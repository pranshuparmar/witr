//go:build windows

package proc

import (
	"os"
	"slices"
	"strings"
	"testing"
)

// The whole command line, as on every system: what a match runs is read from
// its arguments.
func TestGetCmdlineSelf(t *testing.T) {
	got := SplitCommandLine(GetCmdline(os.Getpid()))
	if !slices.Equal(got, os.Args) {
		t.Errorf("GetCmdline(self) = %q, want %q", got, os.Args)
	}
}

// A process witr may not open (csrss.exe, protected from administrators too)
// is still named by its program's file.
func TestGetCmdlineProtected(t *testing.T) {
	procs, err := enumerateProcesses()
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range procs {
		if strings.EqualFold(p.Exe, "csrss.exe") {
			if got := GetCmdline(p.PID); !strings.Contains(strings.ToLower(got), "csrss.exe") {
				t.Errorf("GetCmdline(csrss.exe) = %q", got)
			}
			return
		}
	}
	t.Skip("no csrss.exe")
}

func TestGetCmdlineNonexistentPID(t *testing.T) {
	if got := GetCmdline(2147483646); got != "(unknown)" {
		t.Errorf("GetCmdline(large-pid) = %q, want %q", got, "(unknown)")
	}
}
