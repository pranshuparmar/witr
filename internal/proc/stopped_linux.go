//go:build linux

package proc

import (
	"bytes"
	"fmt"
	"os"
)

// Stopped reports whether pid is stopped by a signal (SIGSTOP), state T.
func Stopped(pid int) bool {
	data, err := os.ReadFile(fmt.Sprintf("/proc/%d/stat", pid))
	if err != nil {
		return false
	}
	// "pid (comm) state ...": comm may hold spaces and parentheses.
	i := bytes.LastIndexByte(data, ')')
	return i >= 0 && i+2 < len(data) && data[i+2] == 'T'
}
