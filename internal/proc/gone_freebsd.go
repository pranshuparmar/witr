//go:build freebsd

package proc

import (
	"context"
	"errors"
	"math"
	"strconv"
	"strings"

	"github.com/pranshuparmar/witr/internal/batch"
	"github.com/pranshuparmar/witr/internal/sysbin"
	"golang.org/x/sys/unix"
)

// processGone reports whether pid no longer exists. FreeBSD answers ESRCH,
// not EPERM, for a process hidden by security.bsd.see_other_uids=0 (or
// see_other_gids, or a jail), so ESRCH alone doesn't mean it exited. It
// still exists while a process we can see names it as its parent: the kernel
// gives a dead process's children a new parent at once. PID 1 never exits.
func processGone(pid int) bool {
	// kill takes a 32-bit pid_t, so a larger number would wrap around to
	// another process (4294967296 to 0, witr's own process group).
	if pid > math.MaxInt32 {
		return true
	}
	if pid == 1 || !errors.Is(unix.Kill(pid, 0), unix.ESRCH) {
		return false
	}
	return !namedAsParent(pid)
}

// Gone reports whether pid no longer names a running process. A process that
// exists but can't be seen or read is not gone.
func Gone(pid int) bool { return processGone(pid) }

// namedAsParent reports whether a process we can see has pid as its parent.
// A hook for tests.
var namedAsParent = func(pid int) bool {
	ctx, cancel := context.WithTimeout(batch.Context(), runtimeQueryTimeout)
	defer cancel()
	cmd := sysbin.CommandContext(ctx, "ps", "-ax", "-o", "ppid=")
	cmd.Env = buildEnvForPS()
	out, err := cmd.Output()
	if err != nil {
		return false
	}
	return hasField(string(out), strconv.Itoa(pid))
}

func hasField(out, want string) bool {
	for _, f := range strings.Fields(out) {
		if f == want {
			return true
		}
	}
	return false
}
