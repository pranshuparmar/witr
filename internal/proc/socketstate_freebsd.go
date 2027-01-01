//go:build freebsd

package proc

import (
	"fmt"
	"net"
	"strconv"
	"strings"

	"github.com/pranshuparmar/witr/internal/sysbin"
	"github.com/pranshuparmar/witr/pkg/model"
)

// GetSocketStates returns all socket states for a given port
func GetSocketStates(port int) ([]model.SocketInfo, error) {
	var sockets []model.SocketInfo

	// Use netstat to get all socket states (not just LISTEN)
	// netstat -an -p tcp shows all TCP connections with states; -W keeps long
	// IPv6 addresses whole
	out, err := sysbin.Command("netstat", "-anW", "-p", "tcp").Output()
	if err != nil {
		return nil, fmt.Errorf("failed to get socket states: %w", err)
	}
	for _, info := range parseNetstatSockets(string(out), port) {
		ExplainSocketState(&info)
		sockets = append(sockets, info)
	}
	return sockets, nil
}

// parseNetstatSockets reads the sockets on port from `netstat -anW -p tcp`
// (Proto Recv-Q Send-Q Local Foreign State). Its addresses end in .port; they
// are given as the other systems give them: the local address alone, with a
// wildcard as 0.0.0.0 or ::, and the remote end as ip:port, or "" when there is
// none (*.*).
func parseNetstatSockets(out string, port int) []model.SocketInfo {
	var sockets []model.SocketInfo
	for line := range strings.Lines(out) {
		fields := strings.Fields(line)
		if len(fields) < 6 {
			continue
		}
		proto := fields[0] // tcp4, tcp6 or tcp46
		local, localPort := parseSockstatAddr(fields[3], proto)
		if localPort != port {
			continue
		}
		if local == "*" {
			local = "0.0.0.0"
			if strings.Contains(proto, "6") {
				local = "::"
			}
		}
		remote := ""
		if ip, p := parseSockstatAddr(fields[4], proto); p > 0 && ip != "" && ip != "*" {
			remote = net.JoinHostPort(ip, strconv.Itoa(p))
		}
		sockets = append(sockets, model.SocketInfo{
			Port:       port,
			State:      fields[5],
			LocalAddr:  local,
			RemoteAddr: remote,
		})
	}
	return sockets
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
