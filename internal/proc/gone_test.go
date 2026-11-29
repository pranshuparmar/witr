package proc

import (
	"os"
	"testing"
)

func TestGone(t *testing.T) {
	if Gone(os.Getpid()) {
		t.Error("the running test process reads as gone")
	}
	if !Gone(2147483646) {
		t.Error("a PID no process has reads as running")
	}
}
