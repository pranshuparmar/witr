package model

// FileContext holds file-related context for a process
type FileContext struct {
	// Number of open file descriptors
	OpenFiles int

	// File descriptor limit for the process
	FileLimit int

	// Files with locks held by this process
	LockedFiles []string

	// LockNote says what LockedFiles may leave out, such as flock locks on
	// files the process has open whose holder witr couldn't tell (FreeBSD
	// without root, or in a jail).
	LockNote string `json:",omitempty"`
}
