//go:build freebsd

package tui

import (
	"runtime"
	"testing"
)

func TestTUIProcs(t *testing.T) {
	for _, tc := range []struct {
		env           string
		current, want int
	}{
		{"", 4, 2},
		{"", 64, 2},
		{"", 2, 2},
		{"", 1, 1},
		{"4", 4, 4}, // the user's GOMAXPROCS is kept
		{"1", 1, 1},
	} {
		if got := tuiProcs(tc.env, tc.current); got != tc.want {
			t.Errorf("tuiProcs(%q, %d) = %d, want %d", tc.env, tc.current, got, tc.want)
		}
	}
}

func TestLimitProcs(t *testing.T) {
	defer runtime.GOMAXPROCS(runtime.GOMAXPROCS(0))
	t.Setenv("GOMAXPROCS", "")
	runtime.GOMAXPROCS(4)
	limitProcs()
	if got := runtime.GOMAXPROCS(0); got != 2 {
		t.Errorf("GOMAXPROCS unset: the TUI runs with %d processors, want 2", got)
	}
	t.Setenv("GOMAXPROCS", "4")
	runtime.GOMAXPROCS(4)
	limitProcs()
	if got := runtime.GOMAXPROCS(0); got != 4 {
		t.Errorf("GOMAXPROCS=4: the TUI runs with %d processors, want 4", got)
	}
}
