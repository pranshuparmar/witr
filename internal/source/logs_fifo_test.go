//go:build unix

package source

import (
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

// The pm2 home comes from a process title anyone can set: a FIFO among its
// pidfiles must not hang witr.
func TestPm2AppIDFIFO(t *testing.T) {
	home := t.TempDir()
	pids := filepath.Join(home, "pids")
	if err := os.Mkdir(pids, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := syscall.Mkfifo(filepath.Join(pids, "a-0.pid"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(pids, "b-1.pid"), []byte("4242\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	done := make(chan string, 1)
	go func() { done <- pm2AppID(home, 4242) }()
	select {
	case id := <-done:
		if id != "1" {
			t.Errorf("pm2AppID = %q, want 1", id)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("pm2AppID blocked on a FIFO pidfile")
	}
}
