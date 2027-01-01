//go:build linux || freebsd

package proc

import (
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

// The mode of a running file is told from the process, also when the file is
// gone, and setuid shows.
func TestExeMode(t *testing.T) {
	sleep, err := exec.LookPath("sleep")
	if err != nil {
		t.Skip(err)
	}
	data, err := os.ReadFile(sleep)
	if err != nil {
		t.Skip(err)
	}
	for _, want := range []fs.FileMode{0o755, 0o711, 0o755 | fs.ModeSetuid} {
		prog := filepath.Join(t.TempDir(), "sleep")
		if err := os.WriteFile(prog, data, 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.Chmod(prog, want); err != nil {
			// A Nix build may not make a file setuid, not even its own.
			if want&fs.ModeSetuid != 0 && errors.Is(err, fs.ErrPermission) {
				t.Logf("not checked, a setuid file can't be made here: %v", err)
				continue
			}
			t.Fatal(err)
		}
		cmd := exec.Command(prog, "30")
		if err := cmd.Start(); err != nil {
			t.Skipf("can't run a copy of sleep here: %v", err)
		}
		// On a busy machine it runs this test's own program for some milliseconds more.
		got, err := ExeMode(cmd.Process.Pid)
		for end := time.Now().Add(10 * time.Second); got != want && time.Now().Before(end); got, err = ExeMode(cmd.Process.Pid) {
			time.Sleep(time.Millisecond)
		}
		if err != nil || got != want {
			t.Errorf("ExeMode = %v, %v; want %v", got, err, want)
		}
		if err := os.Remove(prog); err != nil {
			t.Fatal(err)
		}
		if got, err := ExeMode(cmd.Process.Pid); err != nil || got != want {
			t.Errorf("the file is gone: ExeMode = %v, %v; want %v", got, err, want)
		}
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
		if _, err := ExeMode(cmd.Process.Pid); !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("the process has ended: %v, want that it doesn't exist", err)
		}
	}
}
