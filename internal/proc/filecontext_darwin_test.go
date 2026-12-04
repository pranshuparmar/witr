//go:build darwin

package proc

import (
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

// R2: macOS doesn't let witr read another process's open-file limit, so the
// file context names none, and many open files alone don't make it worth
// showing (there is no headroom to judge).
func TestGetFileContextNoLimit(t *testing.T) {
	dir := t.TempDir()
	var files []*os.File
	t.Cleanup(func() {
		for _, f := range files {
			_ = f.Close()
		}
	})
	for range 300 { // more than half of launchctl's default 256
		f, err := os.Open(os.DevNull)
		if err != nil {
			t.Skip(err)
		}
		files = append(files, f)
	}
	if ctx := GetFileContext(os.Getpid()); ctx != nil {
		t.Errorf("GetFileContext without locks = %+v, want nil (no limit to judge the count against)", ctx)
	}

	lock, err := os.Create(filepath.Join(dir, "held.lock"))
	if err != nil {
		t.Fatal(err)
	}
	files = append(files, lock)
	if err := syscall.Flock(int(lock.Fd()), syscall.LOCK_EX); err != nil {
		t.Fatal(err)
	}
	ctx := GetFileContext(os.Getpid())
	if ctx == nil {
		t.Fatal("GetFileContext with a lock = nil")
	}
	if ctx.FileLimit != 0 || !ctx.FileLimitUnknown || ctx.OpenFiles < 300 {
		t.Errorf("GetFileContext = {OpenFiles:%d FileLimit:%d FileLimitUnknown:%v}, want the count, no limit, and the limit marked unknown", ctx.OpenFiles, ctx.FileLimit, ctx.FileLimitUnknown)
	}
	if _, _, _, _, limit, _, err := ReadExtendedInfo(os.Getpid()); err == nil && limit != 0 {
		t.Errorf("ReadExtendedInfo limit = %d, want 0 (unknown on macOS)", limit)
	}
	if FDLimitKnown {
		t.Error("FDLimitKnown = true on macOS")
	}
}
