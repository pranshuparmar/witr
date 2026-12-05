//go:build unix

package safefile

import (
	"errors"
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

func TestRead(t *testing.T) {
	dir := t.TempDir()
	reg := filepath.Join(dir, "pid")
	if err := os.WriteFile(reg, []byte("1234\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if b, err := Read(reg, 64); err != nil || string(b) != "1234\n" {
		t.Errorf("Read(regular) = %q, %v", b, err)
	}
	if _, err := Read(reg, 3); !errors.Is(err, ErrTooLarge) {
		t.Errorf("Read over the limit: %v, want ErrTooLarge", err)
	}

	link := filepath.Join(dir, "zero")
	if err := os.Symlink("/dev/zero", link); err != nil {
		t.Fatal(err)
	}
	if _, err := Read(link, 64); err == nil {
		t.Error("Read followed a symlink")
	}
	if _, err := Read("/dev/null", 64); !errors.Is(err, ErrNotRegular) {
		t.Errorf("Read(/dev/null): %v, want ErrNotRegular", err)
	}
	if _, err := Read(dir, 64); !errors.Is(err, ErrNotRegular) {
		t.Errorf("Read(folder): %v, want ErrNotRegular", err)
	}

	// A FIFO with no writer must not block.
	fifo := filepath.Join(dir, "fifo")
	if err := syscall.Mkfifo(fifo, 0o644); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { _, err := Read(fifo, 64); done <- err }()
	select {
	case err := <-done:
		if !errors.Is(err, ErrNotRegular) {
			t.Errorf("Read(FIFO): %v, want ErrNotRegular", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("Read(FIFO) blocked")
	}
}
