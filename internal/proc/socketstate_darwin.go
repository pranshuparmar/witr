//go:build darwin

package proc

import (
	"net"
	"strconv"

	"github.com/pranshuparmar/witr/pkg/model"
)

// GetSocketStates returns the state of every TCP socket on port, from the
// kernel's socket table: macOS 27 gives netstat started by witr an empty one.
func GetSocketStates(port int) ([]model.SocketInfo, error) {
	var sockets []model.SocketInfo
	for _, s := range protocolSockets("tcp") {
		if s.Port != port {
			continue
		}
		info := model.SocketInfo{Port: port, State: s.State, LocalAddr: s.Address}
		if s.RemotePort != 0 {
			info.RemoteAddr = net.JoinHostPort(s.RemoteAddress, strconv.Itoa(s.RemotePort))
		}
		ExplainSocketState(&info)
		sockets = append(sockets, info)
	}
	return sockets, nil
}

// GetSocketStateForPort returns the state PickSocketState reports of the
// TCP sockets on port, or nil when there are none.
func GetSocketStateForPort(port int) *model.SocketInfo {
	states, err := GetSocketStates(port)
	if err != nil || len(states) == 0 {
		return nil
	}

	return PickSocketState(states)
}
