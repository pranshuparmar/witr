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

// CommLen is the longest name the kernel keeps for a process
// (TASK_COMM_LEN - 1).
const CommLen = 15

// FullComm is a Linux process's whole name: ProgramComm, or when the kernel
// cut comm at CommLen characters, the name it begins in the process's
// command line (a /proc/PID/cmdline): argv[0]'s program, or the script an
// interpreter runs (`python3 /usr/bin/networkd-dispatcher`). Daemons that
// set their title write "name: what it does" over argv, so an argument's
// first word counts too, without its colon.
func FullComm(comm string, cmdline []byte) string {
	name := ProgramComm(comm, argv0Of(cmdline))
	if len(name) < CommLen {
		return name
	}
	for arg := range strings.SplitSeq(string(cmdline), "\x00") {
		word, _, _ := strings.Cut(arg, " ")
		for _, s := range []string{word, arg} {
			base := strings.TrimSuffix(s[strings.LastIndex(s, "/")+1:], ":")
			if base == name {
				return name // the name is just this long: a later argument is its config or pidfile
			}
			if len(base) > len(name) && strings.HasPrefix(base, name) {
				return base
			}
		}
	}
	return name
}

// commOf is FullComm for pid, reading its command line only when comm
// needs it.
func commOf(pid int, comm string) string {
	if !MainThreadNamed(comm) && len(comm) < CommLen {
		return comm
	}
	cmdline, err := os.ReadFile(fmt.Sprintf("/proc/%d/cmdline", pid))
	if err != nil {
		return comm
	}
	return FullComm(comm, cmdline)
}

// argv0Of is argv[0] from a /proc/PID/cmdline.
func argv0Of(cmdline []byte) string {
	first, _, _ := strings.Cut(string(cmdline), "\x00")
	return first
}
