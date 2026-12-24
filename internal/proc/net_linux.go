//go:build linux

package proc

import (
	"bufio"
	"encoding/hex"
	"fmt"
	"io"
	"net"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/pranshuparmar/witr/internal/batch"
	"github.com/pranshuparmar/witr/pkg/model"
)

// Cached socket table to avoid re-parsing /proc/net/* on every ReadProcess call
// during ancestry walks (typically 5-10 calls within milliseconds).
var (
	socketCache     map[string]model.Socket
	socketCacheTime time.Time
	socketCacheMu   sync.Mutex
	socketCacheTTL  = 2 * time.Second
)

func readSocketsCached() (map[string]model.Socket, error) {
	socketCacheMu.Lock()
	defer socketCacheMu.Unlock()

	if socketCache != nil && batch.Fresh(time.Since(socketCacheTime), socketCacheTTL) {
		return socketCache, nil
	}

	sockets, _ := readSockets("/proc/net")
	socketCache = sockets
	socketCacheTime = time.Now()
	return sockets, nil
}

var stateMap = map[string]string{
	"01": "ESTABLISHED",
	"02": "SYN_SENT",
	"03": "SYN_RECV",
	"04": "FIN_WAIT1",
	"05": "FIN_WAIT2",
	"06": "TIME_WAIT",
	"07": "CLOSE",
	"08": "CLOSE_WAIT",
	"09": "LAST_ACK",
	"0A": "LISTEN",
	"0B": "CLOSING",
}

// socketState names a /proc/net state. An unconnected UDP socket reports
// TCP_CLOSE, but it is open for datagrams, which every platform calls OPEN.
func socketState(proto, stateHex string) string {
	state, ok := stateMap[stateHex]
	if !ok {
		return "UNKNOWN"
	}
	if state == "CLOSE" && strings.HasPrefix(proto, "UDP") {
		return "OPEN"
	}
	return state
}

// readSockets reads a network's TCP and UDP sockets by inode, with the uid
// owning each socket, from dir: /proc/net, or /proc/<pid>/net for the network
// pid is in.
func readSockets(dir string) (map[string]model.Socket, map[string]uint32) {
	sockets := make(map[string]model.Socket)
	uids := make(map[string]uint32)
	for _, t := range []struct {
		file, proto string
		ipv6        bool
	}{
		{"tcp", "TCP", false},
		{"tcp6", "TCP6", true},
		{"udp", "UDP", false},
		{"udp6", "UDP6", true},
	} {
		f, err := os.Open(dir + "/" + t.file)
		if err != nil {
			continue
		}
		parseProcNet(f, t.proto, t.ipv6, sockets, uids)
		_ = f.Close()
	}
	return sockets, uids
}

// parseProcNet reads one /proc/net table (sl, local, remote, state, queues,
// timer, retransmits, uid, timeout, inode, ...) into sockets and uids.
func parseProcNet(r io.Reader, proto string, ipv6 bool, sockets map[string]model.Socket, uids map[string]uint32) {
	scanner := bufio.NewScanner(r)
	scanner.Scan() // skip header
	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) < 10 {
			continue
		}
		inode := fields[9]
		addr, port := parseAddr(fields[1], ipv6)
		s := model.Socket{
			Inode:    inode,
			Port:     port,
			Address:  addr,
			State:    socketState(proto, fields[3]),
			Protocol: proto,
		}
		if raddr, rport := parseAddr(fields[2], ipv6); rport > 0 {
			s.RemoteAddress, s.RemotePort = raddr, rport
		}
		sockets[inode] = s
		if uid, err := ParseUID(fields[7]); err == nil {
			uids[inode] = uid
		}
	}
}

func parseAddr(raw string, ipv6 bool) (string, int) {
	parts := strings.Split(raw, ":")
	if len(parts) < 2 {
		return "", 0
	}
	portHex := parts[1]
	port, _ := strconv.ParseInt(portHex, 16, 32)

	ipHex := parts[0]
	b, err := hex.DecodeString(ipHex)
	if err != nil {
		return "", int(port)
	}

	if ipv6 {
		if len(b) != 16 {
			return "::", int(port)
		}
		// /proc/net/tcp6 stores IPv6 as 4 little-endian 32-bit groups
		// Reverse bytes within each 4-byte group
		ip := make(net.IP, 16)
		for i := 0; i < 4; i++ {
			ip[i*4+0] = b[i*4+3]
			ip[i*4+1] = b[i*4+2]
			ip[i*4+2] = b[i*4+1]
			ip[i*4+3] = b[i*4+0]
		}
		return ip.String(), int(port)
	}

	if len(b) < 4 {
		return "", int(port)
	}
	ip := strconv.Itoa(int(b[3])) + "." +
		strconv.Itoa(int(b[2])) + "." +
		strconv.Itoa(int(b[1])) + "." +
		strconv.Itoa(int(b[0]))

	return ip, int(port)
}

func ListOpenPorts() ([]model.OpenPort, error) {
	if _, err := os.ReadDir("/proc"); err != nil {
		return nil, err
	}
	sockets, uids := readSockets("/proc/net")
	return openPorts(processIDs(), sockets, uids), nil
}

// openPorts is sockets with the processes of pids that hold each.
func openPorts(pids []int, sockets map[string]model.Socket, uids map[string]uint32) []model.OpenPort {
	var openPorts []model.OpenPort
	owned := make(map[string]bool)

	for _, pid := range pids {
		// Scan fds
		fdPath := fmt.Sprintf("/proc/%d/fd", pid)
		fds, err := os.ReadDir(fdPath)
		if err != nil {
			continue
		}

		for _, fd := range fds {
			link, err := os.Readlink(fmt.Sprintf("%s/%s", fdPath, fd.Name()))
			if err != nil {
				continue
			}
			if strings.HasPrefix(link, "socket:[") {
				inode := strings.TrimSuffix(strings.TrimPrefix(link, "socket:["), "]")
				if s, ok := sockets[inode]; ok {
					owned[inode] = true
					openPorts = append(openPorts, model.OpenPort{
						PID:        pid,
						Port:       s.Port,
						Address:    s.Address,
						Protocol:   s.Protocol,
						State:      s.State,
						OwnNetwork: s.OwnNetwork,
					})
				}
			}
		}
	}

	// Another user's process hides its fds from an unprivileged reader, but its
	// sockets are still in /proc/net, with the user owning them: list them with
	// no owner process (PID 0) rather than dropping them. Inode 0 means no
	// process owns the socket at all (e.g. TIME_WAIT).
	for inode, s := range sockets {
		if inode == "0" || owned[inode] {
			continue
		}
		op := model.OpenPort{
			Port:       s.Port,
			Address:    s.Address,
			Protocol:   s.Protocol,
			State:      s.State,
			OwnNetwork: s.OwnNetwork,
		}
		if uid, ok := uids[inode]; ok {
			op.User = UserName(uid)
		}
		openPorts = append(openPorts, op)
	}
	return openPorts
}
