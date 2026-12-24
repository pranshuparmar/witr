//go:build !freebsd && !linux

package proc

// OthersHiddenSetting names what hides other users' processes from witr:
// nothing on macOS and Windows.
func OthersHiddenSetting() string { return "" }
