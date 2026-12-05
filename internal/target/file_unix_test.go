//go:build !windows

package target

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"testing"

	"github.com/pranshuparmar/witr/pkg/model"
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
		noHolderErrorAsRoot(t)
		return
	}
	if fi, err := os.Stat("/etc/passwd"); err != nil || fi.Sys().(*syscall.Stat_t).Uid != 0 {
		t.Skip("/etc/passwd isn't root's here (a build sandbox)")
	}
	err := noHolderError("/etc/passwd")
	if !errors.Is(err, ErrFileHolderHidden) || !strings.HasSuffix(err.Error(), "; it belongs to root") {
		t.Errorf("root's file: %v, want ErrFileHolderHidden naming root", err)
	}
}

// noHolderErrorAsRoot checks another user's file as root: root sees every
// process's files, unless it lacks CAP_SYS_PTRACE (as in a container by
// default), when they are hidden from it as from any user.
func noHolderErrorAsRoot(t *testing.T) {
	theirs := filepath.Join(t.TempDir(), "theirs")
	if err := os.WriteFile(theirs, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chown(theirs, 65534, 65534); err != nil {
		t.Skipf("can't give a file to uid 65534 here: %v", err)
	}
	orig := rootLacksPtrace
	defer func() { rootLacksPtrace = orig }()
	rootLacksPtrace = func() bool { return false }
	if err := noHolderError(theirs); errors.Is(err, ErrFileHolderHidden) || !strings.Contains(err.Error(), "no process found holding file") {
		t.Errorf("root with CAP_SYS_PTRACE, another user's file: %v, want not found", err)
	}
	rootLacksPtrace = func() bool { return true }
	if err := noHolderError(theirs); !errors.Is(err, ErrFileHolderHidden) || !strings.Contains(err.Error(), "; it belongs to ") {
		t.Errorf("root without CAP_SYS_PTRACE, another user's file: %v, want ErrFileHolderHidden naming its owner", err)
	}
	own := filepath.Join(t.TempDir(), "own")
	if err := os.WriteFile(own, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := noHolderError(own); errors.Is(err, ErrFileHolderHidden) {
		t.Errorf("root without CAP_SYS_PTRACE, its own file: %v, want not found", err)
	}
}

// --file takes a path as given: a held file whose name starts with a space is
// found by its relative name, not looked up with the space cut off.
func TestResolveFileKeepsSpaces(t *testing.T) {
	dir := t.TempDir()
	f, err := os.Create(filepath.Join(dir, " held"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := os.WriteFile(filepath.Join(dir, "held"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	t.Chdir(dir)
	got, err := Resolve(model.Target{Type: model.TargetFile, Value: " held"}, false)
	if err != nil || !slices.Contains(got, os.Getpid()) {
		t.Errorf("Resolve(file %q) = %v, %v; want this test's PID %d", " held", got, err, os.Getpid())
	}
}
