//go:build darwin

package target

import (
	"errors"
	"fmt"
	"os"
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
		for _, pid := range localPIDs(string(out), port) {
			pidSet[pid] = true
		}
	}

	if len(pidSet) == 0 {
		// Fallback: processes with a TCP connection from this port. A
		// connection to the port on another machine doesn't count.
		if out, err := sysbin.Command("lsof", "-i", fmt.Sprintf("TCP:%d", port), "-n", "-P", "-F", "pn").Output(); err == nil {
			for _, pid := range localPIDs(string(out), port) {
				pidSet[pid] = true
			}
		}
		if len(pidSet) == 0 {
			// Other users' sockets, which lsof doesn't show without root.
			return resolvePortSocketTable(port)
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

// localPIDs returns the processes in `lsof -F pn` output with a socket whose
// local end is port: "*:5353" or "[::1]:5353", alone or before "->".
func localPIDs(out string, port int) []int {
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

func resolvePortSocketTable(port int) ([]int, error) {
	pids, err := socketPortPIDs(procpkg.SocketTable(), port)
	return pids, hiddenPortError(err, port, os.Geteuid() != 0 && socketTableHidden())
}

// socketTableHidden is procpkg.SocketTableHidden; a variable for tests.
var socketTableHidden = procpkg.SocketTableHidden

// hiddenPortError turns "no process listening" into ErrSocketsHidden when
// the kernel hides other users' sockets: lsof found none of this user's
// processes on the port, and the socket table, which would name the others,
// came back empty. Root needs no table, as lsof sees every socket.
func hiddenPortError(err error, port int, hidden bool) error {
	if err == nil || !hidden || errors.Is(err, ErrSocketOwnerUnknown) {
		return err
	}
	return fmt.Errorf("no process of yours is listening on port %d, and %w", port, ErrSocketsHidden)
}

// socketPortPIDs picks the processes behind port from the socket table:
// listening TCP and bound UDP sockets first, connected TCP sockets only when
// nothing listens. A listener without an owner means the owner isn't visible.
func socketPortPIDs(socks []model.OpenPort, port int) ([]int, error) {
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
