//go:build !linux

package proc

// ThreadGroup returns the process a Linux thread ID belongs to; elsewhere
// thread IDs are not PIDs, so it is always 0.
func ThreadGroup(int) int { return 0 }
