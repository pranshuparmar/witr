//go:build freebsd

package proc

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

// The TUI's list names a process and shows its command line as the report
// does: a shebang script, a long command line and one with control
// characters look the same in both.
func TestListProcessesMatchesReadProcess(t *testing.T) {
	script := filepath.Join(t.TempDir(), "witre2e-script")
	if err := os.WriteFile(script, []byte("#!/bin/sh\n/bin/sleep 30\n:\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	long := strings.Repeat("a", 3000)
	cmds := map[string]*exec.Cmd{
		"shebang script":    exec.Command(script),
		"long command line": exec.Command("/bin/sh", "-c", "/bin/sleep 30; :", "witre2e", long),
		"control character": exec.Command("/bin/sh", "-c", "/bin/sleep 30; :", "witre2e", "tab\there\x01"),
	}
	for _, cmd := range cmds {
		cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
		if err := cmd.Start(); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL); _ = cmd.Wait() })
	}
	// Each is sh once it has started; until then the kernel has the child Go
	// forked.
	for name, cmd := range cmds {
		for range 50 {
			if a, err := kernelArgs(cmd.Process.Pid); err == nil && a[0] == "/bin/sh" {
				break
			}
			time.Sleep(20 * time.Millisecond)
		}
		if a, err := kernelArgs(cmd.Process.Pid); err != nil || a[0] != "/bin/sh" {
			t.Fatalf("%s: never ran sh: %q, %v", name, a, err)
		}
	}

	procs, err := ListProcesses()
	if err != nil {
		t.Fatal(err)
	}
	for name, cmd := range cmds {
		pid := cmd.Process.Pid
		i := -1
		for j := range procs {
			if procs[j].PID == pid {
				i = j
			}
		}
		if i < 0 {
			t.Errorf("%s: pid %d isn't listed", name, pid)
			continue
		}
		p, err := ReadProcess(pid)
		if err != nil {
			t.Fatal(err)
		}
		listed := procs[i]
		if listed.Command != p.Command {
			t.Errorf("%s: listed as %q, reported as %q", name, listed.Command, p.Command)
		}
		if listed.Cmdline != p.Cmdline {
			t.Errorf("%s: listed command line %q (%d bytes), reported %q (%d bytes)", name, short(listed.Cmdline), len(listed.Cmdline), short(p.Cmdline), len(p.Cmdline))
		}
	}
}

func short(s string) string {
	if len(s) > 60 {
		return s[:30] + "…" + s[len(s)-30:]
	}
	return s
}
