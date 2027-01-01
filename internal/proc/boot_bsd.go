//go:build darwin || freebsd

package proc

import (
	"time"

	"golang.org/x/sys/unix"
)

// kernBoottime reads kern.boottime. A variable for tests.
var kernBoottime = func() (*unix.Timeval, error) { return unix.SysctlTimeval("kern.boottime") }

// bootTime is when the system started, the zero time when the kernel doesn't
// say: with the current time instead, nothing would seem to have ended since.
func bootTime() time.Time {
	tv, err := kernBoottime()
	if err != nil || tv.Sec <= 0 {
		return time.Time{}
	}
	return time.Unix(tv.Sec, 0)
}
