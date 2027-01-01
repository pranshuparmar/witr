package proc

import "sync/atomic"

// lockNote is what the last ListLockedFiles call couldn't cover, for the TUI
// to show beside the list. darwin and FreeBSD set it.
var lockNote atomic.Value // string

func setLockNote(s string) { lockNote.Store(s) }

// LockNote says what the last ListLockedFiles call left out, such as other
// users' processes or files it couldn't check, and on macOS that ListAllOpenFiles
// had none to add; "" when there's nothing to say.
func LockNote() string {
	s, _ := lockNote.Load().(string)
	return s
}
