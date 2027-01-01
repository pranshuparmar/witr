//go:build linux

package target

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

// A comm that is only the main thread's name (Node 24's MainThread) matches
// as the program from argv[0]; any other short comm matches as itself.
func TestProgramNameOfMainThread(t *testing.T) {
	self := strconv.Itoa(os.Getpid())
	if got, want := programNameOf(self, "MainThread"), filepath.Base(os.Args[0]); got != want {
		t.Errorf("programNameOf(self, MainThread) = %q, want %q", got, want)
	}
	if got := programNameOf(self, "bash"); got != "bash" {
		t.Errorf("programNameOf(self, bash) = %q, want bash", got)
	}
	if got := programNameOf("999999999", "MainThread"); got != "MainThread" {
		t.Errorf("programNameOf(gone, MainThread) = %q, want MainThread", got)
	}
}

// --exact finds a process by its whole name and by the name cut at 15
// characters that ps, top and pgrep show (a #! script's, here).
func TestResolveNameExactCutName(t *testing.T) {
	const name = "witr-long-script-name.sh"
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte("#!/bin/sh\nsleep 30\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	c := exec.Command(path)
	c.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	if err := c.Start(); err != nil {
		t.Skipf("cannot run %s: %v", path, err)
	}
	pid := c.Process.Pid
	t.Cleanup(func() { _ = syscall.Kill(-pid, syscall.SIGKILL); _ = c.Wait() })
	for deadline := time.Now().Add(3 * time.Second); ; time.Sleep(20 * time.Millisecond) {
		if b, err := os.ReadFile("/proc/" + strconv.Itoa(pid) + "/cmdline"); err == nil && strings.Contains(string(b), name) {
			break
		}
		if time.Now().After(deadline) {
			t.Skip("the script didn't start")
		}
	}
	for _, q := range []string{name, name[:15], "WITR-LONG-SCRIP"} {
		if pids, err := ResolveName(q, true); err != nil || !slices.Contains(pids, pid) {
			t.Errorf("ResolveName(%q, exact) = %v, %v; want pid %d", q, pids, err, pid)
		}
	}
	if pids, _ := ResolveName(name[:14], true); slices.Contains(pids, pid) {
		t.Errorf("ResolveName(%q, exact) found pid %d, which only begins with it", name[:14], pid)
	}
}

// systemctl takes some names for patterns, which name no service.
func TestServiceNameIsNoPattern(t *testing.T) {
	if _, err := resolveSystemdServiceMainPID("systemd-journald"); err != nil {
		t.Skip(err)
	}
	for _, name := range []string{"systemd-journal[d]", "systemd-journal*", "systemd-journal?"} {
		if pid, err := resolveSystemdServiceMainPID(name); err == nil {
			t.Errorf("%s: found pid %d", name, pid)
		}
	}
}

// A program with a service's other name as an argument isn't the service.
func TestResolveExactAlias(t *testing.T) {
	const alias = "syslog" // rsyslog's, or another's
	service, err := resolveSystemdServiceMainPID(alias)
	if err != nil {
		t.Skip(err)
	}
	startMention(t, alias)
	time.Sleep(50 * time.Millisecond) // a process just forked has its parent's arguments
	if pids, err := resolveExact(alias); err != nil || !slices.Equal(pids, []int{service}) {
		t.Errorf("found %v, %v, want the service's process %d", pids, err, service)
	}
}

// A systemd that hangs doesn't hold a lookup up for good, and an answer counts
// though something still holds the output open.
func TestSystemctlThatHangs(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root runs only a systemctl that is root's")
	}
	defer func(f func() bool) { systemdRuns = f }(systemdRuns)
	systemdRuns = func() bool { return true }
	dir := t.TempDir()
	fake := func(script string) {
		if err := os.WriteFile(filepath.Join(dir, "systemctl"), []byte("#!/bin/sh\n"+script+"\n"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	fake("sleep 3 &\necho 42")
	if pid, err := resolveSystemdServiceMainPID("web"); pid != 42 {
		t.Errorf("found %d, %v; want 42", pid, err)
	}
	fake("exec sleep 30")
	defer func(d time.Duration) { systemctlWait = d }(systemctlWait)
	systemctlWait = 200 * time.Millisecond
	at := time.Now()
	if pid, err := resolveSystemdServiceMainPID("web"); err == nil {
		t.Errorf("found pid %d", pid)
	}
	if list := listUnits("--system"); list != "" {
		t.Errorf("listed %q", list)
	}
	if took := time.Since(at); took > 10*time.Second {
		t.Errorf("took %v", took)
	}
}

// Where systemd doesn't run, as in most containers, its systemctl isn't started
// only to say so.
func TestSystemctlWithoutSystemd(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root runs only a systemctl that is root's")
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "systemctl"), []byte("#!/bin/sh\necho >>"+dir+"/asked\necho 42\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	defer func(f func() bool) { systemdRuns = f }(systemdRuns)
	for _, runs := range []bool{false, true} {
		systemdRuns = func() bool { return runs }
		pid, err := resolveSystemdServiceMainPID("web")
		serviceNames()
		if _, asked := os.Stat(filepath.Join(dir, "asked")); (asked == nil) != runs || (err == nil && pid == 42) != runs {
			t.Errorf("systemd runs %v: pid %d, %v, asked %v", runs, pid, err, asked == nil)
		}
	}
}
