package target

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	procpkg "github.com/pranshuparmar/witr/internal/proc"
	"github.com/pranshuparmar/witr/pkg/model"
)

// addressOwnerPIDs picks the processes behind a port from its sockets grouped
// by local address (FreeBSD's sockstat): the lowest PID of each address, since
// a forking server's workers share its listener, and each process once, so one
// process bound to both 127.0.0.1 and ::1 is a single owner. Several distinct
// owners go to the caller's multiple-match handling, as on other platforms.
func addressOwnerPIDs(addressToPIDs map[string][]int) []int {
	var pids []int
	for _, list := range addressToPIDs {
		if len(list) == 0 {
			continue
		}
		if pid := slices.Min(list); !slices.Contains(pids, pid) {
			pids = append(pids, pid)
		}
	}
	slices.Sort(pids)
	return pids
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

// matchesExactToken checks whether name matches any token in the cmdline,
// including path components. For example, "core24" matches the argument
// "/snap/core24/1349" because "core24" is a complete path segment.
// Handles both forward slashes and backslashes as path separators.
func matchesExactToken(cmdline, name string) bool {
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
		return ResolvePort(port)
	case model.TargetName:
		return ResolveName(val, exact)
	case model.TargetFile:
		return ResolveFile(t.Value) // a path as given, spaces and all
	default:
		return nil, fmt.Errorf("unknown target")
	}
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
