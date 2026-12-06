package model

import (
	"runtime"
	"testing"
)

func TestSocketListening(t *testing.T) {
	windows := runtime.GOOS == "windows"
	cases := []struct {
		s    Socket
		want bool
	}{
		{Socket{Port: 80, State: "LISTEN"}, true},
		{Socket{Port: 50000, State: "LISTEN"}, true},
		{Socket{Port: 53, Protocol: "UDP", State: "OPEN"}, true},
		{Socket{Port: 49151, Protocol: "UDP", State: "OPEN"}, true},
		// Windows can't tell a client on the dynamic range from a server.
		{Socket{Port: 49152, Protocol: "UDP", State: "OPEN"}, !windows},
		{Socket{Port: 54730, Protocol: "UDP", State: "OPEN"}, !windows},
		{Socket{Port: 5000, Protocol: "UDP", State: "OPEN", RemotePort: 53}, false},
		{Socket{Port: 40000, State: "ESTABLISHED", RemotePort: 443}, false},
		{Socket{State: "LISTEN"}, false},
	}
	for _, tc := range cases {
		if got := tc.s.Listening(); got != tc.want {
			t.Errorf("%+v: Listening = %v, want %v", tc.s, got, tc.want)
		}
	}
}
