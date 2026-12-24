package model

type Socket struct {
	Inode    string
	Port     int
	Address  string // 0.0.0.0, 127.0.0.1, ::
	State    string
	Protocol string
	// The other end of a connected socket; empty for listeners.
	RemoteAddress string `json:",omitempty"`
	RemotePort    int    `json:",omitempty"`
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
	LocalAddr   string
	RemoteAddr  string
	Explanation string // Human-readable explanation of the state
	Workaround  string // Suggested workaround if applicable
}
