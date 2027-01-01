//go:build darwin

package proc

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/pranshuparmar/witr/internal/batch"
	"github.com/pranshuparmar/witr/internal/sysbin"
	"github.com/pranshuparmar/witr/pkg/model"
	"golang.org/x/sys/unix"
)

// ListOpenPorts returns every TCP and UDP socket with its owner. When lsof gives
// no answer, the error is ErrLsofSilent, beside what the kernel's socket tables
// have: of the processes that share a socket, those name only one or two.
func ListOpenPorts() ([]model.OpenPort, error) {
	// lsof exits 1 when it has nothing to list (e.g. a user with no sockets);
	// its output is still valid.
	out, err := Lsof("-i", "-P", "-n")
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		err = nil
	}
	silent := errors.Is(err, ErrLsofSilent)
	if err != nil && !silent {
		return nil, err
	}
	ports := parseLsofPorts(string(out))

	// Without root, lsof only sees this user's processes; the kernel's socket
	// tables have every socket, and usually its owner too.
	if silent || os.Geteuid() != 0 {
		ports = append(ports, missingPorts(SocketTable(), ports)...)
	}
	return ports, err
}

// SocketTable lists every TCP and UDP socket on the system, with its owner
// when the kernel names it (PID 0 otherwise). Unlike lsof, it sees other
// users' sockets without root.
func SocketTable() []model.OpenPort {
	var byProto [2][]model.OpenPort
	var wg sync.WaitGroup
	for i, proto := range []string{"tcp", "udp"} {
		wg.Add(1)
		go func() {
			defer wg.Done()
			byProto[i] = protocolSockets(proto)
		}()
	}
	wg.Wait()
	return append(byProto[0], byProto[1]...)
}

// protocolSockets lists one protocol's sockets from the kernel's table, as
// netstat does internally: macOS 27 gives netstat an empty table when witr
// starts it, but witr itself the full one. netstat, asked for the one
// protocol, is the fallback for a table that doesn't parse (a release may
// lay it out differently) or that the kernel restricted to witr's own
// sockets.
func protocolSockets(proto string) []model.OpenPort {
	if socks, ok := readPcblist(proto); ok && !onlyOwnSockets(socks) {
		return socks
	}
	return netstatProtocol(proto)
}

// onlyOwnSockets reports whether socks has nothing but witr's own sockets,
// none included: all a process the kernel restricts gets.
func onlyOwnSockets(socks []model.OpenPort) bool {
	self := os.Getpid()
	for _, s := range socks {
		if s.PID != self {
			return false
		}
	}
	return true
}

// SocketTableHidden reports whether the kernel hides the TCP and UDP socket
// tables from witr: it counts sockets, yet neither the tables nor netstat
// list any. macOS 27 does this to a copy re-signed ad-hoc or with a
// self-signed certificate, and to witr started under a program that is only
// ad-hoc signed (a Homebrew tool, a Go program); without root, witr then sees
// only the sockets lsof shows for this user's own processes.
func SocketTableHidden() bool {
	return socketTableHidden.Get(time.Minute, func() bool {
		return socketTableHiddenFrom(socketCount(), len(SocketTable()))
	})
}

var socketTableHidden batch.Cached[bool]

// RunsUnderRosetta reports whether witr is an Intel build that Rosetta
// translates on an Apple silicon Mac. macOS hides the socket tables from it
// too, though it's signed like the Apple silicon build.
func RunsUnderRosetta() bool { return runsUnderRosetta() }

var runsUnderRosetta = sync.OnceValue(func() bool {
	v, err := unix.SysctlUint32("sysctl.proc_translated")
	return err == nil && v == 1
})

// socketTableHiddenFrom: the kernel counts sockets, yet none were listed.
func socketTableHiddenFrom(counted uint32, listed int) bool {
	return counted > 0 && listed == 0
}

// socketCount is the number of TCP and UDP sockets the kernel counts. The
// counts stay readable when the tables themselves are hidden.
func socketCount() uint32 {
	var n uint32
	for _, name := range []string{"net.inet.tcp.pcbcount", "net.inet.udp.pcbcount"} {
		if c, err := unix.SysctlUint32(name); err == nil {
			n += c
		}
	}
	return n
}

// netstatProtocol lists one protocol's sockets. -l prints IPv6 addresses in
// full; -v adds the owner. netstat can exit non-zero after printing what it
// could read, so whatever it printed is used; a release that rejects -l is
// asked again without it.
func netstatProtocol(proto string) []model.OpenPort {
	for _, flags := range []string{"-anvl", "-anv"} {
		out, _ := sysbin.Command("netstat", flags, "-p", proto).Output()
		if ports := parseNetstatSockets(string(out)); len(ports) > 0 {
			return ports
		}
	}
	return nil
}

// parseLsofPorts parses `lsof -i -P -n` output.
func parseLsofPorts(out string) []model.OpenPort {
	var ports []model.OpenPort
	lines := strings.Split(out, "\n")

	startIdx := 0
	if len(lines) > 0 && strings.HasPrefix(lines[0], "COMMAND") {
		startIdx = 1
	}

	for _, line := range lines[startIdx:] {
		fields := strings.Fields(line)
		if len(fields) < 9 {
			continue
		}

		pidStr := fields[1]
		pid, err := strconv.Atoi(pidStr)
		if err != nil {
			continue
		}

		protocol := fields[7]
		if protocol != "TCP" && protocol != "UDP" {
			if strings.Contains(line, "TCP") {
				protocol = "TCP"
			} else if strings.Contains(line, "UDP") {
				protocol = "UDP"
			} else {
				protocol = "UNKNOWN"
			}
		}

		// Address:Port, or local->remote for a connected socket.
		nameField, remoteField, _ := strings.Cut(fields[8], "->")
		state := "UNKNOWN"
		if len(fields) > 9 {
			state = strings.Trim(fields[9], "()")
		} else if protocol == "UDP" {
			state = "OPEN"
		}

		addr, port := parseNetstatAddr(nameField)
		// lsof prints every wildcard bind as "*"; its TYPE column says
		// whether it's IPv6 (or dual-stack, which is an IPv6 socket too).
		if strings.HasPrefix(nameField, "*") && fields[4] == "IPv6" {
			addr = "::"
		}
		if port == 0 {
			lastColon := strings.LastIndex(nameField, ":")
			if lastColon != -1 {
				portStr := nameField[lastColon+1:]
				if p, err := strconv.Atoi(portStr); err == nil {
					port = p
					addr = nameField[:lastColon]
					if addr == "*" {
						addr = "0.0.0.0"
					}
				}
			}
		}

		if port > 0 {
			remoteAddr, remotePort := parseNetstatAddr(remoteField)
			ports = append(ports, model.OpenPort{
				PID:           pid,
				Port:          port,
				Address:       lsofAddr(addr),
				Protocol:      protocol,
				State:         state,
				RemoteAddress: lsofAddr(remoteAddr),
				RemotePort:    remotePort,
			})
		}
	}

	return ports
}

// missingPorts returns the socket table's sockets that no lsof port accounts
// for, once each, and once more for the process that opened one when the
// table names another, so a server's master has its listener as its worker
// does. Sockets no process holds any more are left out, as on Linux.
func missingPorts(sockets, owned []model.OpenPort) []model.OpenPort {
	key := func(p model.OpenPort) string {
		return fmt.Sprintf("%s|%s|%d|%s|%s|%d", p.Protocol, p.Address, p.Port, p.State, p.RemoteAddress, p.RemotePort)
	}
	seen := make(map[string]bool, len(owned))
	for _, p := range owned {
		seen[key(p)] = true
	}

	var ports []model.OpenPort
	for _, p := range sockets {
		if p.Closed || seen[key(p)] {
			continue
		}
		seen[key(p)] = true
		opener := p.Opener
		p.Opener = 0
		ports = append(ports, p)
		if opener > 0 {
			p.PID = opener
			ports = append(ports, p)
		}
	}
	return ports
}

// parseNetstatSockets parses `netstat -anvl` output: Proto Recv-Q Send-Q
// Local Foreign, then (state) for TCP only, then the -v columns.
func parseNetstatSockets(out string) []model.OpenPort {
	var withBytes, procPID bool
	var ports []model.OpenPort
	for line := range strings.Lines(out) {
		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue
		}
		if fields[0] == "Proto" {
			withBytes = strings.Contains(line, "rxbytes")
			procPID = strings.Contains(line, "process:pid")
			continue
		}
		if len(fields) < 5 {
			continue
		}
		var p model.OpenPort
		next := 5 // the first column after the addresses
		switch {
		case strings.HasPrefix(fields[0], "tcp"):
			if len(fields) < 6 {
				continue
			}
			p.Protocol, p.State = "TCP", fields[5]
			p.Closed = p.State == "TIME_WAIT"
			next++
		case strings.HasPrefix(fields[0], "udp"):
			p.Protocol, p.State = "UDP", "OPEN"
		default:
			continue
		}
		p.Address, p.Port = parseNetstatAddr(fields[3])
		// netstat prints every wildcard bind as "*"; tcp6/udp6 and the
		// dual-stack tcp46/udp46 sockets are IPv6 ones.
		if strings.HasPrefix(fields[3], "*") && strings.Contains(fields[0], "6") {
			p.Address = "::"
		}
		p.RemoteAddress, p.RemotePort = parseNetstatAddr(fields[4])
		if p.Port == 0 {
			continue
		}
		p.PID = netstatOwner(fields[next:], withBytes, procPID)
		ports = append(ports, p)
	}
	return ports
}

// netstatOwner reads the owner PID from the -v columns of a netstat row. The
// layout depends on the macOS release: the PID follows rhiwat and shiwat,
// which newer releases precede with rxbytes and txbytes, and current releases
// print it as process:pid, where the process name may contain spaces. That
// form is recognised wherever it appears, since no other -v column holds a
// colon, so a release that moves the column or renames its header still
// gives the owner.
func netstatOwner(cols []string, withBytes, procPID bool) int {
	if j := slices.IndexFunc(cols, isProcessPID); j >= 0 {
		pid, _ := strconv.Atoi(cols[j][strings.LastIndex(cols[j], ":")+1:])
		return pid
	}
	if procPID {
		return 0
	}
	i := 2 // rhiwat, shiwat
	if withBytes {
		i += 2
	}
	if i >= len(cols) {
		return 0
	}
	pid, err := strconv.Atoi(cols[i])
	if err != nil || pid < 0 {
		return 0
	}
	return pid
}

// isProcessPID reports whether a netstat column is a process:pid owner, such
// as "mDNSResponder:547".
func isProcessPID(s string) bool {
	i := strings.LastIndex(s, ":")
	if i < 0 || i == len(s)-1 {
		return false
	}
	_, err := strconv.Atoi(s[i+1:])
	return err == nil
}

// parseNetstatAddr parses addresses like "*.8080", "127.0.0.1.8080", "[::1].8080"
func parseNetstatAddr(addr string) (string, int) {
	// Handle IPv6 format [::]:port or [::1]:port
	if strings.HasPrefix(addr, "[") {
		// IPv6 format
		bracketEnd := strings.LastIndex(addr, "]")
		if bracketEnd == -1 {
			return "", 0
		}
		ip := addr[1:bracketEnd]
		rest := addr[bracketEnd+1:]
		// rest should be ":port" or ".port"
		if len(rest) > 1 && (rest[0] == ':' || rest[0] == '.') {
			port, err := strconv.Atoi(rest[1:])
			if err == nil {
				if ip == "::" || ip == "" {
					return "::", port
				}
				return ip, port
			}
		}
		return "", 0
	}

	// Handle formats like "*:8080" or "*.8080"
	if strings.HasPrefix(addr, "*") {
		if len(addr) > 1 && (addr[1] == ':' || addr[1] == '.') {
			port, err := strconv.Atoi(addr[2:])
			if err == nil {
				return "0.0.0.0", port
			}
		}
		return "", 0
	}

	// Handle IPv4 format: "127.0.0.1:8080" or "127.0.0.1.8080"
	// Try colon-separated first (standard format)
	if idx := strings.LastIndex(addr, ":"); idx != -1 {
		ip := addr[:idx]
		portStr := addr[idx+1:]
		port, err := strconv.Atoi(portStr)
		if err == nil {
			return ip, port
		}
	}

	// macOS netstat uses dot-separated: "127.0.0.1.8080"
	// Find the last dot and check if what follows is a port
	if idx := strings.LastIndex(addr, "."); idx != -1 {
		portStr := addr[idx+1:]
		port, err := strconv.Atoi(portStr)
		if err == nil {
			ip := addr[:idx]
			return ip, port
		}
	}

	return "", 0
}
