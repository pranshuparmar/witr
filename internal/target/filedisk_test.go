//go:build linux || darwin || freebsd

package target

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	procpkg "github.com/pranshuparmar/witr/internal/proc"
)

// A file whose disk doesn't answer isn't one that nobody holds, nor one that
// doesn't exist. On Linux its holder is found all the same, by the file's name.
func TestResolveFileSilentDisk(t *testing.T) {
	old := diskAnswers
	t.Cleanup(func() { diskAnswers = old })
	diskAnswers = func(string) bool { return false }
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "a")
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS == "linux" {
		if pids, err := ResolveFile(path); err != nil || !slices.Contains(pids, os.Getpid()) {
			t.Errorf("its holder: %v, %v", pids, err)
		}
	}
	_ = f.Close()
	pids, err := ResolveFile(path)
	if pids != nil || !errors.Is(err, procpkg.ErrDiskSilent) || errors.Is(err, ErrNotFound) || !strings.Contains(err.Error(), path) {
		t.Errorf("ResolveFile = %v, %v", pids, err)
	}
}
