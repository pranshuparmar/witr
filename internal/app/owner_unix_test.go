//go:build !windows

package app

import (
	"os"
	"os/exec"
	"strconv"
	"strings"
	"syscall"
)

// fileUID is the owner of path, or false when it can't be read.
func fileUID(path string) (int, bool) {
	info, err := os.Stat(path)
	if err != nil {
		return 0, false
	}
	st, ok := info.Sys().(*syscall.Stat_t)
	if !ok {
		return 0, false
	}
	return int(st.Uid), true
}

// pid1UID is the owner of PID 1, or false when it can't be told. In a build
// sandbox (nix build) PID 1 is the builder's own shell, whose environment
// anyone in the sandbox can read.
func pid1UID() (int, bool) {
	if uid, ok := fileUID("/proc/1"); ok {
		return uid, true
	}
	out, err := exec.Command("ps", "-o", "uid=", "-p", "1").Output()
	if err != nil {
		return 0, false
	}
	uid, err := strconv.Atoi(strings.TrimSpace(string(out)))
	return uid, err == nil
}
