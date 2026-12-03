//go:build freebsd

package proc

import (
	"os"
	"slices"
	"testing"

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
