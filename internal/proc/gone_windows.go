//go:build windows

package proc

import (
	"errors"
	"math"
	"syscall"

	"golang.org/x/sys/windows"
)

// stillActive is the exit code Windows reports for a running process.
const stillActive = 259

// processGone reports whether pid no longer exists. ReadProcess only fails on
// Windows when the process has exited: one it can't open still comes back from
// the system snapshot.
func processGone(int) bool { return true }

// Gone reports whether pid no longer names a running process: Windows has no
// process by that ID, or it has exited and only a handle keeps it. It asks
// Windows itself, not the process snapshot, which witr all keeps for its whole
// run. A process that can't be opened for another reason (a protected one)
// exists.
func Gone(pid int) bool {
	if pid <= 0 || uint64(pid) > math.MaxUint32 {
		return true
	}
	h, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, uint32(pid))
	if err != nil {
		return errors.Is(err, windows.ERROR_INVALID_PARAMETER)
	}
	defer func() { _ = windows.CloseHandle(h) }()
	if !isPID(h, pid) {
		return true
	}
	var code uint32
	return windows.GetExitCodeProcess(h, &code) == nil && code != stillActive
}

// isPID reports whether h, opened for pid, is pid's own process. Windows
// ignores a PID's two low bits, so asking for 5 opens process 4, and
// OpenProcess takes only 32 of them, so 2^32+4 opens it too.
func isPID(h windows.Handle, pid int) bool {
	id, err := windows.GetProcessId(h)
	return err != nil || int(id) == pid
}

// processExited reports whether pid has exited even though its process object
// lingers because something still holds a handle to it.
func processExited(pid int) bool {
	h, err := syscall.OpenProcess(PROCESS_QUERY_LIMITED_INFORMATION, false, uint32(pid))
	if err != nil {
		return false
	}
	defer syscall.CloseHandle(h)
	var code uint32
	if err := syscall.GetExitCodeProcess(h, &code); err != nil {
		return false
	}
	return code != stillActive
}
