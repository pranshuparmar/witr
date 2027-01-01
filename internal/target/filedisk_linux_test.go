package target

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"

	procpkg "github.com/pranshuparmar/witr/internal/proc"
)

// What looks at a file would hang where its disk doesn't answer.
func TestSilentDiskIsLeftAlone(t *testing.T) {
	oldAnswers, oldHolders := diskAnswers, unixSocketHolders
	t.Cleanup(func() { diskAnswers, unixSocketHolders = oldAnswers, oldHolders })
	diskAnswers = func(string) bool { return false }
	unixSocketHolders = func(string) ([]int, error) {
		t.Error("the file was looked at")
		return nil, nil
	}
	t.Chdir(t.TempDir())
	for _, path := range []string{filepath.Join(t.TempDir(), "a"), "a"} {
		if pids, err := ResolveFile(path); pids != nil || !errors.Is(err, procpkg.ErrDiskSilent) {
			t.Errorf("ResolveFile(%s) = %v, %v", path, pids, err)
		}
	}
	f, err := os.Create("held")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	if pids, err := ResolveFile("held"); err != nil || !slices.Contains(pids, os.Getpid()) {
		t.Errorf("its holder, by a relative path: %v, %v", pids, err)
	}

	// Following the path there can already show it: then the disk isn't waited
	// for a second time.
	oldMount := onOthersMount
	t.Cleanup(func() { onOthersMount = oldMount })
	onOthersMount = func(string) (string, bool, error) { return "", false, procpkg.ErrDiskSilent }
	diskAnswers = func(string) bool { t.Error("the disk was asked again"); return true }
	if pids, err := ResolveFile("a"); pids != nil || !errors.Is(err, procpkg.ErrDiskSilent) {
		t.Errorf("ResolveFile = %v, %v", pids, err)
	}
}
