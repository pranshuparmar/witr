//go:build linux

package target

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/pranshuparmar/witr/internal/batch"
	procpkg "github.com/pranshuparmar/witr/internal/proc"
)

// FindName finds the processes name fits in any way, the closest first.
func FindName(name string) ([]Found, error) {
	l := lookup{name: name, services: oneService(resolveSystemdServiceMainPID)}
	l.candidates, _ = candidates()
	l.skip, l.nameOnly = callerChain()
	l.pipeline = pipelineMates
	found := withServices(name, l.find())
	if len(found) == 0 {
		return nil, NameNotFound(name)
	}
	return found, nil
}

// candidates are the running processes as a name lookup sees them.
func candidates() ([]Candidate, error) {
	var out []Candidate
	for _, r := range nameRows() {
		out = append(out, Candidate{PID: r.pid, Names: []string{r.name}, Cmdline: r.cmdline})
	}
	return out, nil
}

// resolveExact finds processes whose whole name is name, or when there are
// none, those with it as a whole argument, as on every OS.
func resolveExact(name string) ([]int, error) {
	var byName, byCmdline []int
	lower := strings.ToLower(name)
	skip, nameOnly := callerChain()
	var pids []int
	for _, r := range nameRows() {
		pids = append(pids, r.pid)
		if lower == strconv.Itoa(r.pid) || skip[r.pid] {
			continue
		}
		switch {
		// The name cut at CommLen, as ps, top and pgrep show it, names the
		// process too.
		case strings.ToLower(r.name) == lower, len(r.comm) == procpkg.CommLen && strings.ToLower(r.comm) == lower:
			byName = append(byName, r.pid)
		case !nameOnly[r.pid] && MatchesExactToken(strings.ToLower(r.cmdline), lower):
			byCmdline = append(byCmdline, r.pid)
		}
	}
	byCmdline = outsidePipeline(byCmdline, skip, pids)
	// Only consult systemd when no process is called that. Most services'
	// main processes are, so this skips a systemctl fork on the common path and
	// only pays it when resolving a service whose process name differs (or a
	// service that isn't currently running).
	var services []int
	if len(byName) == 0 {
		services = oneService(resolveSystemdServiceMainPID)(name)
	}
	if len(services)+len(byName) == 0 {
		services = calledExactly(name)
	}
	if len(services) > 0 {
		byCmdline = nil // these only have the service's name as an argument
	}
	return mergeExact(name, services, byName, byCmdline)
}

// nameRow is what a name lookup goes by for one process: its whole name, the
// kernel's own copy of it, cut at CommLen, and its command line.
type nameRow struct {
	pid                 int
	name, comm, cmdline string
}

func nameRows() []nameRow {
	entries, _ := os.ReadDir("/proc")
	var rows []nameRow
	for _, e := range entries {
		pid, err := strconv.Atoi(e.Name())
		if err != nil {
			continue
		}
		r := nameRow{pid: pid}
		if comm, err := os.ReadFile("/proc/" + e.Name() + "/comm"); err == nil {
			r.comm = strings.TrimSpace(string(comm))
			r.name = programNameOf(e.Name(), r.comm)
		}
		if cmdline, err := os.ReadFile("/proc/" + e.Name() + "/cmdline"); err == nil {
			r.cmdline = strings.TrimSpace(strings.ReplaceAll(string(cmdline), "\x00", " "))
		}
		rows = append(rows, r)
	}
	return rows
}

// programNameOf is a process's name: its comm, or its whole name from its
// command line when the kernel cut comm short or comm is only the main
// thread's name (proc.FullComm).
func programNameOf(pid, comm string) string {
	if len(comm) < procpkg.CommLen && !procpkg.MainThreadNamed(comm) {
		return comm
	}
	cmdline, err := os.ReadFile("/proc/" + pid + "/cmdline")
	if err != nil {
		return comm
	}
	return procpkg.FullComm(comm, cmdline)
}

// resolveSystemdServiceMainPID tries to resolve a systemd service and returns
// its MainPID if running: a system service, or else one of the caller's own
// user services.
func resolveSystemdServiceMainPID(name string) (int, error) {
	// systemctl would take it for a pattern, and answer for any unit that fits.
	if strings.ContainsAny(name, "*?[") {
		return 0, fmt.Errorf("invalid service name %q", name)
	}
	// Accept both foo and foo.service
	svcName := name
	if !strings.HasSuffix(svcName, ".service") {
		svcName += ".service"
	}
	if !systemdRuns() {
		return 0, errors.New("systemd isn't running")
	}
	ctx, cancel := context.WithTimeout(batch.Context(), systemctlWait)
	defer cancel()
	pid, err := serviceMainPID(ctx, "--system", svcName)
	if err != nil && os.Geteuid() != 0 {
		if userPID, userErr := serviceMainPID(ctx, "--user", svcName); userErr == nil {
			return userPID, nil
		}
	}
	return pid, err
}

// systemdRuns is procpkg.SystemdRuns: systemctl, when it's there but systemd
// isn't (many containers, WSL), only takes its time to say so. A variable for
// tests.
var systemdRuns = procpkg.SystemdRuns

// systemctlWait is procpkg.SystemctlWait, for both service managers together;
// a variable for tests.
var systemctlWait = procpkg.SystemctlWait

// serviceMainPID asks one service manager (scope "--system" or "--user") for
// a service's main PID.
func serviceMainPID(ctx context.Context, scope, svcName string) (int, error) {
	out, err := procpkg.Systemctl(ctx, scope, "show", "-p", "MainPID", "--value", "--", svcName)
	if err != nil {
		return 0, err
	}
	pid, err := strconv.Atoi(strings.TrimSpace(string(out)))
	if err != nil || pid == 0 {
		return 0, fmt.Errorf("service %q not running", svcName)
	}
	return pid, nil
}
