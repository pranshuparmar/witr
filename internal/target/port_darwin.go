//go:build darwin

package target

import (
	"errors"
	"fmt"
	"os"
	"slices"
	"sort"
	"strconv"
	"strings"

	procpkg "github.com/pranshuparmar/witr/internal/proc"
	"github.com/pranshuparmar/witr/pkg/model"
)

// ResolvePort finds the processes behind port from lsof's sockets, grouped by
// socket (lsof's DEVICE field is the socket's kernel address, shared by the
// processes that inherited it), so a forking server is its master and not
// its workers (socketOwners).
func ResolvePort(port int) ([]int, error) {
	holders, silent := socketHolders(port)
	if len(holders) == 0 {
		// Other users' sockets, which lsof doesn't show without root, or all when
		// it didn't answer.
		return resolvePortSocketTable(port, silent)
	}
	return socketOwners(holders, parentPID), nil
}

// portHolders are the processes holding each of port's sockets, as lsof
// shows them.
func portHolders(port int) map[string][]int {
	holders, _ := socketHolders(port)
	return holders
}

// socketHolders is portHolders, with procpkg.ErrLsofSilent when lsof didn't
// answer: there may be others then.
func socketHolders(port int) (holders map[string][]int, silent error) {
	holders = make(map[string][]int)
	ask := func(args ...string) {
		args = append(args, "-n", "-P", "-F", "pdn")
		out, err := lsof(args...)
		switch {
		case err == nil:
			addLocalHolders(holders, args[1], string(out), port)
		case errors.Is(err, procpkg.ErrLsofSilent):
			silent = err
		}
	}

	ask("-i", fmt.Sprintf("TCP:%d", port), "-s", "TCP:LISTEN")
	// UDP sockets bound to the port. lsof -i UDP:<port> also matches a socket
	// connected *to* the port, such as a browser's QUIC connection to 443, so
	// only sockets whose local end is the port count.
	ask("-i", fmt.Sprintf("UDP:%d", port))

	if len(holders) == 0 {
		// Fallback: processes with a TCP connection from this port. A
		// connection to the port on another machine doesn't count.
		ask("-i", fmt.Sprintf("TCP:%d", port))
	}

	dropLaunchdHolder(holders)
	dropPassers(holders, passesSocket)
	return holders, silent
}

// lsof is procpkg.Lsof and socketTable procpkg.SocketTable; variables for tests.
var (
	lsof        = procpkg.Lsof
	socketTable = procpkg.SocketTable
)

// parentPID is procpkg.ParentPID; a variable for tests.
var parentPID = procpkg.ParentPID

// addLocalHolders adds the processes in `lsof -F pdn` output with a socket
// whose local end is port ("*:5353" or "[::1]:5353", alone or before "->")
// to holders, keyed by the socket's kernel address (lsof's DEVICE), or by
// its local address where lsof gives none. which, the lsof query, keeps a
// TCP socket and a UDP one apart.
func addLocalHolders(holders map[string][]int, which, out string, port int) {
	pid := 0
	device := ""
	for line := range strings.Lines(out) {
		line = strings.TrimSpace(line)
		if len(line) < 2 {
			continue
		}
		switch line[0] {
		case 'p':
			pid, _ = strconv.Atoi(line[1:])
		case 'f':
			device = ""
		case 'd':
			device = line[1:]
		case 'n':
			local, _, _ := strings.Cut(line[1:], "->")
			i := strings.LastIndex(local, ":")
			if i < 0 || pid <= 0 || local[i+1:] != strconv.Itoa(port) {
				continue
			}
			key := which + " " + device
			if device == "" {
				key = which + " " + local
			}
			if !slices.Contains(holders[key], pid) {
				holders[key] = append(holders[key], pid)
			}
		}
	}
}

// dropLaunchdHolder leaves launchd (PID 1) out of a port's holders when a job
// holds a socket on it too: launchd opens a socket-activated job's socket and
// keeps it while the job runs, so the job is the answer. Alone, launchd
// stays: the job isn't running, and launchd is what answers on the port.
func dropLaunchdHolder(holders map[string][]int) {
	others := false
	for _, group := range holders {
		others = others || slices.ContainsFunc(group, func(pid int) bool { return pid != 1 })
	}
	if !others {
		return
	}
	for key, group := range holders {
		holders[key] = slices.DeleteFunc(group, func(pid int) bool { return pid == 1 })
	}
}

// dropLaunchd is dropLaunchdHolder for a set of holders without sockets
// (the socket table names one owner per socket).
func dropLaunchd(pids map[int]bool) {
	if pids[1] && len(pids) > 1 {
		delete(pids, 1)
	}
}

// resolvePortSocketTable finds the processes behind port in the kernel's socket
// table, for a port lsof shows none of, or about which it was silent.
func resolvePortSocketTable(port int, silent error) ([]int, error) {
	pids, err := socketPortPIDs(socketTable(), port)
	if err != nil && silent != nil && (errors.Is(err, ErrSocketOwnerUnknown) || socketTableHidden()) {
		return nil, fmt.Errorf("can't tell which process holds port %d: %w", port, silent)
	}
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
// nothing listens, and never a closed one, which the table still credits to
// the process that last used it. A listener is its opener's, the server's
// master, where the table names one of its workers. A listener without an
// owner means the owner isn't visible.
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
		case s.Closed:
		case s.PID <= 0:
			if s.State == "LISTEN" {
				sawListenNoOwner = true
			}
		case listening && s.Opener > 0:
			pidSet[s.Opener] = true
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

	return nil, NotFound("no process listening on port %d", port)
}
