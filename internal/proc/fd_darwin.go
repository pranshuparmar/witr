//go:build darwin

package proc

import (
	"strconv"
	"sync"
	"time"

	"github.com/pranshuparmar/witr/internal/batch"
	"github.com/pranshuparmar/witr/pkg/model"
)

// Cached results of ListOpenPorts to avoid running lsof multiple times during
// an ancestry walk (typically 5-10 ReadProcess calls within milliseconds).
var (
	openPortsCache     []model.OpenPort
	openPortsCacheTime time.Time
	openPortsCacheMu   sync.Mutex
	openPortsCacheTTL  = 2 * time.Second
)

func listOpenPortsCached() []model.OpenPort {
	openPortsCacheMu.Lock()
	defer openPortsCacheMu.Unlock()

	if openPortsCache != nil && batch.Fresh(time.Since(openPortsCacheTime), openPortsCacheTTL) {
		return openPortsCache
	}
	ports, err := ListOpenPorts()
	if err != nil {
		return nil
	}
	openPortsCache = ports
	openPortsCacheTime = time.Now()
	return ports
}

// socketsForPID returns every IP socket owned by a PID, including non-listening
// sockets. Backed by `lsof -i -P -n` via ListOpenPorts.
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
		})
	}
	return sockets
}
