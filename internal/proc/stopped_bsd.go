//go:build darwin || freebsd

package proc

import (
	"strconv"
	"strings"

	"github.com/pranshuparmar/witr/internal/sysbin"
)

// Stopped reports whether pid is stopped by a signal (SIGSTOP), state T.
func Stopped(pid int) bool {
	out, err := sysbin.Command("ps", "-o", "state=", "-p", strconv.Itoa(pid)).Output()
	return err == nil && strings.HasPrefix(strings.TrimSpace(string(out)), "T")
}
