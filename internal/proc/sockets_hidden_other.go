//go:build !darwin

package proc

// SocketTableHidden reports whether the kernel hides the TCP and UDP socket
// tables from witr. Only macOS does.
func SocketTableHidden() bool { return false }

// RunsUnderRosetta reports whether witr is an Intel build that Rosetta
// translates on an Apple silicon Mac. Only on macOS.
func RunsUnderRosetta() bool { return false }
