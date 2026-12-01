//go:build darwin || freebsd

package proc

import (
	"os/exec"
	"strconv"
	"strings"
)

// Stopped reports whether pid is stopped by a signal (SIGSTOP), state T.
func Stopped(pid int) bool {
	out, err := exec.Command("ps", "-o", "state=", "-p", strconv.Itoa(pid)).Output()
	return err == nil && strings.HasPrefix(strings.TrimSpace(string(out)), "T")
}
