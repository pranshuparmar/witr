package model

type OpenPort struct {
	PID      int
	Port     int
	Address  string
	Protocol string
	State    string
	// The other end of a connected socket; empty for listeners.
	RemoteAddress string
	RemotePort    int
	OwnNetwork    bool // as Socket's
	// User owns the socket when its process isn't visible (PID 0); Linux
	// records it even for other users' sockets.
	User string
}

// Listening reports whether the socket accepts connections or datagrams, by
// Socket.Listening's rule: a program's outgoing UDP socket isn't an open port.
func (p OpenPort) Listening() bool {
	return Socket{Port: p.Port, State: p.State, RemotePort: p.RemotePort}.Listening()
}
