//go:build windows

package proc

import "golang.org/x/sys/windows"

// Elevated reports whether witr runs with full access: as administrator,
// with an elevated token.
func Elevated() bool { return windows.GetCurrentProcessToken().IsElevated() }
