package target

import (
	"errors"
	"fmt"
	"path"
	"slices"
	"strconv"
	"strings"

	procpkg "github.com/pranshuparmar/witr/internal/proc"
	"github.com/pranshuparmar/witr/pkg/model"
)

// socketOwners picks the processes behind a port from the holders of each of
// its sockets: the holders no other holder of the same socket started (at any
// depth, through parentOf), since a forking server's workers inherit its
// listener, and each process once, so one process bound to both 127.0.0.1
// and ::1 is a single owner. Sockets stay apart: servers with sockets of
// their own on one address (SO_REUSEPORT) are separate owners, for the
// caller's multiple-match handling.
func socketOwners(holders map[string][]int, parentOf func(int) int) []int {
	var pids []int
	for _, group := range holders {
		for _, pid := range group {
			if !slices.Contains(pids, pid) && !startedByHolder(pid, group, parentOf) {
				pids = append(pids, pid)
			}
		}
	}
	slices.Sort(pids)
	return pids
}

// startedByHolder reports whether one of pid's ancestors is in group.
func startedByHolder(pid int, group []int, parentOf func(int) int) bool {
	seen := map[int]bool{pid: true}
	for p := parentOf(pid); p > 0 && !seen[p]; p = parentOf(p) {
		if slices.Contains(group, p) {
			return true
		}
		seen[p] = true
	}
	return false
}

// socketPassers open a socket and hand it to the program they start: inetd's
// and xinetd's wait services, supervisord's fcgi-program, circus's
// use_sockets, einhorn. Sharing the socket with that program, the program
// answers for it, as with systemd's socket activation and launchd's.
var socketPassers = map[string]bool{"inetd": true, "xinetd": true, "supervisord": true, "circusd": true, "einhorn": true}

// passesSocket reports whether pid runs one of socketPassers, as its command
// line names it. A variable for tests.
var passesSocket = func(pid int) bool {
	return socketPassers[commandProgram(procpkg.GetCmdline(pid))]
}

// commandProgram is the program a command line runs: its first word's file
// name, or for an interpreter the script it's given (python3
// /usr/bin/supervisord) or the module (python3 -m supervisor.supervisord).
func commandProgram(cmdline string) string {
	words := strings.Fields(cmdline)
	if len(words) == 0 {
		return ""
	}
	name := path.Base(words[0])
	// macOS's framework Python runs as Python.app's "Python".
	interp := strings.ToLower(name)
	if !strings.HasPrefix(interp, "python") && !strings.HasPrefix(interp, "ruby") && !strings.HasPrefix(interp, "perl") {
		return name
	}
	i, module, ok := procpkg.ScriptArg(interp, words[1:])
	switch {
	case !ok:
		return name
	case module: // python3 -m supervisor.supervisord
		return words[1+i][strings.LastIndex(words[1+i], ".")+1:]
	}
	return path.Base(words[1+i])
}

// dropPassers leaves out of each socket's holders the ones passes reports,
// when another holder of the socket remains: the program they handed it to.
func dropPassers(holders map[string][]int, passes func(int) bool) {
	for key, group := range holders {
		if slices.ContainsFunc(group, func(pid int) bool { return !passes(pid) }) {
			holders[key] = slices.DeleteFunc(group, passes)
		}
	}
}

// untruncated is a process's name when the system keeps only max characters
// of it: the program name from argv0, when that begins with what was kept.
func untruncated(comm, argv0 string, max int) string {
	if len(comm) < max {
		return comm
	}
	if base := argv0[strings.LastIndex(argv0, "/")+1:]; strings.HasPrefix(base, comm) {
		return base
	}
	return comm
}

// MatchesExactToken checks whether name matches any token in the cmdline,
// including path components. For example, "core24" matches the argument
// "/snap/core24/1349" because "core24" is a complete path segment.
// Handles both forward slashes and backslashes as path separators.
func MatchesExactToken(cmdline, name string) bool {
	if name == "" {
		return false
	}
	for _, part := range splitCmdlineTokens(cmdline) {
		if part == name {
			return true
		}
		// Normalize backslashes to forward slashes for uniform splitting
		normalized := strings.ReplaceAll(part, "\\", "/")
		for _, seg := range strings.Split(normalized, "/") {
			if seg == name {
				return true
			}
		}
	}
	return false
}

// splitCmdlineTokens splits a command line into argv tokens, as the process's
// own OS does (proc.SplitCommandLine).
func splitCmdlineTokens(cmdline string) []string {
	return procpkg.SplitCommandLine(cmdline)
}

func Resolve(t model.Target, exact bool) ([]int, error) {
	if err := Validate(t); err != nil {
		return nil, err
	}
	val := strings.TrimSpace(t.Value)

	switch t.Type {
	case model.TargetPID:
		pid, _ := strconv.Atoi(val)
		return []int{pid}, nil
	case model.TargetPort:
		port, _ := strconv.Atoi(val)
		pids, err := ResolvePort(port)
		return pids, inOwnNetworks(port, heldByClosed(port, err))
	case model.TargetName:
		return ResolveName(val, exact)
	case model.TargetFile:
		return ResolveFile(t.Value) // a path as given, spaces and all
	default:
		return nil, fmt.Errorf("unknown target")
	}
}

// socketState is procpkg.GetSocketStateForPort; a variable for tests.
var socketState = procpkg.GetSocketStateForPort

// heldByClosed adds to err, a port lookup that found no process, that a
// closed connection still holds the port, when one does. No process has such
// a socket: the system keeps it until the connection is over, and until then
// a server may fail to bind the port ("address already in use").
func heldByClosed(port int, err error) error {
	if !errors.Is(err, ErrNotFound) {
		return err
	}
	s := socketState(port)
	if s == nil {
		return err
	}
	switch s.State {
	case "TIME_WAIT", "FIN_WAIT_1", "FIN_WAIT_2", "LAST_ACK", "CLOSING":
		return NotFound("%s; a closed connection still holds it (%s)", err, s.State)
	}
	return err
}

// Validate checks a target's value as Resolve does, without looking anything
// up: a value that isn't empty or only spaces, a positive PID, a port from 1
// to 65535. A file's path is otherwise taken as given.
func Validate(t model.Target) error {
	val := strings.TrimSpace(t.Value)
	if val == "" {
		return fmt.Errorf("invalid %s: must not be empty", t.Type)
	}
	switch t.Type {
	case model.TargetPID:
		pid, err := strconv.Atoi(val)
		if err != nil {
			return fmt.Errorf("invalid pid")
		}
		if pid <= 0 {
			return fmt.Errorf("invalid pid: must be a positive integer")
		}
	case model.TargetPort:
		port, err := strconv.Atoi(val)
		if err != nil {
			return fmt.Errorf("invalid port")
		}
		if port < 1 || port > 65535 {
			return fmt.Errorf("invalid port: must be between 1 and 65535")
		}
	}
	return nil
}
