package model

// FileContext holds file-related context for a process
type FileContext struct {
	// Number of open file descriptors
	OpenFiles int

	// File descriptor limit for the process: 0 when there is none, and on
	// macOS, which doesn't let witr read it
	FileLimit int

	// FileLimitUnknown is set where witr can't read the process's own limit
	// (macOS): FileLimit is then 0 without meaning unlimited.
	FileLimitUnknown bool `json:"-"`

	// Files with locks held by this process, as paths. A file whose name the
	// system doesn't give, such as a deleted one, is "inode N on <mount
	// point>" or "inode N on device N" on FreeBSD, and "major:minor:inode"
	// (the device's numbers in hexadecimal, as in /proc/locks) on Linux.
	LockedFiles []string

	// LockNote says what LockedFiles may leave out, such as flock locks on
	// files the process has open whose holder witr couldn't tell (FreeBSD
	// without root, or in a jail).
	LockNote string `json:",omitempty"`
}
