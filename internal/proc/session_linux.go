package proc

import "golang.org/x/sys/unix"

// initSession returns PID 1's session, and whether it is known. The kernel
// answers even where /proc hides PID 1 (hidepid).
func initSession() (int, bool) {
	sid, err := unix.Getsid(1)
	return sid, err == nil
}

// SessionID returns pid's session ID, or 0 when it can't be read.
func SessionID(pid int) int {
	sid, err := unix.Getsid(pid)
	if err != nil {
		return 0
	}
	return sid
}
