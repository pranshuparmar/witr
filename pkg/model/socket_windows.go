//go:build windows

package model

// dynamicUDPPort reports whether port is in Windows' dynamic port range
// (49152–65535 by default), which the system binds clients' UDP sockets to.
// Windows' UDP table gives no peer, so a client can't be told from a server
// there; a service on a fixed port below the range still counts.
func dynamicUDPPort(port int) bool {
	return port >= 49152
}
