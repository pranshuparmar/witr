//go:build darwin

package target

import (
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/pranshuparmar/witr/internal/launchd"
	procpkg "github.com/pranshuparmar/witr/internal/proc"
	"github.com/pranshuparmar/witr/internal/sysbin"
)

// isValidServiceLabel validates that a launchd service label contains only
// safe characters to prevent command injection. Valid labels contain only
// alphanumeric characters, dots, hyphens, underscores, and what Homebrew's
// formulae have in their names: sh.brew.mysql@8.4.
var validServiceLabelRegex = regexp.MustCompile(`^[a-zA-Z0-9._@+-]+$`)

func isValidServiceLabel(label string) bool {
	if len(label) == 0 || len(label) > 256 {
		return false
	}
	return validServiceLabelRegex.MatchString(label)
}

// FindName finds the processes name fits in any way, the closest first.
func FindName(name string) ([]Found, error) {
	l := lookup{name: name, services: jobPIDs}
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
	out := make([]Candidate, 0, len(rows))
	for _, r := range rows {
		c := Candidate{PID: r.pid, Names: []string{r.name()}, Cmdline: r.args}
		if strings.HasPrefix(r.comm, "/") {
			c.Path = r.comm
		}
		if r.exe != "" && r.exe != c.Names[0] {
			c.Names = append(c.Names, r.exe)
		}
		if app := AppName(r.comm); app != "" && !slices.Contains(c.Names, app) {
			c.App, c.Names = app, append(c.Names, app)
		}
		out = append(out, c)
	}
	return out, nil
}

// resolveExact finds processes whose whole name is name, or when there are
// none, the programs of the app called that ("Visual Studio Code" runs Code),
// and then those with it as a whole argument, as on every OS.
func resolveExact(name string) ([]int, error) {
	rows, err := nameRows()
	if err != nil {
		return nil, err
	}
	var byName, byApp, byCmdline []int
	lower := strings.ToLower(name)
	skip, nameOnly := callerChain()
	pids := make([]int, 0, len(rows))
	for _, r := range rows {
		pids = append(pids, r.pid)
		// Prevent matching the PID itself as a name
		if lower == strconv.Itoa(r.pid) || skip[r.pid] {
			continue
		}
		comm := strings.ToLower(r.comm)
		switch {
		case comm == lower, comm[strings.LastIndex(comm, "/")+1:] == lower, strings.ToLower(r.exe) == lower:
			byName = append(byName, r.pid)
		case strings.ToLower(AppName(r.comm)) == lower:
			byApp = append(byApp, r.pid)
		case !nameOnly[r.pid] && MatchesExactToken(strings.ToLower(r.args), lower):
			byCmdline = append(byCmdline, r.pid)
		}
	}
	byCmdline = outsidePipeline(byCmdline, skip, pids)
	if len(byName) == 0 {
		byName = byApp
	}
	label := jobLabel(name)
	services := oneService(resolveLaunchdServicePID)(label)
	if len(services) == 0 && len(byName) == 0 && len(byCmdline) == 0 {
		services = userJobPIDs(label)
	}
	if len(services)+len(byName) == 0 {
		services = calledExactly(name)
	}
	if len(services) > 0 {
		byCmdline = nil // these only have the service's name as an argument
	}
	return mergeExact(name, services, byName, byCmdline)
}

// nameRow is what a name lookup goes by for one process: what ps calls its
// executable (a full path that may hold spaces), the name of the file it
// runs, which the process list shows, and its command line.
type nameRow struct {
	pid             int
	comm, exe, args string
}

// name is the process's name: the file name when ps gives a path, all of it
// when a program or a login shell called itself something else ("-zsh",
// "postgres: writer", "npm exec vite").
func (r nameRow) name() string {
	program, _, _ := strings.Cut(r.comm, " ")
	if strings.HasPrefix(r.comm, "/") || strings.Contains(program, "/") {
		return r.comm[strings.LastIndex(r.comm, "/")+1:]
	}
	return r.comm
}

// nameRows lists every process. The executable and the command line come
// from separate listings, so neither is split at a space.
func nameRows() ([]nameRow, error) {
	comms, err := psColumn("comm")
	if err != nil {
		return nil, fmt.Errorf("failed to list processes: %w", err)
	}
	args, err := psColumn("args")
	if err != nil {
		return nil, fmt.Errorf("failed to list processes: %w", err)
	}
	listed := make([]int, 0, len(comms))
	for pid := range comms {
		listed = append(listed, pid)
	}
	exes := procpkg.ExecutableNames(listed)
	rows := make([]nameRow, 0, len(comms))
	for pid, comm := range comms {
		r := nameRow{pid: pid, comm: comm, exe: exes[pid], args: args[pid]}
		// ps names a zombie "<defunct>" in both columns; every report and
		// list names it after its command, as Linux and FreeBSD do, so the
		// lookup does too.
		if kernelName := procpkg.Undefunct(pid, comm); kernelName != comm {
			r.comm = kernelName
			if r.args == procpkg.DefunctName {
				r.args = kernelName
			}
		}
		rows = append(rows, r)
	}
	return rows, nil
}

// psColumn lists one ps column for every process, by PID, in the locale witr
// reads ps in.
func psColumn(column string) (map[int]string, error) {
	cmd := sysbin.Command("ps", "-axo", "pid=,"+column+"=")
	cmd.Env = procpkg.PSEnv()
	out, err := cmd.Output()
	if err != nil {
		return nil, err
	}
	rows := parsePSColumn(string(out))
	// ps lists itself. It has exited by now, so `witr -x ps` would name a
	// process that no longer exists.
	delete(rows, cmd.Process.Pid)
	return rows, nil
}

// parsePSColumn reads "pid value" lines; the value is the rest of the line,
// spaces included.
func parsePSColumn(out string) map[int]string {
	rows := map[int]string{}
	for line := range strings.Lines(out) {
		pidText, value, _ := strings.Cut(strings.TrimSpace(line), " ")
		if pid, err := strconv.Atoi(pidText); err == nil {
			rows[pid] = strings.TrimSpace(value)
		}
	}
	return rows
}

// jobPIDs are the processes of the launchd job labelled name: its own, or the
// several that launchd started of it, one for each connection for example.
func jobPIDs(name string) []int {
	name = jobLabel(name)
	if pid, err := resolveLaunchdServicePID(name); err == nil {
		return []int{pid}
	}
	return userJobPIDs(name)
}

// jobLabel is the label to look for a job called name by: name, or when no job
// has it, the other one that a Homebrew service can have, if a job has that. A
// job labelled name is the one that's meant, also when it isn't running and
// the other is. A job is called as its plist is, too: ssh for ssh.plist, whose
// label is com.openssh.sshd.
func jobLabel(name string) string {
	if !isValidServiceLabel(name) {
		return name
	}
	labels := launchd.Labels(name)
	for _, p := range jobPlists() {
		if p.Label != name {
			continue
		}
		if own := p.OwnLabel(); !slices.Contains(labels, own) {
			labels = append(labels, own)
		}
	}
	if len(labels) == 1 {
		return name
	}
	for _, label := range labels {
		for _, domain := range launchd.UserDomains() {
			if st, _ := launchd.StateOf(domain, label); st.Loaded {
				return label
			}
		}
	}
	return name
}

// jobPlists is launchd.JobPlists. A variable for tests.
var jobPlists = launchd.JobPlists

// userJobPIDs is jobPIDs without the system's jobs of a single process.
func userJobPIDs(name string) []int {
	if pid := agentPID(name); pid > 0 {
		return []int{pid}
	}
	if !strings.Contains(name, ".") {
		return nil // no job of several processes has such a label, and asking takes a while
	}
	return instancePIDs(name)
}

// instancePIDs is launchd.InstancePIDs. A variable for tests.
var instancePIDs = launchd.InstancePIDs

// agentPID is the PID of the user's own launchd job labelled name, an agent's
// or an app's, 0 when none runs. A variable for tests.
var agentPID = func(name string) int {
	if !isValidServiceLabel(name) {
		return 0
	}
	for _, domain := range launchd.UserDomains() {
		if domain == "system" {
			continue // resolveLaunchdServicePID's
		}
		if st, _ := launchd.StateOf(domain, name); st.PID > 0 {
			return st.PID
		}
	}
	return 0
}

// resolveLaunchdServicePID tries to resolve a launchd service and returns its PID if running.
func resolveLaunchdServicePID(name string) (int, error) {
	// Validate input before using in command
	if !isValidServiceLabel(name) {
		return 0, fmt.Errorf("invalid service name %q", name)
	}

	// Try common launchd service label patterns
	labels := []string{
		name,
		"com.apple." + name,
		"org." + name,
		"io." + name,
	}

	for _, label := range labels {
		// All labels are derived from validated name, so they're safe
		// launchctl print system/<label> or gui/<uid>/<label>
		out, err := sysbin.Command("launchctl", "print", "system/"+label).Output()
		if err == nil {
			// Parse output to find PID
			// Look for "pid = <number>"
			for line := range strings.Lines(string(out)) {
				line = strings.TrimSpace(line)
				if strings.HasPrefix(line, "pid = ") {
					pidStr := strings.TrimPrefix(line, "pid = ")
					pid, err := strconv.Atoi(strings.TrimSpace(pidStr))
					if err == nil && pid > 0 {
						return pid, nil
					}
				}
			}
		}
	}

	return 0, fmt.Errorf("service %q not found", name)
}
