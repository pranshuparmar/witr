//go:build linux

package target

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"

	procpkg "github.com/pranshuparmar/witr/internal/proc"
)

// findSocketInodes returns the inodes of the sockets whose local end is port,
// each with the uid that owns it: listeners, or with listenersOnly false any
// socket using the port. A connection to the port on another machine doesn't
// count, as that port isn't this machine's.
func findSocketInodes(port int, listenersOnly bool) (map[string]int, error) {
	inodes := make(map[string]int)
	for _, f := range []struct {
		path  string
		isTCP bool
	}{
		{"/proc/net/tcp", true},
		{"/proc/net/tcp6", true},
		{"/proc/net/udp", false},
		{"/proc/net/udp6", false},
	} {
		if data, err := os.ReadFile(f.path); err == nil {
			matchProcNet(string(data), f.isTCP, port, listenersOnly, inodes)
		}
	}

	if len(inodes) == 0 {
		if listenersOnly {
			return nil, fmt.Errorf("no process listening on port %d", port)
		}
		return nil, fmt.Errorf("no process bound to or connected on port %d", port)
	}
	return inodes, nil
}

// matchProcNet adds to inodes the sockets in a /proc/net table whose local
// end is port, each with its owner's uid. A socket with inode 0 belongs to no
// process: a closed connection the kernel keeps until it times out.
func matchProcNet(table string, isTCP bool, port int, listenersOnly bool, inodes map[string]int) {
	targetHex := fmt.Sprintf("%04X", port)
	lines := strings.Split(table, "\n")
	for _, line := range lines[1:] {
		fields := strings.Fields(line)
		if len(fields) < 10 {
			continue
		}
		localParts := strings.Split(fields[1], ":")
		if len(localParts) != 2 || localParts[1] != targetHex || fields[9] == "0" {
			continue
		}
		state := fields[3]
		switch {
		case isTCP && listenersOnly && state != "0A":
			// 0A = TCP_LISTEN. In fallback mode any TCP state counts, so
			// connected sockets (ESTABLISHED, TIME_WAIT, etc.) using the
			// port are surfaced.
			continue
		case !isTCP && state != "07" && state != "01":
			// UDP is connectionless; state 07 (CLOSE) means the socket is
			// bound and ready to receive, and 01 (ESTABLISHED) is a
			// connected UDP socket.
			continue
		}
		uid, err := strconv.Atoi(fields[7])
		if err != nil {
			uid = -1
		}
		inodes[fields[9]] = uid
	}
}

func ResolvePort(port int) ([]int, error) {
	inodes, err := findSocketInodes(port, true)
	if err != nil {
		fallbackInodes, fallbackErr := findSocketInodes(port, false)
		if fallbackErr != nil {
			return nil, err
		}
		inodes = fallbackInodes
	}

	// collect all owning pids so callers can handle multi-owner sockets.
	pidSet := make(map[int]bool)
	procEntries, _ := os.ReadDir("/proc")
	for _, entry := range procEntries {
		pid, err := strconv.Atoi(entry.Name())
		if err != nil {
			continue
		}

		fdDir := filepath.Join("/proc", entry.Name(), "fd")
		fds, err := os.ReadDir(fdDir)
		if err != nil {
			continue
		}

		for _, fd := range fds {
			link, err := os.Readlink(filepath.Join(fdDir, fd.Name()))
			if err != nil {
				continue
			}

			if rest, ok := strings.CutPrefix(link, "socket:["); ok {
				inode, ok := strings.CutSuffix(rest, "]")
				if _, hit := inodes[inode]; ok && hit {
					pidSet[pid] = true
					break
				}
			}
		}
	}

	result := make([]int, 0, len(pidSet))
	for pid := range pidSet {
		if len(pidSet) > 1 && pid == 1 {
			continue
		}
		result = append(result, pid)
	}
	sort.Ints(result)

	if len(result) == 0 {
		return nil, ownerUnknownError(inodes)
	}

	return result, nil
}

// ownerUnknownError is ErrSocketOwnerUnknown naming the users the port's
// sockets belong to: /proc/net records them even when the processes are
// hidden from this user.
func ownerUnknownError(inodes map[string]int) error {
	var users []string
	for _, uid := range inodes {
		if uid < 0 {
			continue
		}
		if name := procpkg.UserName(uid); !slices.Contains(users, name) {
			users = append(users, name)
		}
	}
	if len(users) == 0 {
		return ErrSocketOwnerUnknown
	}
	slices.Sort(users)
	return fmt.Errorf("%w; it belongs to %s", ErrSocketOwnerUnknown, strings.Join(users, ", "))
}
