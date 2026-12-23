//go:build freebsd

package target

import (
	"errors"
	"slices"
	"testing"

	procpkg "github.com/pranshuparmar/witr/internal/proc"
)

// A port that only closed connections linger on (TIME_WAIT and the like) has
// no process: it isn't an owner witr can't see.
func TestNetstatHasOwnedPort(t *testing.T) {
	const tcp = `Active Internet connections (including servers)
Proto Recv-Q Send-Q Local Address          Foreign Address        (state)
tcp4       0      0 127.0.0.1.8080         127.0.0.1.51234        TIME_WAIT
tcp4       0      0 10.0.0.5.9090          10.0.0.9.40000         FIN_WAIT_2
tcp4       0      0 *.22                   *.*                    LISTEN
tcp6       0      0 ::1.7000               ::1.50000              ESTABLISHED
tcp4       0      0 10.0.0.5.6000          10.0.0.9.40001         CLOSE_WAIT
`
	const udp = `Active Internet connections (including servers)
Proto Recv-Q Send-Q Local Address          Foreign Address        (state)
udp4       0      0 *.514                  *.*
`
	for _, tt := range []struct {
		table string
		port  int
		want  bool
	}{
		{tcp, 8080, false},
		{tcp, 9090, false},
		{tcp, 22, true},
		{tcp, 7000, true},
		{tcp, 6000, true},
		{tcp, 2, false}, // a suffix of 22 only as text
		{udp, 514, true},
		{udp, 51, false},
	} {
		if got := netstatHasOwnedPort(tt.table, tt.port); got != tt.want {
			t.Errorf("port %d: %v, want %v", tt.port, got, tt.want)
		}
	}
}

// Where the system hides other users' sockets, a port no visible socket is on
// may be another user's: the message says which setting hides them and that
// sudo can check. Otherwise, and as root, it's the plain message. Both are
// not-found errors (exit 2).
func TestPortNotFoundHiddenSockets(t *testing.T) {
	orig, origVnet := othersHidden, vnetHidden
	t.Cleanup(func() { othersHidden, vnetHidden = orig, origVnet })
	vnetHidden = func() bool { return false }
	for setting, want := range map[string]string{
		"":                            "no process listening on port 18098",
		"security.bsd.see_other_uids": "no process listening on port 18098 that you can see: security.bsd.see_other_uids=0 hides other users' sockets (sudo can check them)",
		"security.bsd.see_other_gids": "no process listening on port 18098 that you can see: security.bsd.see_other_gids=0 hides other users' sockets (sudo can check them)",
		"security.bsd.see_jail_proc":  "no process listening on port 18098 that you can see: security.bsd.see_jail_proc=0 hides the sockets of processes in jails (sudo can check them)",
	} {
		othersHidden = func() string { return setting }
		err := portNotFound(18098)
		if err == nil || err.Error() != want || !errors.Is(err, ErrNotFound) {
			t.Errorf("setting %q: %v, want %q (not found)", setting, err, want)
		}
	}
}

// A VNET jail's sockets aren't in the host's list, and only root can read
// them: a user's miss says so.
func TestPortNotFoundVnetJail(t *testing.T) {
	orig, origVnet := othersHidden, vnetHidden
	t.Cleanup(func() { othersHidden, vnetHidden = orig, origVnet })
	othersHidden = func() string { return "" }
	vnetHidden = func() bool { return true }
	want := "no process listening on port 18442 that you can see: jails with a network stack of their own (VNET) keep their sockets apart (sudo can check them)"
	if err := portNotFound(18442); err == nil || err.Error() != want || !errors.Is(err, ErrNotFound) {
		t.Errorf("portNotFound = %v, want %q", err, want)
	}
}

// withSockstat has sockstat give each of answers in turn, then the last one
// again, and netstat show a socket on the port or not.
func withSockstat(t *testing.T, onNetstat error, answers ...func() ([]procpkg.SockstatRow, error)) {
	t.Helper()
	oldSockstat, oldNetstat, oldParent := sockstat, portWithoutHolder, parentPID
	t.Cleanup(func() { sockstat, portWithoutHolder, parentPID = oldSockstat, oldNetstat, oldParent })
	parentPID = func(int) int { return 1 }
	portWithoutHolder = func(int) error { return onNetstat }
	n := 0
	sockstat = func(...string) ([]procpkg.SockstatRow, error) {
		a := answers[min(n, len(answers)-1)]
		n++
		return a()
	}
}

// A server that starts between sockstat's list and netstat's is only in the
// second: it's asked for again before the kernel is said to hold its socket.
func TestResolvePortServerJustStarted(t *testing.T) {
	none := func() ([]procpkg.SockstatRow, error) { return nil, nil }
	server := func() ([]procpkg.SockstatRow, error) {
		return []procpkg.SockstatRow{{PID: 4242, Proto: "tcp4", Local: "*:8080", ID: "9"}}, nil
	}
	withSockstat(t, ErrSocketOwnerUnknown, none, none, server) // the listeners, then every socket
	if pids, err := ResolvePort(8080); err != nil || !slices.Equal(pids, []int{4242}) {
		t.Errorf("a server just started: %v, %v, want [4242]", pids, err)
	}
	withSockstat(t, ErrSocketOwnerUnknown, none)
	if pids, err := ResolvePort(8080); !errors.Is(err, ErrSocketOwnerUnknown) {
		t.Errorf("a socket the kernel holds: %v, %v", pids, err)
	}
	withSockstat(t, NotFound("no process listening on port 8080"), none, none, server)
	if pids, err := ResolvePort(8080); !errors.Is(err, ErrNotFound) {
		t.Errorf("a free port: %v, %v, want not found", pids, err)
	}
}

// A port may be in a jail whose sockets couldn't be listed: that's said,
// rather than that nothing listens. A port found elsewhere is answered.
func TestResolvePortJailUnread(t *testing.T) {
	jail := &procpkg.JailSocketsError{Jails: []string{"7"}, Err: errors.New("no answer within 10s")}
	withSockstat(t, NotFound("no process listening on port 8080"), func() ([]procpkg.SockstatRow, error) { return nil, jail })
	const want = "can't tell which process holds port 8080: sockstat couldn't list the sockets of jail 7: no answer within 10s"
	if pids, err := ResolvePort(8080); err == nil || err.Error() != want || errors.Is(err, ErrNotFound) {
		t.Errorf("%v, %v, want %q", pids, err, want)
	}
	withSockstat(t, nil, func() ([]procpkg.SockstatRow, error) {
		return []procpkg.SockstatRow{{PID: 4242, Proto: "tcp4", Local: "*:8080", ID: "9"}}, jail
	})
	if pids, err := ResolvePort(8080); err != nil || !slices.Equal(pids, []int{4242}) {
		t.Errorf("found on the host: %v, %v, want [4242]", pids, err)
	}
	withSockstat(t, nil, func() ([]procpkg.SockstatRow, error) { return nil, errors.New("exit status 1") })
	if _, err := ResolvePort(8080); err == nil || err.Error() != "can't tell which process holds port 8080: sockstat failed: exit status 1" {
		t.Errorf("sockstat failing: %v", err)
	}
}
