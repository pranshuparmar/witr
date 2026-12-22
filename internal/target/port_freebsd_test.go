//go:build freebsd

package target

import (
	"errors"
	"testing"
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
