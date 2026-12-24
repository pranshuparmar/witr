//go:build linux

package proc

import (
	"os"
	"os/exec"
	"path/filepath"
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

// A comm the kernel cut at 15 characters reads as the whole name it begins
// in the command line: argv[0]'s program, a #! script an interpreter runs,
// or the first word of a title written over argv.
func TestFullComm(t *testing.T) {
	for _, tt := range []struct{ comm, cmdline, want string }{
		{"networkd-dispat", "/usr/bin/python3\x00/usr/bin/networkd-dispatcher\x00--run-startup-triggers", "networkd-dispatcher"},
		{"systemd-resolve", "/usr/lib/systemd/systemd-resolved", "systemd-resolved"},
		{"my-long-daemon-", "my-long-daemon-name: worker process", "my-long-daemon-name"},
		{"unattended-upgr", "/usr/bin/python3\x00/usr/share/unattended-upgrades/unattended-upgrade-shutdown\x00--wait-for-signal", "unattended-upgrade-shutdown"},
		{"kworker/0:1-eve", "", "kworker/0:1-eve"},
		{"renamed-by-prct", "/usr/bin/app\x00--flag", "renamed-by-prct"},
		{"bash", "/usr/bin/bash-static-long-name", "bash"},
		{"consul-template", "consul-template\x00-config=/etc/consul-template.d/consul-template.hcl", "consul-template"},
		{"mysqld_exporter", "/usr/local/bin/mysqld_exporter\x00--config.my-cnf=/etc/mysqld_exporter.cnf", "mysqld_exporter"},
		{"fail2ban-server", "/usr/bin/python3\x00/usr/bin/fail2ban-server\x00-p\x00/run/fail2ban-server.pid\x00start", "fail2ban-server"},
		{"MainThread", "/usr/local/bin/node\x00server.js", "node"},
	} {
		if got := FullComm(tt.comm, []byte(tt.cmdline)); got != tt.want {
			t.Errorf("FullComm(%q, %q) = %q, want %q", tt.comm, tt.cmdline, got, tt.want)
		}
	}
}

// startLongScript runs a #! script whose name is longer than comm keeps and
// returns its PID: the kernel names it after the script, cut at 15
// characters, and its command line is the interpreter's.
func startLongScript(t *testing.T) (int, string) {
	t.Helper()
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
	for deadline := time.Now().Add(3 * time.Second); time.Now().Before(deadline); time.Sleep(20 * time.Millisecond) {
		if b, err := os.ReadFile("/proc/" + strconv.Itoa(pid) + "/cmdline"); err == nil && strings.Contains(string(b), name) {
			return pid, name
		}
	}
	t.Skip("the script didn't start")
	return 0, ""
}

// A #! script's long name is whole in the report, the TUI's list and the
// snapshot that names --tree's children, so they agree.
func TestLongScriptName(t *testing.T) {
	pid, name := startLongScript(t)
	if p, err := ReadProcess(pid); err != nil || p.Command != name {
		t.Errorf("ReadProcess = %q, %v; want %q", p.Command, err, name)
	}
	for list, fn := range map[string]func() ([]model.Process, error){"ListProcesses": ListProcesses, "ListProcessSnapshot": ListProcessSnapshot} {
		procs, err := fn()
		if err != nil {
			t.Fatal(err)
		}
		for _, p := range procs {
			if p.PID == pid && p.Command != name {
				t.Errorf("%s Command = %q, want %q", list, p.Command, name)
			}
		}
	}
}
