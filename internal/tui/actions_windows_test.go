//go:build windows

package tui

import (
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/pranshuparmar/witr/internal/proc"
	"golang.org/x/sys/windows"
)

// startPing starts a long-lived child process to act on.
func startPing(t *testing.T) *exec.Cmd {
	t.Helper()
	c := exec.Command("ping", "-n", "60", "127.0.0.1")
	if err := c.Start(); err != nil {
		t.Skipf("can't start ping: %v", err)
	}
	t.Cleanup(func() {
		_ = c.Process.Kill()
		_ = c.Wait()
	})
	return c
}

// openHandle keeps pid's process object, and so its PID, from being reused
// while a test looks at it.
func openHandle(t *testing.T, pid int, access uint32) windows.Handle {
	t.Helper()
	h, err := windows.OpenProcess(access, false, uint32(pid))
	if err != nil {
		t.Fatalf("OpenProcess(%d): %v", pid, err)
	}
	t.Cleanup(func() { _ = windows.CloseHandle(h) })
	return h
}

// waitSuspended polls, since threads change state asynchronously.
func waitSuspended(pid int, want bool) bool {
	for deadline := time.Now().Add(3 * time.Second); time.Now().Before(deadline); time.Sleep(50 * time.Millisecond) {
		if proc.Suspended(pid) == want {
			return true
		}
	}
	return false
}

func TestWindowsSetNiceRangeGuard(t *testing.T) {
	for _, v := range []int{100, -100, 20, -21} {
		if err := setNice(os.Getpid(), v); err == nil {
			t.Errorf("setNice(%d) should be rejected as out of range", v)
		}
	}
}

func TestWindowsKillAndTerminate(t *testing.T) {
	for name, act := range map[string]func(int) error{"kill": killProcess, "terminate": termProcess} {
		c := startPing(t)
		h := openHandle(t, c.Process.Pid, windows.SYNCHRONIZE)
		if err := act(c.Process.Pid); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		// TerminateProcess returns before the process has fully exited.
		if ev, err := windows.WaitForSingleObject(h, 5000); err != nil || ev != windows.WAIT_OBJECT_0 {
			t.Errorf("%s: process still running (wait = %#x, %v)", name, ev, err)
		}
	}
}

func TestWindowsPauseResume(t *testing.T) {
	c := startPing(t)
	pid := c.Process.Pid

	if err := pauseProcess(pid); err != nil {
		t.Fatalf("pause: %v", err)
	}
	if !waitSuspended(pid, true) {
		t.Fatal("pause didn't suspend the process")
	}
	// A second Pause must not stack, so one Resume brings it back.
	if err := pauseProcess(pid); err != nil {
		t.Fatalf("second pause: %v", err)
	}
	if err := resumeProcess(pid); err != nil {
		t.Fatalf("resume: %v", err)
	}
	if !waitSuspended(pid, false) {
		t.Fatal("one resume after two pauses left the process suspended")
	}

	// Suspensions stacked by another tool are undone by one Resume too.
	h := openHandle(t, pid, windows.PROCESS_SUSPEND_RESUME)
	for range 3 {
		if err := ntCall(procNtSuspendProcess, h, pid); err != nil {
			t.Fatalf("NtSuspendProcess: %v", err)
		}
	}
	if !waitSuspended(pid, true) {
		t.Fatal("NtSuspendProcess didn't suspend the process")
	}
	if err := resumeProcess(pid); err != nil {
		t.Fatalf("resume after three suspensions: %v", err)
	}
	if !waitSuspended(pid, false) {
		t.Error("resume left a process suspended three times still suspended")
	}
}

func TestWindowsSetNiceMapsToPriorityClass(t *testing.T) {
	c := startPing(t)
	h := openHandle(t, c.Process.Pid, windows.PROCESS_QUERY_LIMITED_INFORMATION)
	for _, tt := range []struct {
		nice int
		want uint32
	}{
		{-15, windows.HIGH_PRIORITY_CLASS},
		{-5, windows.ABOVE_NORMAL_PRIORITY_CLASS},
		{0, windows.NORMAL_PRIORITY_CLASS},
		{5, windows.BELOW_NORMAL_PRIORITY_CLASS},
		{15, windows.IDLE_PRIORITY_CLASS},
	} {
		if err := setNice(c.Process.Pid, tt.nice); err != nil {
			t.Fatalf("setNice(%d): %v", tt.nice, err)
		}
		if got, err := windows.GetPriorityClass(h); err != nil || got != tt.want {
			t.Errorf("nice %d: priority class = %#x (%v), want %#x", tt.nice, got, err, tt.want)
		}
	}
}

func TestWindowsActionsRefuseExitedProcess(t *testing.T) {
	c := startPing(t)
	pid := c.Process.Pid
	h := openHandle(t, pid, windows.SYNCHRONIZE|windows.PROCESS_TERMINATE)
	if err := windows.TerminateProcess(h, 1); err != nil {
		t.Fatalf("TerminateProcess: %v", err)
	}
	if ev, err := windows.WaitForSingleObject(h, 5000); err != nil || ev != windows.WAIT_OBJECT_0 {
		t.Fatalf("process didn't exit (wait = %#x, %v)", ev, err)
	}

	for name, act := range map[string]func() error{
		"kill":      func() error { return killProcess(pid) },
		"terminate": func() error { return termProcess(pid) },
		"pause":     func() error { return pauseProcess(pid) },
		"resume":    func() error { return resumeProcess(pid) },
		"renice":    func() error { return setNice(pid, 5) },
	} {
		if err := act(); err == nil || !strings.Contains(err.Error(), "has already exited") {
			t.Errorf("%s on an exited process: err = %v, want \"has already exited\"", name, err)
		}
	}
}
