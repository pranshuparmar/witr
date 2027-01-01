//go:build darwin

package target

import (
	"cmp"
	"errors"
	"fmt"
	"os"
	"slices"
	"sort"

	procpkg "github.com/pranshuparmar/witr/internal/proc"
	"github.com/pranshuparmar/witr/pkg/model"
)

// ResolvePort finds the processes behind port from the sockets processes hold,
// grouped by socket, which the processes that inherited it share, so a forking
// server is its master and not its workers (socketOwners).
func ResolvePort(port int) ([]int, error) {
	holders, silent := socketHolders(port)
	if len(holders) == 0 {
		// Other users' sockets, which witr can't see in their processes without
		// root, or all when nothing told of them.
		return resolvePortSocketTable(port, silent)
	}
	return socketOwners(holders, parentPID), nil
}

// portHolders are the processes holding each of port's sockets, of those that
// witr can read.
func portHolders(port int) map[string][]int {
	holders, _ := socketHolders(port)
	return holders
}

// socketHolders is portHolders, with procpkg.ErrLsofSilent when it had to ask
// lsof, which didn't answer: there may be others then.
func socketHolders(port int) (holders map[string][]int, silent error) {
	socks, err := heldSockets()
	if errors.Is(err, procpkg.ErrLsofSilent) {
		silent = err
	}
	holders = localHolders(socks, port)
	dropLaunchdHolder(holders)
	dropPassers(holders, passesSocket)
	return holders, silent
}

// heldSockets is procpkg.HeldSockets and socketTable procpkg.SocketTable;
// variables for tests.
var (
	heldSockets = procpkg.HeldSockets
	socketTable = procpkg.SocketTable
)

// localHolders are the processes with a socket whose local end is port, by
// socket: listening TCP and bound UDP sockets or, when there are none, TCP
// connections from this port. One connected to the port on another machine,
// such as a browser's QUIC connection to 443, doesn't count.
func localHolders(socks []procpkg.HeldSocket, port int) map[string][]int {
	holders, connected := make(map[string][]int), make(map[string][]int)
	for _, s := range socks {
		if s.Port != port {
			continue
		}
		group := holders
		if s.Protocol == "TCP" && s.State != "LISTEN" {
			group = connected
		}
		key := s.Protocol + " " + cmp.Or(s.ID, s.Address)
		if !slices.Contains(group[key], s.PID) {
			group[key] = append(group[key], s.PID)
		}
	}
	if len(holders) == 0 {
		return connected
	}
	return holders
}

// parentPID is procpkg.ParentPID; a variable for tests.
var parentPID = procpkg.ParentPID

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
// table, for a port that no process witr can read holds, or none that it knows
// of, for silent's reason.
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
// the kernel hides other users' sockets: none of this user's
// processes is on the port, and the socket table, which would name the others,
// came back empty. Root needs no table, as it sees every process's sockets.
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
