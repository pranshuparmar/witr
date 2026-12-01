//go:build !windows

package target

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/user"
	"strconv"
	"syscall"
)

// noHolderError explains a file no visible process holds: it doesn't exist;
// or it isn't this user's, so a holder may be among other users' processes,
// whose open files are hidden without root (ErrFileHolderHidden); or nothing
// holds it.
func noHolderError(path string) error {
	info, err := os.Stat(path)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return fmt.Errorf("file %s does not exist", path)
	case os.Geteuid() == 0:
	case errors.Is(err, fs.ErrPermission):
		return fmt.Errorf("%w: %s", ErrFileHolderHidden, path)
	case err == nil:
		if st, ok := info.Sys().(*syscall.Stat_t); ok && int(st.Uid) != os.Geteuid() {
			return fmt.Errorf("%w: %s; it belongs to %s", ErrFileHolderHidden, path, userName(int(st.Uid)))
		}
	}
	return fmt.Errorf("no process found holding file: %s", path)
}

// userName is the name of the user with uid, or the uid itself.
func userName(uid int) string {
	if u, err := user.LookupId(strconv.Itoa(uid)); err == nil {
		return u.Username
	}
	return strconv.Itoa(uid)
}
