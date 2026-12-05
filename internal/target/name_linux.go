//go:build linux

package target

import (
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"

	procpkg "github.com/pranshuparmar/witr/internal/proc"
	"github.com/pranshuparmar/witr/internal/sysbin"
)

// ResolveName finds processes by name, and by command line only when no
// process has that name, as on every OS.
func ResolveName(name string, exact bool) ([]int, error) {
	var byName, byCmdline []int

	entries, _ := os.ReadDir("/proc")
	lowerName := strings.ToLower(name)
	skip, nameOnly := callerChain()

	for _, e := range entries {
		pid, err := strconv.Atoi(e.Name())
		if err != nil {
			continue
		}

		if lowerName == strconv.Itoa(pid) {
			continue
		}

		if skip[pid] {
			continue
		}

		comm, err := os.ReadFile("/proc/" + e.Name() + "/comm")
		if err == nil {
			commLower := strings.ToLower(programNameOf(e.Name(), strings.TrimSpace(string(comm))))
			var match bool
			if exact {
				match = commLower == lowerName
			} else {
				match = strings.Contains(commLower, lowerName)
			}
			if match {
				byName = append(byName, pid)
				continue
			}
		}
		if nameOnly[pid] || len(byName) > 0 {
			continue
		}

		cmdline, err := os.ReadFile("/proc/" + e.Name() + "/cmdline")
		if err == nil {
			cmd := strings.ReplaceAll(string(cmdline), "\x00", " ")
			cmdLower := strings.ToLower(cmd)
			var match bool
			if exact {
				match = matchesExactToken(cmdLower, lowerName)
			} else {
				match = strings.Contains(cmdLower, lowerName)
			}
			if match {
				byCmdline = append(byCmdline, pid)
			}
		}
	}
	procPIDs := byName
	if len(procPIDs) == 0 {
		procPIDs = byCmdline
	}

	// Only consult systemd when the /proc scan found nothing. A running
	// service's main process is virtually always caught by the comm/cmdline
	// match above, so this skips a systemctl fork on the common path and only
	// pays it when resolving a service whose process name differs (or a service
	// that isn't currently running).
	var servicePID int
	if len(procPIDs) == 0 {
		servicePID, _ = resolveSystemdServiceMainPID(name)
	}

	seen := map[int]bool{}
	var procUnique []int
	for _, pid := range procPIDs {
		if pid == servicePID || seen[pid] {
			continue
		}
		seen[pid] = true
		procUnique = append(procUnique, pid)
	}
	sort.Ints(procUnique)

	var pids []int
	if servicePID > 0 {
		pids = append(pids, servicePID)
	}
	pids = append(pids, procUnique...)

	if len(pids) == 0 {
		return nil, NotFound("no running process or service named %q", name)
	}
	return pids, nil
}

// commLen is the longest name the kernel keeps for a process (TASK_COMM_LEN - 1).
const commLen = 15

// programNameOf is a process's name: its comm, or the program name from its
// argv[0] when the kernel cut comm short (comm begins it) or comm is only the
// main thread's name.
func programNameOf(pid, comm string) string {
	if len(comm) < commLen && !procpkg.MainThreadNamed(comm) {
		return comm
	}
	cmdline, err := os.ReadFile("/proc/" + pid + "/cmdline")
	if err != nil {
		return comm
	}
	argv0, _, _ := strings.Cut(string(cmdline), "\x00")
	return untruncated(procpkg.ProgramComm(comm, argv0), argv0, commLen)
}

// resolveSystemdServiceMainPID tries to resolve a systemd service and returns
// its MainPID if running: a system service, or else one of the caller's own
// user services.
func resolveSystemdServiceMainPID(name string) (int, error) {
	// Accept both foo and foo.service
	svcName := name
	if !strings.HasSuffix(svcName, ".service") {
		svcName += ".service"
	}
	pid, err := serviceMainPID("--system", svcName)
	if err != nil && os.Geteuid() != 0 {
		if userPID, userErr := serviceMainPID("--user", svcName); userErr == nil {
			return userPID, nil
		}
	}
	return pid, err
}

// serviceMainPID asks one service manager (scope "--system" or "--user") for
// a service's main PID.
func serviceMainPID(scope, svcName string) (int, error) {
	out, err := sysbin.Command("systemctl", scope, "show", "-p", "MainPID", "--value", "--", svcName).Output()
	if err != nil {
		return 0, err
	}
	pid, err := strconv.Atoi(strings.TrimSpace(string(out)))
	if err != nil || pid == 0 {
		return 0, fmt.Errorf("service %q not running", svcName)
	}
	return pid, nil
}
