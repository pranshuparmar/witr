//go:build windows

package proc

import (
	"errors"
	"unsafe"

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

// suspendedPIDs lists the processes whose threads are all suspended, which is
// when Task Manager shows a process as "Suspended". It comes from the process
// snapshot's read, so the CLI and the TUI list share it. The map must not be
// modified.
func suspendedPIDs() map[int]bool {
	s, err := cachedSystemProcesses()
	if err != nil {
		return map[int]bool{}
	}
	return s.suspended
}

// ForgetSuspended drops the cached process list, so the next read sees a
// change witr itself just made.
func ForgetSuspended() {
	snapshotCacheMu.Lock()
	snapshotCache = nil
	snapshotCacheMu.Unlock()
}

// Suspended reports whether every thread of pid is suspended right now,
// bypassing the cache.
func Suspended(pid int) bool {
	s, err := readSystemProcesses()
	return err == nil && s.suspended[pid]
}

// SomeThreadSuspended reports whether any thread of pid is suspended right
// now, bypassing the cache. Suspensions can stack unevenly, so one Resume can
// leave a thread suspended while the others run.
func SomeThreadSuspended(pid int) bool {
	s, err := readSystemProcesses()
	return err == nil && s.someSuspended[pid]
}

// suspendedThreads counts the suspended threads among the thread entries that
// follow a process entry.
func suspendedThreads(entry []byte, threads uint32) int {
	base := unsafe.Sizeof(windows.SYSTEM_PROCESS_INFORMATION{})
	if uintptr(len(entry)) < base+uintptr(threads)*threadEntrySize {
		return 0
	}
	n := 0
	for i := uintptr(0); i < uintptr(threads); i++ {
		t := (*systemThreadInformation)(unsafe.Pointer(&entry[base+i*threadEntrySize]))
		if t.ThreadState == threadStateWaiting && t.WaitReason == waitReasonSuspended {
			n++
		}
	}
	return n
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
