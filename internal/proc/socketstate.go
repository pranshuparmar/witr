package proc

import (
	"runtime"

	"github.com/pranshuparmar/witr/pkg/model"
)

// socketStateText says what each TCP state means. It never guesses why a
// socket is in it or for how long: TIME_WAIT lasts 60 s on Linux, about two
// minutes on Windows, 30 s on macOS and 20 ms over FreeBSD's loopback, and a
// CLOSE_WAIT socket may be a healthy program still sending.
var socketStateText = map[string]string{
	"LISTEN":       "Listening for connections",
	"ESTABLISHED":  "Active connection",
	"SYN_SENT":     "Connection request sent, waiting for an answer",
	"SYN_RECV":     "Connection request received and answered, waiting for its acknowledgment",
	"SYN_RCVD":     "Connection request received and answered, waiting for its acknowledgment",
	"SYN_RECEIVED": "Connection request received and answered, waiting for its acknowledgment",
	"FIN_WAIT_1":   "This side has closed the connection, waiting for the other end to acknowledge",
	"FIN_WAIT_2":   "This side has closed the connection, waiting for the other end to finish sending",
	"CLOSE_WAIT":   "The other end has finished sending; this process still has its side open",
	"CLOSING":      "Both ends closed the connection at once, waiting for the acknowledgment",
	"LAST_ACK":     "Both ends have closed the connection, waiting for the final acknowledgment",
	"TIME_WAIT":    "Connection closed; the system holds the port for a while so its late packets aren't taken for a new connection's",
	"CLOSE":        "Closed",
	"CLOSED":       "Closed",
}

// ExplainSocketState fills info's Explanation from its state, and for
// TIME_WAIT its Workaround: binding with SO_REUSEADDR, which Unix systems
// allow while the port waits.
func ExplainSocketState(info *model.SocketInfo) {
	text, ok := socketStateText[info.State]
	if !ok {
		text = "Socket in " + info.State + " state"
	}
	info.Explanation = text
	info.Workaround = ""
	if info.State == "TIME_WAIT" && runtime.GOOS != "windows" {
		info.Workaround = "The system releases the port when the wait ends; a server can bind it sooner with SO_REUSEADDR"
	}
}

// PickSocketState is the socket state a port lookup reports: the listener's
// when the port has one, otherwise a closed connection's still holding the
// port (TIME_WAIT, CLOSE_WAIT, FIN_WAIT_1/2), otherwise the first.
func PickSocketState(states []model.SocketInfo) *model.SocketInfo {
	for _, s := range states {
		if s.State == "LISTEN" {
			return &s
		}
	}
	for _, s := range states {
		switch s.State {
		case "TIME_WAIT", "CLOSE_WAIT", "FIN_WAIT_1", "FIN_WAIT_2":
			return &s
		}
	}
	if len(states) == 0 {
		return nil
	}
	return &states[0]
}
