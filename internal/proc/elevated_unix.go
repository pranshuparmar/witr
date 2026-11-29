//go:build !windows

package proc

import "os"

// Elevated reports whether witr runs with full access: as root.
func Elevated() bool { return os.Geteuid() == 0 }
