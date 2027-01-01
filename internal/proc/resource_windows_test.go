//go:build windows

package proc

import (
	"os"
	"syscall"
	"testing"
	"time"

	"github.com/pranshuparmar/witr/pkg/model"
)

func TestFiletimeTicksToDuration(t *testing.T) {
	tests := []struct {
		name string
		high uint32
		low  uint32
		want time.Duration
	}{
		{"zero", 0, 0, 0},
		{"one microsecond", 0, 10, time.Microsecond},
		{"one second", 0, 10_000_000, time.Second},
		{"high word only", 1, 0, time.Duration(uint64(1)<<32) * 100 * time.Nanosecond},
	}
	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			ft := syscall.Filetime{HighDateTime: tt.high, LowDateTime: tt.low}
			if got := filetimeTicksToDuration(ft); got != tt.want {
				t.Errorf("filetimeTicksToDuration(%d:%d) = %v, want %v",
					tt.high, tt.low, got, tt.want)
			}
		})
	}
}

func TestGetResourceContextSelf(t *testing.T) {
	rc := GetResourceContext(model.Process{PID: os.Getpid()})
	if rc == nil {
		t.Fatalf("GetResourceContext(self) = nil")
	}
	if rc.MemoryUsage == 0 {
		t.Errorf("MemoryUsage = 0, want > 0")
	}
	if rc.CPUUsage < 0 {
		t.Errorf("CPUUsage = %v, want >= 0", rc.CPUUsage)
	}
	if rc.CPUUsage > 10000 {
		t.Errorf("CPUUsage = %v, suspiciously high", rc.CPUUsage)
	}
}

func TestGetResourceContextNonexistentPID(t *testing.T) {
	if got := GetResourceContext(model.Process{}); got != nil {
		t.Errorf("GetResourceContext(0) = %+v, want nil", got)
	}
}

func TestWindowsHealth(t *testing.T) {
	const gib = uint64(1) << 30
	tests := []struct {
		name    string
		rss     uint64
		cpuTime time.Duration
		want    string
	}{
		{"healthy", 100 << 20, time.Minute, "healthy"},
		{"high-mem", 2 * gib, time.Minute, "high-mem"},
		{"high-cpu", 100 << 20, 3 * time.Hour, "high-cpu"},
		{"high-cpu wins over high-mem", 2 * gib, 3 * time.Hour, "high-cpu"},
		{"1 GiB exactly is not high-mem", gib, time.Minute, "healthy"},
	}
	for _, tt := range tests {
		if got := windowsHealth(tt.rss, tt.cpuTime, false, false); got != tt.want {
			t.Errorf("windowsHealth(%d, %v) = %q, want %q", tt.rss, tt.cpuTime, got, tt.want)
		}
	}
	// A suspended process reads as stopped, ahead of high CPU or memory, as on Unix.
	if got := windowsHealth(2*gib, 3*time.Hour, true, false); got != "stopped" {
		t.Errorf("suspended windowsHealth = %q, want \"stopped\"", got)
	}
}

// Every process has its memory and CPU time in the system's process list, also
// one witr may not open.
func TestListedMetrics(t *testing.T) {
	pid := os.Getpid()
	rss, _, _, started := windowsProcMetrics(pid)
	listed, _, _, since := listedMetrics(pid)
	if listed < rss/4 || listed > rss*4 || !since.Equal(started) {
		t.Errorf("listed %d bytes since %v, opened %d since %v", listed, since, rss, started)
	}
	snapshot, err := enumerateProcesses()
	if err != nil {
		t.Fatal(err)
	}
	refused := 0
	for _, p := range snapshot {
		h, err := syscall.OpenProcess(PROCESS_QUERY_LIMITED_INFORMATION, false, uint32(p.PID))
		if err == nil {
			_ = syscall.CloseHandle(h)
			continue
		}
		if p.PID == 0 || p.Memory == 0 || err != syscall.ERROR_ACCESS_DENIED {
			continue
		}
		refused++
		if rss, _, _, _ := windowsProcMetrics(p.PID); rss == 0 {
			t.Errorf("%s (pid %d) has %d bytes in the list, and none here", p.Exe, p.PID, p.Memory)
		}
	}
	t.Logf("%d processes that can't be opened", refused)
}

// The kernel's CPU time is no program's.
func TestKernelsOwn(t *testing.T) {
	for _, c := range []struct {
		pid, ppid int
		name      string
		want      bool
	}{
		{4, 0, "System", true}, {3784, 4, "Memory Compression", true}, {856, 4, "smss.exe", false}, {900, 700, "web", false},
	} {
		if got := kernelsOwn(c.pid, c.ppid, c.name); got != c.want {
			t.Errorf("%s (pid %d): %v", c.name, c.pid, got)
		}
	}
	if got := windowsHealth(0, 3*time.Hour, false, true); got != "healthy" {
		t.Errorf("the kernel is %s", got)
	}
}
