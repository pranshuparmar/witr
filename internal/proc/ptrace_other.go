//go:build !linux

package proc

// RootLacksPtrace reports whether witr runs as root without CAP_SYS_PTRACE,
// which only Linux has: elsewhere root sees every process's files.
func RootLacksPtrace() bool { return false }
