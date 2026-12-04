//go:build unix && !linux

package source

import (
	"os"
	"path/filepath"
	"syscall"
)

// isMountPoint reports whether dir is a mount point: it sits on another
// device than its parent folder. A variable for tests.
var isMountPoint = func(dir string) bool {
	d, err1 := os.Lstat(dir)
	p, err2 := os.Lstat(filepath.Dir(dir))
	if err1 != nil || err2 != nil || !d.IsDir() {
		return false
	}
	ds, ok1 := d.Sys().(*syscall.Stat_t)
	ps, ok2 := p.Sys().(*syscall.Stat_t)
	return ok1 && ok2 && ds.Dev != ps.Dev
}
