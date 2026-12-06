package target

import (
	"os"
	"path/filepath"
	"slices"
	"syscall"
	"testing"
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
