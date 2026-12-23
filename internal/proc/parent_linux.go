//go:build linux

package proc

import (
	"os"
	"strconv"
	"strings"
)

// ParentPID is pid's parent from /proc/<pid>/stat, or 0 when unreadable.
func ParentPID(pid int) int {
	data, err := os.ReadFile("/proc/" + strconv.Itoa(pid) + "/stat")
	if err != nil {
		return 0
	}
	s := string(data)
	fields := strings.Fields(s[strings.LastIndexByte(s, ')')+1:])
	if len(fields) < 2 {
		return 0
	}
	ppid, _ := strconv.Atoi(fields[1])
	return ppid
}
