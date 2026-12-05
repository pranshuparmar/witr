//go:build linux

package proc

import (
	"fmt"
	"os"
	"strings"
)

// MainThreadNamed reports whether a Linux process's comm is only the name a
// runtime gave its main thread (Node 24's MainThread). A process's name is
// its main thread's, so /proc, ps and top show that instead of node.
func MainThreadNamed(comm string) bool {
	return comm == "MainThread"
}

// ProgramComm is a Linux process's name from its comm: comm itself, or, when
// that is only its main thread's name, the program's from argv[0].
func ProgramComm(comm, argv0 string) string {
	if !MainThreadNamed(comm) {
		return comm
	}
	if base := argv0[strings.LastIndex(argv0, "/")+1:]; base != "" {
		return base
	}
	return comm
}

// commOf is ProgramComm for pid, reading its command line only when comm
// needs it.
func commOf(pid int, comm string) string {
	if !MainThreadNamed(comm) {
		return comm
	}
	cmdline, err := os.ReadFile(fmt.Sprintf("/proc/%d/cmdline", pid))
	if err != nil {
		return comm
	}
	return ProgramComm(comm, argv0Of(cmdline))
}

// argv0Of is argv[0] from a /proc/PID/cmdline.
func argv0Of(cmdline []byte) string {
	first, _, _ := strings.Cut(string(cmdline), "\x00")
	return first
}
