//go:build darwin

package target

import (
	"fmt"
	"sort"
	"strconv"
	"strings"

	procpkg "github.com/pranshuparmar/witr/internal/proc"
	"github.com/pranshuparmar/witr/internal/sysbin"
	"github.com/pranshuparmar/witr/pkg/model"
)

func ResolvePort(port int) ([]int, error) {
	pidSet := make(map[int]bool)

	// Query TCP listeners: lsof -i TCP:<port> -s TCP:LISTEN -n -P -t
	if out, err := sysbin.Command("lsof", "-i", fmt.Sprintf("TCP:%d", port), "-s", "TCP:LISTEN", "-n", "-P", "-t").Output(); err == nil {
		for _, pidStr := range strings.Split(strings.TrimSpace(string(out)), "\n") {
			if pid, err := strconv.Atoi(strings.TrimSpace(pidStr)); err == nil && pid > 0 {
				pidSet[pid] = true
			}
		}
	}

	// UDP sockets bound to the port. lsof -i UDP:<port> also matches a socket
	// connected *to* the port, such as a browser's QUIC connection to 443, so
	// only sockets whose local end is the port count.
	if out, err := sysbin.Command("lsof", "-i", fmt.Sprintf("UDP:%d", port), "-n", "-P", "-F", "pn").Output(); err == nil {
		for _, pid := range udpLocalPIDs(string(out), port) {
			pidSet[pid] = true
		}
	}

	if len(pidSet) == 0 {
		// Fallback: include processes with connected (non-listening) sockets
		// on this port — `lsof -i :port` matches either side of the connection.
		if out, err := sysbin.Command("lsof", "-i", fmt.Sprintf(":%d", port), "-n", "-P", "-t").Output(); err == nil {
			for _, pidStr := range strings.Split(strings.TrimSpace(string(out)), "\n") {
				if pid, err := strconv.Atoi(strings.TrimSpace(pidStr)); err == nil && pid > 0 {
					pidSet[pid] = true
				}
			}
		}
		if len(pidSet) == 0 {
			// Try alternative: netstat fallback
			return resolvePortNetstat(port)
		}
	}

	dropLaunchd(pidSet)
	// collect all owning pids so callers can handle multi-owner sockets
	result := make([]int, 0, len(pidSet))
	for pid := range pidSet {
		result = append(result, pid)
	}
	sort.Ints(result)

	return result, nil
}

// udpLocalPIDs returns the processes in `lsof -F pn` output with a socket
// whose local end is port: "*:5353" or "[::1]:5353", alone or before "->".
func udpLocalPIDs(out string, port int) []int {
	var pids []int
	pid := 0
	for line := range strings.Lines(out) {
		line = strings.TrimSpace(line)
		if len(line) < 2 {
			continue
		}
		switch line[0] {
		case 'p':
			pid, _ = strconv.Atoi(line[1:])
		case 'n':
			local, _, _ := strings.Cut(line[1:], "->")
			i := strings.LastIndex(local, ":")
			if i < 0 || pid <= 0 || local[i+1:] != strconv.Itoa(port) {
				continue
			}
			if len(pids) == 0 || pids[len(pids)-1] != pid {
				pids = append(pids, pid)
			}
		}
	}
	return pids
}

// dropLaunchd leaves launchd (PID 1) out of a port's holders when a job holds
// the socket too: launchd opens a socket-activated job's socket and keeps it
// while the job runs, so the job is the answer. Alone, launchd stays: the job
// isn't running, and launchd is what answers on the port.
func dropLaunchd(pids map[int]bool) {
	if pids[1] && len(pids) > 1 {
		delete(pids, 1)
	}
}

func resolvePortNetstat(port int) ([]int, error) {
	return netstatPortPIDs(procpkg.NetstatSockets(), port)
}

// netstatPortPIDs picks the processes behind port from netstat's sockets:
// listening TCP and bound UDP sockets first, connected TCP sockets only when
// nothing listens. A listener without an owner means the owner isn't visible.
func netstatPortPIDs(socks []model.OpenPort, port int) ([]int, error) {
	pidSet := make(map[int]bool)
	fallbackSet := make(map[int]bool)
	sawListenNoOwner := false

	for _, s := range socks {
		if s.Port != port {
			continue
		}
		listening := s.Protocol == "UDP" || s.State == "LISTEN"
		switch {
		case s.PID <= 0:
			if s.State == "LISTEN" {
				sawListenNoOwner = true
			}
		case listening:
			pidSet[s.PID] = true
		default:
			fallbackSet[s.PID] = true
		}
	}

	if len(pidSet) == 0 && len(fallbackSet) > 0 {
		pidSet = fallbackSet
	}
	dropLaunchd(pidSet)

	result := make([]int, 0, len(pidSet))
	for pid := range pidSet {
		result = append(result, pid)
	}
	sort.Ints(result)
	if len(result) > 0 {
		return result, nil
	}
	if sawListenNoOwner {
		return nil, ErrSocketOwnerUnknown
	}

	return nil, fmt.Errorf("no process listening on port %d", port)
}
