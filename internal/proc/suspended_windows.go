//go:build windows

package proc

import (
	"errors"
	"sync"
	"time"
	"unsafe"

	"github.com/pranshuparmar/witr/internal/batch"
	"golang.org/x/sys/windows"
)

// systemThreadInformation is SYSTEM_THREAD_INFORMATION, which follows each
// SYSTEM_PROCESS_INFORMATION entry once per thread of that process.
type systemThreadInformation struct {
	KernelTime      int64
	UserTime        int64
	CreateTime      int64
	WaitTime        uint32
	StartAddress    uintptr
	ClientID        struct{ UniqueProcess, UniqueThread uintptr }
	Priority        int32
	BasePriority    int32
	ContextSwitches uint32
	ThreadState     uint32
	WaitReason      uint32
}

const (
	threadStateWaiting  = 5 // KTHREAD_STATE Waiting
	waitReasonSuspended = 5 // KWAIT_REASON Suspended
)

// threadEntrySize is the distance between thread entries. Windows aligns them
// to 8 bytes for their LARGE_INTEGER times, padding Go doesn't add on 32-bit.
const threadEntrySize = (unsafe.Sizeof(systemThreadInformation{}) + 7) &^ 7

// suspendedCache keeps one snapshot for a second, so a report that reads every
// process in an ancestry chain takes it once.
var suspendedCache struct {
	sync.Mutex
	at   time.Time
	pids map[int]bool
}

// suspendedPIDs lists the processes whose threads are all suspended, which is
// when Task Manager shows a process as "Suspended". One snapshot covers every
// process, so the CLI and the TUI list share it. The map must not be modified.
func suspendedPIDs() map[int]bool {
	suspendedCache.Lock()
	defer suspendedCache.Unlock()
	if suspendedCache.pids == nil || !batch.Fresh(time.Since(suspendedCache.at), time.Second) {
		suspendedCache.pids, suspendedCache.at = readSuspendedPIDs(), time.Now()
	}
	return suspendedCache.pids
}

// ForgetSuspended drops the cached snapshot, so the next read sees a change
// witr itself just made.
func ForgetSuspended() {
	suspendedCache.Lock()
	suspendedCache.pids = nil
	suspendedCache.Unlock()
}

// Suspended reports whether every thread of pid is suspended right now,
// bypassing the cache.
func Suspended(pid int) bool { return readSuspendedPIDs()[pid] }

func readSuspendedPIDs() map[int]bool {
	buf, err := systemProcessInformation()
	if err != nil {
		return map[int]bool{}
	}
	procSize := int(unsafe.Sizeof(windows.SYSTEM_PROCESS_INFORMATION{}))
	out := map[int]bool{}
	for off := 0; off+procSize <= len(buf); {
		p := (*windows.SYSTEM_PROCESS_INFORMATION)(unsafe.Pointer(&buf[off]))
		if allThreadsSuspended(buf[off:], p.NumberOfThreads) {
			out[int(p.UniqueProcessID)] = true
		}
		if p.NextEntryOffset == 0 {
			break
		}
		off += int(p.NextEntryOffset)
	}
	return out
}

// allThreadsSuspended reads the thread entries that follow a process entry.
func allThreadsSuspended(entry []byte, threads uint32) bool {
	if threads == 0 {
		return false
	}
	base := unsafe.Sizeof(windows.SYSTEM_PROCESS_INFORMATION{})
	if uintptr(len(entry)) < base+uintptr(threads)*threadEntrySize {
		return false
	}
	for i := uintptr(0); i < uintptr(threads); i++ {
		t := (*systemThreadInformation)(unsafe.Pointer(&entry[base+i*threadEntrySize]))
		if t.ThreadState != threadStateWaiting || t.WaitReason != waitReasonSuspended {
			return false
		}
	}
	return true
}

// systemProcessInformation returns the raw SystemProcessInformation list,
// growing the buffer while processes start between calls.
func systemProcessInformation() ([]byte, error) {
	size := uint32(1 << 20)
	for range 8 {
		buf := make([]byte, size)
		var need uint32
		err := windows.NtQuerySystemInformation(windows.SystemProcessInformation, unsafe.Pointer(&buf[0]), size, &need)
		if err == nil {
			return buf, nil
		}
		if !errors.Is(err, windows.STATUS_INFO_LENGTH_MISMATCH) {
			return nil, err
		}
		size = max(need, size*2) + 64<<10
	}
	return nil, errors.New("process list kept growing")
}
