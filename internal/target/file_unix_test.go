//go:build !windows

package target

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
)

// A file nothing visible holds is explained: missing, possibly held by a
// hidden process of another user, or simply not held.
func TestNoHolderError(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "no-such-file")
	if err := noHolderError(missing); err == nil || !strings.Contains(err.Error(), "does not exist") || errors.Is(err, ErrFileHolderHidden) {
		t.Errorf("missing file: %v", err)
	}
	own := filepath.Join(t.TempDir(), "own")
	if err := os.WriteFile(own, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := noHolderError(own); err == nil || errors.Is(err, ErrFileHolderHidden) || !strings.Contains(err.Error(), "no process found holding file") {
		t.Errorf("own file: %v", err)
	}

	if os.Geteuid() == 0 {
		t.Skip("root sees every process's files")
	}
	if fi, err := os.Stat("/etc/passwd"); err != nil || fi.Sys().(*syscall.Stat_t).Uid != 0 {
		t.Skip("/etc/passwd isn't root's here (a build sandbox)")
	}
	err := noHolderError("/etc/passwd")
	if !errors.Is(err, ErrFileHolderHidden) || !strings.HasSuffix(err.Error(), "; it belongs to root") {
		t.Errorf("root's file: %v, want ErrFileHolderHidden naming root", err)
	}
}
