//go:build !linux && !darwin && !freebsd

package proc

import "io/fs"

// ExeMode is the mode of the file pid runs, which tells a setuid program:
// Windows has none.
func ExeMode(int) (fs.FileMode, error) { return 0, fs.ErrNotExist }
