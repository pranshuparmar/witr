package source

import "github.com/pranshuparmar/witr/pkg/model"

// IsPublicBind reports whether any listening socket (a TCP listener, or a UDP
// socket bound with no fixed peer) is bound to a public (any-address)
// interface. Other sockets are ignored — an established outbound connection
// to a public address is not the same as exposing one — and so is a listener
// in a network of its own (a container's), whose interfaces aren't this
// machine's.
func IsPublicBind(sockets []model.Socket) bool {
	for _, s := range sockets {
		if !s.Listening() || s.OwnNetwork {
			continue
		}
		if s.Address == "0.0.0.0" || s.Address == "::" {
			return true
		}
	}
	return false
}
