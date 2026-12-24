//go:build windows

package proc

import (
	"github.com/pranshuparmar/witr/pkg/model"
)

// GetSocketStateForPort returns the state PickSocketState reports of the
// TCP sockets on port, or nil when there are none.
func GetSocketStateForPort(port int) *model.SocketInfo {
	socks, err := ListSockets()
	if err != nil {
		return nil
	}

	var states []model.SocketInfo
	for _, s := range socks {
		if s.Protocol != "TCP" || s.LocalPort != port {
			continue
		}
		info := model.SocketInfo{
			Port:       port,
			State:      s.State,
			LocalAddr:  s.LocalIP,
			RemoteAddr: s.RemoteIP,
		}
		ExplainSocketState(&info)
		states = append(states, info)
	}

	if len(states) == 0 {
		return nil
	}

	return PickSocketState(states)
}
