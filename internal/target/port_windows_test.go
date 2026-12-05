//go:build windows

package target

import (
	"errors"
	"slices"
	"testing"

	procpkg "github.com/pranshuparmar/witr/internal/proc"
)

func TestPortOwnerPIDs(t *testing.T) {
	tcp := func(local, remote int, state string, pid int) procpkg.WinSocket {
		return procpkg.WinSocket{Protocol: "TCP", LocalPort: local, RemotePort: remote, State: state, PID: pid}
	}
	tests := []struct {
		name    string
		port    int
		socks   []procpkg.WinSocket
		want    []int
		wantErr error
	}{
		{"listeners win over connections", 8080, []procpkg.WinSocket{
			tcp(8080, 0, "LISTEN", 100), tcp(8080, 0, "LISTEN", 100), // IPv4 and IPv6
			tcp(8080, 51000, "ESTABLISHED", 100), tcp(51000, 8080, "ESTABLISHED", 200),
		}, []int{100}, nil},
		{"UDP binds count, owned ones only", 5353, []procpkg.WinSocket{
			{Protocol: "UDP", LocalPort: 5353, PID: 0}, {Protocol: "UDP", LocalPort: 5353, PID: 300},
		}, []int{300}, nil},
		{"connections from the port when nothing listens", 443, []procpkg.WinSocket{
			tcp(443, 60000, "ESTABLISHED", 200), tcp(51000, 443, "ESTABLISHED", 210), tcp(51001, 443, "TIME_WAIT", 0),
		}, []int{200}, nil},
		{"clients of the port elsewhere aren't its owners", 443, []procpkg.WinSocket{
			tcp(51000, 443, "ESTABLISHED", 210), {Protocol: "UDP", LocalPort: 51002, RemotePort: 443, PID: 220},
		}, nil, nil},
		{"a listener without an owner", 445, []procpkg.WinSocket{tcp(445, 0, "LISTEN", 0)}, nil, ErrSocketOwnerUnknown},
	}
	for _, tt := range tests {
		got, err := portOwnerPIDs(tt.socks, tt.port)
		if !slices.Equal(got, tt.want) || (tt.wantErr != nil && !errors.Is(err, tt.wantErr)) || (tt.want == nil && err == nil) {
			t.Errorf("%s: %v, %v; want %v, %v", tt.name, got, err, tt.want, tt.wantErr)
		}
	}
	if got, err := portOwnerPIDs([]procpkg.WinSocket{tcp(80, 0, "LISTEN", 4)}, 81); err == nil || got != nil {
		t.Errorf("nothing on the port: %v, %v; want an error", got, err)
	}
}
