//go:build windows

package proc

import (
	"github.com/pranshuparmar/witr/pkg/model"
)

// ListProcesses returns all running processes with the columns the TUI renders:
// PID/PPID/command name, owner, start time, command line, CPU% and resident
// memory. The system's process list has the figures of every process; each one
// is opened for its owner and command line, which are left empty where they
// can't be read (protected/system processes without elevation) rather than
// failing the whole list. The TUI loads this asynchronously.
//
// The command line is read via NtQueryInformationProcess (windowsProcessCmdline)
// rather than a PEB walk, so it performs no remote process-memory access and is
// safe to call across every process.
func ListProcesses() ([]model.Process, error) {
	procs, err := enumerateProcesses()
	if err != nil {
		return nil, err
	}

	suspended := suspendedPIDs()
	out := make([]model.Process, 0, len(procs))
	for _, p := range procs {
		// PID 0 is the System Idle Process, a placeholder rather than a
		// process; the CLI rejects it too.
		if p.PID == 0 {
			continue
		}
		var cpu float64
		if !p.Started.IsZero() {
			cpu = averageCPU(p.CPU, p.Started)
		}
		out = append(out, model.Process{
			PID:           p.PID,
			PPID:          p.PPID,
			Command:       p.Exe,
			Cmdline:       windowsProcessCmdline(p.PID),
			User:          readUser(p.PID),
			StartedAt:     p.Started,
			CPUPercent:    cpu,
			MemoryRSS:     p.Memory,
			MemoryPercent: windowsMemoryPercent(p.Memory),
			Health:        windowsHealth(p.Memory, p.CPU, suspended[p.PID], kernelsOwn(p.PID, p.PPID, p.Exe)),
		})
	}
	return out, nil
}

// ListProcessSnapshot collects a lightweight view of running processes for
// child/descendant discovery, with each one's start time: Windows never
// updates a parent PID, so a process whose parent exited still names it, and
// a newer process given that PID isn't its parent (ReusedParent).
func ListProcessSnapshot() ([]model.Process, error) {
	procs, err := enumerateProcesses()
	if err != nil {
		return nil, err
	}
	out := make([]model.Process, 0, len(procs))
	for _, p := range procs {
		out = append(out, model.Process{
			PID:       p.PID,
			PPID:      p.PPID,
			Command:   p.Exe,
			StartedAt: p.Started,
		})
	}
	return out, nil
}
