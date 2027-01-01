//go:build !freebsd && !darwin

package proc

// SocketsUnread is nil: only FreeBSD and macOS read every process's sockets from
// one program that can fail as a whole.
func SocketsUnread(int) error { return nil }
