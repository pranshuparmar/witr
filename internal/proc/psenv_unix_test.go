//go:build darwin || freebsd

package proc

import (
	"os"
	"slices"
	"testing"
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
