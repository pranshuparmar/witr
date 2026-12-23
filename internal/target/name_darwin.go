//go:build darwin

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

// isValidServiceLabel validates that a launchd service label contains only
// safe characters to prevent command injection. Valid labels contain only
// alphanumeric characters, dots, hyphens, and underscores.
var validServiceLabelRegex = regexp.MustCompile(`^[a-zA-Z0-9._-]+$`)

func isValidServiceLabel(label string) bool {
	if len(label) == 0 || len(label) > 256 {
		return false
	}
	return validServiceLabelRegex.MatchString(label)
}

// ResolveName finds processes by name, and by command line only when no
// process has that name, as on every OS.
func ResolveName(name string, exact bool) ([]int, error) {
	var byName, byCmdline []int

	lowerName := strings.ToLower(name)
	skip, nameOnly := callerChain()

	// The executable (comm, a full path that may hold spaces) and the command
	// line come from separate listings, so neither is split at a space.
	comms, err := psColumn("comm")
	if err != nil {
		return nil, fmt.Errorf("failed to list processes: %w", err)
	}
	argsByPID, err := psColumn("args")
	if err != nil {
		return nil, fmt.Errorf("failed to list processes: %w", err)
	}
	listed := make([]int, 0, len(comms))
	for pid := range comms {
		listed = append(listed, pid)
	}
	exes := procpkg.ExecutableNames(listed)

	for pid, rawComm := range comms {
		// Prevent matching the PID itself as a name
		if lowerName == strconv.Itoa(pid) {
			continue
		}

		if skip[pid] {
			continue
		}

		rawArgs := argsByPID[pid]
		// ps names a zombie "<defunct>" in both columns; every report and
		// list names it after its command, as Linux and FreeBSD do, so the
		// lookup does too.
		if kernelName := procpkg.Undefunct(pid, rawComm); kernelName != rawComm {
			rawComm = kernelName
			if rawArgs == procpkg.DefunctName {
				rawArgs = kernelName
			}
		}
		comm := strings.ToLower(rawComm)
		exe := strings.ToLower(exes[pid])
		args := strings.ToLower(rawArgs)
		// Match against what ps calls the executable: its name exactly, or
		// anywhere in its path for a substring search. Then against the name
		// of the file it runs, which the process list shows.
		var match bool
		if exact {
			match = comm == lowerName || comm[strings.LastIndex(comm, "/")+1:] == lowerName || exe == lowerName
		} else {
			match = strings.Contains(OwnName(comm), lowerName) || strings.Contains(exe, lowerName)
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

	// Service detection (launchd)
	servicePID, _ := resolveLaunchdServicePID(name)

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

// psColumn lists one ps column for every process, by PID, in the locale witr
// reads ps in.
func psColumn(column string) (map[int]string, error) {
	cmd := sysbin.Command("ps", "-axo", "pid=,"+column+"=")
	cmd.Env = procpkg.PSEnv()
	out, err := cmd.Output()
	if err != nil {
		return nil, err
	}
	rows := parsePSColumn(string(out))
	// ps lists itself. It has exited by now, so `witr -x ps` would name a
	// process that no longer exists.
	delete(rows, cmd.Process.Pid)
	return rows, nil
}

// parsePSColumn reads "pid value" lines; the value is the rest of the line,
// spaces included.
func parsePSColumn(out string) map[int]string {
	rows := map[int]string{}
	for line := range strings.Lines(out) {
		pidText, value, _ := strings.Cut(strings.TrimSpace(line), " ")
		if pid, err := strconv.Atoi(pidText); err == nil {
			rows[pid] = strings.TrimSpace(value)
		}
	}
	return rows
}

// resolveLaunchdServicePID tries to resolve a launchd service and returns its PID if running.
func resolveLaunchdServicePID(name string) (int, error) {
	// Validate input before using in command
	if !isValidServiceLabel(name) {
		return 0, fmt.Errorf("invalid service name %q", name)
	}

	// Try common launchd service label patterns
	labels := []string{
		name,
		"com.apple." + name,
		"org." + name,
		"io." + name,
	}

	for _, label := range labels {
		// All labels are derived from validated name, so they're safe
		// launchctl print system/<label> or gui/<uid>/<label>
		out, err := sysbin.Command("launchctl", "print", "system/"+label).Output()
		if err == nil {
			// Parse output to find PID
			// Look for "pid = <number>"
			for line := range strings.Lines(string(out)) {
				line = strings.TrimSpace(line)
				if strings.HasPrefix(line, "pid = ") {
					pidStr := strings.TrimPrefix(line, "pid = ")
					pid, err := strconv.Atoi(strings.TrimSpace(pidStr))
					if err == nil && pid > 0 {
						return pid, nil
					}
				}
			}
		}
	}

	return 0, fmt.Errorf("service %q not found", name)
}
