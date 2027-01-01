package target

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"syscall"
	"testing"

	procpkg "github.com/pranshuparmar/witr/internal/proc"
)

// R5: lsof can't find a named pipe by its name; witr finds the processes
// that have it open.
func TestResolveFileNamedPipe(t *testing.T) {
	fifo := filepath.Join(t.TempDir(), "fifo")
	if err := syscall.Mkfifo(fifo, 0o600); err != nil {
		t.Fatal(err)
	}
	f, err := os.OpenFile(fifo, os.O_RDWR, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	got, err := ResolveFile(fifo)
	if err != nil || !slices.Contains(got, os.Getpid()) {
		t.Errorf("ResolveFile(%s) = %v, %v; want this test's pid %d", fifo, got, err, os.Getpid())
	}
}

// Neither an lsof that gives no answer, nor a disk that gives none about the
// file, means that nobody holds it.
func TestResolveFileSilent(t *testing.T) {
	oldLsof, oldAnswers := lsof, diskAnswers
	t.Cleanup(func() { lsof, diskAnswers = oldLsof, oldAnswers })
	path := filepath.Join(t.TempDir(), "a")
	if err := os.WriteFile(path, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	lsof = func(...string) ([]byte, error) { return nil, procpkg.ErrLsofSilent }
	if pids, err := ResolveFile(path); pids != nil || !errors.Is(err, procpkg.ErrLsofSilent) || errors.Is(err, ErrNotFound) {
		t.Errorf("lsof silent: %v, %v", pids, err)
	}
	lsof = func(...string) ([]byte, error) { t.Error("lsof was asked"); return nil, nil }
	diskAnswers = func(string) bool { return false }
	if pids, err := ResolveFile(path); pids != nil || !errors.Is(err, procpkg.ErrDiskSilent) || errors.Is(err, ErrNotFound) {
		t.Errorf("disk silent: %v, %v", pids, err)
	}
}
