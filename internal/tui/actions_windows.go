//go:build windows

package tui

import (
	"errors"
	"fmt"
	"sync"
	"time"
	"unsafe"

	"github.com/pranshuparmar/witr/internal/proc"
	"golang.org/x/sys/windows"
)

const actionsSupported = true

// signalsSupported: Windows has no hangup or interrupt that one process can
// send another, so the menu doesn't offer them.
const signalsSupported = false

// terminateNote is added to the Terminate prompt: Windows has no signal a
// process can handle to shut down cleanly, so Terminate ends it like Kill.
const terminateNote = " (same as kill on Windows)"

// stillActive is the exit code GetExitCodeProcess reports while a process runs.
const stillActive = 259

// maxResumes bounds how many stacked suspensions Resume undoes.
const maxResumes = 64

// pauseRounds bounds how many times Pause suspends a process whose new
// threads escaped the last suspension, waiting pauseRoundWait each time.
const (
	pauseRounds    = 5
	pauseRoundWait = 100 * time.Millisecond
)

// suspendsIssued counts, per PID, the suspensions Pause stacked and Resume
// hasn't undone yet. A thread waiting in the kernel takes each suspension
// but may never show the suspended state, so Resume undoes at least these.
var suspendsIssued = struct {
	sync.Mutex
	n map[int]int
}{n: map[int]int{}}

func addSuspends(pid, n int) {
	suspendsIssued.Lock()
	suspendsIssued.n[pid] += n
	suspendsIssued.Unlock()
}

func takeSuspends(pid int) int {
	suspendsIssued.Lock()
	defer suspendsIssued.Unlock()
	n := suspendsIssued.n[pid]
	delete(suspendsIssued.n, pid)
	return n
}

// someThreadSuspended is replaced by a test, to hide a suspended thread.
var someThreadSuspended = proc.SomeThreadSuspended

// NtSuspendProcess and NtResumeProcess are ntdll exports; Windows has no
// documented API to suspend or resume every thread of another process.
var (
	ntdll                = windows.NewLazySystemDLL("ntdll.dll")
	procNtSuspendProcess = ntdll.NewProc("NtSuspendProcess")
	procNtResumeProcess  = ntdll.NewProc("NtResumeProcess")
)

func killProcess(pid int) error { return terminate(pid) }
func termProcess(pid int) error { return terminate(pid) }

func hangupProcess(int) error    { return errors.ErrUnsupported }
func interruptProcess(int) error { return errors.ErrUnsupported }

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

// errCritical refuses an action that would take the whole system down.
var errCritical = errors.New("it's critical to Windows, which would crash")

// critical reports whether Windows stops with a blue screen when the process
// ends (csrss, some service hosts): Windows marks those itself. A variable for
// tests.
var critical = func(h windows.Handle) bool {
	var marked uint32
	err := windows.NtQueryInformationProcess(h, windows.ProcessBreakOnTermination,
		unsafe.Pointer(&marked), uint32(unsafe.Sizeof(marked)), nil)
	return err == nil && marked != 0
}

func terminate(pid int) error {
	return withLiveProcess(pid, windows.PROCESS_TERMINATE, func(h windows.Handle) error {
		if critical(h) {
			return fmt.Errorf("PID %d can't be ended: %w", pid, errCritical)
		}
		if err := windows.TerminateProcess(h, 1); err != nil {
			return fmt.Errorf("terminating PID %d failed: %w", pid, err)
		}
		takeSuspends(pid)
		return nil
	})
}

// pauseProcess suspends every thread of pid. A process that is already
// suspended is left alone: suspensions stack on Windows, and one Resume should
// undo a Pause, as SIGCONT undoes any number of SIGSTOPs on Unix.
//
// NtSuspendProcess suspends the threads that exist when it runs, so a thread
// the process starts meanwhile (a thread pool's new worker) keeps running.
// While one does, the process is suspended again: the threads already
// suspended stack another suspension, which Resume undoes too.
func pauseProcess(pid int) error {
	return withLiveProcess(pid, windows.PROCESS_SUSPEND_RESUME, func(h windows.Handle) error {
		if critical(h) {
			return fmt.Errorf("PID %d can't be paused: %w", pid, errCritical)
		}
		if proc.Suspended(pid) {
			return nil
		}
		defer proc.ForgetSuspended()
		for range pauseRounds {
			if err := ntCall(procNtSuspendProcess, h, pid); err != nil {
				return err
			}
			addSuspends(pid, 1)
			// Threads reach the suspended state asynchronously; wait briefly
			// so what witr shows next reflects the pause.
			for deadline := time.Now().Add(pauseRoundWait); time.Now().Before(deadline); time.Sleep(10 * time.Millisecond) {
				if proc.Suspended(pid) {
					return nil
				}
			}
		}
		return nil
	})
}

// resumeProcess resumes pid until none of its threads is suspended, which also
// undoes suspensions stacked by other tools, as SIGCONT does, and at least as
// many times as Pause suspended it. Resuming a thread that isn't suspended
// does nothing.
func resumeProcess(pid int) error {
	return withLiveProcess(pid, windows.PROCESS_SUSPEND_RESUME, func(h windows.Handle) error {
		issued := takeSuspends(pid)
		limit := max(maxResumes, issued)
		for i := range limit {
			if err := ntCall(procNtResumeProcess, h, pid); err != nil {
				return err
			}
			if i+1 < issued {
				continue
			}
			if !someThreadSuspended(pid) {
				proc.ForgetSuspended()
				return nil
			}
			time.Sleep(10 * time.Millisecond)
		}
		return fmt.Errorf("PID %d is still suspended after %d resumes", pid, limit)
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
