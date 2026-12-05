//go:build unix

package proc

import (
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

// A .git that is a FIFO, in a working folder its user controls, must not
// hang witr (as root, reading another user's process).
func TestDetectGitInfoFIFO(t *testing.T) {
	dir := t.TempDir()
	if err := syscall.Mkfifo(filepath.Join(dir, ".git"), 0o644); err != nil {
		t.Fatal(err)
	}
	done := make(chan string, 1)
	go func() { repo, _, _ := detectGitInfo(dir); done <- repo }()
	select {
	case repo := <-done:
		if repo != "" {
			t.Errorf("a FIFO .git gave repo %q", repo)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("detectGitInfo blocked on a FIFO .git")
	}
}
