//go:build linux

package proc

import (
	"bufio"
	"os"
	"strconv"
	"strings"
	"time"

	"golang.org/x/sys/unix"

	"github.com/pranshuparmar/witr/internal/batch"
)

// procStat is the file with the kernel's boot time. A variable for tests.
var procStat = "/proc/stat"

var bootMemo batch.Memo[string, time.Time]

// bootTime is when the system started, by today's clock, so setting the clock
// moves it: only a run keeps it, for the start times of all its processes.
func bootTime() time.Time { return bootMemo.Get(procStat, readBootTime) }

func readBootTime() time.Time {
	f, err := os.Open(procStat)
	if err != nil {
		return bootByUptime()
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := scanner.Text()
		if strings.HasPrefix(line, "btime") {
			parts := strings.Fields(line)
			if len(parts) < 2 {
				continue
			}
			sec, _ := strconv.ParseInt(parts[1], 10, 64)
			return time.Unix(sec, 0)
		}
	}
	return bootByUptime()
}

// bootByUptime is the boot time by how long the system runs, to the second. The
// current time instead would make every process look as if it had just started.
func bootByUptime() time.Time {
	var info unix.Sysinfo_t
	if err := unix.Sysinfo(&info); err != nil {
		return time.Time{}
	}
	return time.Now().Add(-time.Duration(info.Uptime) * time.Second).Truncate(time.Second)
}

func ticksPerSecond() int {
	return 100 // Linux default; portable enough for now
}

// startTimeFromTicks converts a process start time expressed in clock ticks
// since boot (/proc/[pid]/stat field 22) into an absolute time. It divides
// before scaling to nanoseconds: the naive `ticks * time.Second / hz` overflows
// int64 once ticks·1e9 exceeds ~9.2e18, i.e. for any process on a host whose
// uptime exceeds ~2.9 years, which would yield a garbage (often negative) time.
func startTimeFromTicks(boot time.Time, startTicks int64, hz int) time.Time {
	if hz <= 0 {
		hz = 100
	}
	h := int64(hz)
	secs := startTicks / h
	nsec := (startTicks % h) * int64(time.Second) / h
	return boot.Add(time.Duration(secs)*time.Second + time.Duration(nsec))
}
