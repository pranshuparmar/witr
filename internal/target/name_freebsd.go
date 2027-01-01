//go:build freebsd

package target

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/pranshuparmar/witr/internal/batch"
	procpkg "github.com/pranshuparmar/witr/internal/proc"
	"github.com/pranshuparmar/witr/internal/sysbin"
)

// isValidServiceLabel validates that a service name contains only
// safe characters to prevent command injection. Valid names contain only
// alphanumeric characters, dots, hyphens, and underscores.
var validServiceLabelRegex = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9._-]*$`)

func isValidServiceLabel(label string) bool {
	if len(label) == 0 || len(label) > 256 {
		return false
	}
	return validServiceLabelRegex.MatchString(label)
}

// maxComLen is the longest name FreeBSD keeps for a process (MAXCOMLEN).
const maxComLen = 19

// FindName finds the processes name fits in any way, the closest first.
func FindName(name string) ([]Found, error) {
	l := lookup{name: name, services: oneService(resolveRcServicePID)}
	var err error
	if l.candidates, err = candidates(); err != nil {
		return nil, err
	}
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
	rows, err := nameRows()
	if err != nil {
		return nil, err
	}
	out := make([]Candidate, len(rows))
	for i, r := range rows {
		out[i] = Candidate{PID: r.pid, Names: []string{r.comm}, Cmdline: r.args}
	}
	return out, nil
}

// resolveExact finds processes whose whole name is name, or when there are
// none, those with it as a whole argument, as on every OS.
func resolveExact(name string) ([]int, error) {
	rows, err := nameRows()
	if err != nil {
		return nil, err
	}
	var byName, byCmdline []int
	lower := strings.ToLower(name)
	skip, nameOnly := callerChain()
	pids := make([]int, 0, len(rows))
	for _, r := range rows {
		pids = append(pids, r.pid)
		// Prevent matching the PID itself as a name
		if lower == strconv.Itoa(r.pid) || skip[r.pid] {
			continue
		}
		switch {
		case r.namedExactly(lower):
			byName = append(byName, r.pid)
		case !nameOnly[r.pid] && MatchesExactToken(strings.ToLower(r.args), lower):
			byCmdline = append(byCmdline, r.pid)
		}
	}
	byCmdline = outsidePipeline(byCmdline, skip, pids)
	services := oneService(resolveRcServicePID)(name)
	if len(services)+len(byName) == 0 {
		services = calledExactly(name)
	}
	if len(services) > 0 {
		byCmdline = nil // these only have the service's name as an argument
	}
	return mergeExact(name, services, byName, byCmdline)
}

// nameRow is one process's name (untruncated where its first argument shows
// more) and command line, for ResolveName.
type nameRow struct {
	pid        int
	comm, args string
	raw        string // the kernel's name, cut at maxComLen, as ps shows it
}

// namedExactly reports whether r is named name (lowercase) for --exact: its
// whole name, or the name cut at maxComLen, as ps, top and pgrep show it.
func (r nameRow) namedExactly(name string) bool {
	return strings.ToLower(r.comm) == name || len(r.raw) == maxComLen && strings.ToLower(r.raw) == name
}

// nameRows lists every process's name and command line from the kernel,
// byte for byte, so a name with a blank, a tab, a newline or bytes that
// aren't UTF-8 can be found. ps's text is the fallback.
func nameRows() ([]nameRow, error) {
	procs, err := procpkg.KernelProcesses()
	if err != nil {
		return psNameRows()
	}
	rows := make([]nameRow, 0, len(procs))
	for _, p := range procs {
		r := nameRow{pid: p.PID, comm: p.Comm, raw: p.Comm}
		if len(p.Args) > 0 {
			r.comm = untruncated(p.Comm, p.Args[0], maxComLen)
			r.args = strings.Join(p.Args, " ")
		}
		rows = append(rows, r)
	}
	return rows, nil
}

// psNameRows reads ps's columns. A name with a blank in it is cut there.
func psNameRows() ([]nameRow, error) {
	cmd := sysbin.Command("ps", "-axww", "-o", "pid", "-o", "comm", "-o", "args")
	cmd.Env = procpkg.PSEnv()
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("failed to list processes: %w", err)
	}
	var rows []nameRow
	for i, line := range strings.Split(string(out), "\n") {
		fields := strings.Fields(line)
		if i == 0 || len(fields) < 2 {
			continue
		}
		pid, err := strconv.Atoi(fields[0])
		// ps lists itself. It has exited by now, so `witr -x ps` would name a
		// process that no longer exists.
		if err != nil || pid == cmd.Process.Pid {
			continue
		}
		r := nameRow{pid: pid, comm: fields[1], raw: fields[1]}
		if len(fields) > 2 {
			r.comm = untruncated(fields[1], fields[2], maxComLen)
			r.args = strings.Join(fields[2:], " ")
		}
		rows = append(rows, r)
	}
	return rows, nil
}

// serviceStatusWait is how long an rc.d script's status command may take: it can
// be anyone's program, and hang. A variable for tests.
var serviceStatusWait = 5 * time.Second

// serviceStatus is what "service name status" prints. When its time is up, the
// script is ended with all it started.
func serviceStatus(name string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(batch.Context(), serviceStatusWait)
	defer cancel()
	cmd := sysbin.CommandContext(ctx, "service", name, "status")
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error { return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) }
	cmd.WaitDelay = time.Second // for a program that left the group and holds the output
	out, err := cmd.Output()
	if errors.Is(err, exec.ErrWaitDelay) { // only after exit status 0
		err = nil
	}
	return out, err
}

// hasRcScript is procpkg.HasRcScript. A variable for tests.
var hasRcScript = procpkg.HasRcScript

// resolveRcServicePID tries to resolve a FreeBSD rc.d service and returns its PID if running.
func resolveRcServicePID(name string) (int, error) {
	// Validate input before using in command
	if !isValidServiceLabel(name) {
		return 0, fmt.Errorf("invalid service name %q", name)
	}

	// The script's pidfile, when its PID runs what the script starts.
	if pid := procpkg.RcServicePID(name); pid > 0 {
		return pid, nil
	}

	if !hasRcScript(name) {
		return 0, fmt.Errorf("service %q not found", name)
	}

	// Try service <name> status
	out, err := serviceStatus(name)
	if err == nil {
		outStr := string(out)
		// Look for "is running as pid <number>" or "PID: <number>"
		if strings.Contains(outStr, "is running") {
			// Extract PID from output
			if idx := strings.Index(outStr, "pid "); idx != -1 {
				start := idx + 4
				end := start
				for end < len(outStr) && outStr[end] >= '0' && outStr[end] <= '9' {
					end++
				}
				if end > start {
					pid, err := strconv.Atoi(outStr[start:end])
					if err == nil && pid > 0 {
						return pid, nil
					}
				}
			}
		}
	}

	return 0, fmt.Errorf("service %q not found", name)
}
