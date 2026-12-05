//go:build linux

package proc

import (
	"os"
	"strconv"
	"strings"
	"sync"
)

// capSysPtrace is CAP_SYS_PTRACE's bit in a capability mask.
const capSysPtrace = 19

// RootLacksPtrace reports whether witr runs as root without CAP_SYS_PTRACE,
// as root in a container does by default: Docker's and Podman's default
// capabilities leave it out. Linux then hides another user's open files,
// working directory and environment from root as from any user, since
// /proc/<pid>/fd and the rest need it for a process of another uid. witr's
// capabilities don't change while it runs, so they're read once.
func RootLacksPtrace() bool { return rootLacksPtrace() }

var rootLacksPtrace = sync.OnceValue(func() bool {
	if os.Geteuid() != 0 {
		return false
	}
	status, err := os.ReadFile("/proc/self/status")
	if err != nil {
		return false
	}
	lacks, ok := lacksPtrace(string(status))
	return ok && lacks
})

// lacksPtrace reads a /proc/<pid>/status: whether its effective capabilities
// lack CAP_SYS_PTRACE, and ok false when they can't be read.
func lacksPtrace(status string) (lacks, ok bool) {
	for line := range strings.SplitSeq(status, "\n") {
		if hex, found := strings.CutPrefix(line, "CapEff:"); found {
			mask, err := strconv.ParseUint(strings.TrimSpace(hex), 16, 64)
			if err != nil {
				return false, false
			}
			return mask&(1<<capSysPtrace) == 0, true
		}
	}
	return false, false
}
