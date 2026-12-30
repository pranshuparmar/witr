package proc

import (
	"os"
	"path/filepath"
	"strconv"
	"time"
)

// scopeWait is how long a runtime's command that is about to be stopped may
// take to get into its scope.
const scopeWait = 300 * time.Millisecond

// commandState is a process's program and cgroup; a variable for tests.
var commandState = func(pid string) (program, cgroup string) {
	exe, _ := os.Readlink("/proc/" + pid + "/exe")
	data, _ := os.ReadFile("/proc/" + pid + "/cgroup")
	return filepath.Base(exe), string(data)
}

// awaitScope waits until pid, a runtime's command, is where it can be stopped.
// Podman without root and snaps (LXD's lxc) start by asking systemd to move
// them into a scope of their own: systemd keeps a scope whose process is gone
// by then as a failed unit.
func awaitScope(pid int) {
	_, own := commandState("self")
	for end := time.Now().Add(scopeWait); time.Now().Before(end); time.Sleep(5 * time.Millisecond) {
		program, cgroup := commandState(strconv.Itoa(pid))
		if cgroup != own {
			return // it's there, or gone
		}
		switch program {
		case "podman", "snap", "snapd":
		default:
			return
		}
	}
}
