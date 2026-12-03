//go:build freebsd

package proc

import (
	"os"
	"testing"
)

// A parent that see_other_uids=0 hides answers kill(pid, 0) with ESRCH, as an
// exited one does; a child that still names it as its parent tells them apart.
func TestGoneHiddenParent(t *testing.T) {
	old := namedAsParent
	t.Cleanup(func() { namedAsParent = old })
	namedAsParent = func(pid int) bool { return pid == 2147483646 }
	if Gone(2147483646) {
		t.Error("a PID that a visible process names as its parent reads as gone")
	}
	namedAsParent = func(int) bool { return false }
	if !Gone(2147483646) {
		t.Error("a PID no process has and none names as parent reads as running")
	}
}

func TestNamedAsParent(t *testing.T) {
	// The test binary is go test's child, so its parent is named.
	if !namedAsParent(os.Getppid()) {
		t.Errorf("namedAsParent(%d) = false for the test's own parent", os.Getppid())
	}
	if namedAsParent(2147483646) {
		t.Error("namedAsParent is true for a PID no process has")
	}
}
