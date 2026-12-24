//go:build darwin || freebsd

package proc

import (
	"runtime"

	"golang.org/x/sys/unix"
)

// sessionID returns pid's session ID, or 0 when it can't be read.
func sessionID(pid int) int {
	sid, err := unix.Getsid(pid)
	if err != nil {
		return 0
	}
	return sid
}

// initSession returns PID 1's session, and whether it is known. FreeBSD's
// init always leads its own, which can't be asked for where PID 1 is hidden.
func initSession() (int, bool) {
	if runtime.GOOS == "freebsd" {
		return 1, true
	}
	sid := sessionID(1)
	return sid, sid > 0
}
