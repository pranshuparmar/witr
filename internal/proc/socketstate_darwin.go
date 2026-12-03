//go:build darwin

package proc

import (
	"net"
	"strconv"
	"strings"

	"github.com/pranshuparmar/witr/internal/sysbin"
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
		addStateExplanation(&info)
		sockets = append(sockets, info)
	}
	return sockets, nil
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
		info.Explanation = "Connection closed, waiting for delayed packets (default 60s on macOS)"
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

	case "SYN_RCVD", "SYN_RECEIVED": // macOS names it SYN_RCVD
		info.Explanation = "Connection request received, sending acknowledgment"

	case "CLOSING":
		info.Explanation = "Both sides initiated close simultaneously"

	case "LAST_ACK":
		info.Explanation = "Waiting for final acknowledgment of close"

	default:
		info.Explanation = "Socket in " + info.State + " state"
	}
}

// GetTIMEWAITRemaining estimates remaining TIME_WAIT duration
// macOS default MSL is 30 seconds, so TIME_WAIT is 60 seconds
func GetTIMEWAITRemaining() string {
	// We can't easily determine when TIME_WAIT started without additional tracking
	// Return a general estimate
	return "up to 60s remaining (macOS default)"
}

// CountSocketsByState returns a count of sockets by state for a port
func CountSocketsByState(port int) map[string]int {
	counts := make(map[string]int)

	states, err := GetSocketStates(port)
	if err != nil {
		return counts
	}

	for _, s := range states {
		counts[s.State]++
	}

	return counts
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
