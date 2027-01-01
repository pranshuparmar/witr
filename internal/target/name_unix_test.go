//go:build linux || darwin || freebsd

package target

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"testing"
	"time"
)

// TestHelperSleeper is the process startNamed runs under another name. It
// sleeps only when started that way.
func TestHelperSleeper(t *testing.T) {
	if os.Getenv("WITR_TEST_SLEEPER") != "1" {
		t.Skip("helper process")
	}
	time.Sleep(60 * time.Second)
}

// startNamed runs a copy of the test binary under the given file name. A
// copy of the system's sleep won't do: macOS kills copies of its own programs.
func startNamed(t *testing.T, dir, name string) *exec.Cmd {
	t.Helper()
	return copyNamed(t, dir, name)()
}

// copyNamed is startNamed in two steps: it makes the copy, and what it returns
// starts it.
func copyNamed(t *testing.T, dir, name string) (start func() *exec.Cmd) {
	t.Helper()
	self, err := os.Executable()
	if err != nil {
		t.Skip(err)
	}
	data, err := os.ReadFile(self)
	if err != nil {
		t.Skip(err)
	}
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, data, 0o755); err != nil {
		t.Fatal(err)
	}
	return func() *exec.Cmd {
		t.Helper()
		cmd := exec.Command(path, "-test.run=^TestHelperSleeper$")
		cmd.Env = append(os.Environ(), "WITR_TEST_SLEEPER=1")
		if err := cmd.Start(); err != nil {
			t.Skip(err)
		}
		t.Cleanup(func() { _ = cmd.Process.Kill(); _, _ = cmd.Process.Wait() })
		return cmd
	}
}

// startHolding runs a shell whose command line holds name.
func startHolding(t *testing.T, name string) *exec.Cmd {
	t.Helper()
	cmd := exec.Command("/bin/sh", "-c", "read wait; : "+name)
	if _, err := cmd.StdinPipe(); err != nil { // open until the test is over
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Skip(err)
	}
	t.Cleanup(func() { _ = cmd.Process.Kill(); _, _ = cmd.Process.Wait() })
	return cmd
}

func resolveUntil(name string, exact bool, want func([]int) bool) []int {
	var pids []int
	for i := 0; i < 40; i++ {
		pids, _ = ResolveName(name, exact)
		if want(pids) {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	return pids
}

// A process's name wins over another's command line, which is used only
// when no process has the name.
func TestResolveNameNameBeforeCommandLine(t *testing.T) {
	name := "witrnm" + strconv.Itoa(os.Getpid())
	byArgs := startHolding(t, name)
	named := startNamed(t, t.TempDir(), name)

	for _, exact := range []bool{false, true} {
		pids := resolveUntil(name, exact, func(p []int) bool { return slices.Contains(p, named.Process.Pid) })
		if !slices.Equal(pids, []int{named.Process.Pid}) {
			t.Errorf("exact=%v: ResolveName = %v, want only the named process %d", exact, pids, named.Process.Pid)
		}
	}

	_ = named.Process.Kill()
	_, _ = named.Process.Wait()
	pids := resolveUntil(name, false, func(p []int) bool { return slices.Contains(p, byArgs.Process.Pid) })
	if !slices.Equal(pids, []int{byArgs.Process.Pid}) {
		t.Errorf("with no process named %s, ResolveName = %v, want the one whose command line holds it (%d)", name, pids, byArgs.Process.Pid)
	}
}

// A name longer than the system keeps (15 characters on Linux, 19 on
// FreeBSD) still matches by name, so it wins over a command line holding it.
func TestResolveNameLongName(t *testing.T) {
	name := "witrlongname-over19-" + strconv.Itoa(os.Getpid())
	startHolding(t, name)
	named := startNamed(t, t.TempDir(), name)
	pids := resolveUntil(name, true, func(p []int) bool { return slices.Contains(p, named.Process.Pid) })
	if !slices.Equal(pids, []int{named.Process.Pid}) {
		t.Errorf("ResolveName(%q, exact) = %v, want %d", name, pids, named.Process.Pid)
	}
}

// startMention starts a program with word as an argument.
func startMention(t *testing.T, word string) (pid int) {
	t.Helper()
	// Not one with a pipe from the test, which would count as reading its output.
	cmd := exec.Command("/usr/bin/tail", "-f", "/dev/null", word)
	if err := cmd.Start(); err != nil {
		t.Skip(err)
	}
	t.Cleanup(func() { _ = cmd.Process.Kill(); _ = cmd.Wait() })
	return cmd.Process.Pid
}
