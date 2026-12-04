//go:build freebsd

package proc

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/pranshuparmar/witr/pkg/model"
)

// The kernel's environment keeps values whole: spaces, and arguments that
// merely look like variables, don't split or add entries.
func TestParseProcEnv(t *testing.T) {
	buf := []byte("PATH=/usr/bin:/bin\x00WITRE2E_SP=hello world FAKEVAR=injected\x00EMPTY=\x00\x00")
	want := []string{"PATH=/usr/bin:/bin", "WITRE2E_SP=hello world FAKEVAR=injected", "EMPTY="}
	if got := parseProcEnv(buf); !slices.Equal(got, want) {
		t.Errorf("parseProcEnv = %q, want %q", got, want)
	}
}

func TestGetEnvironmentSelf(t *testing.T) {
	env, err := getEnvironment(os.Getpid())
	if err != nil || !slices.ContainsFunc(env, func(s string) bool { return len(s) > 5 && s[:5] == "PATH=" }) {
		t.Errorf("own environment: %d variables, %v", len(env), err)
	}
}

// FreeBSD 15's ps printed only pids for "-o pid=,ppid=,comm=", so the
// snapshot was empty and --tree showed no children.
func TestListProcessSnapshotListsSelf(t *testing.T) {
	procs, err := ListProcessSnapshot()
	if err != nil {
		t.Fatal(err)
	}
	i := slices.IndexFunc(procs, func(p model.Process) bool { return p.PID == os.Getpid() })
	if i < 0 {
		t.Fatalf("ListProcessSnapshot: %d processes, none is this one (pid %d)", len(procs), os.Getpid())
	}
	if p := procs[i]; p.PPID != os.Getppid() || p.Command == "" {
		t.Errorf("this process: ppid %d command %q, want ppid %d and a command", p.PPID, p.Command, os.Getppid())
	}
}

// A process whose executable was deleted after it started is flagged: the
// kernel has no name for the file any more (kern.proc.pathname: ENOENT).
func TestReadProcessDeletedExecutable(t *testing.T) {
	exe := filepath.Join(t.TempDir(), "witr-test-deleted")
	data, err := os.ReadFile("/bin/sleep")
	if err != nil {
		t.Skip(err)
	}
	if err := os.WriteFile(exe, data, 0o755); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(exe, "30")
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cmd.Process.Kill(); _ = cmd.Wait() })
	if err := os.Remove(exe); err != nil {
		t.Fatal(err)
	}
	p, err := ReadProcess(cmd.Process.Pid)
	if err != nil {
		t.Fatal(err)
	}
	if !p.ExeDeleted {
		t.Errorf("ExeDeleted = false for a deleted executable (Exe %q)", p.Exe)
	}
}

// A zombie's environment is empty, not unreadable: the kernel answers ESRCH
// for it, which isn't a permission problem.
func TestReadProcessZombieEnvironment(t *testing.T) {
	cmd := exec.Command("/usr/bin/true")
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cmd.Wait() })
	pid := cmd.Process.Pid
	deadline := time.Now().Add(5 * time.Second)
	for {
		p, err := ReadProcess(pid)
		if err != nil {
			t.Fatal(err)
		}
		if p.Health == "zombie" {
			if p.EnvUnreadable || len(p.Env) != 0 {
				t.Errorf("zombie: EnvUnreadable %v, Env %q; want an empty, readable environment", p.EnvUnreadable, p.Env)
			}
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("pid %d never became a zombie (health %q)", pid, p.Health)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

// A PID no process has says so as the other views do, without ps's exit
// status ("process N not found: exit status 1" before).
func TestReadProcessGone(t *testing.T) {
	const pid = 2147483646
	_, err := ReadProcess(pid)
	if err == nil || err.Error() != fmt.Sprintf("process %d does not exist", pid) {
		t.Errorf("ReadProcess(%d) error = %v", pid, err)
	}
}
