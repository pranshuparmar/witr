package proc

import (
	"os"
	"slices"
	"strconv"
	"strings"

	"github.com/pranshuparmar/witr/internal/batch"
	"github.com/pranshuparmar/witr/pkg/model"
)

// listenerHolders tells which of pids hold a listening socket (TCP, UDP or
// Unix) that p holds, and which can't be read. A variable for tests.
var listenerHolders = func(p model.Process, pids []int) (holders, unknown []int) {
	own := socketsForPID(p.PID)
	if len(own) == 0 {
		return nil, nil // nothing to share, as with most shells in a row
	}
	listening := make(map[string]bool)
	for _, s := range p.Sockets {
		if s.Inode != "" && s.Listening() {
			listening[s.Inode] = true
		}
	}
	unix := unixListenersOf(p.PID)
	for _, inode := range own {
		if unix[inode] {
			listening[inode] = true
		}
	}
	if len(listening) == 0 {
		return nil, nil
	}
	for _, pid := range pids {
		inodes, err := socketInodes(pid)
		switch {
		case err != nil:
			unknown = append(unknown, pid)
		case slices.ContainsFunc(inodes, func(inode string) bool { return listening[inode] }):
			holders = append(holders, pid)
		}
	}
	return holders, unknown
}

// forkedBelow reports whether p and one of siblings were forked by one run of
// a program that parent isn't. The kernel puts the stack at a random address
// each time a program is run, and a fork keeps it: nginx's workers have their
// master's.
func forkedBelow(p, parent model.Process, siblings []int) bool {
	stack := stackStart(p.PID)
	above := stackStart(parent.PID)
	return stack != "" && above != "" && stack != above &&
		slices.ContainsFunc(siblings, func(pid int) bool { return stackStart(pid) == stack })
}

// stackStart is the address of the bottom of pid's stack, "" when it can't be
// read (another user's process). A variable for tests.
var stackStart = func(pid int) string {
	stat, err := os.ReadFile("/proc/" + strconv.Itoa(pid) + "/stat")
	if err != nil {
		return ""
	}
	const startstack = 25 // field 28; the first after the name is field 3
	f := strings.Fields(string(stat[strings.LastIndexByte(string(stat), ')')+1:]))
	if len(f) <= startstack || f[startstack] == "0" {
		return ""
	}
	return f[startstack]
}

// unixListenersOf is unixListeners for the network pid is in, which a run reads
// once for all of a server's workers.
func unixListenersOf(pid int) map[string]bool {
	read := func() map[string]bool {
		data, err := os.ReadFile("/proc/" + strconv.Itoa(pid) + "/net/unix")
		if err != nil {
			return nil
		}
		return unixListeners(string(data))
	}
	if id := networkOf(pid); id != 0 {
		return networkUnixListeners.Get(id, read)
	}
	return read()
}

var networkUnixListeners batch.Memo[uint64, map[string]bool]

// unixListeners is the inodes of the listening sockets in /proc/net/unix:
// "Num RefCount Protocol Flags Type St Inode Path", where the flag 00010000
// (__SO_ACCEPTCON) marks one that accepts connections.
func unixListeners(table string) map[string]bool {
	inodes := make(map[string]bool)
	for line := range strings.Lines(table) {
		if f := strings.Fields(line); len(f) >= 7 && f[3] == "00010000" {
			inodes[f[6]] = true
		}
	}
	return inodes
}
