//go:build darwin

package proc

import (
	"encoding/binary"
	"net"
	"net/netip"
	"strconv"

	"github.com/pranshuparmar/witr/pkg/model"
	"golang.org/x/sys/unix"
)

// The kernel's socket tables, read the way netstat reads them (inet.c in
// Apple's network_cmds): net.inet.{tcp,udp}.pcblist_n is an xinpgen header,
// then for each socket a group of records, each starting with its length and
// kind and padded to 8 bytes, and a closing xinpgen. witr reads them itself
// because macOS 27 gives netstat an empty table when witr starts it, while
// witr, signed as the Go linker signs it, gets the full one. A process the
// kernel restricts (re-signed ad-hoc, self-signed, or started under
// ad-hoc-signed code) gets only its own sockets.

// Record kinds (XSO_* in sys/socketvar.h).
const (
	xsoSocket = 0x001
	xsoRcvbuf = 0x002
	xsoSndbuf = 0x004
	xsoStats  = 0x008
	xsoInpcb  = 0x010
	xsoTcpcb  = 0x020

	// The records that make up one socket of each table.
	pcbRecordsUDP = xsoSocket | xsoRcvbuf | xsoSndbuf | xsoStats | xsoInpcb
	pcbRecordsTCP = pcbRecordsUDP | xsoTcpcb
)

// Byte offsets in the records the parser reads. The kernel declares them
// packed to 4 bytes (#pragma pack(4)), the same on arm64 and x86_64.
const (
	xinpgenLen = 24 // struct xinpgen: len, count, gen (8), sogen (8)
	xinpgenGen = 8

	inpFport   = 16 // struct xinpcb_n: u_short, network order
	inpLport   = 18
	inpGencnt  = 28 // inp_gen_t
	inpVflag   = 44
	inpFaddr   = 48 // 16 bytes: an in6_addr, or an IPv4 address in its last 4
	inpLaddr   = 64
	inpMinSize = inpLaddr + 16

	soState    = 26 // struct xsocket_n: so_state (short)
	soProtocol = 36
	soUID      = 64
	soLastPID  = 68 // the PID netstat's process:pid column shows
	soMinSize  = soLastPID + 4

	tcpState   = 36 // struct xtcpcb_n: t_state
	tcpMinSize = tcpState + 4

	inpIPv4 = 0x1 // inp_vflag
	inpIPv6 = 0x2
)

const ssNoFDRef = 0x1 // SS_NOFDREF (sys/socketvar.h): no descriptor refers to the socket

// tcpStates are netstat's names for TCP states (tcpstates[] in tcp_fsm.h).
var tcpStates = []string{
	"CLOSED", "LISTEN", "SYN_SENT", "SYN_RCVD", "ESTABLISHED", "CLOSE_WAIT",
	"FIN_WAIT_1", "CLOSING", "LAST_ACK", "FIN_WAIT_2", "TIME_WAIT",
}

// pcbEntry is one socket from a table, with the uid that owns it.
type pcbEntry struct {
	model.OpenPort
	UID int
}

// readPcblist is pcblistSockets; a variable for tests.
var readPcblist = pcblistSockets

// pcblistSockets reads one protocol's sockets ("tcp" or "udp") from the
// kernel. ok is false when the table can't be read or doesn't parse; a table
// the kernel restricts to witr's own sockets parses fine, with those alone.
// A socket whose owner the kernel doesn't name (PID 0) carries its user
// instead.
func pcblistSockets(proto string) (socks []model.OpenPort, ok bool) {
	buf, err := unix.SysctlRaw("net.inet." + proto + ".pcblist_n")
	if err != nil {
		return nil, false
	}
	entries, ok := parsePcblist(buf, proto == "tcp")
	for _, e := range entries {
		switch {
		case e.PID == 0:
			e.User = readUserByUID(e.UID)
		case e.Listening():
			e.Opener = socketOpener(e.PID, e.UID)
		}
		socks = append(socks, e.OpenPort)
	}
	return socks, ok
}

// socketOpener finds the process that opened a listening socket for pid, the
// last process that used it, or 0 when pid may have opened it itself. The
// socket keeps the user it was opened as (uid). A process of another user
// that was forked and never started a program of its own got the socket from
// a process it descends from: the nearest of those that runs as that user, as
// nginx's master, run by root, is above its workers. Where the workers run as
// their master's user, nothing tells who opened it.
func socketOpener(pid, uid int) int {
	at, ok := readForked(pid)
	for ok && at.uid != uid && !at.execed && at.parent > 1 {
		pid = at.parent
		name := at.name
		if at, ok = readForked(pid); ok && at.name != name {
			return 0 // it has started another program since
		}
		if ok && at.uid == uid {
			return pid
		}
	}
	return 0
}

// forked is what the kernel says about how a process came to be: its parent,
// its user, its program's name, and whether it has started a program since it
// was forked (P_EXEC).
type forked struct {
	parent, uid int
	name        string
	execed      bool
}

const pExec = 0x4000 // P_EXEC (sys/proc.h)

// readForked reads pid's forked from kern.proc.pid, which any user may. A
// variable for tests.
var readForked = func(pid int) (forked, bool) {
	k, err := unix.SysctlKinfoProc("kern.proc.pid", pid)
	if err != nil || int(k.Proc.P_pid) != pid {
		return forked{}, false
	}
	return forked{
		parent: int(k.Eproc.Ppid),
		uid:    int(k.Eproc.Ucred.Uid),
		name:   unix.ByteSliceToString(k.Proc.P_comm[:]),
		execed: k.Proc.P_flag&pExec != 0,
	}, true
}

// parsePcblist parses a pcblist_n table, grouping each socket's records as
// netstat does. Anything that doesn't fit (a short or overlong record, a
// record repeated within one socket, a socket left incomplete, no closing
// header) makes the whole table unusable rather than guessed at.
func parsePcblist(buf []byte, tcp bool) ([]pcbEntry, bool) {
	le := binary.LittleEndian
	if len(buf) < xinpgenLen {
		return nil, false
	}
	hdr := int(le.Uint32(buf))
	if hdr < xinpgenLen || hdr > len(buf) {
		return nil, false
	}
	gen := le.Uint64(buf[xinpgenGen:])
	want := uint32(pcbRecordsUDP)
	proto := 17 // IPPROTO_UDP
	if tcp {
		want, proto = pcbRecordsTCP, 6 // IPPROTO_TCP
	}

	var socks []pcbEntry
	var have uint32
	var inp, so, tp []byte
	off := roundUp8(hdr)
	for {
		if off+8 > len(buf) {
			return nil, false // no closing xinpgen
		}
		n := int(le.Uint32(buf[off:]))
		kind := le.Uint32(buf[off+4:])
		if n <= xinpgenLen {
			break // the closing xinpgen
		}
		if off+n > len(buf) {
			return nil, false
		}
		rec := buf[off : off+n]
		off += roundUp8(n)
		if kind&want == 0 || kind&(kind-1) != 0 {
			continue // a kind this table doesn't use: skipped, as netstat does
		}
		if have&kind != 0 {
			return nil, false
		}
		have |= kind
		switch kind {
		case xsoSocket:
			so = rec
		case xsoInpcb:
			inp = rec
		case xsoTcpcb:
			tp = rec
		}
		if have != want {
			continue
		}
		s, keep, valid := pcbSocket(inp, so, tp, tcp, proto, gen)
		if !valid {
			return nil, false
		}
		if keep {
			socks = append(socks, s)
		}
		have, inp, so, tp = 0, nil, nil, nil
	}
	if have != 0 {
		return nil, false
	}
	return socks, true
}

// pcbSocket builds one socket from its records. keep is false for a socket
// netstat leaves out too: another protocol's, one freed while the table was
// copied out, or one with no local port yet.
func pcbSocket(inp, so, tp []byte, tcp bool, proto int, gen uint64) (s pcbEntry, keep, valid bool) {
	le := binary.LittleEndian
	if len(inp) < inpMinSize || len(so) < soMinSize || (tcp && len(tp) < tcpMinSize) {
		return s, false, false
	}
	if int(int32(le.Uint32(so[soProtocol:]))) != proto || le.Uint64(inp[inpGencnt:]) > gen {
		return s, false, true
	}
	s.Port = int(binary.BigEndian.Uint16(inp[inpLport:]))
	if s.Port == 0 {
		return s, false, true
	}
	vflag := inp[inpVflag]
	s.Protocol, s.State = "UDP", "OPEN"
	if tcp {
		s.Protocol, s.State = "TCP", tcpStateName(int(int32(le.Uint32(tp[tcpState:]))))
	}
	s.OpenPort = withAddresses(s.OpenPort, inp[inpLaddr:inpLaddr+16], inp[inpFaddr:inpFaddr+16], vflag, int(binary.BigEndian.Uint16(inp[inpFport:])))
	s.PID = int(int32(le.Uint32(so[soLastPID:])))
	if s.PID < 0 {
		s.PID = 0
	}
	s.UID = int(le.Uint32(so[soUID:]))
	s.Closed = closedState(s.State) && (s.State == "TIME_WAIT" || le.Uint16(so[soState:])&ssNoFDRef != 0)
	return s, true, true
}

func tcpStateName(state int) string {
	if state >= 0 && state < len(tcpStates) {
		return tcpStates[state]
	}
	return strconv.Itoa(state)
}

// withAddresses is p with the addresses of its two ends, as the kernel holds
// them. A wildcard bind keeps its family, as netstat's tcp4/tcp6/tcp46 do:
// IPv6 and dual-stack sockets are "::".
func withAddresses(p model.OpenPort, local, remote []byte, vflag byte, remotePort int) model.OpenPort {
	p.Address = pcbAddr(local, vflag)
	if p.Address == "" {
		p.Address = "0.0.0.0"
		if vflag&inpIPv6 != 0 {
			p.Address = "::"
		}
	}
	if remotePort != 0 {
		p.RemoteAddress, p.RemotePort = pcbAddr(remote, vflag), remotePort
	}
	return p
}

// closedState reports whether a TCP state is one this side's close leads to.
// A process that only shut down its sending half still holds its socket in
// one of them, so the socket's descriptor has to be gone too, except in
// TIME_WAIT, which counts as no process's, as it is on Linux. A connection
// waiting to be accepted has no descriptor either, but isn't in one of them.
func closedState(state string) bool {
	switch state {
	case "FIN_WAIT_1", "FIN_WAIT_2", "CLOSING", "LAST_ACK", "TIME_WAIT":
		return true
	}
	return false
}

// pcbAddr formats an address as netstat -n prints it, or "" for none (a
// wildcard): an IPv4 socket's address is the last 4 bytes; an IPv6 one
// carries the interface of a link-local address in bytes 2-3, which netstat
// prints as a zone ("fe80::1%en0").
func pcbAddr(b []byte, vflag byte) string {
	if vflag&inpIPv4 != 0 {
		a := netip.AddrFrom4([4]byte(b[12:16]))
		if a.IsUnspecified() {
			return ""
		}
		return a.String()
	}
	a := embeddedZone([16]byte(b[:16]))
	if a.IsUnspecified() {
		return ""
	}
	return a.String()
}

// embeddedZone is the IPv6 address raw with the interface index the kernel
// keeps in bytes 2-3 of a link-local or interface- or link-local multicast
// address moved into a zone, as netstat prints it ("fe80::1%en0").
func embeddedZone(raw [16]byte) netip.Addr {
	zone := ""
	if raw[0] == 0xfe && raw[1]&0xc0 == 0x80 || raw[0] == 0xff && (raw[1]&0x0f == 0x01 || raw[1]&0x0f == 0x02) {
		if idx := int(binary.BigEndian.Uint16(raw[2:4])); idx != 0 {
			zone = strconv.Itoa(idx)
			if ifc, err := net.InterfaceByIndex(idx); err == nil {
				zone = ifc.Name
			}
			raw[2], raw[3] = 0, 0
		}
	}
	return netip.AddrFrom16(raw).WithZone(zone)
}

// lsofAddr is an address lsof printed as the socket table prints it. lsof
// prints a link-local IPv6 address as the kernel holds it, with the
// interface index inside ("fe80:1::1"), so without this one socket would be
// listed twice, once each way.
func lsofAddr(addr string) string {
	a, err := netip.ParseAddr(addr)
	if err != nil || !a.Is6() || a.Is4In6() || a.Zone() != "" {
		return addr
	}
	return embeddedZone(a.As16()).String()
}

func roundUp8(n int) int { return (n + 7) &^ 7 }
