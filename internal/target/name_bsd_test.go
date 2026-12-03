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
func TestResolveNameLeavesOutItsOwnPS(t *testing.T) {
	named := startNamed(t, t.TempDir(), "ps")
	gone := func(pids []int) []int {
		var out []int
		for _, pid := range pids {
			if errors.Is(syscall.Kill(pid, 0), syscall.ESRCH) {
				out = append(out, pid)
			}
		}
		return out
	}
	// A system ps that exits between the lookup and the check would look the
	// same, so only a vanished PID in every try is a failure.
	var pids, vanished []int
	for range 3 {
		pids = resolveUntil("ps", true, func(p []int) bool { return slices.Contains(p, named.Process.Pid) })
		if vanished = gone(pids); len(vanished) == 0 {
			break
		}
	}
	if !slices.Contains(pids, named.Process.Pid) {
		t.Fatalf("ResolveName(ps) = %v, want the process named ps (%d)", pids, named.Process.Pid)
	}
	if len(vanished) > 0 {
		t.Errorf("ResolveName(ps) = %v, holding %v that no longer exist (witr's own ps)", pids, vanished)
	}
}
