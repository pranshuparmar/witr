package proc

import (
	"encoding/binary"
	"errors"
	"os/exec"
	"strconv"
	"strings"
	"syscall"

	"github.com/pranshuparmar/witr/pkg/model"
)

// More of struct socket_fdinfo (sys/proc_info.h).
const (
	offSocketID       = 160 // psi.soi_so
	offSocketProtocol = 180 // psi.soi_protocol
	offTCPState       = 344 // psi.soi_proto.pri_tcp.tcpsi_state
)

// HeldSocket is a TCP or UDP socket that a process has open. ID, when it is
// known, tells it from every other, and is the same in each process that
// holds it.
type HeldSocket struct {
	model.OpenPort
	ID string
}

// HeldSockets lists the TCP and UDP sockets that pids have open, those of every
// process when there are none, once for each descriptor. Without root that is
// this user's processes. The kernel is asked what lsof asks it, which takes
// many times as long; lsof itself is only for a release of macOS whose kernel
// answers in another form, and the error is ErrLsofSilent when it doesn't answer.
func HeldSockets(pids ...int) ([]HeldSocket, error) {
	of := pids
	if len(of) == 0 {
		of, _ = allPIDs()
	}
	if socks, ok := kernelSockets(of); ok && len(of) > 0 {
		return socks, nil
	}
	args := []string{"-n", "-P", "-i", "-F", "pftdPnT"}
	if len(pids) > 0 {
		list := make([]string, len(pids))
		for i, pid := range pids {
			list[i] = strconv.Itoa(pid)
		}
		args = append(args, "-a", "-p", strings.Join(list, ","))
	}
	// lsof exits 1 when it has nothing to list, or nothing for one of pids;
	// its output is still valid.
	out, err := Lsof(args...)
	var exitErr *exec.ExitError
	if err != nil && !errors.As(err, &exitErr) {
		return nil, err
	}
	return parseLsofSockets(string(out)), nil
}

// kernelSockets is HeldSockets from the kernel. ok is false when its records
// aren't as witr knows them. A variable for tests.
var kernelSockets = func(pids []int) (socks []HeldSocket, ok bool) {
	buf := make([]byte, sizeofSocketFDInfo)
	for _, pid := range pids {
		fds, err := listFDs(pid)
		if err != nil {
			if unreadable(err) {
				continue
			}
			return nil, false
		}
		for _, fd := range fds {
			if fd.fdType != fdTypeSocket {
				continue
			}
			err := pidFDInfo(pid, fd.fd, procPIDFDSocketInfo, buf)
			if errors.Is(err, syscall.EIO) || errors.Is(err, syscall.ENOMEM) {
				return nil, false // a shorter record, or a longer one
			}
			if err != nil {
				continue // closed since
			}
			if s, isIP := heldSocket(pid, buf); isIP {
				socks = append(socks, s)
			}
		}
	}
	return socks, true
}

// heldSocket reads a struct socket_fdinfo. isIP is false for a socket that is
// neither TCP nor UDP, or has no port yet.
func heldSocket(pid int, info []byte) (s HeldSocket, isIP bool) {
	family := int32(le.Uint32(info[offSocketFamily:]))
	if family != syscall.AF_INET && family != syscall.AF_INET6 {
		return s, false
	}
	switch le.Uint32(info[offSocketProtocol:]) {
	case syscall.IPPROTO_TCP:
		s.Protocol, s.State = "TCP", tcpStateName(int(int32(le.Uint32(info[offTCPState:]))))
	case syscall.IPPROTO_UDP:
		s.Protocol, s.State = "UDP", "OPEN"
	default:
		return s, false
	}
	in := info[offSocketInet:]
	vflag := in[offInetVFlag]
	if family == syscall.AF_INET {
		vflag |= inetVFlagIPv4 // a connection that was reset has lost its flags
	}
	// The ports are stored in network byte order in an int.
	s.PID, s.Port = pid, int(binary.BigEndian.Uint16(in[offInetLPort:]))
	s.ID = strconv.FormatUint(le.Uint64(info[offSocketID:]), 16)
	s.OpenPort = withAddresses(s.OpenPort, in[offInetLAddr:offInetLAddr+16], in[offInetFAddr:offInetFAddr+16], vflag,
		int(binary.BigEndian.Uint16(in[offInetFPort:])))
	return s, s.Port > 0
}

// parseLsofSockets reads `lsof -F pftdPnT` output: a process (p), and for each
// of its descriptors (f) the address family (t), the socket's kernel address
// (d), its protocol (P), its addresses (n) and, for TCP, its state (TST=).
func parseLsofSockets(out string) []HeldSocket {
	var socks []HeldSocket
	var s HeldSocket
	pid, ipv6 := 0, false
	add := func() {
		if s.Port > 0 && (s.Protocol == "TCP" || s.Protocol == "UDP") {
			socks = append(socks, s)
		}
		s, ipv6 = HeldSocket{}, false
		s.PID = pid
	}
	for line := range strings.Lines(out) {
		line = strings.TrimSpace(line)
		if len(line) < 2 {
			continue
		}
		value := line[1:]
		switch line[0] {
		case 'p':
			pid, _ = strconv.Atoi(value)
			add()
		case 'f':
			add()
		case 't':
			ipv6 = value == "IPv6"
		case 'd':
			s.ID = value
		case 'P':
			s.Protocol = value
			if value == "UDP" {
				s.State = "OPEN"
			}
		case 'n':
			// Address:port, or local->remote for a connected socket.
			local, remote, _ := strings.Cut(value, "->")
			s.Address, s.Port = parseNetstatAddr(local)
			// lsof prints every wildcard bind as "*"; the family says
			// whether it's IPv6 (or dual-stack, which is an IPv6 socket too).
			if strings.HasPrefix(local, "*") && ipv6 {
				s.Address = "::"
			}
			s.Address = lsofAddr(s.Address)
			s.RemoteAddress, s.RemotePort = parseNetstatAddr(remote)
			s.RemoteAddress = lsofAddr(s.RemoteAddress)
		case 'T':
			if state, ok := strings.CutPrefix(value, "ST="); ok {
				s.State = state
			}
		}
	}
	add()
	return socks
}
