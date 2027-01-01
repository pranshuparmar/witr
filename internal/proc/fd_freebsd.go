//go:build freebsd

package proc

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/pranshuparmar/witr/internal/batch"
	"github.com/pranshuparmar/witr/pkg/model"
)

// Cached results of ListOpenPorts to avoid re-invoking sockstat for every
// process visited during an ancestry walk.
var (
	openPortsCache     []model.OpenPort
	openPortsCacheErr  error // why the last listing failed, or lacks some jails
	openPortsCacheTime time.Time
	openPortsCacheMu   sync.Mutex
	openPortsCacheTTL  = 2 * time.Second
)

func listOpenPortsCached() []model.OpenPort {
	openPortsCacheMu.Lock()
	defer openPortsCacheMu.Unlock()

	if !openPortsCacheTime.IsZero() && batch.Fresh(openPortsCacheTime, openPortsCacheTTL) {
		return openPortsCache
	}
	// A failure is kept too: a sockstat that hangs would hold up witr again for
	// every process.
	openPortsCache, openPortsCacheErr = listOpenPorts()
	openPortsCacheTime = time.Now()
	return openPortsCache
}

// SocketsUnread is why the process pid, or for 0 any of those read last, has
// no sockets; nil when its sockets were read. Where only the sockets of some
// jails are missing, the others' processes have theirs.
func SocketsUnread(pid int) error {
	openPortsCacheMu.Lock()
	err := openPortsCacheErr
	openPortsCacheMu.Unlock()
	jails := (*JailSocketsError)(nil)
	if err == nil {
		return nil
	}
	if !errors.As(err, &jails) {
		return fmt.Errorf("sockstat: %w", err)
	}
	if pid == 0 {
		return fmt.Errorf("sockstat: jail %s: %w", strings.Join(jails.Jails, ", "), jails.Err)
	}
	if jid, ok := kernelJID(pid); ok && slices.Contains(jails.Jails, strconv.Itoa(jid)) {
		return fmt.Errorf("sockstat: %w", jails.Err)
	}
	return nil
}

// socketsForPID returns every IP socket owned by a PID, including non-listening
// sockets. Backed by `sockstat` via ListOpenPorts.
func socketsForPID(pid int) []model.Socket {
	all := listOpenPortsCached()
	var sockets []model.Socket
	seen := make(map[string]bool)
	for _, p := range all {
		if p.PID != pid {
			continue
		}
		key := p.Protocol + "|" + p.Address + "|" + strconv.Itoa(p.Port) + "|" + p.State + "|" + p.RemoteAddress + "|" + strconv.Itoa(p.RemotePort)
		if seen[key] {
			continue
		}
		seen[key] = true
		sockets = append(sockets, model.Socket{
			Port:          p.Port,
			Address:       p.Address,
			Protocol:      p.Protocol,
			State:         p.State,
			RemoteAddress: p.RemoteAddress,
			RemotePort:    p.RemotePort,
			OwnNetwork:    p.OwnNetwork,
		})
	}
	return sockets
}
