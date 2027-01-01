//go:build windows

package proc

import (
	"sync"
	"time"
	"unsafe"

	"github.com/pranshuparmar/witr/internal/batch"
	"golang.org/x/sys/windows"
)

type processSnapshot struct {
	PID     int
	PPID    int
	Exe     string
	Threads int
	// Started is the process's start time, which the system lists whatever
	// witr's rights to the process.
	Started time.Time
	// Memory is its working set and CPU the CPU time it has used, listed for
	// every process too.
	Memory uint64
	CPU    time.Duration
	// Session is the session the process runs in: 0 for services and what
	// they start, where nobody can log in, then one for each login.
	Session int
}

// systemProcesses is one read of the system's process list: every process,
// the ones whose threads are all suspended, and the ones with any thread
// suspended.
type systemProcesses struct {
	procs         []processSnapshot
	suspended     map[int]bool
	someSuspended map[int]bool
}

var (
	snapshotCache     *systemProcesses
	snapshotCacheTime time.Time
	snapshotCacheMu   sync.Mutex
	snapshotCacheTTL  = 1 * time.Second
)

// enumerateProcesses returns every running process. Cached so repeated calls
// within a render pass reuse a single snapshot.
func enumerateProcesses() ([]processSnapshot, error) {
	s, err := cachedSystemProcesses()
	if err != nil {
		return nil, err
	}
	return s.procs, nil
}

// cachedSystemProcesses reads the process list at most once a second (once
// for a whole witr all run). The process snapshot and the suspended check
// share it.
func cachedSystemProcesses() (*systemProcesses, error) {
	snapshotCacheMu.Lock()
	defer snapshotCacheMu.Unlock()
	if snapshotCache != nil && batch.Fresh(snapshotCacheTime, snapshotCacheTTL) {
		return snapshotCache, nil
	}
	s, err := readSystemProcesses()
	if err != nil {
		return nil, err
	}
	snapshotCache, snapshotCacheTime = s, time.Now()
	return s, nil
}

// readSystemProcesses reads the process list from SystemProcessInformation,
// which gives each process's threads along with it.
func readSystemProcesses() (*systemProcesses, error) {
	buf, err := systemProcessInformation()
	if err != nil {
		return nil, err
	}
	s := &systemProcesses{suspended: map[int]bool{}, someSuspended: map[int]bool{}}
	procSize := int(unsafe.Sizeof(windows.SYSTEM_PROCESS_INFORMATION{}))
	for off := 0; off+procSize <= len(buf); {
		p := (*windows.SYSTEM_PROCESS_INFORMATION)(unsafe.Pointer(&buf[off]))
		pid := int(p.UniqueProcessID)
		var name string
		if p.ImageName.Buffer != nil {
			name = p.ImageName.String()
		} else if pid == 0 {
			name = "[System Process]" // as ToolHelp names it; the system gives no name
		}
		s.procs = append(s.procs, processSnapshot{
			PID:     pid,
			PPID:    int(p.InheritedFromUniqueProcessID),
			Exe:     name,
			Threads: int(p.NumberOfThreads),
			Started: filetimeToTime(p.CreateTime),
			Memory:  uint64(p.WorkingSetSize),
			CPU:     time.Duration(p.UserTime+p.KernelTime) * 100, // in units of 100 ns
			Session: int(p.SessionID),
		})
		if n := suspendedThreads(buf[off:], p.NumberOfThreads); n > 0 {
			s.someSuspended[pid] = true
			if n == int(p.NumberOfThreads) {
				s.suspended[pid] = true
			}
		}
		if p.NextEntryOffset == 0 {
			break
		}
		off += int(p.NextEntryOffset)
	}
	return s, nil
}
