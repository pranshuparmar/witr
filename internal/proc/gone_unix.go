//go:build !windows && !freebsd

package proc

import (
	"errors"
	"math"

	"golang.org/x/sys/unix"
)

// processGone reports whether pid no longer exists. A process we can't see or
// signal (another user's under a hidden /proc) still exists, and PID 1 never
// exits even when it is invisible from inside a jail.
func processGone(pid int) bool {
	// kill takes a 32-bit pid_t, so a larger number would wrap around to
	// another process (4294967296 to 0, witr's own process group).
	if pid > math.MaxInt32 {
		return true
	}
	return pid != 1 && errors.Is(unix.Kill(pid, 0), unix.ESRCH)
}

// Gone reports whether pid no longer names a running process. A process that
// exists but can't be read is not gone.
func Gone(pid int) bool { return processGone(pid) }
