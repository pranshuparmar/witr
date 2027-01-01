//go:build !windows

package target

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"syscall"

	procpkg "github.com/pranshuparmar/witr/internal/proc"
)

// noHolderError explains a file no visible process holds: it doesn't exist;
// or it isn't this user's, so a holder may be among other users' processes,
// whose open files are hidden without root, or from a root without
// CAP_SYS_PTRACE (ErrFileHolderHidden); or nothing holds it.
func noHolderError(path string) error {
	info, err := os.Stat(path)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return NotFound("file %s does not exist", path)
	case os.Geteuid() == 0 && !rootLacksPtrace():
	case errors.Is(err, fs.ErrPermission):
		return fmt.Errorf("%w: %s", ErrFileHolderHidden, path)
	case err == nil:
		if st, ok := info.Sys().(*syscall.Stat_t); ok && int(st.Uid) != os.Geteuid() {
			return fmt.Errorf("%w: %s; it belongs to %s", ErrFileHolderHidden, path, procpkg.UserName(st.Uid))
		}
	}
	return NotFound("no process found holding file: %s", path)
}

// silentDisk is the error of a file whose disk doesn't answer (procpkg.DiskAnswers).
func silentDisk(path string) error {
	return fmt.Errorf("can't tell which process holds %s: %w", path, procpkg.ErrDiskSilent)
}

// diskAnswers is procpkg.DiskAnswers; a variable for tests.
var diskAnswers = func(path string) bool { return procpkg.DiskAnswers(path, procpkg.DiskWait) }

// rootLacksPtrace reports whether witr runs as root without CAP_SYS_PTRACE,
// as in a container by default. A variable for tests.
var rootLacksPtrace = procpkg.RootLacksPtrace
