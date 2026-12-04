//go:build freebsd

package proc

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"
)

// B6 in the staging review: fstat's columns shift when a process name has a
// blank in it ("witr 1" read as PID 1). The descriptor tables name the PIDs.
func TestFileHoldersLive(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "held.txt")
	if err := os.WriteFile(file, []byte("hi\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile("/bin/sleep")
	if err != nil {
		t.Skip(err)
	}
	exe := filepath.Join(dir, "witr 1")
	if err := os.WriteFile(exe, data, 0o755); err != nil {
		t.Fatal(err)
	}
	in, err := os.Open(file)
	if err != nil {
		t.Fatal(err)
	}
	defer in.Close()
	cmd := exec.Command(exe, "30")
	cmd.Stdin = in
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cmd.Process.Kill(); _ = cmd.Wait() })
	got, err := FileHolders(file)
	if err != nil {
		t.Fatal(err)
	}
	want := []int{os.Getpid(), cmd.Process.Pid}
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Errorf("FileHolders = %v, want %v (this test and its child)", got, want)
	}
	if _, err := FileHolders(filepath.Join(dir, "missing")); err == nil {
		t.Error("FileHolders of a missing file: no error")
	}
}
