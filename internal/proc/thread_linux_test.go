//go:build linux

package proc

import (
	"os"
	"runtime"
	"testing"

	"golang.org/x/sys/unix"
)

func TestThreadGroupOf(t *testing.T) {
	status := "Name:\tworker\nUmask:\t0022\nState:\tS (sleeping)\nTgid:\t812\nNgid:\t0\nPid:\t815\nPPid:\t1\n"
	if got := threadGroupOf(815, status); got != 812 {
		t.Errorf("a thread of 812: got %d", got)
	}
	if got := threadGroupOf(812, "Name:\tserver\nTgid:\t812\nPid:\t812\n"); got != 0 {
		t.Errorf("a process is its own thread group, not a thread: got %d", got)
	}
	for _, s := range []string{"", "Name:\tx\n", "Tgid:\tx\n", "Tgid:\t0\n"} {
		if got := threadGroupOf(5, s); got != 0 {
			t.Errorf("threadGroupOf(%q) = %d, want 0", s, got)
		}
	}
}

// A thread of this process belongs to it; the process itself is no thread.
func TestThreadGroup(t *testing.T) {
	tid := make(chan int)
	done := make(chan struct{})
	go func() {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		tid <- unix.Gettid()
		<-done
	}()
	thread := <-tid
	defer close(done)
	if thread != os.Getpid() {
		if got := ThreadGroup(thread); got != os.Getpid() {
			t.Errorf("ThreadGroup(%d) = %d, want this process, %d", thread, got, os.Getpid())
		}
	}
	if got := ThreadGroup(os.Getpid()); got != 0 {
		t.Errorf("ThreadGroup(self) = %d, want 0", got)
	}
}
