//go:build !freebsd

package proc

// OthersHiddenSetting names the FreeBSD setting that hides other users'
// processes from witr. Only on FreeBSD.
func OthersHiddenSetting() string { return "" }
