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
