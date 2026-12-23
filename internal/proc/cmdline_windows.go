//go:build windows

package proc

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
