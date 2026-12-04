//go:build freebsd

package target

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"golang.org/x/sys/unix"

	procpkg "github.com/pranshuparmar/witr/internal/proc"
	"github.com/pranshuparmar/witr/internal/sysbin"
)

func ResolvePort(port int) ([]int, error) {
	addressToPIDs, err := sockstatPortLookup(port, true)
	if err == nil && len(addressToPIDs) == 0 {
		err = fmt.Errorf("empty")
	}
	if err != nil {
		if fallback, fbErr := sockstatPortLookup(port, false); fbErr == nil && len(fallback) > 0 {
			addressToPIDs = fallback
		}
	}

	if len(addressToPIDs) == 0 {
		// Try netstat as fallback
		return resolvePortNetstat(port)
	}

	result := addressOwnerPIDs(addressToPIDs)
	if len(result) == 0 {
		return nil, ErrSocketOwnerUnknown
	}

	return result, nil
}

// sockstatPortLookup queries sockstat for the given port. When listenersOnly
// is true, only listening sockets are returned (the historical behavior). When
// false, all sockets bound to or connected from the local port are returned so
// processes with established connections become discoverable.
//
// The PIDs are grouped by socket: a master and the workers it shares its
// socket with are one owner (addressOwnerPIDs keeps the master), but two
// processes with sockets of their own on one address (SO_REUSEPORT) are
// two. Where sockstat can't show socket IDs (before -i), the address groups.
func sockstatPortLookup(port int, listenersOnly bool) (map[string][]int, error) {
	args := []string{"-P", "tcp,udp", "-p", strconv.Itoa(port)}
	if listenersOnly {
		args = append([]string{"-l"}, args...)
	}
	rows, err := procpkg.Sockstat(args...)
	if err != nil {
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
	return addressToPIDs, nil
}

// resolvePortNetstat looks for the port in netstat's tables when sockstat
// showed no process for it. netstat names no processes (nor does fstat, which
// shows a socket's control block, not its address), so a socket found there
// has an owner witr can't tell.
func resolvePortNetstat(port int) ([]int, error) {
	for _, proto := range []string{"tcp", "udp"} {
		out, err := sysbin.Command("netstat", "-an", "-p", proto).Output()
		if err == nil && netstatHasOwnedPort(string(out), port) {
			return nil, ErrSocketOwnerUnknown
		}
	}
	return nil, portNotFound(port)
}

// portNotFound is the error for a port no socket witr can see is on. Where
// the system hides other users' sockets from this user, the kernel leaves
// them out of sockstat and netstat alike, so the port may only look free:
// the message says so, and that sudo can check.
func portNotFound(port int) error {
	if setting := othersHidden(); setting != "" {
		return NotFound("no process listening on port %d that you can see: %s=0 hides other users' sockets (sudo can check them)", port, setting)
	}
	return NotFound("no process listening on port %d", port)
}

// othersHidden names the setting that hides other users' processes and
// sockets from this user, or "" when none does (and always as root). A
// variable for tests.
var othersHidden = func() string {
	if os.Geteuid() == 0 {
		return ""
	}
	for _, name := range []string{"security.bsd.see_other_uids", "security.bsd.see_other_gids"} {
		if v, err := unix.SysctlUint32(name); err == nil && v == 0 {
			return name
		}
	}
	return ""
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
