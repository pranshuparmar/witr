//go:build darwin

package proc

import (
	"testing"

	"github.com/pranshuparmar/witr/pkg/model"
)

// Socket states come from the kernel's TCP table, which macOS 27 still gives
// witr when netstat gets an empty one.
func TestGetSocketStatesFromTable(t *testing.T) {
	orig := readPcblist
	t.Cleanup(func() { readPcblist = orig })
	readPcblist = func(proto string) ([]model.OpenPort, bool) {
		if proto != "tcp" {
			return nil, false
		}
		return []model.OpenPort{
			{PID: 42, Port: 18080, Address: "127.0.0.1", Protocol: "TCP", State: "LISTEN"},
			{Port: 18080, Address: "127.0.0.1", Protocol: "TCP", State: "TIME_WAIT", RemoteAddress: "127.0.0.1", RemotePort: 50000},
			{PID: 42, Port: 18081, Address: "::1", Protocol: "TCP", State: "SYN_RCVD", RemoteAddress: "::1", RemotePort: 50001},
		}, true
	}

	states, err := GetSocketStates(18080)
	if err != nil || len(states) != 2 {
		t.Fatalf("GetSocketStates(18080) = %+v, %v; want the 2 sockets on the port", states, err)
	}
	if s := states[0]; s.State != "LISTEN" || s.LocalAddr != "127.0.0.1" || s.RemoteAddr != "" || s.Explanation != "Listening for connections" {
		t.Errorf("listener: %+v", s)
	}
	if s := states[1]; s.State != "TIME_WAIT" || s.RemoteAddr != "127.0.0.1:50000" || s.Workaround == "" {
		t.Errorf("TIME_WAIT socket: %+v", s)
	}
	if s := GetSocketStateForPort(18080); s == nil || s.State != "LISTEN" {
		t.Errorf("GetSocketStateForPort(18080) = %+v, want the listener", s)
	}
	if s := GetSocketStateForPort(18081); s == nil || s.RemoteAddr != "[::1]:50001" || s.Explanation != "Connection request received and answered, waiting for its acknowledgment" {
		t.Errorf("GetSocketStateForPort(18081) = %+v", s)
	}
	if s := GetSocketStateForPort(18082); s != nil {
		t.Errorf("a port with no sockets: %+v", s)
	}
}
