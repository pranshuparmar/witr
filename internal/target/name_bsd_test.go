//go:build darwin || freebsd

package target

import (
	"errors"
	"slices"
	"syscall"
	"testing"
)

// A name lookup for "ps" finds a process named ps, and never the ps witr
// itself ran to list processes, which has exited by the time it's reported.
// Other programs' ps processes come and go meanwhile, so only witr's own is
// looked for (ownPSListed, per OS).
func TestResolveNameLeavesOutItsOwnPS(t *testing.T) {
	named := startNamed(t, t.TempDir(), "ps")
	pids := resolveUntil("ps", true, func(p []int) bool { return slices.Contains(p, named.Process.Pid) })
	if !slices.Contains(pids, named.Process.Pid) {
		t.Fatalf("ResolveName(ps) = %v, want the process named ps (%d)", pids, named.Process.Pid)
	}
	for range 3 {
		if pid := ownPSListed(t, named.Process.Pid); pid != 0 {
			t.Fatalf("the process list holds witr's own ps (pid %d), which no longer exists", pid)
		}
	}
}

// gone reports whether pid no longer exists.
func gone(pid int) bool {
	return errors.Is(syscall.Kill(pid, 0), syscall.ESRCH)
}
