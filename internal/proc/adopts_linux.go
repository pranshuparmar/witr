//go:build linux

package proc

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/pranshuparmar/witr/internal/batch"
	"github.com/pranshuparmar/witr/pkg/model"
)

// subreapers are programs that make themselves a subreaper, so orphans below
// them are re-parented to them rather than to init: a user's systemd, the
// container shims and inits, s6's scanner, and WSL's relay, named init in
// older releases (now Relay(<pid>), see wslRelay).
var subreapers = map[string]bool{
	"systemd": true, "conmon": true, "tini": true, "docker-init": true,
	"catatonit": true, "dumb-init": true, "s6-svscan": true, "init": true,
}

// adopts reports whether orphans can be re-parented to p: init, the init of a
// PID namespace (a container's, seen from the host), or a subreaper.
func adopts(p model.Process) bool {
	name := strings.ToLower(p.Command)
	return p.PID == 1 || subreapers[name] || strings.HasPrefix(name, "containerd-shim") || wslRelay(p.Command) || namespaceInit(p.PID)
}

// wslRelay reports whether a process named command is WSL's relay, its init
// for a terminal session, which adopts the jobs a shell there leaves
// behind: WSL names it Relay(<pid of the shell it serves>).
func wslRelay(command string) bool {
	digits, ok := strings.CutPrefix(command, "Relay(")
	digits, closed := strings.CutSuffix(digits, ")")
	if !ok || !closed || digits == "" {
		return false
	}
	return strings.Trim(digits, "0123456789") == ""
}

// namespaceInit reports whether pid is PID 1 of a PID namespace below this
// one: the last of its NSpid values. A variable for tests.
var namespaceInit = func(pid int) bool {
	return namespaceInits.Get(pid, func() bool { return readNamespaceInit(pid) })
}

// namespaceInits shares the answers across a batch run, where most processes
// have the same few above them.
var namespaceInits batch.Memo[int, bool]

func readNamespaceInit(pid int) bool {
	f, err := os.Open(fmt.Sprintf("/proc/%d/status", pid))
	if err != nil {
		return false
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		if ids, ok := strings.CutPrefix(sc.Text(), "NSpid:"); ok {
			f := strings.Fields(ids)
			return len(f) > 1 && f[len(f)-1] == "1"
		}
	}
	return false
}

// launchdAdopted is launchd.Adopted on macOS.
func launchdAdopted(int) bool { return false }
