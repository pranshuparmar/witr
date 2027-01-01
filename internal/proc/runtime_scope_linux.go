package proc

import (
	"os"
	"path/filepath"
	"strconv"
	"syscall"
	"time"
)

// scopeWait is how much longer a runtime's command that is about to be stopped
// may take to get into its scope. Podman is there 0.8 s after its start, and on
// a busy computer after 2 s, where witr waits 1 or 2 s for its answer.
const scopeWait = time.Second

// commandState is a process's program and cgroup; a variable for tests.
var commandState = func(pid string) (program, cgroup string) {
	exe, _ := os.Readlink("/proc/" + pid + "/exe")
	data, _ := os.ReadFile("/proc/" + pid + "/cgroup")
	program = filepath.Base(exe)
	if program == "podman" && procUID(pid) == 0 {
		program = "podman of root" // it stays where it is
	}
	return program, string(data)
}

// procUID is the user a process runs as, or -1; a variable for tests.
var procUID = func(pid string) int64 {
	if info, err := os.Stat("/proc/" + pid); err == nil {
		if st, ok := info.Sys().(*syscall.Stat_t); ok {
			return int64(st.Uid)
		}
	}
	return -1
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
