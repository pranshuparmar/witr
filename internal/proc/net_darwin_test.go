//go:build darwin

package proc

import (
	"maps"
	"net"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"

	"golang.org/x/sys/unix"

	"github.com/pranshuparmar/witr/pkg/model"
)

func TestParseNetstatAddr(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		raw      string
		wantAddr string
		wantPort int
	}{
		// macOS lsof / netstat use dot-separated format by default.
		{name: "ipv4 dot-separated", raw: "127.0.0.1.8080", wantAddr: "127.0.0.1", wantPort: 8080},
		{name: "ipv4 colon-separated", raw: "127.0.0.1:8080", wantAddr: "127.0.0.1", wantPort: 8080},

		// Wildcard means "all interfaces" → 0.0.0.0.
		{name: "wildcard dot", raw: "*.443", wantAddr: "0.0.0.0", wantPort: 443},
		{name: "wildcard colon", raw: "*:443", wantAddr: "0.0.0.0", wantPort: 443},

		// IPv6 forms.
		{name: "ipv6 any-address bracketed dot", raw: "[::].443", wantAddr: "::", wantPort: 443},
		{name: "ipv6 any-address bracketed colon", raw: "[::]:443", wantAddr: "::", wantPort: 443},
		{name: "ipv6 loopback bracketed", raw: "[::1].8080", wantAddr: "::1", wantPort: 8080},
		{name: "ipv6 specific bracketed", raw: "[fe80::1].22", wantAddr: "fe80::1", wantPort: 22},

		// Garbage / malformed.
		{name: "empty", raw: "", wantAddr: "", wantPort: 0},
		{name: "bare star", raw: "*", wantAddr: "", wantPort: 0},
		{name: "unterminated bracket", raw: "[::1.8080", wantAddr: "", wantPort: 0},
		{name: "non-numeric port", raw: "127.0.0.1.abc", wantAddr: "", wantPort: 0},
		{name: "ipv6 with non-numeric port", raw: "[::1].abc", wantAddr: "", wantPort: 0},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			gotAddr, gotPort := parseNetstatAddr(tt.raw)
			if gotAddr != tt.wantAddr || gotPort != tt.wantPort {
				t.Errorf("parseNetstatAddr(%q) = (%q, %d), want (%q, %d)",
					tt.raw, gotAddr, gotPort, tt.wantAddr, tt.wantPort)
			}
		})
	}
}

const sampleLsof = `p512
f4
tIPv4
d0x1234567890abcdef
PTCP
n*:49152
TST=LISTEN
f5
tIPv6
d0x1234567890abcdee
PTCP
n*:49152
TST=LISTEN
p700
f20
tIPv4
d0x1234567890abcdea
PTCP
n192.168.1.10:51234->17.57.146.20:443
TST=ESTABLISHED
f21
tIPv6
d0x1234567890abcde9
PTCP
n[2001:db8::10]:51235->[2001:db8::20]:443
TST=ESTABLISHED
f22
tIPv4
d0x1234567890abcde7
PUDP
n*:*
f23
tIPv4
d0x1234567890abcde6
PICMP
n*:*
p300
f8
tIPv4
d0x1234567890abcde8
PUDP
n*:5353
`

// lsofPorts is what parseLsofSockets reads, without the sockets' IDs.
func lsofPorts(out string) []model.OpenPort {
	var ports []model.OpenPort
	for _, s := range parseLsofSockets(out) {
		ports = append(ports, s.OpenPort)
	}
	return ports
}

// A connected socket's lsof NAME is local->remote; the local side is the port
// the socket holds.
func TestParseLsofSockets(t *testing.T) {
	want := []model.OpenPort{
		{PID: 512, Port: 49152, Address: "0.0.0.0", Protocol: "TCP", State: "LISTEN"},
		{PID: 512, Port: 49152, Address: "::", Protocol: "TCP", State: "LISTEN"},
		{PID: 700, Port: 51234, Address: "192.168.1.10", Protocol: "TCP", State: "ESTABLISHED", RemoteAddress: "17.57.146.20", RemotePort: 443},
		{PID: 700, Port: 51235, Address: "2001:db8::10", Protocol: "TCP", State: "ESTABLISHED", RemoteAddress: "2001:db8::20", RemotePort: 443},
		{PID: 300, Port: 5353, Address: "0.0.0.0", Protocol: "UDP", State: "OPEN"},
	}
	if got := lsofPorts(sampleLsof); !slices.Equal(got, want) {
		t.Errorf("parseLsofSockets =\n%+v\nwant\n%+v", got, want)
	}
	if got := parseLsofSockets(sampleLsof)[1].ID; got != "0x1234567890abcdee" {
		t.Errorf("the second socket's ID is %q", got)
	}
}

// sampleNetstat is `netstat -anvl` output in the current layout, where the
// owner is printed as process:pid.
const sampleNetstat = `Active Internet connections (including servers)
Proto Recv-Q Send-Q  Local Address          Foreign Address        (state)          rxbytes      txbytes  rhiwat  shiwat          process:pid    state  options           gencnt    flags   flags1 usscnt rtncnt fltrs
tcp4       0      0  192.168.1.10.51234     17.57.146.20.443       ESTABLISHED         4096         2048  131072  131072  Google Chrome He:700    00102 00000000 0000000000001a2b 00000080 00000800      1      0 000001
tcp4       0      0  192.168.1.10.51000     17.1.1.1.443           TIME_WAIT              0            0  131072  131072                  :0      00000 00000000 0000000000001a2c 00000000 00000000      0      0 000000
tcp46      0      0  *.49152                *.*                    LISTEN                 0            0  131072  131072          rapportd:512    00002 00000106 0000000000001a2d 00000000 00000800      1      0 000001
tcp6       0      0  *.22                   *.*                    LISTEN                 0            0  131072  131072           launchd:1      00002 00000006 0000000000001a2e 00000000 00000800      1      0 000001
tcp4       0      0  *.22                   *.*                    LISTEN                 0            0  131072  131072           launchd:1      00002 00000006 0000000000001a2f 00000000 00000800      1      0 000001
tcp4       0      0  127.0.0.1.631          *.*                    LISTEN                 0            0  131072  131072             cupsd:250    00002 00000006 0000000000001a30 00000000 00000800      1      0 000001
tcp6       0      0  ::1.631                *.*                    LISTEN                 0            0  131072  131072             cupsd:250    00002 00000006 0000000000001a31 00000000 00000800      1      0 000001
udp4       0      0  *.5353                 *.*                                     1024          512  786896    9216     mDNSResponder:300    00000 00000000 0000000000001a32 00000000 00000000      1      0 000000
udp4       0      0  *.123                  *.*                                        0            0  786896    9216             timed:180    00000 00000000 0000000000001a33 00000000 00000000      1      0 000000
udp6       0      0  *.123                  *.*                                        0            0  786896    9216             timed:180    00000 00000000 0000000000001a34 00000000 00000000      1      0 000000
Active LOCAL (UNIX) domain sockets
Address          Type   Recv-Q Send-Q            Inode             Conn             Refs          Nextref Addr
2bd2e58f8c9a19d3 stream      0      0                0 2bd2e58f8c9a1a9b                0                0
`

// Without root, lsof misses other users' sockets; netstat fills them in with
// their owners, once each, skipping sockets lsof already accounts for and
// TIME_WAIT sockets that no process owns. A wildcard bind keeps its family, so
// an IPv4 and an IPv6 socket on the same port (launchd's *.22, timed's *.123)
// are two sockets, as lsof reports them.
func TestMissingPorts(t *testing.T) {
	want := []model.OpenPort{
		{PID: 1, Port: 22, Address: "::", Protocol: "TCP", State: "LISTEN"},
		{PID: 1, Port: 22, Address: "0.0.0.0", Protocol: "TCP", State: "LISTEN"},
		{PID: 250, Port: 631, Address: "127.0.0.1", Protocol: "TCP", State: "LISTEN"},
		{PID: 250, Port: 631, Address: "::1", Protocol: "TCP", State: "LISTEN"},
		{PID: 180, Port: 123, Address: "0.0.0.0", Protocol: "UDP", State: "OPEN"},
		{PID: 180, Port: 123, Address: "::", Protocol: "UDP", State: "OPEN"},
	}
	got := missingPorts(parseNetstatSockets(sampleNetstat), lsofPorts(sampleLsof))
	if !slices.Equal(got, want) {
		t.Errorf("missingPorts =\n%+v\nwant\n%+v", got, want)
	}
}

// A server's master has its listener too, where the table names a worker;
// what the worker accepted is its own.
func TestMissingPortsOpener(t *testing.T) {
	listener := model.OpenPort{PID: 101, Port: 80, Address: "0.0.0.0", Protocol: "TCP", State: "LISTEN"}
	conn := model.OpenPort{PID: 101, Port: 80, Address: "10.0.0.2", Protocol: "TCP", State: "ESTABLISHED", RemoteAddress: "10.0.0.9", RemotePort: 61000}
	table := listener
	table.Opener = 100
	master := listener
	master.PID = 100
	if got, want := missingPorts([]model.OpenPort{table, conn}, nil), []model.OpenPort{listener, master, conn}; !slices.Equal(got, want) {
		t.Errorf("missingPorts = %+v, want %+v", got, want)
	}
	if got := missingPorts([]model.OpenPort{table}, []model.OpenPort{listener}); len(got) != 0 {
		t.Errorf("a socket lsof showed: %+v, want none", got)
	}
}

// lsof prints a link-local address with the kernel's interface index inside
// it ("fe80:1::1"); the socket table and netstat print it with a zone
// ("fe80::1%lo0"). Both name one socket, which is listed once, in the
// socket table's form.
func TestLinkLocalSocketListedOnce(t *testing.T) {
	zone := "1"
	if ifc, err := net.InterfaceByIndex(1); err == nil {
		zone = ifc.Name
	}
	lsof := "p30166\nf3\ntIPv6\nd0x3\nPTCP\nn[fe80:1::1]:47311\nTST=LISTEN\n" +
		"f4\ntIPv6\nd0x4\nPTCP\nn[fe80:1::1]:47311->[fe80:1::2]:5000\nTST=ESTABLISHED\n" +
		"f5\ntIPv6\nd0x5\nPUDP\nn[fe80:7fff::9]:5353\n"
	owned := lsofPorts(lsof)
	want := []model.OpenPort{
		{PID: 30166, Port: 47311, Address: "fe80::1%" + zone, Protocol: "TCP", State: "LISTEN"},
		{PID: 30166, Port: 47311, Address: "fe80::1%" + zone, Protocol: "TCP", State: "ESTABLISHED", RemoteAddress: "fe80::2%" + zone, RemotePort: 5000},
		{PID: 30166, Port: 5353, Address: "fe80::9%32767", Protocol: "UDP", State: "OPEN"},
	}
	if !slices.Equal(owned, want) {
		t.Errorf("parseLsofSockets =\n%+v\nwant\n%+v", owned, want)
	}
	table := []model.OpenPort{{PID: 30166, Port: 47311, Address: "fe80::1%" + zone, Protocol: "TCP", State: "LISTEN"}}
	if extra := missingPorts(table, owned); len(extra) != 0 {
		t.Errorf("a link-local socket is listed twice: %+v", extra)
	}
	for _, a := range []string{"fe80::1%lo0", "::1", "::", "192.168.1.2", "0.0.0.0", "2001:db8::1"} {
		if got := lsofAddr(a); got != a {
			t.Errorf("lsofAddr(%q) = %q, want it unchanged", a, got)
		}
	}
}

// The owner column moved between macOS releases; each layout must yield the
// PID, never a buffer size.
func TestParseNetstatSocketsOwner(t *testing.T) {
	layouts := map[string]string{
		"macOS 12": `Proto Recv-Q Send-Q  Local Address          Foreign Address        (state)     rhiwat shiwat    pid   epid  state    options
tcp4       0      0  *.22                   *.*                    LISTEN      131072 131072      1      0 0x0080 0x00000006
udp4       0      0  *.123                  *.*                                786896   9216    180      0 0x0000 0x00000000
`,
		"rxbytes": `Proto Recv-Q Send-Q  Local Address          Foreign Address        (state)          rxbytes      txbytes  rhiwat  shiwat    pid   epid  state  options
tcp4       0      0  *.22                   *.*                    LISTEN                 0            0  131072  131072      1      0 00002 00000006
udp4       0      0  *.123                  *.*                                        0            0  786896    9216    180      0 00000 00000000
`,
		"process:pid": `Proto Recv-Q Send-Q  Local Address          Foreign Address        (state)          rxbytes      txbytes  rhiwat  shiwat          process:pid    state  options
tcp4       0      0  *.22                   *.*                    LISTEN                 0            0  131072  131072  Some Daemon Name:1      00002 00000006
udp4       0      0  *.123                  *.*                                        0            0  786896    9216             timed:180    00000 00000000
`,
		// The owner keeps its process:pid form under a header that no longer
		// names it, and in a column that has moved.
		"process:pid, new header": `Proto Recv-Q Send-Q  Local Address          Foreign Address        (state)          rxbytes      txbytes  rhiwat  shiwat  owner    state  options  extra
tcp4       0      0  *.22                   *.*                    LISTEN                 0            0  131072  131072  12 34  Some Daemon Name:1      00002 00000006
udp4       0      0  *.123                  *.*                                        0            0  786896    9216             timed:180    00000 00000000
`,
	}
	for name, out := range layouts {
		got := parseNetstatSockets(out)
		if len(got) != 2 || got[0].Port != 22 || got[0].PID != 1 || got[1].Port != 123 || got[1].PID != 180 {
			t.Errorf("%s: parseNetstatSockets = %+v, want port 22 owned by 1 and port 123 by 180", name, got)
		}
	}
}

// A wildcard bind keeps its address family: "*" is 0.0.0.0 for an IPv4
// socket but [::] for an IPv6 or dual-stack one.
func TestWildcardFamily(t *testing.T) {
	lsof := "p100\nf3\ntIPv4\nd0x1\nPTCP\nn*:45211\nTST=LISTEN\n" +
		"p101\nf3\ntIPv6\nd0x2\nPTCP\nn*:45212\nTST=LISTEN\n" +
		"p102\nf3\ntIPv6\nd0x3\nPTCP\nn[::1]:45213\nTST=LISTEN\n"
	got := map[int]string{}
	for _, p := range lsofPorts(lsof) {
		got[p.PID] = p.Address
	}
	if want := map[int]string{100: "0.0.0.0", 101: "::", 102: "::1"}; !maps.Equal(got, want) {
		t.Errorf("lsof addresses = %v, want %v", got, want)
	}

	netstat := `Proto Recv-Q Send-Q  Local Address          Foreign Address        (state)          rxbytes      txbytes  rhiwat  shiwat          process:pid    state  options
tcp4       0      0  *.45211                *.*                    LISTEN                 0            0  131072  131072  v4:100      00002 00000006
tcp6       0      0  *.45212                *.*                    LISTEN                 0            0  131072  131072  v6only:101  00002 00000006
tcp46      0      0  *.45214                *.*                    LISTEN                 0            0  131072  131072  dual:103    00002 00000006
udp46      0      0  *.45215                *.*                                           0            0  786896    9216  dualu:104    00000 00000000
`
	got = map[int]string{}
	for _, p := range parseNetstatSockets(netstat) {
		got[p.PID] = p.Address
	}
	if want := map[int]string{100: "0.0.0.0", 101: "::", 103: "::", 104: "::"}; !maps.Equal(got, want) {
		t.Errorf("netstat addresses = %v, want %v", got, want)
	}
}

// When the kernel's table can't be used, netstat is asked, per protocol: the
// full listing on macOS 27 gave none of other users' sockets. The stand-in
// answers only when asked for tcp or udp.
func TestSocketTableNetstatFallback(t *testing.T) {
	orig := readPcblist
	t.Cleanup(func() { readPcblist = orig })
	readPcblist = func(string) ([]model.OpenPort, bool) { return nil, false }

	script := filepath.Join(t.TempDir(), "netstat")
	const header = "Proto Recv-Q Send-Q  Local Address          Foreign Address        (state)          rxbytes      txbytes  rhiwat  shiwat          process:pid    state  options"
	body := `#!/bin/sh
case "$*" in
*"-p tcp"*) printf '%s\n' "` + header + `" "tcp4       0      0  127.0.0.1.45120        *.*                    LISTEN                 0            0  131072  131072  witre2e-rootlist:8873  00100 00000006" ;;
*"-p udp"*) printf '%s\n' "` + header + `" "udp4 0 0 *.137 *.* 321020 6828 786896 9216 netbiosd:702 00080 00000024" "udp6 0 0 *.5353 *.* 290046 115263 786896 9216 mDNSResponder:547 00100 00050200" ;;
*) printf '%s\n' "` + header + `" "tcp4       0      0  127.0.0.1.8080         *.*                    LISTEN                 0            0  131072  131072  other:1  00100 00000006"; exit 1 ;;
esac
`
	if err := os.WriteFile(script, []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}
	useFakeTool(t, "netstat", script)

	owners := map[int]int{}
	for _, s := range SocketTable() {
		owners[s.Port] = s.PID
	}
	if want := map[int]int{45120: 8873, 137: 702, 5353: 547}; !maps.Equal(owners, want) {
		t.Errorf("SocketTable owners = %v, want %v", owners, want)
	}

	// A table that reads fine is used, and netstat isn't asked.
	readPcblist = func(proto string) ([]model.OpenPort, bool) {
		if proto == "tcp" {
			return []model.OpenPort{{PID: 77, Port: 8080, Address: "127.0.0.1", Protocol: "TCP", State: "LISTEN"}}, true
		}
		return []model.OpenPort{{PID: 547, Port: 5353, Address: "::", Protocol: "UDP", State: "OPEN"}}, true
	}
	owners = map[int]int{}
	for _, s := range SocketTable() {
		owners[s.Port] = s.PID
	}
	if want := map[int]int{8080: 77, 5353: 547}; !maps.Equal(owners, want) {
		t.Errorf("SocketTable from the table = %v, want %v", owners, want)
	}
}

// macOS 27 gives witr an empty socket table while the kernel still counts the
// sockets: that's hidden, not empty.
func TestSocketTableHiddenFrom(t *testing.T) {
	for _, tt := range []struct {
		counted uint32
		listed  int
		want    bool
	}{
		{70, 0, true},
		{70, 64, false},
		{0, 0, false},
	} {
		if got := socketTableHiddenFrom(tt.counted, tt.listed); got != tt.want {
			t.Errorf("counted %d, listed %d: %v, want %v", tt.counted, tt.listed, got, tt.want)
		}
	}
}

// A table with nothing but witr's own sockets is what the kernel gives a
// process it restricts: the fallback is asked, as for an empty one.
func TestOnlyOwnSockets(t *testing.T) {
	self := os.Getpid()
	if !onlyOwnSockets(nil) || !onlyOwnSockets([]model.OpenPort{{PID: self, Port: 1}}) {
		t.Error("an empty table, or witr's own sockets alone, should count as restricted")
	}
	if onlyOwnSockets([]model.OpenPort{{PID: self, Port: 1}, {PID: 547, Port: 5353}}) {
		t.Error("a table with another process's socket isn't restricted")
	}
}

// An arm64 build is never translated; an amd64 one is on an Apple silicon
// Mac (go test runs it under Rosetta there).
func TestRunsUnderRosetta(t *testing.T) {
	appleSilicon, err := unix.SysctlUint32("hw.optional.arm64")
	want := runtime.GOARCH == "amd64" && err == nil && appleSilicon == 1
	if got := RunsUnderRosetta(); got != want {
		t.Errorf("RunsUnderRosetta() = %v, want %v (GOARCH %s)", got, want, runtime.GOARCH)
	}
}
