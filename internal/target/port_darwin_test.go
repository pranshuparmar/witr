//go:build darwin

package target

import (
	"errors"
	"maps"
	"reflect"
	"slices"
	"testing"

	procpkg "github.com/pranshuparmar/witr/internal/proc"
	"github.com/pranshuparmar/witr/pkg/model"
)

func TestSocketPortPIDs(t *testing.T) {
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
		got, err := socketPortPIDs(tt.socks, tt.socks[0].Port)
		if !slices.Equal(got, tt.want) || !errors.Is(err, tt.wantErr) {
			t.Errorf("%s: %v, %v; want %v, %v", tt.name, got, err, tt.want, tt.wantErr)
		}
	}
	if got, err := socketPortPIDs([]model.OpenPort{{Port: 80, Protocol: "TCP", State: "LISTEN", PID: 1}}, 81); err == nil || got != nil {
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
func TestAddLocalHolders(t *testing.T) {
	out := "p547\nf12\nd0xa1\nn*:5353\nf13\nd0xa2\nn[::]:5353\n" +
		"p1172\nf40\nd0xb1\nn[2401:4900::7c48]:51550->[2607:6bc0::10]:443\n" +
		"p1180\nf41\nd0xb2\nn192.168.1.5:51551->140.82.112.3:443\n" +
		"p900\nf5\nd0xc1\nn127.0.0.1:443->127.0.0.1:60000\n"
	holders := map[string][]int{}
	addLocalHolders(holders, "UDP:5353", out, 5353)
	if want := map[string][]int{"UDP:5353 0xa1": {547}, "UDP:5353 0xa2": {547}}; !reflect.DeepEqual(holders, want) {
		t.Errorf("port 5353: %v, want %v", holders, want)
	}
	holders = map[string][]int{}
	addLocalHolders(holders, "TCP:443", out, 443)
	if want := map[string][]int{"TCP:443 0xc1": {900}}; !reflect.DeepEqual(holders, want) {
		t.Errorf("port 443: %v, want %v (not the clients 1172 and 1180)", holders, want)
	}
}

// A forking server's listener is one socket its workers inherit: lsof gives
// them all the same DEVICE, and the master answers; nginx's workers and a
// SO_REUSEPORT pair are told apart by their sockets.
func TestResolvePortGroupsBySocket(t *testing.T) {
	defer func(f func(int) int) { parentPID = f }(parentPID)
	parentPID = func(pid int) int { return map[int]int{4100: 1, 4101: 4100, 4102: 4100, 5000: 1, 5001: 1}[pid] }
	out := "p4100\nf6\nd0xfeed\nn*:8080\np4101\nf6\nd0xfeed\nn*:8080\np4102\nf6\nd0xfeed\nn*:8080\n" +
		"p5000\nf3\nd0x1\nn*:9090\np5001\nf3\nd0x2\nn*:9090\n"
	holders := map[string][]int{}
	addLocalHolders(holders, "TCP:8080", out, 8080)
	if got := socketOwners(holders, parentPID); !slices.Equal(got, []int{4100}) {
		t.Errorf("forking server: %v, want the master [4100]", got)
	}
	holders = map[string][]int{}
	addLocalHolders(holders, "TCP:9090", out, 9090)
	if got := socketOwners(holders, parentPID); !slices.Equal(got, []int{5000, 5001}) {
		t.Errorf("SO_REUSEPORT: %v, want both", got)
	}
	// Without a DEVICE, the local address groups.
	holders = map[string][]int{}
	addLocalHolders(holders, "TCP:8080", "p4100\nf6\nn*:8080\np4101\nf6\nn*:8080\n", 8080)
	if got := socketOwners(holders, parentPID); !slices.Equal(got, []int{4100}) {
		t.Errorf("no DEVICE: %v, want [4100]", got)
	}
	// launchd holds a socket-activated job's socket: the job answers.
	holders = map[string][]int{"TCP 0x9": {1, 702}, "TCP 0xa": {1}}
	dropLaunchdHolder(holders)
	if got := socketOwners(holders, func(pid int) int { return map[int]int{702: 1}[pid] }); !slices.Equal(got, []int{702}) {
		t.Errorf("launchd and its job: %v, want [702]", got)
	}
	holders = map[string][]int{"TCP 0x9": {1}}
	dropLaunchdHolder(holders)
	if got := socketOwners(holders, parentPID); !slices.Equal(got, []int{1}) {
		t.Errorf("launchd alone: %v, want [1]", got)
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
	pids, err := socketPortPIDs([]model.OpenPort{
		{Protocol: "UDP", Port: 137, PID: 1, State: "OPEN"},
		{Protocol: "UDP", Port: 137, PID: 702, State: "OPEN"},
	}, 137)
	if err != nil || !slices.Equal(pids, []int{702}) {
		t.Errorf("netstat holders of 137 = %v (%v), want [702]", pids, err)
	}
}

// The socket table names one worker of a forking server; the process that
// opened the socket answers for the port.
func TestSocketPortPIDsOpener(t *testing.T) {
	pids, err := socketPortPIDs([]model.OpenPort{
		{Protocol: "TCP", Port: 80, PID: 101, Opener: 100, State: "LISTEN"},
		{Protocol: "TCP", Port: 80, PID: 102, Opener: 100, State: "LISTEN"}, // its IPv6 listener
		{Protocol: "TCP", Port: 80, PID: 101, State: "ESTABLISHED", RemoteAddress: "10.0.0.9", RemotePort: 61000},
	}, 80)
	if err != nil || !slices.Equal(pids, []int{100}) {
		t.Errorf("port 80 = %v (%v), want the master [100]", pids, err)
	}
}

// A connection the server closed and the system is still finishing belongs to
// no process, though the table names the one that last used it.
func TestSocketPortPIDsClosed(t *testing.T) {
	closed := model.OpenPort{Protocol: "TCP", Port: 443, PID: 700, State: "TIME_WAIT", RemoteAddress: "10.0.0.9", RemotePort: 61000, Closed: true}
	if pids, err := socketPortPIDs([]model.OpenPort{closed}, 443); !errors.Is(err, ErrNotFound) {
		t.Errorf("a closed connection alone: %v (%v), want no process", pids, err)
	}
	open := closed
	open.PID, open.State, open.Closed, open.RemotePort = 701, "CLOSE_WAIT", false, 61001
	if pids, err := socketPortPIDs([]model.OpenPort{closed, open}, 443); err != nil || !slices.Equal(pids, []int{701}) {
		t.Errorf("beside a connection a process still holds: %v (%v), want [701]", pids, err)
	}
}

// An lsof that gives no answer leaves it to the kernel's socket table, which has
// every socket: only where that is hidden, or names nobody, can't witr tell.
func TestResolvePortSilentLsof(t *testing.T) {
	oldLsof, oldTable, oldHidden := lsof, socketTable, socketTableHidden
	t.Cleanup(func() { lsof, socketTable, socketTableHidden = oldLsof, oldTable, oldHidden })
	lsof = func(...string) ([]byte, error) { return nil, procpkg.ErrLsofSilent }
	table := []model.OpenPort{
		{PID: 4242, Port: 8080, Protocol: "TCP", State: "LISTEN"},
		{Port: 8081, Protocol: "TCP", State: "LISTEN"},
	}
	for _, tt := range []struct {
		port   int
		hidden bool
		want   []int
		err    error
	}{
		{8080, false, []int{4242}, nil},
		{8081, false, nil, procpkg.ErrLsofSilent},
		{8082, false, nil, ErrNotFound},
		{8082, true, nil, procpkg.ErrLsofSilent},
	} {
		socketTable = func() []model.OpenPort { return table }
		if tt.hidden {
			socketTable = func() []model.OpenPort { return nil }
		}
		socketTableHidden = func() bool { return tt.hidden }
		pids, err := ResolvePort(tt.port)
		if !slices.Equal(pids, tt.want) || !errors.Is(err, tt.err) || tt.err == procpkg.ErrLsofSilent && errors.Is(err, ErrNotFound) {
			t.Errorf("port %d, table hidden %v: %v, %v", tt.port, tt.hidden, pids, err)
		}
	}
}
