//go:build freebsd

package target

import (
	"errors"
	"fmt"
	"maps"
	"strconv"
	"strings"

	procpkg "github.com/pranshuparmar/witr/internal/proc"
	"github.com/pranshuparmar/witr/internal/sysbin"
)

func ResolvePort(port int) ([]int, error) {
	holders, err := socketHolders(port)
	if err != nil {
		return nil, err
	}
	if len(holders) == 0 {
		// netstat names no process, but says whether a socket is there.
		err := portWithoutHolder(port)
		if !errors.Is(err, ErrSocketOwnerUnknown) {
			return nil, err
		}
		// A server that started between the two lists is only in netstat's:
		// sockstat, asked again, names it, unless no process holds the socket.
		again, againErr := socketHolders(port)
		if againErr != nil || len(again) == 0 {
			return nil, err
		}
		holders = again
	}

	result := socketOwners(holders, parentPID)
	if len(result) == 0 {
		return nil, ErrSocketOwnerUnknown
	}

	return result, nil
}

// portHolders are the processes holding each of port's sockets, leaving out
// sockets sockstat gave no ID: those are grouped by address, which servers
// with sockets of their own can share.
func portHolders(port int) map[string][]int {
	holders, err := socketHolders(port)
	if err != nil {
		return nil
	}
	maps.DeleteFunc(holders, func(key string, _ []int) bool { return !strings.Contains(key, " #") })
	return holders
}

// socketHolders are the processes sockstat shows on port, by socket: the
// listeners, or every socket on it when there are none.
func socketHolders(port int) (map[string][]int, error) {
	holders, err := sockstatPortLookup(port, true)
	if err != nil || len(holders) == 0 {
		fallback, fbErr := sockstatPortLookup(port, false)
		if err != nil && fbErr != nil {
			// sockstat never answered: a socket netstat lists would have an
			// owner nobody asked about, not one the kernel holds. Nor is the
			// port free when a jail it couldn't ask may listen on it.
			return nil, fmt.Errorf("can't tell which process holds port %d: %w", port, sockstatFailed(fbErr))
		}
		if fbErr == nil {
			holders = fallback
		}
	}
	dropPassers(holders, passesSocket)
	return holders, nil
}

// sockstatFailed says that sockstat is what failed, where err doesn't.
func sockstatFailed(err error) error {
	if jails := (*procpkg.JailSocketsError)(nil); errors.As(err, &jails) {
		return err
	}
	return fmt.Errorf("sockstat failed: %w", err)
}

// sockstat is procpkg.Sockstat; a variable for tests.
var sockstat = procpkg.Sockstat

// sockstatPortLookup queries sockstat for the given port. When listenersOnly
// is true, only listening sockets are returned (the historical behavior). When
// false, all sockets bound to or connected from the local port are returned so
// processes with established connections become discoverable.
//
// The PIDs are grouped by socket: a master and the workers it shares its
// socket with are one owner (socketOwners keeps the master), but two
// processes with sockets of their own on one address (SO_REUSEPORT) are
// two. Where sockstat can't show socket IDs (before -i), the address groups.
func sockstatPortLookup(port int, listenersOnly bool) (map[string][]int, error) {
	args := []string{"-P", "tcp,udp", "-p", strconv.Itoa(port)}
	if listenersOnly {
		args = append([]string{"-l"}, args...)
	}
	rows, err := sockstat(args...)
	if jails := (*procpkg.JailSocketsError)(nil); err != nil && !errors.As(err, &jails) {
		return nil, err
	}
	addressToPIDs := make(map[string][]int)
	suffix := ":" + strconv.Itoa(port)
	for _, r := range rows {
		// sockstat -p matches the foreign port too; only sockets whose
		// local end is the port count, not clients of it.
		if !strings.HasSuffix(r.Local, suffix) {
			continue
		}
		key := r.Proto + " " + r.Local
		if r.ID != "" {
			key += " #" + r.ID
		}
		addressToPIDs[key] = append(addressToPIDs[key], r.PID)
	}
	if len(addressToPIDs) == 0 {
		return nil, err // a jail that couldn't be listed may have the port
	}
	return addressToPIDs, nil
}

// vnetHidden is procpkg.VnetSocketsHidden; a variable for tests.
var vnetHidden = procpkg.VnetSocketsHidden

// parentPID is procpkg.ParentPID; a variable for tests.
var parentPID = procpkg.ParentPID

// portWithoutHolder is resolvePortNetstat; a variable for tests.
var portWithoutHolder = resolvePortNetstat

// resolvePortNetstat looks for the port in netstat's tables when sockstat
// showed no process for it. netstat names no processes (nor does fstat, which
// shows a socket's control block, not its address), so a socket found there
// has an owner witr can't tell.
func resolvePortNetstat(port int) error {
	for _, proto := range []string{"tcp", "udp"} {
		out, err := sysbin.Command("netstat", "-an", "-p", proto).Output()
		if err == nil && netstatHasOwnedPort(string(out), port) {
			return ErrSocketOwnerUnknown
		}
	}
	return portNotFound(port)
}

// portNotFound is the error for a port no socket witr can see is on. Where
// the system hides other users' sockets, or those of processes in jails, from
// this user, the kernel leaves them out of sockstat and netstat alike, so the
// port may only look free: the message says so, and that sudo can check. A
// jail with a network stack of its own (VNET) keeps its sockets out of the
// host's list, and only root can read them.
func portNotFound(port int) error {
	switch setting := othersHidden(); {
	case setting == "" && vnetHidden():
		return NotFound("no process listening on port %d that you can see: jails with a network stack of their own (VNET) keep their sockets apart (sudo can check them)", port)
	case setting == "":
		return NotFound("no process listening on port %d", port)
	case setting == "security.bsd.see_jail_proc":
		return NotFound("no process listening on port %d that you can see: %s=0 hides the sockets of processes in jails (sudo can check them)", port, setting)
	default:
		return NotFound("no process listening on port %d that you can see: %s=0 hides other users' sockets (sudo can check them)", port, setting)
	}
}

// ownedTCPStates are the TCP states of a socket some process still holds
// open. After the process closes it, a connection lingers (TIME_WAIT,
// FIN_WAIT_2, LAST_ACK) with no owner at all: a port with only those has no
// process on it.
var ownedTCPStates = map[string]bool{"LISTEN": true, "ESTABLISHED": true, "SYN_SENT": true, "SYN_RCVD": true, "CLOSE_WAIT": true}

// netstatHasOwnedPort reports whether netstat -an's table has a socket on
// local port port that a process holds: any UDP socket, a TCP one by its
// state.
func netstatHasOwnedPort(table string, port int) bool {
	dot, colon := fmt.Sprintf(".%d", port), fmt.Sprintf(":%d", port)
	for line := range strings.Lines(table) {
		fields := strings.Fields(line)
		if len(fields) < 5 || !strings.HasPrefix(fields[0], "tcp") && !strings.HasPrefix(fields[0], "udp") {
			continue
		}
		if !strings.HasSuffix(fields[3], dot) && !strings.HasSuffix(fields[3], colon) {
			continue
		}
		if strings.HasPrefix(fields[0], "udp") || len(fields) > 5 && ownedTCPStates[fields[5]] {
			return true
		}
	}
	return false
}
