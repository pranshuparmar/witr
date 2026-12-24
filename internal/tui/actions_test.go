//go:build !windows

package tui

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"runtime"
	"strings"
	"syscall"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/pranshuparmar/witr/internal/proc"
	"github.com/pranshuparmar/witr/pkg/model"
)

func TestSetNiceRangeGuard(t *testing.T) {
	// Out-of-range values are rejected before any syscall is attempted.
	if err := setNice(os.Getpid(), 100); err == nil {
		t.Error("setNice(+100) should be rejected as out of range")
	}
	if err := setNice(os.Getpid(), -100); err == nil {
		t.Error("setNice(-100) should be rejected as out of range")
	}
}

// startSleeper spawns a long-lived child to receive signals.
func startSleeper(t *testing.T) *exec.Cmd {
	t.Helper()
	c := exec.Command("sleep", "60")
	if err := c.Start(); err != nil {
		t.Skipf("cannot spawn child process: %v", err)
	}
	return c
}

// startReady starts a shell script and waits until it prints a line. The
// shell is killed at the end of the test.
func startReady(t *testing.T, script string) *exec.Cmd {
	t.Helper()
	c := exec.Command("sh", "-c", script)
	out, err := c.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := c.Start(); err != nil {
		t.Skipf("cannot spawn child process: %v", err)
	}
	t.Cleanup(func() { _ = c.Process.Kill() })
	if _, err := out.Read(make([]byte, 6)); err != nil {
		t.Fatal(err)
	}
	return c
}

// defaultSignals has programs the test starts react to a hangup and an
// interrupt also when the tests run where these are ignored (nohup, a shell's
// &): a program inherits what its starter ignores, but not what it handles.
func defaultSignals(t *testing.T) {
	c := make(chan os.Signal, 1)
	signal.Notify(c, syscall.SIGHUP, syscall.SIGINT)
	t.Cleanup(func() { signal.Stop(c) })
}

// waitExit reports whether the child reaps within the timeout (i.e. the signal
// actually terminated it).
func waitExit(c *exec.Cmd, timeout time.Duration) bool {
	done := make(chan struct{})
	go func() { _ = c.Wait(); close(done) }()
	select {
	case <-done:
		return true
	case <-time.After(timeout):
		return false
	}
}

func TestSignalActionsTerminate(t *testing.T) {
	t.Run("SIGTERM exits the process", func(t *testing.T) {
		c := startSleeper(t)
		if err := termProcess(c.Process.Pid); err != nil {
			t.Fatalf("termProcess: %v", err)
		}
		if !waitExit(c, 5*time.Second) {
			_ = c.Process.Kill()
			t.Fatal("process did not exit after SIGTERM")
		}
	})

	t.Run("SIGKILL exits the process", func(t *testing.T) {
		c := startSleeper(t)
		if err := killProcess(c.Process.Pid); err != nil {
			t.Fatalf("killProcess: %v", err)
		}
		if !waitExit(c, 5*time.Second) {
			t.Fatal("process did not exit after SIGKILL")
		}
	})
}

func TestSignalActionsPauseResume(t *testing.T) {
	c := startSleeper(t)
	defer func() {
		_ = c.Process.Kill()
		_ = c.Wait()
	}()

	if err := pauseProcess(c.Process.Pid); err != nil {
		t.Fatalf("pauseProcess: %v", err)
	}
	if !waitForState(c.Process.Pid, 'T', 2*time.Second) {
		t.Error("process did not reach the stopped (T) state after SIGSTOP")
	}
	if err := resumeProcess(c.Process.Pid); err != nil {
		t.Fatalf("resumeProcess: %v", err)
	}
}

func TestSignalDeadProcessErrors(t *testing.T) {
	c := startSleeper(t)
	pid := c.Process.Pid
	_ = c.Process.Kill()
	_ = c.Wait() // reap, so the PID is no longer signalable

	if err := resumeProcess(pid); err == nil {
		t.Error("signalling a reaped PID should fail")
	}
}

// waitForState polls /proc for the given process state on Linux. On other
// platforms it returns true (the /proc check is not meaningful there), so the
// pause assertion is only enforced where it can be observed.
func waitForState(pid int, want byte, timeout time.Duration) bool {
	if runtime.GOOS != "linux" {
		return true
	}
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if data, err := os.ReadFile(fmt.Sprintf("/proc/%d/stat", pid)); err == nil {
			// Format: "pid (comm) state ..."; comm may contain spaces and
			// parens, so the state is the char two positions after the last ')'.
			if i := bytes.LastIndexByte(data, ')'); i >= 0 && i+2 < len(data) && data[i+2] == want {
				return true
			}
		}
		time.Sleep(10 * time.Millisecond)
	}
	return false
}

func readChild(t *testing.T, c *exec.Cmd) model.Process {
	t.Helper()
	p, err := proc.ReadProcess(c.Process.Pid)
	if err != nil {
		t.Skipf("cannot read child process: %v", err)
	}
	return p
}

func TestListActionSignalsCapturedTarget(t *testing.T) {
	target, decoy := startSleeper(t), startSleeper(t)
	defer func() { _ = decoy.Process.Kill() }()

	m := listWith(t, readChild(t, target), readChild(t, decoy))
	m, _ = step(t, m, keyRunes("a"))

	// The rows change under the open menu, leaving the decoy under the cursor.
	m.processes[0], m.processes[1] = m.processes[1], m.processes[0]
	m.filterProcesses()

	m, _ = step(t, m, keyRunes("k"))
	m, _ = step(t, m, keyRunes("y"))

	if !waitExit(target, 5*time.Second) {
		t.Fatal("the process captured when the menu opened should have been killed")
	}
	if waitExit(decoy, 300*time.Millisecond) {
		t.Fatal("the process that moved under the cursor must not be signalled")
	}
	if m.state != stateList || m.actionActive() || !strings.Contains(m.statusMsg, "Signal sent") {
		t.Errorf("state=%v active=%v status=%q, want back on the list with a confirmation", m.state, m.actionActive(), m.statusMsg)
	}
}

func TestListActionRefusesReusedPID(t *testing.T) {
	c := startSleeper(t)
	defer func() { _ = c.Process.Kill() }()

	// The listed start time no longer matches, as if the PID now belongs to
	// a newer process.
	p := readChild(t, c)
	p.StartedAt = p.StartedAt.Add(-time.Hour)

	m := listWith(t, p)
	for _, k := range []string{"a", "k", "y"} {
		m, _ = step(t, m, keyRunes(k))
	}

	if waitExit(c, 300*time.Millisecond) {
		t.Fatal("a process whose identity changed must not be signalled")
	}
	if !strings.Contains(m.statusMsg, "changed since selected") {
		t.Errorf("status = %q, want a PID-changed refusal", m.statusMsg)
	}
}

// A pause, resume or renice from a process's detail view reloads the view, so
// it shows the state the action left the process in.
func TestDetailViewReloadsAfterAction(t *testing.T) {
	c := startSleeper(t)
	defer func() { _ = c.Process.Kill() }()
	p := readChild(t, c)
	m := listWith(t, p)
	m.state = stateDetail
	m.selectedDetail = &model.Result{Process: p}

	act := func(keys ...string) model.Process {
		t.Helper()
		m.openActionMenu(p)
		var cmd tea.Cmd
		for _, k := range keys {
			m, cmd = step(t, m, keyRunes(k))
		}
		if cmd == nil {
			t.Fatalf("%v from the detail view should reload it", keys)
		}
		reply, _ := cmd().(detailReply)
		res, ok := reply.msg.(model.Result)
		if !ok || res.Process.PID != p.PID {
			t.Fatalf("%v: reload returned %T, want the process's report", keys, reply.msg)
		}
		m, _ = step(t, m, reply)
		return m.selectedDetail.Process
	}

	if got := act("p", "y").Health; got != "stopped" {
		t.Errorf("after pause the detail view shows health %q, want stopped", got)
	}
	if got := act("r", "y").Health; got == "stopped" {
		t.Error("after resume the detail view still shows the process as stopped")
	}
	act("n", "1", "0", "enter")

	// From the list there's no detail view to reload.
	l := listWith(t, p)
	l.openActionMenu(p)
	l, _ = step(t, l, keyRunes("p"))
	if _, cmd := step(t, l, keyRunes("y")); cmd != nil {
		t.Error("a pause from the list shouldn't reload a detail view")
	}
	_ = resumeProcess(p.PID)
}

// The menu's h and i send SIGHUP and SIGINT, which only end a program that
// doesn't handle them.
func TestHangupAndInterrupt(t *testing.T) {
	defaultSignals(t)
	for key, sig := range map[string]string{"h": "HUP", "i": "INT"} {
		t.Run(sig, func(t *testing.T) {
			// The shell exits with 7 on the signal alone.
			c := startReady(t, "trap 'exit 7' "+sig+"; echo ready; while :; do sleep 0.05; done")
			m := listWith(t, readChild(t, c))
			var cmd tea.Cmd
			for _, k := range []string{"a", key, "y"} {
				m, cmd = step(t, m, keyRunes(k))
			}
			if !strings.Contains(m.statusMsg, "Signal sent") || cmd == nil {
				t.Errorf("status %q, refreshing %v; want a confirmation and a refresh", m.statusMsg, cmd != nil)
			}
			if !waitExit(c, 5*time.Second) || c.ProcessState.ExitCode() != 7 {
				t.Errorf("the process ended with %v, want its %s handler's exit 7", c.ProcessState, sig)
			}
		})
	}
}

// A signal that ends the process whose detail is open goes back to the list
// and says so, not that something failed, however long the process takes to
// exit.
func TestSignalEndsTheOpenProcess(t *testing.T) {
	defaultSignals(t)
	for name, script := range map[string]string{
		"at once": "echo ready; exec sleep 60",
		"later":   "trap 'sleep 1; exit' INT; echo ready; while :; do sleep 0.05; done",
	} {
		t.Run(name, func(t *testing.T) {
			c := startReady(t, script)
			go func() { _ = c.Wait() }() // reaped as it exits
			p := readChild(t, c)
			m := openedWith(t, listWith(t, p), model.Result{Process: p, Ancestry: []model.Process{p}})
			var cmd tea.Cmd
			for _, k := range []string{"a", "i", "y"} {
				m, cmd = step(t, m, keyRunes(k))
			}
			m, _ = step(t, m, keyRunes("a")) // the menu is open as it exits
			m = runUntil(t, m, cmd, 20*time.Second, func(m MainModel) bool { return m.state == stateList })
			if want := actionTargetLabel(p) + " has exited"; m.statusMsg != want || m.actionActive() {
				t.Errorf("status %q, menu open %v; want %q and no menu", m.statusMsg, m.actionActive(), want)
			}
		})
	}
}

// A process that lives through the signal keeps its view, and nothing looks
// for its exit any more once the view is closed or another signal is sent.
func TestExitWatchEnds(t *testing.T) {
	p := model.Process{PID: os.Getpid(), Command: "server"}
	m := openedWith(t, listWith(t, p), model.Result{Process: p})
	m.exitWatch = 2
	drawn := m.screen

	next, cmd := step(t, m, exitCheck{watch: 2, target: p})
	if cmd == nil || next.state != stateDetail || next.screen != drawn {
		t.Errorf("still running: looks again %v, state %v, drawn again %v", cmd != nil, next.state, next.screen != drawn)
	}
	if next, cmd := step(t, m, exitCheck{watch: 1, target: p, exited: true}); cmd != nil || next.state != stateDetail {
		t.Error("an earlier signal's look isn't dropped")
	}
	m.closeDetail()
	if next, cmd := step(t, m, exitCheck{watch: 2, target: p, exited: true}); cmd != nil || next.statusMsg != "" {
		t.Error("a look for a closed view isn't dropped")
	}
}

// runUntil runs cmd and what follows from it, as the program does, until done.
func runUntil(t *testing.T, m MainModel, cmd tea.Cmd, limit time.Duration, done func(MainModel) bool) MainModel {
	t.Helper()
	msgs := make(chan tea.Msg, 64)
	run := func(cmd tea.Cmd) {
		if cmd != nil {
			go func() { msgs <- cmd() }()
		}
	}
	run(cmd)
	for timeout := time.After(limit); !done(m); {
		select {
		case msg := <-msgs:
			if batch, ok := msg.(tea.BatchMsg); ok {
				for _, c := range batch {
					run(c)
				}
				continue
			}
			var next tea.Cmd
			m, next = step(t, m, msg)
			run(next)
		case <-timeout:
			t.Fatalf("not done after %v: state %v, status %q", limit, m.state, m.statusMsg)
		}
	}
	return m
}
