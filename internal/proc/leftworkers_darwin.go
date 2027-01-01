package proc

import (
	"errors"
	"slices"
	"strconv"
	"strings"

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
// that hold it. A run asks once for the workers of one server, which each ask
// about all of them.
func listenersOf(pids []int) (map[string][]int, error) {
	slices.Sort(pids)
	list := make([]string, len(pids))
	for i, pid := range pids {
		list[i] = strconv.Itoa(pid)
	}
	of := strings.Join(list, ",")
	l := knownListeners.Get(of, func() listeners {
		sockets := make(map[string][]int)
		for _, which := range [][]string{{"-iTCP", "-sTCP:LISTEN"}, {"-iUDP"}} {
			// lsof fails when one of the processes has no such socket, and
			// still lists the others'.
			out, err := Lsof(append([]string{"-a", "-p", of, "-n", "-P", "-F", "pfdn"}, which...)...)
			if errors.Is(err, ErrLsofSilent) {
				return listeners{err: err}
			}
			addListeners(sockets, which[0], string(out))
		}
		return listeners{sockets: sockets}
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

// addListeners adds the processes in `lsof -F pfdn` output to the sockets they
// hold, keyed by the socket's kernel address (lsof's DEVICE). A socket with a
// remote end ("->") accepts nothing, and without an address one can't be told
// from another on the same port.
func addListeners(sockets map[string][]int, which, out string) {
	pid, device := 0, ""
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
			key := which + " " + device
			if pid > 0 && device != "" && !strings.Contains(line, "->") && !slices.Contains(sockets[key], pid) {
				sockets[key] = append(sockets[key], pid)
			}
		}
	}
}

// forkedBelow reports whether another program than launchd started p. launchd
// makes each program it starts the leader of a process group of its own, but
// leaves it in launchd's session, and with it what the program starts: a
// process there that leads no group isn't launchd's own.
func forkedBelow(p, parent model.Process, _ []int) bool {
	group, err := unix.Getpgid(p.PID)
	return err == nil && parent.PID == 1 && group != p.PID
}
