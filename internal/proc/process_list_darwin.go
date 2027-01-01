//go:build darwin

package proc

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/pranshuparmar/witr/internal/sysbin"
	"github.com/pranshuparmar/witr/pkg/model"
	"golang.org/x/sys/unix"
)

// ListProcesses returns a list of all running processes with basic details (PID, Command, State).
// This is used by the TUI to display the process list.
func ListProcesses() ([]model.Process, error) {
	// Use ps to fetch rich information efficiently: pid, ppid, user, lstart, %cpu, rss, %mem, args.
	// comm is excluded from this row because it can contain spaces (e.g.
	// "Microsoft Teams") which breaks the strings.Fields column parse used below;
	// it is asked for separately, for the few processes the kernel names no file
	// for, so the display name is taken from an unambiguous source rather than
	// re-derived from the space-joined args.
	cmd := sysbin.Command("ps", "-axo", "pid,ppid,user,lstart,%cpu,rss,%mem,args")
	cmd.Env = buildEnvForPS()
	out, err := cmd.Output()
	if err != nil {
		// Fallback to fast snapshot if ps fails
		return ListProcessSnapshot()
	}

	pathBuf := make([]byte, procPIDPathInfoMaxSize)

	lines := strings.Split(strings.TrimSpace(string(out)), "\n")

	// Skip header
	if len(lines) > 0 {
		lines = lines[1:]
	}

	paths := make(map[int]string, len(lines))
	var unnamed []int
	for _, line := range lines {
		pidText, _, _ := strings.Cut(strings.TrimSpace(line), " ")
		if pid, err := strconv.Atoi(pidText); err == nil {
			if paths[pid] = executablePath(pid, pathBuf); paths[pid] == "" {
				unnamed = append(unnamed, pid)
			}
		}
	}
	commMap := psComms(unnamed)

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
		started := parseLstart(timeStr)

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
		exe := paths[pid]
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
	procs, err := unix.SysctlKinfoProcSlice("kern.proc.all")
	if err != nil {
		return nil, fmt.Errorf("process list: %w", err)
	}

	pathBuf := make([]byte, procPIDPathInfoMaxSize)
	processes := make([]model.Process, 0, len(procs))
	unnamed := map[int]int{} // by PID, their place in processes
	for i := range procs {
		p := model.Process{PID: int(procs[i].Proc.P_pid), PPID: int(procs[i].Eproc.Ppid)}
		if p.PID == 0 {
			continue // the kernel, which ps doesn't list either
		}
		// A process is named after the file it runs everywhere else
		// (Process.Command, the ancestry, the TUI list), so children in
		// --tree read the same way.
		p.Command = binaryBasename(executablePath(p.PID, pathBuf))
		if p.Command == "" && procs[i].Proc.P_stat == statZombie {
			p.Command = cString(procs[i].Proc.P_comm[:]) // see undefunct
		}
		if p.Command == "" {
			unnamed[p.PID] = len(processes)
		}
		processes = append(processes, p)
	}
	if len(unnamed) == 0 {
		return processes, nil
	}

	// ps's comm, the fallback, follows argv[0] and is vis-encoded ("\040-." for
	// U+202E).
	for pid, command := range psComms(slices.Collect(maps.Keys(unnamed))) {
		processes[unnamed[pid]].Command = undefunct(pid, cmp.Or(binaryBasename(command), command))
	}
	return slices.DeleteFunc(processes, func(p model.Process) bool { return p.Command == "" }), nil
}

const statZombie = 5 // SZOMB (sys/proc.h)

// psComms is ps's comm of each of pids.
func psComms(pids []int) map[int]string {
	if len(pids) == 0 {
		return nil
	}
	out, _ := toolCommand("ps", "-p", pidList(pids), "-o", "pid=,comm=").Output()
	return psRows(string(out), false)
}

// pidList is pids as ps and lsof take them after -p.
func pidList(pids []int) string {
	list := make([]string, len(pids))
	for i, pid := range pids {
		list[i] = strconv.Itoa(pid)
	}
	return strings.Join(list, ",")
}
