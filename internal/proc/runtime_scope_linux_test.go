package proc

import (
	"context"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"github.com/pranshuparmar/witr/internal/sysbin"
)

// A runtime's command that ran out of time is stopped once systemd has moved
// it into its scope; one that never gets there, or that has none, doesn't take
// longer for it.
func TestStoppedInItsScope(t *testing.T) {
	old := commandState
	t.Cleanup(func() { commandState = old })
	for _, tt := range []struct {
		name, program string
		movesAt       int // the look that finds it moved
		looks         int
	}{
		{"podman", "podman", 4, 4},
		{"a snap", "snapd", 2, 2},
		{"moved already", "podman", 1, 1},
		{"docker", "docker", 4, 1},
		{"never moved", "snap", 1 << 30, 0},
	} {
		looks := 0
		commandState = func(pid string) (string, string) {
			if pid == "self" {
				return "witr", "0::/init.scope\n"
			}
			if looks++; looks >= tt.movesAt {
				return tt.program, "0::/user.slice/podman-1.scope\n"
			}
			return tt.program, "0::/init.scope\n"
		}
		ctx, cancel := context.WithTimeout(t.Context(), 20*time.Millisecond)
		start := time.Now()
		_, err := runtimeOutput(sysbin.Tool(ctx, "sleep", "30"))
		cancel()
		if took := time.Since(start); err == nil || took > 15*time.Second {
			t.Errorf("%s: %v after %v", tt.name, err, took)
		}
		if took := time.Since(start); tt.looks == 0 && took < 900*time.Millisecond {
			t.Errorf("%s: given up after %v, but on a busy computer it takes a second", tt.name, took)
		}
		if tt.looks > 0 && looks != tt.looks || looks < 2 && tt.looks == 0 {
			t.Errorf("%s: looked %d times, want %d", tt.name, looks, tt.looks)
		}
	}
}

// Root's podman stays in the cgroup it starts in, so it isn't waited for.
func TestPodmanOfRoot(t *testing.T) {
	if os.Getenv("WITR_TEST_WAITS") != "" {
		_, _ = io.ReadAll(os.Stdin)
		return
	}
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	program, err := os.ReadFile(self)
	if err != nil {
		t.Fatal(err)
	}
	podman := filepath.Join(t.TempDir(), "podman")
	if err := os.WriteFile(podman, program, 0o755); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(podman, "-test.run=^TestPodmanOfRoot$")
	cmd.Env = append(os.Environ(), "WITR_TEST_WAITS=1")
	stdin, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = stdin.Close(); _ = cmd.Wait() }()
	pid := strconv.Itoa(cmd.Process.Pid)

	if got := procUID(pid); got != int64(os.Getuid()) {
		t.Errorf("procUID = %d, want %d", got, os.Getuid())
	}
	if got := procUID("witr-no-such-process"); got != -1 {
		t.Errorf("procUID of no process = %d, want -1", got)
	}
	old := procUID
	t.Cleanup(func() { procUID = old })
	for uid, want := range map[int64]string{0: "podman of root", 1000: "podman"} {
		procUID = func(string) int64 { return uid }
		program, cgroup := commandState(pid)
		if _, own := commandState("self"); program != want || cgroup != own {
			t.Errorf("user %d: %q in %q, want %q in %q", uid, program, cgroup, want, own)
		}
	}
}
