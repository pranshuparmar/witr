//go:build freebsd

package target

import "testing"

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
