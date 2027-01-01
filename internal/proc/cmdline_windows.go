//go:build windows

package proc

import (
	"syscall"
	"time"
)

// GetCmdline returns a process's command line, or its program's file name
// where witr may not open the process.
func GetCmdline(pid int) string {
	if cmdline := windowsProcessCmdline(pid); cmdline != "" {
		return cmdline
	}
	procs, err := enumerateProcesses()
	if err != nil {
		return "(unknown)"
	}
	for _, p := range procs {
		if p.PID == pid && p.Exe != "" {
			return p.Exe
		}
	}
	return "(unknown)"
}

// CommandLine is the command line ReadProcess gives pid, read without the rest
// of what it holds: a name lookup may ask every process for its own.
func CommandLine(pid int) string {
	if h, err := syscall.OpenProcess(PROCESS_QUERY_LIMITED_INFORMATION, false, uint32(pid)); err == nil {
		line, age := processCmdline(h), time.Since(getProcessStartTime(h))
		_ = syscall.CloseHandle(h)
		if line != "" && (age < 0 || age >= startingFor) {
			return line
		}
	}
	// One that is only just starting, or has none that witr may read.
	info, err := GetProcessDetailedInfo(pid)
	if err != nil {
		return ""
	}
	return info.CommandLine
}
