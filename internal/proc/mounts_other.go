//go:build !linux

package proc

import "path/filepath"

// MayLook reports whether witr may look at path at all, which only Linux has
// a reason to refuse.
func MayLook(string) bool { return true }

// OnOthersMount is where on such a file system path leads: only on Linux.
func OnOthersMount(string) (there string, theirs bool, err error) { return "", false, nil }

// OnSilentMount is the same for anyone's that may not answer.
func OnSilentMount(string) bool { return false }

// AbsPath is filepath.Abs, or ErrDiskSilent for a relative path in a working
// folder whose disk doesn't answer: filepath.Abs looks there.
func AbsPath(path string) (string, error) {
	if !filepath.IsAbs(path) && !DiskAnswers(".", DiskWait) {
		return "", ErrDiskSilent
	}
	return filepath.Abs(path)
}
