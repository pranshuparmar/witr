//go:build freebsd

package target

import (
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"

	procpkg "github.com/pranshuparmar/witr/internal/proc"
	"github.com/pranshuparmar/witr/internal/sysbin"
)

// isValidServiceLabel validates that a service name contains only
// safe characters to prevent command injection. Valid names contain only
// alphanumeric characters, dots, hyphens, and underscores.
var validServiceLabelRegex = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9._-]*$`)

func isValidServiceLabel(label string) bool {
	if len(label) == 0 || len(label) > 256 {
		return false
	}
	return validServiceLabelRegex.MatchString(label)
}

// maxComLen is the longest name FreeBSD keeps for a process (MAXCOMLEN).
const maxComLen = 19

// ResolveName finds processes by name, and by command line only when no
// process has that name, as on every OS.
func ResolveName(name string, exact bool) ([]int, error) {
	var byName, byCmdline []int

	lowerName := strings.ToLower(name)
	skip, nameOnly := callerChain()

	rows, err := nameRows()
	if err != nil {
		return nil, err
	}
	for _, r := range rows {
		pid := r.pid
		// Prevent matching the PID itself as a name
		if lowerName == strconv.Itoa(pid) {
			continue
		}
		if skip[pid] {
			continue
		}

		comm := strings.ToLower(r.comm)
		args := strings.ToLower(r.args)

		// Match against command name
		var match bool
		if exact {
			match = r.namedExactly(lowerName)
		} else {
			match = strings.Contains(comm, lowerName)
		}
		if match {
			byName = append(byName, pid)
			continue
		}
		if nameOnly[pid] {
			continue
		}
		if exact {
			match = MatchesExactToken(args, lowerName)
		} else {
			match = strings.Contains(args, lowerName)
		}
		if match {
			byCmdline = append(byCmdline, pid)
		}
	}
	procPIDs := byName
	if len(procPIDs) == 0 {
		procPIDs = byCmdline
	}

	// Service detection (rc.d)
	servicePID, _ := resolveRcServicePID(name)

	// Merge and dedupe matches, keeping service PID first.
	seen := map[int]bool{}
	var procUnique []int
	for _, pid := range procPIDs {
		if pid == servicePID || seen[pid] {
			continue
		}
		seen[pid] = true
		procUnique = append(procUnique, pid)
	}
	sort.Ints(procUnique)

	var pids []int
	if servicePID > 0 {
		pids = append(pids, servicePID)
	}
	pids = append(pids, procUnique...)

	if len(pids) == 0 {
		return nil, NotFound("no running process or service named %q", name)
	}
	return pids, nil
}

// nameRow is one process's name (untruncated where its first argument shows
// more) and command line, for ResolveName.
type nameRow struct {
	pid        int
	comm, args string
	raw        string // the kernel's name, cut at maxComLen, as ps shows it
}

// namedExactly reports whether r is named name (lowercase) for --exact: its
// whole name, or the name cut at maxComLen, as ps, top and pgrep show it.
func (r nameRow) namedExactly(name string) bool {
	return strings.ToLower(r.comm) == name || len(r.raw) == maxComLen && strings.ToLower(r.raw) == name
}

// nameRows lists every process's name and command line from the kernel,
// byte for byte, so a name with a blank, a tab, a newline or bytes that
// aren't UTF-8 can be found. ps's text is the fallback.
func nameRows() ([]nameRow, error) {
	procs, err := procpkg.KernelProcesses()
	if err != nil {
		return psNameRows()
	}
	rows := make([]nameRow, 0, len(procs))
	for _, p := range procs {
		r := nameRow{pid: p.PID, comm: p.Comm, raw: p.Comm}
		if len(p.Args) > 0 {
			r.comm = untruncated(p.Comm, p.Args[0], maxComLen)
			r.args = strings.Join(p.Args, " ")
		}
		rows = append(rows, r)
	}
	return rows, nil
}

// psNameRows reads ps's columns. A name with a blank in it is cut there.
func psNameRows() ([]nameRow, error) {
	cmd := sysbin.Command("ps", "-axww", "-o", "pid", "-o", "comm", "-o", "args")
	cmd.Env = procpkg.PSEnv()
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("failed to list processes: %w", err)
	}
	var rows []nameRow
	for i, line := range strings.Split(string(out), "\n") {
		fields := strings.Fields(line)
		if i == 0 || len(fields) < 2 {
			continue
		}
		pid, err := strconv.Atoi(fields[0])
		// ps lists itself. It has exited by now, so `witr -x ps` would name a
		// process that no longer exists.
		if err != nil || pid == cmd.Process.Pid {
			continue
		}
		r := nameRow{pid: pid, comm: fields[1], raw: fields[1]}
		if len(fields) > 2 {
			r.comm = untruncated(fields[1], fields[2], maxComLen)
			r.args = strings.Join(fields[2:], " ")
		}
		rows = append(rows, r)
	}
	return rows, nil
}

// resolveRcServicePID tries to resolve a FreeBSD rc.d service and returns its PID if running.
func resolveRcServicePID(name string) (int, error) {
	// Validate input before using in command
	if !isValidServiceLabel(name) {
		return 0, fmt.Errorf("invalid service name %q", name)
	}

	// The script's pidfile, when its PID runs what the script starts.
	if pid := procpkg.RcServicePID(name); pid > 0 {
		return pid, nil
	}

	// Try service <name> status
	out, err := sysbin.Command("service", name, "status").Output()
	if err == nil {
		outStr := string(out)
		// Look for "is running as pid <number>" or "PID: <number>"
		if strings.Contains(outStr, "is running") {
			// Extract PID from output
			if idx := strings.Index(outStr, "pid "); idx != -1 {
				start := idx + 4
				end := start
				for end < len(outStr) && outStr[end] >= '0' && outStr[end] <= '9' {
					end++
				}
				if end > start {
					pid, err := strconv.Atoi(outStr[start:end])
					if err == nil && pid > 0 {
						return pid, nil
					}
				}
			}
		}
	}

	return 0, fmt.Errorf("service %q not found", name)
}
