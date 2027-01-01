//go:build freebsd

package proc

import (
	"cmp"
	"errors"
	"slices"
	"strconv"
	"strings"

	"github.com/pranshuparmar/witr/pkg/model"
)

// ListOpenPorts returns every IPv4 and IPv6 TCP and UDP socket with its
// owner, in a fixed order (PID, protocol, address, port, remote end), with
// TCP states as the kernel reports them. sockstat's default list also has
// SCTP, divert and UDP-Lite sockets, which no other platform lists and
// which would read as UNKNOWN or as UDP.
func ListOpenPorts() ([]model.OpenPort, error) {
	openPorts, err := listOpenPorts()
	// A jail whose sockets can't be listed takes nothing from the rest.
	if jails := (*JailSocketsError)(nil); errors.As(err, &jails) {
		err = nil
	}
	return openPorts, err
}

// listOpenPorts is ListOpenPorts, with a *JailSocketsError beside the list for
// the jails it lacks.
func listOpenPorts() ([]model.OpenPort, error) {
	rows, failed := Sockstat("-P", "tcp,udp")
	if jails := (*JailSocketsError)(nil); failed != nil && !errors.As(failed, &jails) {
		return nil, failed
	}
	sockets := make(map[string]model.Socket)
	for _, r := range rows {
		addSockstatRow(r, sockets)
	}

	openPorts := make([]model.OpenPort, 0, len(sockets))
	for _, s := range sockets {
		openPorts = append(openPorts, model.OpenPort{
			PID:           extractPID(s.Inode),
			Port:          s.Port,
			Address:       s.Address,
			Protocol:      s.Protocol,
			State:         s.State,
			RemoteAddress: s.RemoteAddress,
			RemotePort:    s.RemotePort,
			OwnNetwork:    s.OwnNetwork,
		})
	}
	slices.SortFunc(openPorts, func(a, b model.OpenPort) int {
		return cmp.Or(cmp.Compare(a.PID, b.PID), cmp.Compare(a.Protocol, b.Protocol), cmp.Compare(a.Address, b.Address),
			cmp.Compare(a.Port, b.Port), cmp.Compare(a.RemoteAddress, b.RemoteAddress), cmp.Compare(a.RemotePort, b.RemotePort),
			cmp.Compare(a.State, b.State))
	})
	return openPorts, failed
}

func extractPID(inode string) int {
	parts := strings.Split(inode, ":")
	if len(parts) > 0 {
		pid, _ := strconv.Atoi(parts[0])
		return pid
	}
	return 0
}

// addSockstatRow adds one sockstat row to sockets. A TCP socket's state is
// sockstat's (-s) where it shows one; older sockstat shows none, and then
// a socket with no remote end is listening and any other is taken as
// established.
func addSockstatRow(r SockstatRow, sockets map[string]model.Socket) {
	pid, proto, localAddr, foreignAddr := strconv.Itoa(r.PID), r.Proto, r.Local, r.Foreign

	state := "UNKNOWN"
	protocol := "UNKNOWN"
	if strings.Contains(proto, "tcp") {
		protocol = "TCP"
		if strings.Contains(proto, "6") {
			protocol = "TCP6"
		}
		switch {
		case r.State != "":
			state = r.State
		case foreignAddr == "*:*" || foreignAddr == "0.0.0.0:0" || foreignAddr == "[::]:0":
			state = "LISTEN"
		default:
			state = "ESTABLISHED"
		}
	} else if strings.Contains(proto, "udp") {
		protocol = "UDP"
		if strings.Contains(proto, "6") {
			protocol = "UDP6"
		}
		state = "OPEN"
	}

	address, port := parseSockstatAddr(localAddr, proto)
	if port <= 0 {
		return
	}
	// Connections accepted on one local port differ only by the remote end,
	// so it is part of the key; a TCP and a UDP socket on one address and
	// port (a DNS server's) differ only by the protocol.
	inode := pid + ":" + strconv.Itoa(port) + ":" + address + ":" + foreignAddr + ":" + protocol
	s := model.Socket{
		Inode:      inode,
		Port:       port,
		Address:    address,
		Protocol:   protocol,
		State:      state,
		OwnNetwork: r.Jailed,
	}
	if raddr, rport := parseSockstatAddr(foreignAddr, proto); rport > 0 {
		s.RemoteAddress, s.RemotePort = raddr, rport
	}
	sockets[inode] = s
}

// parseSockstatAddr parses addresses like "*:80", "127.0.0.1:8080", "[::1]:8080"
// proto is the protocol field from sockstat (tcp4 or tcp6) to distinguish IPv4 vs IPv6
func parseSockstatAddr(addr string, proto string) (string, int) {
	// Handle IPv6 format [::]:port or [::1]:port
	if strings.HasPrefix(addr, "[") {
		bracketEnd := strings.LastIndex(addr, "]")
		if bracketEnd == -1 {
			return "", 0
		}
		ip := addr[1:bracketEnd]
		rest := addr[bracketEnd+1:]
		// rest should be ":port"
		if len(rest) > 1 && rest[0] == ':' {
			port, err := strconv.Atoi(rest[1:])
			if err == nil {
				// Return IPv6 address without brackets for proper formatting with net.JoinHostPort
				return ip, port
			}
		}
		return "", 0
	}

	// Handle wildcard format "*:port"
	// Distinguish between IPv4 and IPv6 based on protocol
	if strings.HasPrefix(addr, "*:") {
		port, err := strconv.Atoi(addr[2:])
		if err == nil {
			// If proto is tcp6, return IPv6 any address with brackets
			if strings.Contains(proto, "6") {
				return "::", port
			}
			// Default to IPv4 any address
			return "0.0.0.0", port
		}
		return "", 0
	}

	// Handle IPv4 format "127.0.0.1:8080"
	// FreeBSD sockstat uses colon as separator
	if idx := strings.LastIndex(addr, ":"); idx != -1 {
		ip := addr[:idx]
		portStr := addr[idx+1:]
		port, err := strconv.Atoi(portStr)
		if err == nil {
			if ip == "*" {
				// Check protocol for IPv6 vs IPv4
				if strings.Contains(proto, "6") {
					return "[::]", port
				}
				return "0.0.0.0", port
			}
			// If IP contains colons (IPv6), wrap with brackets
			if strings.Contains(ip, ":") {
				return ip, port
			}
			return ip, port
		}
	}

	// Handle dot-separated format (some FreeBSD versions)
	// "127.0.0.1.8080"
	if idx := strings.LastIndex(addr, "."); idx != -1 {
		portStr := addr[idx+1:]
		port, err := strconv.Atoi(portStr)
		if err == nil {
			ip := addr[:idx]
			return ip, port
		}
	}

	return "", 0
}
