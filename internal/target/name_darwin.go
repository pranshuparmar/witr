//go:build darwin

package target

import (
	"fmt"
	"os"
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

func ResolveName(name string, exact bool) ([]int, error) {
	var procPIDs []int

	lowerName := strings.ToLower(name)
	selfPid := os.Getpid()

	// Resolve own ancestry to exclude parents (sudo, shell, etc.) from matching
	ignoredPids := make(map[int]bool)
	ignoredPids[selfPid] = true
	if ancestry, err := procpkg.ResolveAncestry(selfPid); err == nil {
		for _, p := range ancestry {
			ignoredPids[p.PID] = true
		}
	}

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

	for pid, rawComm := range comms {
		// Prevent matching the PID itself as a name
		if lowerName == strconv.Itoa(pid) {
			continue
		}

		// Exclude self and ancestry (parent, witr, sudo, etc.)
		if ignoredPids[pid] {
			continue
		}

		comm := strings.ToLower(rawComm)
		args := strings.ToLower(argsByPID[pid])
		// Match against the executable: its name exactly, or anywhere in its
		// path for a substring search.
		var match bool
		if exact {
			match = comm == lowerName || comm[strings.LastIndex(comm, "/")+1:] == lowerName
		} else {
			match = strings.Contains(comm, lowerName)
		}
		if match {
			procPIDs = append(procPIDs, pid)
			continue
		}
		// Match against full command line
		if exact {
			match = matchesExactToken(args, lowerName)
			if match {
				procPIDs = append(procPIDs, pid)
			}
		} else {
			if strings.Contains(args, lowerName) {
				procPIDs = append(procPIDs, pid)
			}
		}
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
		return nil, fmt.Errorf("no running process or service named %q", name)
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
	return parsePSColumn(string(out)), nil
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
