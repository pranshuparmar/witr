//go:build !windows

package proc

import (
	"os/exec"
	"syscall"
	"testing"
	"time"
)

func TestStopped(t *testing.T) {
	c := exec.Command("sleep", "30")
	if err := c.Start(); err != nil {
		t.Skip("can't start sleep:", err)
	}
	defer func() {
		_ = c.Process.Kill()
		_ = c.Wait()
	}()
	pid := c.Process.Pid
	waitFor := func(want bool) bool {
		for deadline := time.Now().Add(3 * time.Second); time.Now().Before(deadline); time.Sleep(10 * time.Millisecond) {
			if Stopped(pid) == want {
				return true
			}
		}
		return false
	}
	if !waitFor(false) {
		t.Fatal("a running process reads as stopped")
	}
	_ = syscall.Kill(pid, syscall.SIGSTOP)
	if !waitFor(true) {
		t.Error("a process sent SIGSTOP never reads as stopped")
	}
	_ = syscall.Kill(pid, syscall.SIGCONT)
	if !waitFor(false) {
		t.Error("a continued process still reads as stopped")
	}
	if Stopped(2147483646) {
		t.Error("a PID no process has reads as stopped")
	}
}
