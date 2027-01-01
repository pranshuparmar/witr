package proc

import (
	"slices"

	"github.com/pranshuparmar/witr/internal/batch"
	"github.com/pranshuparmar/witr/pkg/model"
)

var connections batch.Memo[struct{}, []model.Socket]

// Connections lists the established TCP connections that the system shows of
// the network witr is in, every user's.
func Connections() []model.Socket {
	return connections.Get(struct{}{}, func() []model.Socket {
		return slices.DeleteFunc(tcpSockets(), func(s model.Socket) bool { return s.State != "ESTABLISHED" || s.RemotePort == 0 })
	})
}
