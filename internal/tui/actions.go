//go:build !windows

package tui

import (
	"fmt"
	"os"
	"syscall"
	"time"

	"github.com/pranshuparmar/witr/internal/proc"
)

const actionsSupported = true

// signalsSupported says the system has the hangup and interrupt signals.
const signalsSupported = true

// terminateNote is added to the Terminate prompt; SIGTERM needs no note.
const terminateNote = ""

func killProcess(pid int) error { return sendSignal(pid, syscall.SIGKILL) }
func termProcess(pid int) error { return sendSignal(pid, syscall.SIGTERM) }

func hangupProcess(pid int) error    { return sendSignal(pid, syscall.SIGHUP) }
func interruptProcess(pid int) error { return sendSignal(pid, syscall.SIGINT) }

// consoleHost is Windows' console host process; a Unix terminal has none.
func consoleHost() int { return 0 }

// pauseProcess stops pid. The process stops asynchronously, after the signal
// is sent; as on Windows, it waits briefly for that, so what witr shows next
// reflects the pause.
func pauseProcess(pid int) error {
	if err := sendSignal(pid, syscall.SIGSTOP); err != nil {
		return err
	}
	waitStopped(pid, true)
	return nil
}

// resumeProcess continues pid, waiting briefly until it no longer reads as
// stopped.
func resumeProcess(pid int) error {
	if err := sendSignal(pid, syscall.SIGCONT); err != nil {
		return err
	}
	waitStopped(pid, false)
	return nil
}

// waitStopped waits up to half a second for pid's stopped state to be want.
func waitStopped(pid int, want bool) {
	for deadline := time.Now().Add(500 * time.Millisecond); proc.Stopped(pid) != want && time.Now().Before(deadline); {
		time.Sleep(10 * time.Millisecond)
	}
}

func sendSignal(pid int, sig syscall.Signal) error {
	p, err := os.FindProcess(pid)
	if err != nil {
		return fmt.Errorf("process %d not found: %w", pid, err)
	}
	if err := p.Signal(sig); err != nil {
		return fmt.Errorf("signal %v to PID %d failed: %w", sig, pid, err)
	}
	return nil
}

// actionDone is the status line after an action succeeds.
func actionDone(_ actionKind, label string) string { return "Signal sent to " + label }

// reniceDone is the status line after a renice succeeds.
func reniceDone(label string, nice int) string {
	return fmt.Sprintf("%s reniced to %d", label, nice)
}

// sets the scheduling priority (nice value) for the given PID.
func setNice(pid, value int) error {
	if value < -20 || value > 19 {
		return fmt.Errorf("nice value %d out of range (−20…19)", value)
	}
	if err := syscall.Setpriority(syscall.PRIO_PROCESS, pid, value); err != nil {
		return fmt.Errorf("renice PID %d to %d failed: %w", pid, value, err)
	}
	return nil
}
