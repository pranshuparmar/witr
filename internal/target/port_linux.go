//go:build linux

package target

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	procpkg "github.com/pranshuparmar/witr/internal/proc"
)

// findSocketInodes returns the inodes of the sockets whose local end is port,
// each with the uid that owns it: listeners, or with listenersOnly false any
// socket using the port. A connection to the port on another machine doesn't
// count, as that port isn't this machine's.
func findSocketInodes(port int, listenersOnly bool) (map[string]uint32, error) {
	inodes := make(map[string]uint32)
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
			return nil, NotFound("no process listening on port %d", port)
		}
		return nil, NotFound("no process bound to or connected on port %d", port)
	}
	return inodes, nil
}

// noUID stands for an owner /proc/net gives no uid for: -1, which is no user's.
const noUID = math.MaxUint32

// matchProcNet adds to inodes the sockets in a /proc/net table whose local
// end is port, each with its owner's uid. A socket with inode 0 belongs to no
// process: a closed connection the kernel keeps until it times out.
func matchProcNet(table string, isTCP bool, port int, listenersOnly bool, inodes map[string]uint32) {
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
		uid, err := procpkg.ParseUID(fields[7])
		if err != nil {
			uid = noUID
		}
		inodes[fields[9]] = uid
	}
}

func ResolvePort(port int) ([]int, error) {
	holders, inodes, err := socketHolders(port)
	if err != nil {
		return nil, err
	}
	result := socketOwners(holders, procpkg.ParentPID)
	if len(result) == 0 {
		return nil, ownerUnknownError(inodes)
	}
	return result, nil
}

// portHolders are the processes holding each of port's sockets.
func portHolders(port int) map[string][]int {
	holders, _, _ := socketHolders(port)
	return holders
}

// socketHolders finds port's sockets, with the uid each belongs to, and the
// processes holding each one, both by inode.
func socketHolders(port int) (map[string][]int, map[string]uint32, error) {
	inodes, err := findSocketInodes(port, true)
	if err != nil {
		fallbackInodes, fallbackErr := findSocketInodes(port, false)
		if fallbackErr != nil {
			return nil, nil, err
		}
		inodes = fallbackInodes
	}

	holders := map[string][]int{}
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
				if _, hit := inodes[inode]; ok && hit && !slices.Contains(holders[inode], pid) {
					holders[inode] = append(holders[inode], pid)
				}
			}
		}
	}

	// systemd (the system's or a user's manager) holds the sockets it
	// activates services with: the service is the socket's owner once it
	// runs. A container's PID 1 is its own program, often a server whose
	// workers share its listener.
	dropPassers(holders, socketActivator)
	return holders, inodes, nil
}

// socketActivator reports whether pid is a service manager holding a socket
// for a service: systemd, as PID 1 or a user's manager, PID 1 named init, or
// one of socketPassers.
var socketActivator = func(pid int) bool {
	comm, err := os.ReadFile("/proc/" + strconv.Itoa(pid) + "/comm")
	name := strings.TrimSpace(string(comm))
	return err == nil && (name == "systemd" || pid == 1 && name == "init") || passesSocket(pid)
}

// ownerUnknownError is ErrSocketOwnerUnknown naming the users the port's
// sockets belong to: /proc/net records them even when the processes are
// hidden from this user.
func ownerUnknownError(inodes map[string]uint32) error {
	var users []string
	for _, uid := range inodes {
		if uid == noUID {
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
