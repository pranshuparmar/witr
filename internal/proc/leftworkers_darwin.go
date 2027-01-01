package proc

import (
	"fmt"
	"slices"

	"golang.org/x/sys/unix"

	"github.com/pranshuparmar/witr/internal/batch"
	"github.com/pranshuparmar/witr/pkg/model"
)

// listenerHolders tells which of pids hold a listening TCP or UDP socket that
// p holds, and which can't be read. launchd is neither: its own sockets need
// root to read, and forkedBelow answers for it without them. When lsof doesn't
// answer, none can be read. A variable for tests.
var listenerHolders = func(p model.Process, pids []int) (holders, unknown []int) {
	all := []int{p.PID}
	for _, pid := range pids {
		if pid != 1 {
			all = append(all, pid)
		}
	}
	sockets, err := listenersOf(all)
	if err != nil {
		return nil, pids
	}
	for _, group := range sockets {
		if !slices.Contains(group, p.PID) {
			continue
		}
		for _, pid := range group {
			if pid != p.PID && slices.Contains(pids, pid) && !slices.Contains(holders, pid) {
				holders = append(holders, pid)
			}
		}
	}
	return holders, nil
}

// listenersOf is the listening TCP and UDP sockets of pids, each with those
// that hold it. A socket with a remote end accepts nothing. A run asks once for
// the workers of one server, which each ask about all of them.
func listenersOf(pids []int) (map[string][]int, error) {
	slices.Sort(pids)
	l := knownListeners.Get(fmt.Sprint(pids), func() listeners {
		socks, err := HeldSockets(pids...)
		return listeners{groupListeners(socks), err}
	})
	return l.sockets, l.err
}

// listeners are the processes of each listening socket, or why they aren't
// known.
type listeners struct {
	sockets map[string][]int
	err     error
}

var knownListeners batch.Memo[string, listeners]

// groupListeners is the listening sockets among socks, by their ID.
func groupListeners(socks []HeldSocket) map[string][]int {
	groups := make(map[string][]int)
	for _, s := range socks {
		if s.ID != "" && s.RemotePort == 0 && (s.Protocol == "UDP" || s.State == "LISTEN") && !slices.Contains(groups[s.ID], s.PID) {
			groups[s.ID] = append(groups[s.ID], s.PID)
		}
	}
	return groups
}

// forkedBelow reports whether another program than launchd started p. launchd
// makes each program it starts the leader of a process group of its own, but
// leaves it in launchd's session, and with it what the program starts: a
// process there that leads no group isn't launchd's own.
func forkedBelow(p, parent model.Process, _ []int) bool {
	group, err := unix.Getpgid(p.PID)
	return err == nil && parent.PID == 1 && group != p.PID
}
