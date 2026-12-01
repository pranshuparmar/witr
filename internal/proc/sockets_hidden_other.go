//go:build !darwin

package proc

// SocketTableHidden reports whether the kernel hides the TCP and UDP socket
// tables from witr. Only macOS does.
func SocketTableHidden() bool { return false }
