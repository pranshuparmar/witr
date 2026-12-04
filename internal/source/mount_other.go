//go:build !unix

package source

// isMountPoint is false: AppImages are Linux's.
var isMountPoint = func(string) bool { return false }
