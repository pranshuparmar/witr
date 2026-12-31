//go:build !linux

package proc

import (
	"io/fs"
	"path/filepath"
)

// MayLook reports whether witr may look at path at all, which only Linux has
// a reason to refuse.
func MayLook(string) bool { return true }

// ExeMode is the mode of the file pid runs, by a link that only Linux has.
func ExeMode(int) (fs.FileMode, error) { return 0, fs.ErrNotExist }

// OnOthersMount is where on such a file system path leads: only on Linux.
func OnOthersMount(string) (there string, theirs bool) { return "", false }

// OnSilentMount is the same for anyone's that may not answer.
func OnSilentMount(string) bool { return false }

// AbsPath is filepath.Abs: only Linux has a working directory that witr may
// not look at.
func AbsPath(path string) (string, error) { return filepath.Abs(path) }
