//go:build windows

package proc

import (
	"strings"

	"github.com/pranshuparmar/witr/pkg/model"
)

func tcpSockets() (socks []model.Socket) {
	all, _ := ListSockets()
	for _, s := range all {
		if strings.HasPrefix(s.Protocol, "TCP") {
			socks = append(socks, model.Socket{
				Protocol: s.Protocol, State: s.State,
				Address: s.LocalIP, Port: s.LocalPort,
				RemoteAddress: s.RemoteIP, RemotePort: s.RemotePort,
			})
		}
	}
	return socks
}
