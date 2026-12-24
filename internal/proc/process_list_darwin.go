//go:build darwin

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
	// comm is excluded from this row because it can contain spaces (e.g.
	// "Microsoft Teams") which breaks the strings.Fields column parse used below;
	// it is fetched separately via readPIDCommMap() so the display name is taken
	// from an unambiguous source rather than re-derived from the space-joined args.
	cmd := sysbin.Command("ps", "-axo", "pid,ppid,user,lstart,%cpu,rss,%mem,args")
	cmd.Env = buildEnvForPS()
	out, err := cmd.Output()
	if err != nil {
		// Fallback to fast snapshot if ps fails
		return ListProcessSnapshot()
	}

	commMap := readPIDCommMap()
	pathBuf := make([]byte, procPIDPathInfoMaxSize)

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
		if args, _, err := procArgs(pid); err == nil {
			if c := argvCommandLine(args); c != "" {
				cmdline = c
			}
		}

		// Name the process after the file it runs, as ReadProcess does: a
		// process that rewrites its title (PM2's "PM2 v7: God Daemon
		// (/Users/…/.pm2)") changes what ps calls comm, but not that. Then
		// ps's comm (the full path on macOS, read separately so spaces
		// survive), then the args, which mis-split paths like
		// "/Applications/Microsoft Teams.app/...".
		exe := executablePath(pid, pathBuf)
		displayName := binaryBasename(exe)
		if exe == "" {
			exe = commMap[pid]
		}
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
		displayName = undefunct(pid, displayName)
		if cmdline == "" || cmdline == defunctName {
			cmdline = displayName
		}

		processes = append(processes, model.Process{
			PID:           pid,
			PPID:          ppid,
			Command:       displayName,
			Exe:           exe,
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
// for child/descendant discovery. We avoid full ReadProcess calls to keep
// this path fast and to reduce permission-sensitive reads.
func ListProcessSnapshot() ([]model.Process, error) {
	out, err := toolCommand("ps", "-axo", "pid=,ppid=,comm=").Output()
	if err != nil {
		return nil, fmt.Errorf("ps process list: %w", err)
	}

	pathBuf := make([]byte, procPIDPathInfoMaxSize)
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

		// A process is named after the file it runs everywhere else
		// (Process.Command, the ancestry, the TUI list), so children in
		// --tree read the same way. ps's comm, the fallback, follows argv[0]
		// and is vis-encoded ("\040-." for U+202E).
		command := binaryBasename(executablePath(pid, pathBuf))
		if command == "" {
			command = strings.Join(fields[2:], " ")
			if base := binaryBasename(command); base != "" {
				command = base
			}
			command = undefunct(pid, command)
		}
		processes = append(processes, model.Process{
			PID:     pid,
			PPID:    ppid,
			Command: command,
		})
	}

	return processes, nil
}
