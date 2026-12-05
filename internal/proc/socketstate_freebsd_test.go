//go:build freebsd

package proc

import (
	"slices"
	"testing"

	"github.com/pranshuparmar/witr/pkg/model"
)

// netstat's addresses end in .port; SocketInfo gives them as macOS does: the
// local address alone (a wildcard as 0.0.0.0 or ::) and the remote end as
// ip:port, or "" for a listener.
func TestParseNetstatSockets(t *testing.T) {
	out := `Active Internet connections (including servers)
Proto Recv-Q Send-Q Local Address          Foreign Address        (state)
tcp4       0      0 127.0.0.1.18088        127.0.0.1.14915        CLOSE_WAIT
tcp4       0      0 127.0.0.1.14915        127.0.0.1.18088        FIN_WAIT_2
tcp4       0      0 *.18088                *.*                    LISTEN
tcp6       0      0 *.18088                *.*                    LISTEN
tcp6       0      0 ::1.18088              ::1.40001              ESTABLISHED
tcp4       0      0 10.0.2.15.22           10.0.2.2.18088         ESTABLISHED
`
	got := parseNetstatSockets(out, 18088)
	want := []model.SocketInfo{
		{Port: 18088, State: "CLOSE_WAIT", LocalAddr: "127.0.0.1", RemoteAddr: "127.0.0.1:14915"},
		{Port: 18088, State: "LISTEN", LocalAddr: "0.0.0.0"},
		{Port: 18088, State: "LISTEN", LocalAddr: "::"},
		{Port: 18088, State: "ESTABLISHED", LocalAddr: "::1", RemoteAddr: "[::1]:40001"},
	}
	if !slices.Equal(got, want) {
		t.Errorf("parseNetstatSockets =\n%+v\nwant\n%+v", got, want)
	}
}
