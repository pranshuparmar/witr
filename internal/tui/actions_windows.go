//go:build windows

package tui

import (
	"fmt"
	"time"
	"unsafe"

	"github.com/pranshuparmar/witr/internal/proc"
	"golang.org/x/sys/windows"
)

const actionsSupported = true

// terminateNote is added to the Terminate prompt: Windows has no signal a
// process can handle to shut down cleanly, so Terminate ends it like Kill.
const terminateNote = " (same as kill on Windows)"

// stillActive is the exit code GetExitCodeProcess reports while a process runs.
const stillActive = 259

// maxResumes bounds how many stacked suspensions Resume undoes.
const maxResumes = 64

// NtSuspendProcess and NtResumeProcess are ntdll exports; Windows has no
// documented API to suspend or resume every thread of another process.
var (
	ntdll                = windows.NewLazySystemDLL("ntdll.dll")
	procNtSuspendProcess = ntdll.NewProc("NtSuspendProcess")
	procNtResumeProcess  = ntdll.NewProc("NtResumeProcess")
)

func killProcess(pid int) error { return terminate(pid) }
func termProcess(pid int) error { return terminate(pid) }

// consoleHost returns the PID of the process that hosts witr's console, as
// Windows records it for the process; 0 when witr has no console or Windows
// doesn't say. The value's low two bits are flags, not part of the PID.
func consoleHost() int {
	var host uintptr
	if windows.NtQueryInformationProcess(windows.CurrentProcess(), windows.ProcessConsoleHostProcess,
		unsafe.Pointer(&host), uint32(unsafe.Sizeof(host)), nil) != nil {
		return 0
	}
	return int(host &^ 3)
}

func terminate(pid int) error {
	return withLiveProcess(pid, windows.PROCESS_TERMINATE, func(h windows.Handle) error {
		if err := windows.TerminateProcess(h, 1); err != nil {
			return fmt.Errorf("terminating PID %d failed: %w", pid, err)
		}
		return nil
	})
}

// pauseProcess suspends every thread of pid. A process that is already
// suspended is left alone: suspensions stack on Windows, and one Resume should
// undo a Pause, as SIGCONT undoes any number of SIGSTOPs on Unix.
func pauseProcess(pid int) error {
	return withLiveProcess(pid, windows.PROCESS_SUSPEND_RESUME, func(h windows.Handle) error {
		if proc.Suspended(pid) {
			return nil
		}
		if err := ntCall(procNtSuspendProcess, h, pid); err != nil {
			return err
		}
		// Threads reach the suspended state asynchronously; wait briefly so
		// what witr shows next reflects the pause.
		for deadline := time.Now().Add(500 * time.Millisecond); !proc.Suspended(pid) && time.Now().Before(deadline); {
			time.Sleep(10 * time.Millisecond)
		}
		proc.ForgetSuspended()
		return nil
	})
}

// resumeProcess resumes pid until none of its threads is suspended, which also
// undoes suspensions stacked by other tools, as SIGCONT does.
func resumeProcess(pid int) error {
	return withLiveProcess(pid, windows.PROCESS_SUSPEND_RESUME, func(h windows.Handle) error {
		for range maxResumes {
			if err := ntCall(procNtResumeProcess, h, pid); err != nil {
				return err
			}
			if !proc.SomeThreadSuspended(pid) {
				proc.ForgetSuspended()
				return nil
			}
			time.Sleep(10 * time.Millisecond)
		}
		return fmt.Errorf("PID %d is still suspended after %d resumes", pid, maxResumes)
	})
}

func ntCall(p *windows.LazyProc, h windows.Handle, pid int) error {
	if r, _, _ := p.Call(uintptr(h)); r != 0 {
		return fmt.Errorf("%s on PID %d failed: %w", p.Name, pid, windows.NTStatus(r))
	}
	return nil
}

// setNice maps the nice value onto a Windows priority class.
func setNice(pid, value int) error {
	if value < -20 || value > 19 {
		return fmt.Errorf("nice value %d out of range (−20…19)", value)
	}
	return withLiveProcess(pid, windows.PROCESS_SET_INFORMATION, func(h windows.Handle) error {
		if err := windows.SetPriorityClass(h, priorityClass(value)); err != nil {
			return fmt.Errorf("renice PID %d to %d failed: %w", pid, value, err)
		}
		return nil
	})
}

// priorityClass maps a nice value onto a priority class. Realtime is never
// used: it can starve the rest of the system, and no nice value asks for it.
func priorityClass(nice int) uint32 {
	switch {
	case nice <= -10:
		return windows.HIGH_PRIORITY_CLASS
	case nice < 0:
		return windows.ABOVE_NORMAL_PRIORITY_CLASS
	case nice == 0:
		return windows.NORMAL_PRIORITY_CLASS
	case nice <= 10:
		return windows.BELOW_NORMAL_PRIORITY_CLASS
	default:
		return windows.IDLE_PRIORITY_CLASS
	}
}

func priorityName(nice int) string {
	switch priorityClass(nice) {
	case windows.HIGH_PRIORITY_CLASS:
		return "high"
	case windows.ABOVE_NORMAL_PRIORITY_CLASS:
		return "above normal"
	case windows.BELOW_NORMAL_PRIORITY_CLASS:
		return "below normal"
	case windows.IDLE_PRIORITY_CLASS:
		return "idle"
	default:
		return "normal"
	}
}

// withLiveProcess opens pid and runs fn, refusing a process that has already
// exited: its process object outlives it while any handle stays open, and
// acting on it should fail as signalling a reaped PID does on Unix.
func withLiveProcess(pid int, access uint32, fn func(windows.Handle) error) error {
	h, err := windows.OpenProcess(access|windows.PROCESS_QUERY_LIMITED_INFORMATION, false, uint32(pid))
	if err != nil {
		return fmt.Errorf("opening PID %d failed: %w", pid, err)
	}
	defer func() { _ = windows.CloseHandle(h) }()
	var code uint32
	if err := windows.GetExitCodeProcess(h, &code); err != nil {
		return fmt.Errorf("reading the state of PID %d failed: %w", pid, err)
	}
	if code != stillActive {
		return fmt.Errorf("PID %d has already exited", pid)
	}
	return fn(h)
}

// actionDone is the status line after an action succeeds.
func actionDone(a actionKind, label string) string {
	switch a {
	case actionPause:
		return "Paused " + label
	case actionResume:
		return "Resumed " + label
	default:
		return "Terminated " + label
	}
}

// reniceDone is the status line after a renice succeeds.
func reniceDone(label string, nice int) string {
	return fmt.Sprintf("%s set to %s priority (nice %d)", label, priorityName(nice), nice)
}
