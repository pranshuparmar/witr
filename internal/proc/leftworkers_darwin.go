package proc

import (
	"slices"
	"strconv"
	"strings"

	"golang.org/x/sys/unix"

	"github.com/pranshuparmar/witr/pkg/model"
)

// listenerHolders tells which of pids hold a listening TCP or UDP socket that
// p holds, and which can't be read. launchd is neither: its own sockets need
// root to read, and forkedBelow answers for it without them. A variable for
// tests.
var listenerHolders = func(p model.Process, pids []int) (holders, unknown []int) {
	list := []string{strconv.Itoa(p.PID)}
	for _, pid := range pids {
		if pid != 1 {
			list = append(list, strconv.Itoa(pid))
		}
	}
	sockets := make(map[string][]int)
	for _, which := range [][]string{{"-iTCP", "-sTCP:LISTEN"}, {"-iUDP"}} {
		// lsof fails when one of the processes has no such socket, and still
		// lists the others'.
		out, _ := toolCommand("lsof", append([]string{"-a", "-p", strings.Join(list, ","), "-n", "-P", "-F", "pfdn"}, which...)...).Output()
		addListeners(sockets, which[0], string(out))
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
