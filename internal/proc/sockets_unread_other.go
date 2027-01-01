//go:build !freebsd

package proc

// SocketsUnread is nil: only FreeBSD reads every process's sockets from one
// program that can fail as a whole.
func SocketsUnread(int) error { return nil }
