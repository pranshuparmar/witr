//go:build windows

package proc

import (
	"os"
	"os/exec"
	"testing"

	"golang.org/x/sys/windows"
)

func TestGoneWindows(t *testing.T) {
	if Gone(os.Getpid()) || Gone(4) {
		t.Error("witr itself and the System process are running")
	}
	if !Gone(os.Getpid()+1) || !Gone(0) || !Gone(1<<40) {
		t.Error("a PID Windows only rounds to a process, PID 0 and a PID past 32 bits name no process")
	}

	// An exited process another handle keeps is gone, though the system
	// still lists it.
	cmd := exec.Command("cmd.exe", "/c", "exit 3")
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	pid := cmd.Process.Pid
	h, err := windows.OpenProcess(windows.SYNCHRONIZE, false, uint32(pid))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = windows.CloseHandle(h) }()
	_ = cmd.Wait()
	if !Gone(pid) {
		t.Errorf("pid %d exited but reads as running", pid)
	}
}
