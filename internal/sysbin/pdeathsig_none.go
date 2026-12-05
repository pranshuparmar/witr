//go:build unix && !linux && !freebsd

package sysbin

import "syscall"

// dieWithParent does nothing: macOS has no signal on a parent's death. The
// program is still bounded by its command's deadline while witr runs.
func dieWithParent(*syscall.SysProcAttr) {}
