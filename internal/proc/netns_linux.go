//go:build linux

package proc

import (
	"maps"
	"os"
	"strconv"
	"sync"
	"syscall"
	"time"

	"github.com/pranshuparmar/witr/internal/batch"
	"github.com/pranshuparmar/witr/pkg/model"
)

// A container, or a service with PrivateNetwork=yes, has a network of its own
// (a network namespace): /proc/net, witr's own, doesn't list its sockets, but
// /proc/<pid>/net of a process in it does.

// networkOf identifies the network pid is in, or is 0 when that can't be
// told. /proc/<pid>/ns/net names it only for one's own processes; the inode
// of /proc/<pid>/net/tcp, which each network has its own of, anyone can read.
// A variable for tests.
var networkOf = func(pid int) uint64 {
	info, err := os.Stat("/proc/" + strconv.Itoa(pid) + "/net/tcp")
	if err != nil {
		return 0
	}
	st, ok := info.Sys().(*syscall.Stat_t)
	if !ok {
		return 0
	}
	return st.Ino
}

// inOwnNetwork reports whether pid is in another network than witr, and which.
func inOwnNetwork(pid int) (uint64, bool) {
	return apartFrom(witrsNetwork(), pid)
}

// apartFrom is inOwnNetwork where the network witr is in is already known.
func apartFrom(here uint64, pid int) (uint64, bool) {
	id := networkOf(pid)
	return id, id != 0 && here != 0 && id != here
}

// witrsNetwork is the network witr is in.
func witrsNetwork() uint64 {
	return ownNetwork.Get(struct{}{}, func() uint64 { return networkOf(os.Getpid()) })
}

var ownNetwork batch.Memo[struct{}, uint64]

// networkSockets keeps the sockets of other networks, by networkOf's ID, as
// socketCache keeps those of witr's.
var (
	networkSocketsMu sync.Mutex
	networkSockets   = map[uint64]networkTable{}
)

type networkTable struct {
	sockets map[string]model.Socket
	at      time.Time
}

// socketsIn is the sockets of the network id, which pid is in.
func socketsIn(id uint64, pid int) map[string]model.Socket {
	networkSocketsMu.Lock()
	defer networkSocketsMu.Unlock()
	if t, ok := networkSockets[id]; ok && batch.Fresh(t.at, socketCacheTTL) {
		return t.sockets
	}
	sockets, _ := readSockets("/proc/" + strconv.Itoa(pid) + "/net")
	maps.DeleteFunc(networkSockets, func(_ uint64, t networkTable) bool { return !batch.Fresh(t.at, socketCacheTTL) })
	networkSockets[id] = networkTable{sockets, time.Now()}
	return sockets
}

// processSockets is the TCP and UDP sockets pid holds, as the kernel lists
// them: a :: listener that also accepts IPv4 is one socket, and one with
// IPV6_V6ONLY (nginx's) accepts no IPv4, whatever the system's default
// (bindv6only). A process in a network of its own can hold sockets of witr's
// too, such as those systemd passes a PrivateNetwork=yes service.
func processSockets(pid int) []model.Socket {
	here, _ := readSocketsCached()
	var apart map[string]model.Socket
	if id, own := inOwnNetwork(pid); own {
		apart = socketsIn(id, pid)
	}
	var out []model.Socket
	for _, inode := range socketsForPID(pid) {
		if s, ok := here[inode]; ok {
			out = append(out, s)
		} else if s, ok := apart[inode]; ok {
			s.OwnNetwork = true
			out = append(out, s)
		}
	}
	return out
}

// ListOwnNetworkPorts lists, as ListOpenPorts does for witr's network, the
// sockets in the other networks this system's processes are in.
func ListOwnNetworkPorts() []model.OpenPort {
	return ownNetworkPorts(func(model.Socket) bool { return true })
}

// OwnNetworkListeners is ListOwnNetworkPorts for the listeners on port alone.
// Without one, it doesn't go through every process's open files.
func OwnNetworkListeners(port int) []model.OpenPort {
	return ownNetworkPorts(listenerOn(port))
}

func listenerOn(port int) func(model.Socket) bool {
	return func(s model.Socket) bool { return s.Port == port && s.Listening() }
}

// ownNetworkPorts lists the wanted sockets of the other networks.
func ownNetworkPorts(wanted func(model.Socket) bool) []model.OpenPort {
	pids := processIDs()
	sockets, uids := make(map[string]model.Socket), make(map[string]uint32)
	seen := map[uint64]bool{}
	here := witrsNetwork()
	for _, pid := range pids {
		id, own := apartFrom(here, pid)
		if !own || seen[id] {
			continue
		}
		seen[id] = true
		inside, owners := readSockets("/proc/" + strconv.Itoa(pid) + "/net")
		for inode, s := range inside {
			if !wanted(s) {
				continue
			}
			s.OwnNetwork = true
			sockets[inode] = s
		}
		for inode, uid := range owners {
			uids[inode] = uid
		}
	}
	if len(sockets) == 0 {
		return nil
	}
	return openPorts(pids, sockets, uids)
}

// processIDs lists the running processes' PIDs.
func processIDs() []int {
	entries, err := os.ReadDir("/proc")
	if err != nil {
		return nil
	}
	var pids []int
	for _, e := range entries {
		if pid, err := strconv.Atoi(e.Name()); err == nil {
			pids = append(pids, pid)
		}
	}
	return pids
}
