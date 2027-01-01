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

// netstat cuts long IPv6 addresses unless it is told not to.
func TestSocketStatesHaveWholeAddresses(t *testing.T) {
	fakeTool(t, "netstat", `#!/bin/sh
echo 'Proto Recv-Q Send-Q Local Address          Foreign Address        (state)'
case "$*" in
*W*) echo 'tcp6 0 0 fd00:1234:5678:9abc:def0:1234:5678:9abc.18088 *.* LISTEN' ;;
*) echo 'tcp6 0 0 fd00:1234:5678:9.18088 *.* LISTEN' ;;
esac
`)
	got := GetSocketStateForPort(18088)
	if got == nil || got.LocalAddr != "fd00:1234:5678:9abc:def0:1234:5678:9abc" {
		t.Errorf("the listener on 18088 is %+v", got)
	}
}
