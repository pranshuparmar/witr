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
	// netstat -an -p tcp shows all TCP connections with states
	out, err := sysbin.Command("netstat", "-an", "-p", "tcp").Output()
	if err != nil {
		return nil, fmt.Errorf("failed to get socket states: %w", err)
	}
	for _, info := range parseNetstatSockets(string(out), port) {
		addStateExplanation(&info)
		sockets = append(sockets, info)
	}
	return sockets, nil
}

// parseNetstatSockets reads the sockets on port from `netstat -an -p tcp`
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

// GetSocketStateForPort returns the most relevant socket state for a port
// Prioritizes non-LISTEN states that explain why a port might be unavailable
func GetSocketStateForPort(port int) *model.SocketInfo {
	states, err := GetSocketStates(port)
	if err != nil || len(states) == 0 {
		return nil
	}

	// Prioritize problematic states
	for _, s := range states {
		if s.State == "TIME_WAIT" || s.State == "CLOSE_WAIT" || s.State == "FIN_WAIT_1" || s.State == "FIN_WAIT_2" {
			return &s
		}
	}

	// Return LISTEN if that's all we have
	for _, s := range states {
		if s.State == "LISTEN" {
			return &s
		}
	}

	// Return first state found
	if len(states) > 0 {
		return &states[0]
	}

	return nil
}

// addStateExplanation adds human-readable explanation for socket states
func addStateExplanation(info *model.SocketInfo) {
	switch info.State {
	case "LISTEN":
		info.Explanation = "Actively listening for connections"

	case "TIME_WAIT":
		info.Explanation = "Connection closed, waiting for delayed packets (default 60s on FreeBSD)"
		info.Workaround = "Wait for timeout to expire, or use SO_REUSEADDR in your server"

	case "CLOSE_WAIT":
		info.Explanation = "Remote side closed connection, local side has not closed yet"
		info.Workaround = "The application should call close() on the socket"

	case "FIN_WAIT_1":
		info.Explanation = "Local side initiated close, waiting for acknowledgment"

	case "FIN_WAIT_2":
		info.Explanation = "Local close acknowledged, waiting for remote close"

	case "ESTABLISHED":
		info.Explanation = "Active connection"

	case "SYN_SENT":
		info.Explanation = "Connection request sent, waiting for response"

	case "SYN_RCVD", "SYN_RECEIVED":
		info.Explanation = "Connection request received, sending acknowledgment"

	case "CLOSING":
		info.Explanation = "Both sides initiated close simultaneously"

	case "LAST_ACK":
		info.Explanation = "Waiting for final acknowledgment of close"

	default:
		info.Explanation = "Socket in " + info.State + " state"
	}
}

// GetMSLDuration returns the Maximum Segment Lifetime setting
// This determines TIME_WAIT duration (2 * MSL)
func GetMSLDuration() int {
	// Try to read from sysctl
	out, err := sysbin.Command("sysctl", "-n", "net.inet.tcp.msl").Output()
	if err != nil {
		return 30000 // Default 30 seconds in milliseconds
	}

	msl, err := strconv.Atoi(strings.TrimSpace(string(out)))
	if err != nil {
		return 30000
	}

	return msl
}
