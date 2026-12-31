//go:build freebsd

package proc

import (
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"testing"

	"github.com/pranshuparmar/witr/internal/sysbin"
	"github.com/pranshuparmar/witr/pkg/model"
)

func TestParseSockstatAddr(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		raw      string
		proto    string
		wantAddr string
		wantPort int
	}{
		// IPv4 happy paths.
		{name: "ipv4 specific", raw: "127.0.0.1:8080", proto: "tcp4", wantAddr: "127.0.0.1", wantPort: 8080},
		{name: "ipv4 wildcard colon", raw: "*:443", proto: "tcp4", wantAddr: "0.0.0.0", wantPort: 443},
		{name: "ipv4 wildcard via '*' ip", raw: "*:53", proto: "udp4", wantAddr: "0.0.0.0", wantPort: 53},

		// IPv6 happy paths — protocol disambiguates wildcards.
		{name: "ipv6 wildcard via tcp6 proto", raw: "*:443", proto: "tcp6", wantAddr: "::", wantPort: 443},
		{name: "ipv6 bracketed loopback", raw: "[::1]:8080", proto: "tcp6", wantAddr: "::1", wantPort: 8080},
		{name: "ipv6 bracketed link-local", raw: "[fe80::1]:22", proto: "tcp6", wantAddr: "fe80::1", wantPort: 22},

		// Dot-separated fallback (older FreeBSD output).
		{name: "ipv4 dot-separated", raw: "127.0.0.1.8080", proto: "tcp4", wantAddr: "127.0.0.1", wantPort: 8080},

		// Garbage / malformed.
		{name: "empty", raw: "", proto: "tcp4", wantAddr: "", wantPort: 0},
		{name: "unterminated bracket", raw: "[::1:8080", proto: "tcp6", wantAddr: "", wantPort: 0},
		{name: "ipv6 missing port separator", raw: "[::1]8080", proto: "tcp6", wantAddr: "", wantPort: 0},
		{name: "non-numeric port", raw: "127.0.0.1:abc", proto: "tcp4", wantAddr: "", wantPort: 0},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			gotAddr, gotPort := parseSockstatAddr(tt.raw, tt.proto)
			if gotAddr != tt.wantAddr || gotPort != tt.wantPort {
				t.Errorf("parseSockstatAddr(%q, %q) = (%q, %d), want (%q, %d)",
					tt.raw, tt.proto, gotAddr, gotPort, tt.wantAddr, tt.wantPort)
			}
		})
	}
}

// Connections accepted on one port stay separate and keep their remote end;
// a listener has none.
func TestSockstatRowsRemote(t *testing.T) {
	out := `USER     COMMAND    PID   FD PROTO  LOCAL ADDRESS         FOREIGN ADDRESS
www      nginx      812   6  tcp4   *:80                  *:*
www      nginx      812   7  tcp4   10.0.0.5:80           10.0.0.9:51000
www      nginx      812   8  tcp4   10.0.0.5:80           10.0.0.9:51002
www      nginx      812   9  tcp4   10.0.0.5:41000        10.0.0.20:5432
`
	sockets := map[string]model.Socket{}
	for _, r := range parseSockstatText(out) {
		addSockstatRow(r, sockets)
	}
	if len(sockets) != 4 {
		t.Fatalf("parsed %d sockets, want 4: %+v", len(sockets), sockets)
	}
	var accepted, outbound int
	for _, s := range sockets {
		switch {
		case s.State == "LISTEN" && s.RemoteAddress != "":
			t.Errorf("listener has a remote end: %+v", s)
		case s.Port == 80 && s.State == "ESTABLISHED" && s.RemoteAddress == "10.0.0.9":
			accepted++
		case s.Port == 41000 && s.RemoteAddress == "10.0.0.20" && s.RemotePort == 5432:
			outbound++
		}
	}
	if accepted != 2 || outbound != 1 {
		t.Errorf("accepted=%d outbound=%d, want 2 and 1", accepted, outbound)
	}
}

// fakeSockstat stands in for sockstat: its text, with -P's protocols only,
// and every protocol it lists by default without -P.
const fakeSockstat = `#!/bin/sh
protos=tcp,udp,sctp,udplite
for a; do
	case $a in --libxo=*) exit 1 ;; esac
done
while [ $# -gt 0 ]; do
	if [ "$1" = -P ]; then protos=$2; fi
	shift
done
echo 'USER     COMMAND    PID   FD PROTO  LOCAL ADDRESS         FOREIGN ADDRESS       ID CONN STATE'
for p in $(echo "$protos" | tr , ' '); do
	case $p in
	tcp) echo 'www      nginx      812   6  tcp4   *:80                  *:*                    3 LISTEN' ;;
	udp) echo 'root     syslogd    504   6  udp4   *:514                 *:*                    5 ??' ;;
	sctp) echo 'root     sctpd      900   5  sctp4  *:9899                *:*                    7 LISTEN' ;;
	udplite) echo 'root     litesrv    901   5  udplite4 *:9900              *:*                    8 ??' ;;
	esac
done
`

// The open ports are TCP and UDP sockets, as on every platform: an SCTP
// socket isn't listed as UNKNOWN, nor a UDP-Lite one as UDP.
func TestListOpenPortsTCPAndUDPOnly(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sockstat")
	if err := os.WriteFile(path, []byte(fakeSockstat), 0o755); err != nil {
		t.Fatal(err)
	}
	old, had := sysbin.Locations["sockstat"]
	sysbin.Locations["sockstat"] = path
	t.Cleanup(func() {
		if had {
			sysbin.Locations["sockstat"] = old
		} else {
			delete(sysbin.Locations, "sockstat")
		}
	})

	ports, err := ListOpenPorts()
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, p := range ports {
		got = append(got, p.Protocol+" "+strconv.Itoa(p.Port))
	}
	if want := []string{"UDP 514", "TCP 80"}; !slices.Equal(got, want) {
		t.Errorf("ListOpenPorts = %q, want %q", got, want)
	}
}
