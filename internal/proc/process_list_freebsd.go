//go:build freebsd

package proc

import (
	"fmt"
	"strconv"
	"strings"

	"time"

	"github.com/pranshuparmar/witr/internal/sysbin"
	"github.com/pranshuparmar/witr/pkg/model"
)

// ListProcesses returns a list of all running processes with basic details (PID, Command, State).
// This is used by the TUI to display the process list.
func ListProcesses() ([]model.Process, error) {
	// Use ps to fetch rich information efficiently: pid, ppid, user, lstart, %cpu, rss, %mem, args.
	// comm is excluded from this row because it can contain spaces which breaks
	// the strings.Fields column parse used below; it is fetched separately via
	// readPIDCommMap() so the display name comes from an unambiguous source
	// instead of being re-derived from the space-joined args.
	// LC_ALL=C is required so lstart yields the expected 5-token English format;
	// otherwise field offsets shift and %cpu picks up the rss column
	cmd := sysbin.Command("ps", "-axo", "pid,ppid,user,lstart,%cpu,rss,%mem,args")
	cmd.Env = buildEnvForPS()
	out, err := cmd.Output()
	if err != nil {
		// Fallback to fast snapshot if ps fails
		return ListProcessSnapshot()
	}

	commMap := readPIDCommMap()

	lines := strings.Split(strings.TrimSpace(string(out)), "\n")

	// Skip header
	if len(lines) > 0 {
		lines = lines[1:]
	}

	processes := make([]model.Process, 0, len(lines))
	for _, line := range lines {
		if strings.TrimSpace(line) == "" {
			continue
		}
		fields := strings.Fields(line)

		// Expected minimum fields: pid(1) + ppid(1) + user(1) + lstart(5) + cpu(1) + rss(1) + mem(1) = 11
		if len(fields) < 11 {
			continue
		}

		pid, err := strconv.Atoi(fields[0])
		if err != nil {
			continue
		}
		ppid, err := strconv.Atoi(fields[1])
		if err != nil {
			continue
		}
		user := fields[2]

		// lstart format: "Mon Jan 1 12:00:00 2024" (5 fields)
		timeStr := strings.Join(fields[3:8], " ")
		started, _ := time.Parse("Mon Jan 2 15:04:05 2006", timeStr)

		cpu, _ := strconv.ParseFloat(fields[8], 64)
		rss, _ := strconv.ParseUint(fields[9], 10, 64)
		rss *= 1024

		mem, _ := strconv.ParseFloat(fields[10], 64)

		cmdline := ""
		if len(fields) > 11 {
			cmdline = strings.Join(fields[11:], " ")
		}
		// The command line and name as ReadProcess reads them. The kernel's
		// copy of the arguments is whole and as given, where ps's is cut
		// and escapes control characters; kernel processes have none, and
		// keep ps's "[name]".
		if argv, err := kernelArgs(pid); err == nil {
			cmdline = strings.Join(argv, " ")
		}

		// Name the process after the file it runs (a shebang script after
		// its interpreter), then the kernel's name for it, read apart from
		// the args so names with spaces survive, then the args.
		exe, _ := kernelExe(pid)
		displayName := binaryBasename(exe)
		if displayName == "" {
			displayName = binaryBasename(commMap[pid])
		}
		if displayName == "" {
			displayName = extractExecutableName(cmdline)
		}
		if displayName == "" && len(fields) > 11 {
			displayName = fields[11]
		}
		if displayName == "" {
			continue
		}
		if cmdline == "" {
			cmdline = displayName
		}

		processes = append(processes, model.Process{
			PID:           pid,
			PPID:          ppid,
			Command:       displayName,
			User:          user,
			StartedAt:     started,
			CPUPercent:    cpu,
			MemoryRSS:     rss,
			MemoryPercent: mem,
			Cmdline:       cmdline,
		})
	}

	return processes, nil
}

// ListProcessSnapshot collects a lightweight view of running processes
// for child/descendant discovery. We use ps on FreeBSD similar to Darwin.
func ListProcessSnapshot() ([]model.Process, error) {
	out, err := toolCommand("ps", append([]string{"-ax"}, psColumns("pid=,ppid=,comm=")...)...).Output()
	if err != nil {
		return nil, fmt.Errorf("ps process list: %w", err)
	}

	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	processes := make([]model.Process, 0, len(lines))
	for _, line := range lines {
		if strings.TrimSpace(line) == "" {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 3 {
			continue
		}

		pid, err := strconv.Atoi(fields[0])
		if err != nil {
			continue
		}
		ppid, err := strconv.Atoi(fields[1])
		if err != nil {
			continue
		}

		command := strings.Join(fields[2:], " ")
		processes = append(processes, model.Process{
			PID:     pid,
			PPID:    ppid,
			Command: command,
		})
	}

	return processes, nil
}
