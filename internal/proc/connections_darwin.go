//go:build darwin

package proc

import "github.com/pranshuparmar/witr/pkg/model"

func tcpSockets() (socks []model.Socket) {
	for _, p := range protocolSockets("tcp") {
		socks = append(socks, model.Socket{
			Protocol: p.Protocol, State: p.State,
			Address: p.Address, Port: p.Port,
			RemoteAddress: p.RemoteAddress, RemotePort: p.RemotePort,
		})
	}
	return socks
}
