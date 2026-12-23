//go:build darwin

package proc

import (
	"encoding/binary"
	"net"
	"os"
	"slices"
	"strconv"
	"testing"

	"github.com/pranshuparmar/witr/pkg/model"
	"golang.org/x/sys/unix"
)

// fakePcb describes one socket of a synthesised pcblist_n table.
type fakePcb struct {
	proto        int // IPPROTO_*; 0 for the table's own
	lport, fport uint16
	vflag        byte
	laddr, faddr []byte // 4 bytes (IPv4) or 16 (IPv6); nil for none
	state        int32  // TCP only
	pid, uid     int32
	noFD         bool // SS_NOFDREF
	gencnt       uint64
}

// pcbRecord is an empty record of kind, n bytes long, padded to 8.
func pcbRecord(kind uint32, n int) []byte {
	b := make([]byte, roundUp8(n))
	binary.LittleEndian.PutUint32(b, uint32(n))
	binary.LittleEndian.PutUint32(b[4:], kind)
	return b
}

func putPcbAddr(dst, a []byte) {
	switch len(a) {
	case 4:
		copy(dst[12:16], a)
	case 16:
		copy(dst[:16], a)
	}
}

// records gives a socket's records in the kernel's order: inpcb, socket,
// receive and send buffers, stats, then for TCP the tcpcb.
func (f fakePcb) records(tcp bool) []byte {
	le := binary.LittleEndian
	inp := pcbRecord(xsoInpcb, 104)
	binary.BigEndian.PutUint16(inp[inpFport:], f.fport)
	binary.BigEndian.PutUint16(inp[inpLport:], f.lport)
	le.PutUint64(inp[inpGencnt:], f.gencnt)
	inp[inpVflag] = f.vflag
	putPcbAddr(inp[inpLaddr:], f.laddr)
	putPcbAddr(inp[inpFaddr:], f.faddr)

	proto := f.proto
	if proto == 0 {
		proto = 17
		if tcp {
			proto = 6
		}
	}
	so := pcbRecord(xsoSocket, 104)
	le.PutUint32(so[soProtocol:], uint32(proto))
	le.PutUint32(so[soUID:], uint32(f.uid))
	le.PutUint32(so[soLastPID:], uint32(f.pid))
	if f.noFD {
		le.PutUint16(so[soState:], 0x0100|ssNoFDRef) // beside another flag
	}

	out := slices.Concat(inp, so, pcbRecord(xsoRcvbuf, 32), pcbRecord(xsoSndbuf, 32), pcbRecord(xsoStats, 136))
	if tcp {
		tp := pcbRecord(xsoTcpcb, 204)
		le.PutUint32(tp[tcpState:], uint32(f.state))
		out = append(out, tp...)
	}
	return out
}

// pcbTable is a whole table: the opening xinpgen (generation gen), the
// sockets' records, and the closing xinpgen.
func pcbTable(gen uint64, body ...[]byte) []byte {
	hdr := make([]byte, xinpgenLen)
	binary.LittleEndian.PutUint32(hdr, xinpgenLen)
	binary.LittleEndian.PutUint64(hdr[xinpgenGen:], gen)
	return slices.Concat(append([][]byte{hdr}, append(body, hdr)...)...)
}

func ip(s string) []byte {
	a := net.ParseIP(s)
	if v4 := a.To4(); v4 != nil {
		return v4
	}
	return a
}

// linkLocal is an fe80:: address with the kernel's embedded interface index.
func linkLocal(s string, index uint16) []byte {
	a := ip(s)
	binary.BigEndian.PutUint16(a[2:4], index)
	return a
}

func entries(e []pcbEntry) []model.OpenPort {
	var out []model.OpenPort
	for _, x := range e {
		out = append(out, x.OpenPort)
	}
	return out
}

func TestParsePcblistTCP(t *testing.T) {
	const gen = 1000
	buf := pcbTable(gen,
		fakePcb{lport: 8080, vflag: inpIPv4, state: 1, pid: 100, uid: 501, gencnt: 10}.records(true),        // IPv4 wildcard listener
		fakePcb{lport: 22, vflag: inpIPv4 | inpIPv6, state: 1, pid: 1, gencnt: 11}.records(true),            // dual-stack wildcard
		fakePcb{lport: 631, vflag: inpIPv6, laddr: ip("::1"), state: 1, pid: 250, gencnt: 12}.records(true), // IPv6 loopback
		fakePcb{lport: 50000, fport: 8080, vflag: inpIPv4, laddr: ip("127.0.0.1"), faddr: ip("127.0.0.1"), state: 4, pid: 300, gencnt: 13}.records(true),
		fakePcb{lport: 443, fport: 61000, vflag: inpIPv4, laddr: ip("10.0.0.2"), faddr: ip("10.0.0.9"), state: 10, gencnt: 14}.records(true), // TIME_WAIT, no owner
		fakePcb{lport: 7000, fport: 7001, vflag: inpIPv6, laddr: linkLocal("fe80::1", 4321), faddr: linkLocal("fe80::2", 4321), state: 4, pid: 9, gencnt: 15}.records(true),
		fakePcb{lport: 9000, vflag: inpIPv4, state: 42, pid: 7, gencnt: 16}.records(true),     // a state netstat has no name for
		fakePcb{proto: 17, lport: 53, vflag: inpIPv4, pid: 5, gencnt: 17}.records(true),       // another protocol's socket
		fakePcb{lport: 1234, vflag: inpIPv4, state: 1, pid: 5, gencnt: gen + 1}.records(true), // freed while copied out
		fakePcb{lport: 0, vflag: inpIPv4, state: 0, pid: 5, gencnt: 18}.records(true),         // not bound yet
		pcbRecord(0x400, 40), // a kind this table doesn't use
	)
	got, ok := parsePcblist(buf, true)
	if !ok {
		t.Fatal("table didn't parse")
	}
	want := []model.OpenPort{
		{PID: 100, Port: 8080, Address: "0.0.0.0", Protocol: "TCP", State: "LISTEN"},
		{PID: 1, Port: 22, Address: "::", Protocol: "TCP", State: "LISTEN"},
		{PID: 250, Port: 631, Address: "::1", Protocol: "TCP", State: "LISTEN"},
		{PID: 300, Port: 50000, Address: "127.0.0.1", Protocol: "TCP", State: "ESTABLISHED", RemoteAddress: "127.0.0.1", RemotePort: 8080},
		{PID: 0, Port: 443, Address: "10.0.0.2", Protocol: "TCP", State: "TIME_WAIT", RemoteAddress: "10.0.0.9", RemotePort: 61000, Closed: true},
		{PID: 9, Port: 7000, Address: "fe80::1%4321", Protocol: "TCP", State: "ESTABLISHED", RemoteAddress: "fe80::2%4321", RemotePort: 7001},
		{PID: 7, Port: 9000, Address: "0.0.0.0", Protocol: "TCP", State: "42"},
	}
	if g := entries(got); !slices.Equal(g, want) {
		t.Errorf("parsePcblist =\n%+v\nwant\n%+v", g, want)
	}
	if got[0].UID != 501 {
		t.Errorf("uid = %d, want 501", got[0].UID)
	}
}

// The table still names the process that last used a socket it has closed. Its
// descriptor being gone says so, in a state a close leads to: a process that
// only shut down its sending half still has it, and a connection nobody
// accepted yet never had one.
func TestPcblistClosedSockets(t *testing.T) {
	conn := func(state int32, noFD bool) []byte {
		return fakePcb{lport: 443, fport: 61000, vflag: inpIPv4, laddr: ip("10.0.0.2"), faddr: ip("10.0.0.9"), state: state, pid: 700, noFD: noFD, gencnt: 1}.records(true)
	}
	for _, c := range []struct {
		state int32
		noFD  bool
		want  bool
	}{
		{10, true, true}, {10, false, true}, // TIME_WAIT
		{9, true, true}, {9, false, false}, // FIN_WAIT_2
		{6, true, true}, {7, true, true}, {8, true, true}, {8, false, false}, // FIN_WAIT_1, CLOSING, LAST_ACK
		{4, true, false}, {4, false, false}, // ESTABLISHED, waiting to be accepted and accepted
		{5, false, false}, {1, false, false}, // CLOSE_WAIT, LISTEN
	} {
		got, ok := parsePcblist(pcbTable(10, conn(c.state, c.noFD)), true)
		if !ok || len(got) != 1 || got[0].Closed != c.want {
			t.Errorf("state %s, no descriptor %v: %+v, want Closed %v", tcpStates[c.state], c.noFD, got, c.want)
		}
	}
}

func TestParsePcblistUDP(t *testing.T) {
	buf := pcbTable(50,
		fakePcb{lport: 5353, vflag: inpIPv6, pid: 547, uid: 65, gencnt: 1}.records(false),                                                   // bound, IPv6 wildcard
		fakePcb{lport: 5000, fport: 53, vflag: inpIPv4, laddr: ip("192.168.1.5"), faddr: ip("1.1.1.1"), pid: 800, gencnt: 2}.records(false), // connected
		pcbRecord(xsoTcpcb, 204), // a TCP record in the UDP table
	)
	got, ok := parsePcblist(buf, false)
	want := []model.OpenPort{
		{PID: 547, Port: 5353, Address: "::", Protocol: "UDP", State: "OPEN"},
		{PID: 800, Port: 5000, Address: "192.168.1.5", Protocol: "UDP", State: "OPEN", RemoteAddress: "1.1.1.1", RemotePort: 53},
	}
	if g := entries(got); !ok || !slices.Equal(g, want) {
		t.Errorf("parsePcblist = %+v, %v; want %+v", g, ok, want)
	}
}

// Whatever doesn't fit the layout makes the table unusable, so witr falls
// back to netstat instead of guessing. A table the kernel hides (header
// only) is well-formed and empty.
func TestParsePcblistMalformed(t *testing.T) {
	sock := fakePcb{lport: 80, vflag: inpIPv4, state: 1, pid: 1, gencnt: 1}.records(true)
	good := pcbTable(10, sock)

	if got, ok := parsePcblist(pcbTable(10), true); !ok || len(got) != 0 {
		t.Errorf("header only: %v, %v; want ok and empty", got, ok)
	}
	shortInp := pcbRecord(xsoInpcb, 40)
	repeated := slices.Concat(sock[:104], sock[:104]) // the inpcb twice
	badHdr := slices.Clone(good)
	binary.LittleEndian.PutUint32(badHdr, 8)
	overlong := slices.Clone(good)
	binary.LittleEndian.PutUint32(overlong[xinpgenLen:], uint32(len(good)))
	for name, buf := range map[string][]byte{
		"empty":                {},
		"garbage":              []byte("not a pcblist at all, just bytes......"),
		"truncated":            good[:len(good)-30],
		"no closing header":    good[:len(good)-xinpgenLen],
		"short inpcb":          pcbTable(10, slices.Concat(shortInp, sock[104:])),
		"a record twice":       pcbTable(10, repeated),
		"an incomplete socket": pcbTable(10, sock[:208]),
		"header length 8":      badHdr,
		"record past the end":  overlong,
	} {
		if got, ok := parsePcblist(buf, true); ok || got != nil {
			t.Errorf("%s: %v, %v; want nothing", name, got, ok)
		}
	}
}

// The live table has this test's own sockets, with its PID and uid, so a
// release that lays the table out differently fails here. Under
// ad-hoc-signed code (the go tool runs this test) macOS 27 shows a process
// only its own sockets, which is all this test needs; it skips only if the
// table lists none at all.
func TestPcblistLive(t *testing.T) {
	ln, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = ln.Close() }()
	accepted := make(chan net.Conn, 1)
	go func() {
		c, err := ln.Accept()
		if err == nil {
			accepted <- c
		}
	}()
	client, err := net.Dial("tcp4", ln.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = client.Close() }()
	server := <-accepted
	defer func() { _ = server.Close() }()
	udp, err := net.ListenPacket("udp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = udp.Close() }()

	port := func(a net.Addr) int {
		_, p, _ := net.SplitHostPort(a.String())
		n, _ := strconv.Atoi(p)
		return n
	}
	lport, cport, uport := port(ln.Addr()), port(client.LocalAddr()), port(udp.LocalAddr())
	pid, uid := os.Getpid(), os.Getuid()

	read := func(proto string) []pcbEntry {
		buf, err := unix.SysctlRaw("net.inet." + proto + ".pcblist_n")
		if err != nil {
			t.Fatalf("%s table: %v", proto, err)
		}
		got, ok := parsePcblist(buf, proto == "tcp")
		if !ok {
			t.Fatalf("the %s table doesn't parse: its layout differs from the one witr reads", proto)
		}
		if len(got) == 0 && socketCount() > 0 {
			t.Skip("the kernel lists no socket to this process, not even its own")
		}
		return got
	}
	find := func(socks []pcbEntry, want model.OpenPort) {
		t.Helper()
		for _, s := range socks {
			if s.Protocol == want.Protocol && s.Port == want.Port && s.State == want.State && s.RemotePort == want.RemotePort {
				if s.Address != want.Address || s.RemoteAddress != want.RemoteAddress || s.PID != pid || s.UID != uid {
					t.Errorf("%+v: want %+v with PID %d, uid %d", s, want, pid, uid)
				}
				return
			}
		}
		t.Errorf("not found: %+v", want)
	}
	tcp, udps := read("tcp"), read("udp")
	find(tcp, model.OpenPort{Protocol: "TCP", Address: "127.0.0.1", Port: lport, State: "LISTEN"})
	find(tcp, model.OpenPort{Protocol: "TCP", Address: "127.0.0.1", Port: cport, State: "ESTABLISHED", RemoteAddress: "127.0.0.1", RemotePort: lport})
	find(tcp, model.OpenPort{Protocol: "TCP", Address: "127.0.0.1", Port: lport, State: "ESTABLISHED", RemoteAddress: "127.0.0.1", RemotePort: cport})
	find(udps, model.OpenPort{Protocol: "UDP", Address: "127.0.0.1", Port: uport, State: "OPEN"})
}

// The kernel names the last process that used a listener: for a server that
// forks workers under another user, one of them. The one that opened it is
// the process above that runs as the socket's user.
func TestSocketOpener(t *testing.T) {
	old := readForked
	t.Cleanup(func() { readForked = old })
	procs := map[int]forked{
		100: {parent: 1, uid: 0, name: "nginx", execed: true}, // the master, run by root
		101: {parent: 100, uid: 70, name: "nginx"},            // its worker
		102: {parent: 101, uid: 70, name: "nginx"},            // one a worker forked
		200: {parent: 1, uid: 0, name: "launcher", execed: true},
		201: {parent: 200, uid: 70, name: "server", execed: true}, // a program of its own
		300: {parent: 1, uid: 501, name: "gunicorn", execed: true},
		301: {parent: 300, uid: 501, name: "gunicorn"}, // its master's user
		401: {parent: 1, uid: 70, name: "orphan"},      // init's now
		500: {parent: 1, uid: 0, name: "sh", execed: true},
		501: {parent: 500, uid: 70, name: "other"}, // forked before 500 became sh
		601: {parent: 600, uid: 70, name: "gone"},  // its parent can't be read
	}
	readForked = func(pid int) (forked, bool) { f, ok := procs[pid]; return f, ok }
	for _, c := range []struct{ pid, uid, want int }{
		{101, 0, 100}, {102, 0, 100}, {100, 0, 0}, {201, 0, 0}, {301, 501, 0}, {401, 0, 0}, {501, 0, 0}, {601, 0, 0}, {999, 0, 0},
	} {
		if got := socketOpener(c.pid, c.uid); got != c.want {
			t.Errorf("socketOpener(%d, uid %d) = %d, want %d", c.pid, c.uid, got, c.want)
		}
	}
}

// The kernel's record of witr's own process: started as a program, by the
// parent it has.
func TestReadForkedLive(t *testing.T) {
	f, ok := readForked(os.Getpid())
	if !ok || f.parent != os.Getppid() || f.uid != os.Geteuid() || f.name == "" || !f.execed {
		t.Errorf("readForked(self) = %+v, %v", f, ok)
	}
}
