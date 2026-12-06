//go:build !darwin

package proc

// Prefetch is a no-op where a process reads quickly on its own (from /proc,
// procstat or the Windows APIs); see the macOS version.
func Prefetch([]int, bool) {}
