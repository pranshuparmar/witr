//go:build freebsd

package target

import (
	"fmt"
	"strconv"
	"strings"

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
	portStr := fmt.Sprintf(".%d", port)
	portColonStr := fmt.Sprintf(":%d", port)

	for _, proto := range []string{"tcp", "udp"} {
		out, err := sysbin.Command("netstat", "-an", "-p", proto).Output()
		if err != nil {
			continue
		}

		for line := range strings.Lines(string(out)) {
			fields := strings.Fields(line)
			if len(fields) < 4 {
				continue
			}
			if strings.HasSuffix(fields[3], portStr) || strings.HasSuffix(fields[3], portColonStr) {
				return nil, ErrSocketOwnerUnknown
			}
		}
	}

	return nil, fmt.Errorf("no process listening on port %d", port)
}
