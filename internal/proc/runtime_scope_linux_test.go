package proc

import (
	"context"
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
		if tt.looks > 0 && looks != tt.looks || looks < 2 && tt.looks == 0 {
			t.Errorf("%s: looked %d times, want %d", tt.name, looks, tt.looks)
		}
	}
}
