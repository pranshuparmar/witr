package target

import (
	"errors"
	"fmt"

	procpkg "github.com/pranshuparmar/witr/internal/proc"
)

// Sentinel errors that resolvers return (directly or wrapped with %w) so callers
// branch on errors.Is rather than matching error-message text — control flow that
// depends on exact prose silently breaks when a message is reworded or differs
// across platforms.
var (
	// ErrSocketOwnerUnknown means a socket is bound to the port but no
	// host-visible process owns it (systemd socket activation, a container
	// runtime, etc.). It triggers the container/socket fallback.
	ErrSocketOwnerUnknown = errors.New("socket found but owning process not detected")

	// ErrFileHolderHidden means no process this user can see holds the file,
	// but it isn't this user's, so another user's process may: their open
	// files are hidden without root.
	ErrFileHolderHidden = errors.New("no visible process holds file")

	// ErrSocketsHidden means none of this user's processes uses the port, and
	// the kernel hides every other socket from witr, so another user's
	// process may. macOS 27 does this, without root, to a copy re-signed
	// ad-hoc or with a self-signed certificate, and to witr started under a
	// program that is only ad-hoc signed.
	ErrSocketsHidden = errors.New("other users' sockets are hidden from witr")

	// ErrFileUncheckable means the system won't say which process holds the
	// file: access to it is denied, or Windows keeps it for its own use. A
	// permission error (exit 3), not a failure of witr's.
	ErrFileUncheckable = errors.New("can't check which process holds")

	// ErrUnsupported means the operation is unavailable on this platform
	// (e.g. resolving by file on Windows).
	ErrUnsupported = errors.New("not supported on this platform")

	// ErrNotFound means the lookup found no process: none by that name, none
	// on the port, no such file or none holding it. NotFound errors wrap it.
	ErrNotFound = errors.New("no matching process found")
)

// NotFound returns an error for a lookup that found no process, with its own
// message, which errors.Is matches to ErrNotFound. The message may quote the
// user's value (a file named "permission denied"), so callers tell what
// failed by the sentinel, not by its words.
func NotFound(format string, args ...any) error {
	return &notFoundError{msg: fmt.Sprintf(format, args...)}
}

type notFoundError struct{ msg string }

func (e *notFoundError) Error() string { return e.msg }
func (e *notFoundError) Unwrap() error { return ErrNotFound }

// othersHidden names what hides other users' processes and sockets from this
// user (FreeBSD's see_other_uids=0, Linux's hidepid), or "" when nothing does
// (and always as root). A variable for tests.
var othersHidden = procpkg.OthersHiddenSetting

// nameNotFound is the error for a name no process witr can see has. Where
// the system hides other users' processes, or those in jails, from this
// user, the process may only look absent: the message says so, and that
// sudo can check.
func nameNotFound(name string) error {
	switch setting := othersHidden(); setting {
	case "":
		return NotFound("no running process or service named %q", name)
	case "hidepid":
		return NotFound("no running process or service named %q that you can see: /proc's hidepid hides other users' processes (sudo can check them)", name)
	case "security.bsd.see_jail_proc":
		return NotFound("no running process or service named %q that you can see: %s=0 hides processes in jails (sudo can check them)", name, setting)
	default:
		return NotFound("no running process or service named %q that you can see: %s=0 hides other users' processes (sudo can check them)", name, setting)
	}
}
