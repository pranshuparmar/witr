//go:build darwin

package proc

import "golang.org/x/sys/unix"

// ParentPID returns pid's parent from the kernel (kern.proc.pid's e_ppid),
// or 0 when it can't be read.
func ParentPID(pid int) int {
	k, err := unix.SysctlKinfoProc("kern.proc.pid", pid)
	if err != nil || int(k.Proc.P_pid) != pid {
		return 0
	}
	return int(k.Eproc.Ppid)
}
