package target

import "errors"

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
)
