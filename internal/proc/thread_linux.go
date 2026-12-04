//go:build linux

package proc

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

// ThreadGroup returns the process a Linux thread ID belongs to, or 0 when pid
// is a process (its own thread group) or can't be read. /proc answers for a
// thread's ID as for a process, but lists only processes.
func ThreadGroup(pid int) int {
	status, err := os.ReadFile(fmt.Sprintf("/proc/%d/status", pid))
	if err != nil {
		return 0
	}
	return threadGroupOf(pid, string(status))
}

// threadGroupOf reads the Tgid line of a /proc/<pid>/status file.
func threadGroupOf(pid int, status string) int {
	for line := range strings.Lines(status) {
		if v, ok := strings.CutPrefix(line, "Tgid:"); ok {
			tgid, err := strconv.Atoi(strings.TrimSpace(v))
			if err != nil || tgid <= 0 || tgid == pid {
				return 0
			}
			return tgid
		}
	}
	return 0
}
