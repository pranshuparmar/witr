//go:build darwin || freebsd

package proc

import (
	"os"
	"slices"
	"testing"
	"time"

	"github.com/pranshuparmar/witr/pkg/model"
)

func TestCPUTimeSeconds(t *testing.T) {
	for in, want := range map[string]float64{
		"0:05.06":    5.06,
		"2:30.33":    150.33,
		"99:49.12":   5989.12,
		"121:00.00":  7260,
		"1:02:03":    3723,
		"1-02:03:04": 93784,
		"3-00:00:00": 259200,
		"garbage":    0,
		"":           0,
		"x-01:00":    0,
		"1:-2:00.00": 0,
	} {
		if got := cpuTimeSeconds(in); got < want-0.001 || got > want+0.001 {
			t.Errorf("cpuTimeSeconds(%q) = %v, want %v", in, got, want)
		}
	}
}

// ps writes start times in UTC; witr gives them in local time, like all others.
func TestParseLstart(t *testing.T) {
	want := time.Date(2025, 1, 2, 10, 26, 0, 0, time.UTC)
	for _, s := range []string{"Thu Jan 2 10:26:00 2025", "Thu Jan 02 10:26:00 2025"} {
		if got := parseLstart(s); !got.Equal(want) || got.Location() != time.Local {
			t.Errorf("parseLstart(%q) = %v, want %v in local time", s, got, want)
		}
	}
	for _, s := range []string{"", "-", "Thu Jan 2"} {
		if got := parseLstart(s); !got.IsZero() {
			t.Errorf("parseLstart(%q) = %v, want no time", s, got)
		}
	}
	p, err := ReadProcess(os.Getpid())
	if err != nil || p.StartedAt.Location() != time.Local {
		t.Errorf("this process started at %v (%v), want local time", p.StartedAt, err)
	}
	list, err := ListProcesses()
	i := slices.IndexFunc(list, func(p model.Process) bool { return p.PID == os.Getpid() })
	if err != nil || i < 0 || !list[i].StartedAt.Equal(p.StartedAt) || list[i].StartedAt.Location() != time.Local {
		t.Errorf("in the list it started otherwise (%v)", err)
	}
}

func TestPSColumns(t *testing.T) {
	want := []string{"-o", "pid=", "-o", "ppid=", "-o", "comm="}
	if got := psColumns("pid=,ppid=,comm="); !slices.Equal(got, want) {
		t.Errorf("psColumns = %q, want %q", got, want)
	}
}

// FreeBSD 15's ps reads "-o pid=,comm=" as one pid column whose header is
// ",comm=", which left this map empty there.
func TestReadPIDCommMapListsSelf(t *testing.T) {
	if name := readPIDCommMap()[os.Getpid()]; name == "" {
		t.Errorf("readPIDCommMap has no name for this process (pid %d)", os.Getpid())
	}
}
