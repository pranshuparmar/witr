//go:build windows

package proc

import (
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"syscall"
	"testing"

	"github.com/pranshuparmar/witr/internal/batch"
	"golang.org/x/sys/windows"
)

func TestGoneWindows(t *testing.T) {
	if Gone(os.Getpid()) || Gone(4) {
		t.Error("witr itself and the System process are running")
	}
	if !Gone(os.Getpid()+1) || !Gone(0) {
		t.Error("a PID Windows only rounds to a process and PID 0 name no process")
	}
	// Past 32 bits only where int holds it (not on windows/386).
	if past32 := int64(1) << 40; strconv.IntSize == 64 && !Gone(int(past32)) {
		t.Error("a PID past 32 bits names no process")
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

// Only a process witr may not open is read from the process snapshot; one
// whose PID names no process any more is not.
func TestSnapshotFallback(t *testing.T) {
	for _, c := range []struct {
		err  error
		want bool
	}{
		{syscall.ERROR_ACCESS_DENIED, true},
		{fmt.Errorf("open: %w", syscall.ERROR_ACCESS_DENIED), true},
		{syscall.Errno(87), false}, // ERROR_INVALID_PARAMETER: no such process
		{syscall.ERROR_FILE_NOT_FOUND, false},
	} {
		if got := snapshotFallback(c.err); got != c.want {
			t.Errorf("snapshotFallback(%v) = %v, want %v", c.err, got, c.want)
		}
	}
}

// In a witr all run the process snapshot lasts the whole run, so a process
// that exits during it is still listed there; it must read as gone, not be
// explained from the snapshot with an unknown user and a bare name.
func TestReadProcessExitedDuringRun(t *testing.T) {
	end := batch.Begin()
	defer end()
	cmd := exec.Command("cmd.exe", "/c", "ping -n 3 127.0.0.1 >nul")
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	pid := cmd.Process.Pid
	// An earlier test may have left a snapshot from before the process
	// started; the run's own snapshot is taken with it alive.
	ForgetSuspended()
	if _, err := getInfoFromSnapshot(pid); err != nil {
		_ = cmd.Wait()
		t.Skip("the run's snapshot was taken before the process started:", err)
	}
	if err := cmd.Wait(); err != nil {
		t.Fatal(err)
	}
	if !Gone(pid) {
		t.Skip("the PID was reused at once")
	}
	if p, err := ReadProcess(pid); err == nil {
		t.Errorf("pid %d exited during the run but reads as %+v", pid, p)
	}
}
