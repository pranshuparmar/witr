//go:build windows

package tui

import (
	"errors"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
	"unsafe"

	tea "charm.land/bubbletea/v2"
	"github.com/pranshuparmar/witr/internal/proc"
	"github.com/pranshuparmar/witr/pkg/model"
	"golang.org/x/sys/windows"
)

// startPing starts a long-lived child process to act on.
func startPing(t *testing.T) *exec.Cmd {
	t.Helper()
	c := exec.Command("ping", "-n", "60", "127.0.0.1")
	if err := c.Start(); err != nil {
		t.Skipf("can't start ping: %v", err)
	}
	t.Cleanup(func() {
		_ = c.Process.Kill()
		_ = c.Wait()
	})
	return c
}

// consoleHost names the process hosting the test's console: conhost.exe, or
// OpenConsole.exe in a Windows Terminal tab.
func TestConsoleHost(t *testing.T) {
	host := consoleHost()
	if host == 0 {
		t.Skip("the test has no console")
	}
	p, err := proc.ReadProcess(host)
	if err != nil {
		t.Fatalf("console host %d: %v", host, err)
	}
	if name := strings.ToLower(p.Command); name != "conhost.exe" && name != "openconsole.exe" {
		t.Errorf("console host %d is %q, want conhost.exe or OpenConsole.exe", host, p.Command)
	}
}

// openHandle keeps pid's process object, and so its PID, from being reused
// while a test looks at it.
func openHandle(t *testing.T, pid int, access uint32) windows.Handle {
	t.Helper()
	h, err := windows.OpenProcess(access, false, uint32(pid))
	if err != nil {
		t.Fatalf("OpenProcess(%d): %v", pid, err)
	}
	t.Cleanup(func() { _ = windows.CloseHandle(h) })
	return h
}

// waitSuspended polls, since threads change state asynchronously.
func waitSuspended(pid int, want bool) bool {
	for deadline := time.Now().Add(3 * time.Second); time.Now().Before(deadline); time.Sleep(50 * time.Millisecond) {
		if proc.Suspended(pid) == want {
			return true
		}
	}
	return false
}

func TestWindowsSetNiceRangeGuard(t *testing.T) {
	for _, v := range []int{100, -100, 20, -21} {
		if err := setNice(os.Getpid(), v); err == nil {
			t.Errorf("setNice(%d) should be rejected as out of range", v)
		}
	}
}

func TestWindowsKillAndTerminate(t *testing.T) {
	for name, act := range map[string]func(int) error{"kill": killProcess, "terminate": termProcess} {
		c := startPing(t)
		h := openHandle(t, c.Process.Pid, windows.SYNCHRONIZE)
		if err := act(c.Process.Pid); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		// TerminateProcess returns before the process has fully exited.
		if ev, err := windows.WaitForSingleObject(h, 5000); err != nil || ev != windows.WAIT_OBJECT_0 {
			t.Errorf("%s: process still running (wait = %#x, %v)", name, ev, err)
		}
	}
}

// A process Windows can't run without is neither ended nor paused: as
// administrator witr can open some of them, and the system would crash.
func TestWindowsCriticalProcessesAreRefused(t *testing.T) {
	pid := startPing(t).Process.Pid

	old := critical
	defer func() { critical = old }()
	if err := withLiveProcess(pid, 0, func(h windows.Handle) error {
		if critical(h) {
			t.Error("an ordinary process counts as critical")
		}
		// Windows does answer, so false isn't a question that failed.
		var marked uint32
		return windows.NtQueryInformationProcess(h, windows.ProcessBreakOnTermination,
			unsafe.Pointer(&marked), uint32(unsafe.Sizeof(marked)), nil)
	}); err != nil {
		t.Fatal(err)
	}
	critical = func(windows.Handle) bool { return true }
	for name, act := range map[string]func(int) error{"kill": killProcess, "terminate": termProcess, "pause": pauseProcess} {
		if err := act(pid); !errors.Is(err, errCritical) {
			t.Errorf("%s of a critical process: %v, want it refused", name, err)
		}
	}
	if proc.Gone(pid) || proc.Suspended(pid) {
		t.Error("a refused action reached the process")
	}

	// Windows marks its session processes; only an administrator can ask.
	proc.UseFullAccess()
	list, err := proc.ListAll()
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range list {
		if !strings.EqualFold(p.Command, "csrss.exe") {
			continue
		}
		if err := withLiveProcess(p.PID, 0, func(h windows.Handle) error {
			if !old(h) {
				t.Errorf("csrss.exe (pid %d) doesn't count as critical", p.PID)
			}
			return nil
		}); err != nil {
			t.Logf("csrss.exe: %v", err)
		}
	}
}

func TestWindowsPauseResume(t *testing.T) {
	c := startPing(t)
	pid := c.Process.Pid

	if err := pauseProcess(pid); err != nil {
		t.Fatalf("pause: %v", err)
	}
	if !waitSuspended(pid, true) {
		t.Fatal("pause didn't suspend the process")
	}
	// A second Pause must not stack, so one Resume brings it back.
	if err := pauseProcess(pid); err != nil {
		t.Fatalf("second pause: %v", err)
	}
	if err := resumeProcess(pid); err != nil {
		t.Fatalf("resume: %v", err)
	}
	if !waitSuspended(pid, false) {
		t.Fatal("one resume after two pauses left the process suspended")
	}

	// Suspensions stacked by another tool are undone by one Resume too. The
	// stack starts with a Pause, which suspends the threads ping starts
	// meanwhile; a bare NtSuspendProcess can miss one.
	if err := pauseProcess(pid); err != nil {
		t.Fatalf("pause: %v", err)
	}
	if !waitSuspended(pid, true) {
		t.Fatal("pause didn't suspend the process")
	}
	h := openHandle(t, pid, windows.PROCESS_SUSPEND_RESUME)
	for range 2 {
		if err := ntCall(procNtSuspendProcess, h, pid); err != nil {
			t.Fatalf("NtSuspendProcess: %v", err)
		}
	}
	if err := resumeProcess(pid); err != nil {
		t.Fatalf("resume after three suspensions: %v", err)
	}
	if !waitSuspended(pid, false) {
		t.Error("resume left a process suspended three times still suspended")
	}
}

// Resume undoes every suspension Pause issued, even when no thread shows the
// suspended state, as one waiting in the kernel may not.
func TestWindowsResumeUndoesEveryPauseRound(t *testing.T) {
	c := startPing(t)
	pid := c.Process.Pid
	if err := pauseProcess(pid); err != nil {
		t.Fatalf("pause: %v", err)
	}
	// Two more rounds, as Pause makes while a thread seems to run.
	h := openHandle(t, pid, windows.PROCESS_SUSPEND_RESUME)
	for range 2 {
		if err := ntCall(procNtSuspendProcess, h, pid); err != nil {
			t.Fatalf("NtSuspendProcess: %v", err)
		}
		addSuspends(pid, 1)
	}
	if !waitSuspended(pid, true) {
		t.Fatal("pause didn't suspend the process")
	}

	someThreadSuspended = func(int) bool { return false }
	t.Cleanup(func() { someThreadSuspended = proc.SomeThreadSuspended })
	if err := resumeProcess(pid); err != nil {
		t.Fatalf("resume: %v", err)
	}
	for deadline := time.Now().Add(3 * time.Second); proc.SomeThreadSuspended(pid); time.Sleep(50 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatal("resume left a thread suspended")
		}
	}
	if n := takeSuspends(pid); n != 0 {
		t.Errorf("%d suspensions still counted after Resume", n)
	}
}

// Suspensions stacked unevenly (one thread suspended once more than the
// rest) are all undone by one Resume, not just until one thread runs.
func TestWindowsResumeUndoesUnevenSuspensions(t *testing.T) {
	c := startPing(t)
	pid := c.Process.Pid

	var ids []uint32
	for deadline := time.Now().Add(2 * time.Second); len(ids) < 2 && time.Now().Before(deadline); time.Sleep(20 * time.Millisecond) {
		snap, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPTHREAD, 0)
		if err != nil {
			t.Fatalf("CreateToolhelp32Snapshot: %v", err)
		}
		ids = ids[:0]
		te := windows.ThreadEntry32{Size: uint32(unsafe.Sizeof(windows.ThreadEntry32{}))}
		for err = windows.Thread32First(snap, &te); err == nil; err = windows.Thread32Next(snap, &te) {
			if te.OwnerProcessID == uint32(pid) {
				ids = append(ids, te.ThreadID)
			}
		}
		_ = windows.CloseHandle(snap)
	}
	if len(ids) < 2 {
		t.Skipf("ping has %d thread(s); the test needs two", len(ids))
	}
	th, err := windows.OpenThread(windows.THREAD_SUSPEND_RESUME, false, ids[0])
	if err != nil {
		t.Fatalf("OpenThread: %v", err)
	}
	t.Cleanup(func() { _ = windows.CloseHandle(th) })

	if err := pauseProcess(pid); err != nil {
		t.Fatalf("pause: %v", err)
	}
	suspendThread := windows.NewLazySystemDLL("kernel32.dll").NewProc("SuspendThread")
	if r, _, err := suspendThread.Call(uintptr(th)); r == 0xFFFFFFFF {
		t.Fatalf("SuspendThread: %v", err)
	}
	if !waitSuspended(pid, true) {
		t.Fatal("the process didn't reach the suspended state")
	}
	if err := resumeProcess(pid); err != nil {
		t.Fatalf("resume: %v", err)
	}
	for deadline := time.Now().Add(3 * time.Second); proc.SomeThreadSuspended(pid); time.Sleep(50 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatal("resume left a thread suspended")
		}
	}
}

func TestWindowsSetNiceMapsToPriorityClass(t *testing.T) {
	c := startPing(t)
	h := openHandle(t, c.Process.Pid, windows.PROCESS_QUERY_LIMITED_INFORMATION)
	for _, tt := range []struct {
		nice int
		want uint32
	}{
		{-15, windows.HIGH_PRIORITY_CLASS},
		{-5, windows.ABOVE_NORMAL_PRIORITY_CLASS},
		{0, windows.NORMAL_PRIORITY_CLASS},
		{5, windows.BELOW_NORMAL_PRIORITY_CLASS},
		{15, windows.IDLE_PRIORITY_CLASS},
	} {
		if err := setNice(c.Process.Pid, tt.nice); err != nil {
			t.Fatalf("setNice(%d): %v", tt.nice, err)
		}
		if got, err := windows.GetPriorityClass(h); err != nil || got != tt.want {
			t.Errorf("nice %d: priority class = %#x (%v), want %#x", tt.nice, got, err, tt.want)
		}
	}
}

func TestWindowsActionsRefuseExitedProcess(t *testing.T) {
	c := startPing(t)
	pid := c.Process.Pid
	h := openHandle(t, pid, windows.SYNCHRONIZE|windows.PROCESS_TERMINATE)
	if err := windows.TerminateProcess(h, 1); err != nil {
		t.Fatalf("TerminateProcess: %v", err)
	}
	if ev, err := windows.WaitForSingleObject(h, 5000); err != nil || ev != windows.WAIT_OBJECT_0 {
		t.Fatalf("process didn't exit (wait = %#x, %v)", ev, err)
	}

	for name, act := range map[string]func() error{
		"kill":      func() error { return killProcess(pid) },
		"terminate": func() error { return termProcess(pid) },
		"pause":     func() error { return pauseProcess(pid) },
		"resume":    func() error { return resumeProcess(pid) },
		"renice":    func() error { return setNice(pid, 5) },
	} {
		if err := act(); err == nil || !strings.Contains(err.Error(), "has already exited") {
			t.Errorf("%s on an exited process: err = %v, want \"has already exited\"", name, err)
		}
	}
}

// Pausing from the detail view reloads it showing the process as stopped, and
// resuming clears that, despite the cached suspended snapshot.
func TestWindowsDetailViewReloadsAfterPauseAndResume(t *testing.T) {
	c := startPing(t)
	p, err := proc.ReadProcess(c.Process.Pid)
	if err != nil {
		t.Skipf("can't read ping: %v", err)
	}
	m, _ := step(t, InitialModel("test"), tea.WindowSizeMsg{Width: 160, Height: 40})
	m.processes = []model.Process{p}
	m.filterProcesses()
	m.state = stateDetail
	m.selectedDetail = &model.Result{Process: p}

	act := func(key string) string {
		t.Helper()
		m.openActionMenu(p)
		m, _ = step(t, m, keyRunes(key))
		var cmd tea.Cmd
		m, cmd = step(t, m, keyRunes("y"))
		if cmd == nil {
			t.Fatalf("%s from the detail view should reload it", key)
		}
		reply, _ := cmd().(detailReply)
		if _, ok := reply.msg.(model.Result); !ok {
			t.Fatalf("%s: reload returned %T, want the process's report", key, reply.msg)
		}
		m, _ = step(t, m, reply)
		return m.selectedDetail.Process.Health
	}
	if got := act("p"); got != "stopped" {
		t.Errorf("after pause the detail view shows health %q, want stopped", got)
	}
	if got := act("r"); got == "stopped" {
		t.Error("after resume the detail view still shows the process as stopped")
	}
}
