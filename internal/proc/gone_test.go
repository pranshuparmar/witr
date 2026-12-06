package proc

import (
	"os"
	"strconv"
	"testing"
)

func TestGone(t *testing.T) {
	if Gone(os.Getpid()) {
		t.Error("the running test process reads as gone")
	}
	if !Gone(2147483646) {
		t.Error("a PID no process has reads as running")
	}
	// A number past 32 bits can't be a PID; it mustn't wrap around to one
	// (1<<32 to 0, witr's own process group).
	if strconv.IntSize == 64 {
		big := int64(1) << 32
		for _, pid := range []int64{big, big + 1} {
			if !Gone(int(pid)) {
				t.Errorf("Gone(%d) = false: a 64-bit number wrapped to a running PID", pid)
			}
		}
	}
}

// KernelPID names the kernel's own processes, which ListAll leaves out, and
// no ordinary one.
func TestKernelPID(t *testing.T) {
	if !KernelPID(0) {
		t.Error("PID 0 is the kernel's")
	}
	if KernelPID(os.Getpid()) {
		t.Error("the running test process reads as the kernel's")
	}
	if KernelPID(2147483646) {
		t.Error("a PID no process has reads as the kernel's")
	}
}
