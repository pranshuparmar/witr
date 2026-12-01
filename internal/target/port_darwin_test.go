//go:build darwin

package target

import (
	"errors"
	"maps"
	"slices"
	"testing"

	"github.com/pranshuparmar/witr/pkg/model"
)

func TestNetstatPortPIDs(t *testing.T) {
	tests := []struct {
		name    string
		socks   []model.OpenPort
		want    []int
		wantErr error
	}{
		{"listeners win over connections", []model.OpenPort{
			{Port: 8080, Protocol: "TCP", State: "LISTEN", PID: 120}, {Port: 8080, Protocol: "TCP", State: "LISTEN", PID: 110},
			{Port: 8080, Protocol: "TCP", State: "ESTABLISHED", PID: 300},
		}, []int{110, 120}, nil},
		{"UDP binds count", []model.OpenPort{{Port: 5353, Protocol: "UDP", PID: 90}}, []int{90}, nil},
		{"connections when nothing listens", []model.OpenPort{
			{Port: 443, Protocol: "TCP", State: "ESTABLISHED", PID: 200}, {Port: 443, Protocol: "TCP", State: "CLOSE_WAIT", PID: 200},
		}, []int{200}, nil},
		{"a listener without an owner", []model.OpenPort{{Port: 445, Protocol: "TCP", State: "LISTEN", PID: 0}}, nil, ErrSocketOwnerUnknown},
	}
	for _, tt := range tests {
		got, err := netstatPortPIDs(tt.socks, tt.socks[0].Port)
		if !slices.Equal(got, tt.want) || !errors.Is(err, tt.wantErr) {
			t.Errorf("%s: %v, %v; want %v, %v", tt.name, got, err, tt.want, tt.wantErr)
		}
	}
	if got, err := netstatPortPIDs([]model.OpenPort{{Port: 80, Protocol: "TCP", State: "LISTEN", PID: 1}}, 81); err == nil || got != nil {
		t.Errorf("nothing on the port: %v, %v; want an error", got, err)
	}
}

// When the kernel hides the socket tables, "no process listening" would be a
// wrong answer: another user's process may be listening.
func TestHiddenPortError(t *testing.T) {
	notFound := errors.New("no process listening on port 5353")
	if err := hiddenPortError(notFound, 5353, true); !errors.Is(err, ErrSocketsHidden) ||
		err.Error() != "no process of yours is listening on port 5353, and other users' sockets are hidden from witr" {
		t.Errorf("hidden: %v", err)
	}
	if err := hiddenPortError(notFound, 5353, false); err != notFound {
		t.Errorf("visible: %v, want the error unchanged", err)
	}
	if err := hiddenPortError(ErrSocketOwnerUnknown, 445, true); err != ErrSocketOwnerUnknown {
		t.Errorf("a listener without an owner: %v, want it unchanged", err)
	}
	if err := hiddenPortError(nil, 80, true); err != nil {
		t.Errorf("found: %v", err)
	}
}

// A socket connected to the port on another machine (a client of :443, over
// QUIC or TCP) doesn't own it; one whose local end is the port does,
// connected or not.
func TestLocalPIDs(t *testing.T) {
	out := "p547\nf12\nn*:5353\nf13\nn[::]:5353\n" +
		"p1172\nf40\nn[2401:4900::7c48]:51550->[2607:6bc0::10]:443\n" +
		"p1180\nf41\nn192.168.1.5:51551->140.82.112.3:443\n" +
		"p900\nf5\nn127.0.0.1:443->127.0.0.1:60000\n"
	if got := localPIDs(out, 5353); !slices.Equal(got, []int{547}) {
		t.Errorf("port 5353: %v, want [547]", got)
	}
	if got := localPIDs(out, 443); !slices.Equal(got, []int{900}) {
		t.Errorf("port 443: %v, want [900] (not the clients 1172 and 1180)", got)
	}
}

// launchd holds a socket-activated job's socket alongside the running job;
// the job is the answer, and launchd only when nothing else holds it.
func TestDropLaunchd(t *testing.T) {
	both := map[int]bool{1: true, 702: true}
	dropLaunchd(both)
	if !maps.Equal(both, map[int]bool{702: true}) {
		t.Errorf("with the job running: %v, want just the job", both)
	}
	alone := map[int]bool{1: true}
	dropLaunchd(alone)
	if !alone[1] {
		t.Error("launchd alone should stay")
	}
	pids, err := netstatPortPIDs([]model.OpenPort{
		{Protocol: "UDP", Port: 137, PID: 1, State: "OPEN"},
		{Protocol: "UDP", Port: 137, PID: 702, State: "OPEN"},
	}, 137)
	if err != nil || !slices.Equal(pids, []int{702}) {
		t.Errorf("netstat holders of 137 = %v (%v), want [702]", pids, err)
	}
}
