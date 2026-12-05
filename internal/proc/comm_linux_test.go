//go:build linux

package proc

import (
	"os"
	"os/exec"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/pranshuparmar/witr/pkg/model"
)

func TestProgramComm(t *testing.T) {
	for _, tt := range []struct{ comm, argv0, want string }{
		{"MainThread", "node", "node"},
		{"MainThread", "/usr/local/bin/node", "node"},
		{"MainThread", "", "MainThread"},
		{"MainThread", "/usr/bin/", "MainThread"},
		{"nginx", "/usr/sbin/nginx", "nginx"},
		{"python3", "/usr/bin/python3.12", "python3"},
		{"mainthread", "node", "mainthread"},
	} {
		if got := ProgramComm(tt.comm, tt.argv0); got != tt.want {
			t.Errorf("ProgramComm(%q, %q) = %q, want %q", tt.comm, tt.argv0, got, tt.want)
		}
	}
}

// startMainThreadNamed runs a shell that names its main thread MainThread, as
// Node 24 does, and returns its PID.
func startMainThreadNamed(t *testing.T) int {
	t.Helper()
	c := exec.Command("sh", "-c", "printf MainThread > /proc/$$/comm; sleep 30; :")
	c.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	if err := c.Start(); err != nil {
		t.Skipf("cannot spawn child: %v", err)
	}
	pid := c.Process.Pid
	t.Cleanup(func() { _ = syscall.Kill(-pid, syscall.SIGKILL); _ = c.Wait() })
	for deadline := time.Now().Add(3 * time.Second); time.Now().Before(deadline); time.Sleep(20 * time.Millisecond) {
		if b, err := os.ReadFile("/proc/" + strconv.Itoa(pid) + "/comm"); err == nil && strings.TrimSpace(string(b)) == "MainThread" {
			return pid
		}
	}
	t.Skip("the shell couldn't rename its main thread")
	return 0
}

// A process whose main thread is named MainThread is named after its program
// in the report, the TUI's list, the snapshot (children, witr all) and the
// Locks tab.
func TestMainThreadNamedProcess(t *testing.T) {
	pid := startMainThreadNamed(t)

	if p, err := ReadProcess(pid); err != nil {
		t.Fatalf("ReadProcess: %v", err)
	} else if p.Command != "sh" {
		t.Errorf("ReadProcess Command = %q, want sh", p.Command)
	}
	if name := lockProcessName(pid, map[int]string{}); name != "sh" {
		t.Errorf("lockProcessName = %q, want sh", name)
	}
	for name, list := range map[string]func() ([]model.Process, error){
		"ListProcesses":       ListProcesses,
		"ListProcessSnapshot": ListProcessSnapshot,
	} {
		procs, err := list()
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		found := false
		for _, p := range procs {
			if p.PID == pid {
				found = true
				if p.Command != "sh" {
					t.Errorf("%s Command = %q, want sh", name, p.Command)
				}
			}
		}
		if !found {
			t.Errorf("%s doesn't list pid %d", name, pid)
		}
	}
}
