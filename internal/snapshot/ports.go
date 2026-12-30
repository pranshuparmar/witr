package snapshot

import (
	"cmp"
	"slices"
	"strings"

	"github.com/pranshuparmar/witr/pkg/model"
)

// AddPort adds p to ports. Sockets of one owner on the same port, such as
// those for IPv4 and IPv6, are one entry with every address.
func AddPort(ports []model.ListeningPort, p model.ListeningPort) []model.ListeningPort {
	p.Protocol = strings.TrimSuffix(p.Protocol, "6")
	for i, q := range ports {
		if q.Port != p.Port || q.Protocol != p.Protocol || q.OwnNetwork != p.OwnNetwork || q.User != p.User {
			continue
		}
		for _, a := range p.Addresses {
			if !slices.Contains(q.Addresses, a) {
				ports[i].Addresses = append(ports[i].Addresses, a)
			}
		}
		return ports
	}
	p.Addresses = slices.Clone(p.Addresses)
	return append(ports, p)
}

// SortPorts orders ports by number, those of networks of their own last.
func SortPorts(ports []model.ListeningPort) {
	slices.SortStableFunc(ports, func(a, b model.ListeningPort) int {
		if a.OwnNetwork != b.OwnNetwork {
			if a.OwnNetwork {
				return 1
			}
			return -1
		}
		return cmp.Or(cmp.Compare(a.Port, b.Port), cmp.Compare(a.Protocol, b.Protocol), cmp.Compare(a.User, b.User))
	})
	for _, p := range ports {
		slices.Sort(p.Addresses)
	}
}

// Ports are the ports the processes listen on.
func Ports(processes ...model.Process) []model.ListeningPort {
	var ports []model.ListeningPort
	for _, p := range processes {
		for _, s := range p.Sockets {
			if s.Listening() {
				ports = AddPort(ports, model.ListeningPort{Port: s.Port, Protocol: s.Protocol, Addresses: []string{s.Address}, OwnNetwork: s.OwnNetwork})
			}
		}
	}
	SortPorts(ports)
	return ports
}
