package model

// Socket is a network socket that a process has open.
type Socket struct {
	Inode    string // the socket's inode on Linux; empty on other systems
	Port     int    // the local port
	Address  string // the local address, such as 127.0.0.1; 0.0.0.0 and :: are all addresses
	State    string // LISTEN, ESTABLISHED, CLOSE_WAIT and so on; OPEN for UDP
	Protocol string // TCP or UDP, on some systems TCP6 and UDP6 for IPv6
	// The other end of a connected socket; left out for listeners.
	RemoteAddress string `json:",omitempty"`
	RemotePort    int    `json:",omitempty"` // the port at the other end
	// OwnNetwork is set for a socket in a network apart from the one witr
	// runs in: a container's, a PrivateNetwork=yes service's, a VNET jail's.
	// Its port and addresses are that network's, not this machine's.
	OwnNetwork bool `json:",omitempty"`
}

// Listening reports whether the socket accepts connections or datagrams: a
// TCP listener, or a bound UDP socket with no fixed peer. Windows doesn't say
// whether a UDP socket has a peer, so there one on the dynamic port range,
// where clients' sockets are bound, doesn't count (dynamicUDPPort).
func (s Socket) Listening() bool {
	if s.Port <= 0 {
		return false
	}
	return s.State == "LISTEN" || (s.State == "OPEN" && s.RemotePort == 0 && !dynamicUDPPort(s.Port))
}

// SocketInfo holds information about a socket's state
type SocketInfo struct {
	Port        int
	State       string // LISTEN, TIME_WAIT, CLOSE_WAIT, ESTABLISHED, etc.
	LocalAddr   string // the local address
	RemoteAddr  string // the address at the other end of a connection, on macOS and FreeBSD with its port; for a listener empty, 0.0.0.0 or ::
	Explanation string // what the state means, in words
	Workaround  string // what to do about a port still taken by a finished connection; else empty
}
