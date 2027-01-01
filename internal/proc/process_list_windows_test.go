//go:build windows

package proc

import (
	"os"
	"testing"
)

// PID 0 is the System Idle Process placeholder; the TUI list leaves it out.
func TestListProcessesSkipsIdleProcess(t *testing.T) {
	procs, err := ListProcesses()
	if err != nil {
		t.Fatalf("ListProcesses: %v", err)
	}
	for _, p := range procs {
		if p.PID == 0 {
			t.Fatalf("ListProcesses includes PID 0 (%s)", p.Command)
		}
	}
	if len(procs) == 0 {
		t.Fatal("ListProcesses returned nothing")
	}
}

// The list has the figures a process has when it's asked itself.
func TestListProcessesFigures(t *testing.T) {
	pid := os.Getpid()
	rss, _, _, started := windowsProcMetrics(pid)
	procs, err := ListProcesses()
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range procs {
		if p.PID != pid {
			continue
		}
		if p.MemoryRSS < rss/4 || p.MemoryRSS > rss*4 || p.MemoryPercent <= 0 || !p.StartedAt.Equal(started) {
			t.Errorf("listed with %d bytes (%v%%) since %v, opened %d since %v", p.MemoryRSS, p.MemoryPercent, p.StartedAt, rss, started)
		}
		return
	}
	t.Errorf("the list doesn't have this process (%d)", pid)
}
