//go:build darwin

package launchd

import (
	"maps"
	"math"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/pranshuparmar/witr/internal/batch"
	"github.com/pranshuparmar/witr/internal/sysbin"
)

// state is what launchd knows of every job in every domain at one moment,
// from `launchctl dumpstate`. Unlike `launchctl print <domain>`, it needs no
// root for the domains of other users and other processes, so it names jobs
// the other commands don't: the XPC services and extensions launchd runs for
// one process (pid/<pid>), and the agents of system accounts (user/<uid>).
type state struct {
	at         time.Time
	jobs       map[int]stateJob    // running jobs, by PID
	coalitions map[uint64]stateJob // by the resource coalition launchd made for the job
	complete   bool                // every running job is in jobs
}

// stateJob is one job of a state.
type stateJob struct {
	label, domain string
	// user is the ID of the user whose domain it is in, or below, and "" in
	// the system's and the pid/<pid> domains.
	user  string
	files jobFiles
}

// dumpState is `launchctl dumpstate`. A variable for tests.
var dumpState = func() (string, error) {
	out, err := sysbin.Command("launchctl", "dumpstate").Output()
	return string(out), err
}

// parseState reads `launchctl dumpstate`: a block for each domain, with its
// list of services, and one for each job, as `launchctl print <domain>/<label>`
// prints it. Each is named by its service path and closed by a brace in the
// first column.
//
// launchctl prints a job's environment and label as they are, line breaks
// included, so any user's job can hold text that reads like another block. So
// a job counts only when a domain lists it, a domain only when the system's
// domain (which comes first, before anything a user can set) or one of its
// subdomains lists it, and nothing counts that appears twice or doesn't add
// up. complete is then false, and what's missing is unknown rather than absent.
// What a user's text can still say within the user's own domains, runs and
// coalitionJob check against the kernel.
func parseState(out string) *state {
	s := &state{jobs: map[int]stateJob{}, coalitions: map[uint64]stateJob{}, complete: true}
	blocks := map[string]string{}
	twice := map[string]bool{}
	for out != "" {
		header, rest, _ := strings.Cut(out, "\n")
		path, isBlock := strings.CutSuffix(header, " = {")
		if !isBlock || path == "" || path[0] == '\t' {
			out = rest
			continue
		}
		body, after, closed := strings.Cut(rest, "\n}\n")
		if !closed {
			body = rest // the last block
		}
		out = after
		if _, seen := blocks[path]; seen {
			twice[path] = true
		}
		blocks[path] = body
	}

	claimed := map[int]bool{}
	domains := []string{"system"}
	users := map[string]string{} // by domain, as stateJob's user
	for i := 0; i < len(domains); i++ {
		domain := domains[i]
		body, ok := blocks[domain]
		if !ok || twice[domain] {
			s.complete = false
			continue
		}
		count, subdomains := domainSummary(body)
		for _, d := range subdomains {
			user, ok := subdomainUser(users[domain], d)
			if !ok {
				s.complete = false
				continue
			}
			if !slices.Contains(domains, d) {
				domains = append(domains, d)
				users[d] = user
			}
		}
		listed := parseDomainJobs(body)
		if len(listed) != count {
			s.complete = false
			continue
		}
		for _, l := range listed {
			path := domain + "/" + l.label
			files := parseJobPrint(blocks[path])
			if twice[path] || files.pid != l.pid {
				s.complete = false
				continue
			}
			// The text is several megabytes, and a job's strings are parts of it.
			job := stateJob{strings.Clone(l.label), strings.Clone(domain), strings.Clone(users[domain]), files.clone()}
			switch {
			case l.pid == 0:
			case claimed[l.pid]:
				delete(s.jobs, l.pid)
				s.complete = false
			default:
				claimed[l.pid] = true
				s.jobs[l.pid] = job
			}
			// The services launchd runs for a process share its coalition, whose
			// name is the label of the job it was made for.
			if files.coalition > 0 && files.coalitionName == l.label {
				if _, taken := s.coalitions[files.coalition]; taken {
					job = stateJob{} // two jobs can't both be it, so neither is
				}
				s.coalitions[files.coalition] = job
			}
		}
	}
	return s
}

// subdomainUser is the user whose domain d is, when a domain of user's lists
// it, with user "" for the system's domain. ok is false for a domain that no
// domain of a user's has below it.
func subdomainUser(user, d string) (of string, ok bool) {
	kind, id, _ := strings.Cut(d, "/")
	switch kind {
	case "system":
		return "", false
	case "pid":
		return "", user == ""
	case "user", "gui":
		return id, user == "" || user == id
	}
	return user, true
}

// domainSummary reads, from a domain's block, how many services it says it
// has and the domains below it. Both come before its environment, which can
// hold anything.
func domainSummary(body string) (services int, subdomains []string) {
	inList := false
	for line := range strings.Lines(body) {
		text := strings.TrimSpace(line)
		switch {
		case strings.HasPrefix(line, "\t\t"):
			if inList {
				subdomains = append(subdomains, text)
			}
			continue
		case strings.HasPrefix(line, "\tservices = {"), strings.HasPrefix(line, "\tenvironment = {"):
			return services, subdomains
		}
		inList = text == "subdomains = {"
		if n, ok := strings.CutPrefix(text, "service count = "); ok {
			services, _ = strconv.Atoi(n)
		}
	}
	return services, subdomains
}

// clone is f with strings of its own, so it doesn't keep what it was parsed
// from in memory.
func (f jobFiles) clone() jobFiles {
	for _, s := range []*string{&f.plist, &f.stdout, &f.stderr, &f.keepAlive, &f.kind, &f.calendar, &f.watchPaths, &f.queueDirectories, &f.coalitionName} {
		*s = strings.Clone(*s)
	}
	return f
}

var (
	stateMu sync.Mutex
	// current is the last state read, nil before the first or when launchctl
	// gave none.
	current *state
	// preloaded is set during a batch run that read the state for all its
	// processes, which then ask launchctl nothing else.
	preloaded bool
	// failed is when launchctl last gave no state, zero once it gives one.
	failed time.Time
)

const (
	// retryState is how long after launchctl gave no state it is asked again.
	retryState = 10 * time.Second
	// coalitionAge is how old a state may be to say which job a coalition
	// is of: the job is gone once its app quits.
	coalitionAge = 2 * time.Second
)

// Prefetch reads launchd's state for a batch run about to look up pids, in
// one call instead of several for each process, and the plists of their jobs.
// Where launchctl gives none, it asks about each of pids, a few at a time.
func Prefetch(pids []int) {
	if !batch.Active() {
		return
	}
	s := readState()
	setState(s, s != nil)
	if s == nil {
		prefetchBlame(pids)
		return
	}
	batch.OnEnd(func() { setState(s, false) })
	files := map[string]bool{}
	for _, pid := range pids {
		if job, ok := s.jobs[pid]; ok {
			files[jobPlist(job.label, job.files)] = true
		}
	}
	delete(files, "")
	readPlists(slices.Sorted(maps.Keys(files)))
}

func setState(s *state, forRun bool) {
	stateMu.Lock()
	defer stateMu.Unlock()
	current, preloaded, failed = s, forRun, time.Time{}
	if s == nil {
		failed = time.Now()
	}
}

// readState reads launchd's state now, or nil when launchctl gives none.
func readState() *state {
	at := time.Now()
	out, err := dumpState()
	if err != nil {
		return nil
	}
	s := parseState(out)
	if len(s.jobs) == 0 {
		return nil
	}
	s.at = at
	return s
}

// preloadedState is the batch run's state, or nil when it read none.
func preloadedState() *state {
	stateMu.Lock()
	defer stateMu.Unlock()
	if !preloaded {
		return nil
	}
	return current
}

// anyAge is the maxAge of a caller to whom a state's age doesn't matter.
const anyAge = time.Duration(math.MaxInt64)

// stateFor is a state that knows pid: the last one read, unless pid started
// after it. A process's job doesn't change while it runs, so the state's age
// doesn't matter otherwise, except to callers that give a maxAge. A batch run
// sees one state throughout. nil when launchctl gives none, which it isn't
// asked for again in a run, or for a while. What an earlier question of witr
// mcp read, or failed to, doesn't count (batch.Expire).
func stateFor(pid int, maxAge time.Duration) *state {
	stateMu.Lock()
	defer stateMu.Unlock()
	if current != nil && batch.Fresh(current.at, maxAge) && startedBefore(pid, current.at) {
		return current
	}
	if !failed.IsZero() && batch.Fresh(failed, retryState) {
		return nil
	}
	s := readState()
	if s == nil {
		failed = time.Now()
		return nil
	}
	current, failed = s, time.Time{}
	return s
}

// CoalitionOf is the ID of the resource coalition the kernel has pid in, 0
// when it won't say. Package proc sets it.
var CoalitionOf = func(pid int) uint64 { return 0 }

// userOf is the user pid runs as. A variable for tests.
var userOf = processUID

// userID is userOf as text, "" when the kernel won't say.
func userID(pid int) string {
	uid, ok := userOf(pid)
	if !ok {
		return ""
	}
	return strconv.Itoa(uid)
}

// runs reports whether pid can be the process of job j, whatever launchctl's
// text says: launchd runs the jobs of a user's domain as that user, and those
// of a process's domain as that process's user or else in its coalition.
func (j stateJob) runs(pid int) bool {
	if j.user != "" {
		return userID(pid) == j.user
	}
	owner := (&LaunchdInfo{Domain: j.domain}).Owner()
	if owner == 0 {
		return true
	}
	if user := userID(pid); user != "" && user == userID(owner) {
		return true
	}
	id := CoalitionOf(pid)
	return id != 0 && id == CoalitionOf(owner)
}

// startedBefore reports whether pid is known to have started before t. The
// kernel's start time has microseconds. A variable for tests.
var startedBefore = func(pid int, t time.Time) bool {
	kp := kernelRecord(pid)
	if kp == nil {
		return false
	}
	return time.Unix(kp.Proc.P_starttime.Unix()).Before(t)
}

// Adopted reports whether launchd, pid's parent, only adopted it after the
// process that started it exited: launchd has a job for every process it
// starts. false when launchd's state can't be read.
func Adopted(pid int) bool {
	_, isJob, known := stateFor(pid, anyAge).jobFrom(pid)
	return known && !isJob
}

// CoalitionJob is the job whose coalition pid is in, or nil. The kernel puts
// every process a job starts, directly or through others, in the job's
// coalition, where it stays when the process that started it exits.
func CoalitionJob(pid int) *LaunchdInfo {
	id := CoalitionOf(pid)
	if id == 0 {
		return nil
	}
	s := stateFor(pid, coalitionAge)
	if s == nil {
		return nil
	}
	job := s.coalitions[id]
	if job.label == "" {
		return nil // the job was removed, as an app's is when it quits
	}
	// Launchctl's text alone doesn't make it that job's: its process has to be
	// in the coalition too, or, for a job that isn't running, pid has to be
	// one the job could have run.
	if running := job.files.pid; running > 0 && (!job.runs(running) || CoalitionOf(running) != id) || running == 0 && !job.runs(pid) {
		return nil
	}
	return job.info()
}

// jobFrom looks pid up in s: its job, when it is one, and whether s can tell,
// having been read after pid started. A complete state knows what is no job,
// but not when it names one for pid that the kernel says it can't be.
func (s *state) jobFrom(pid int) (job stateJob, isJob, known bool) {
	if s == nil {
		return stateJob{}, false, false
	}
	job, isJob = s.jobs[pid]
	if isJob && !job.runs(pid) {
		return stateJob{}, false, false
	}
	return job, isJob, (isJob || s.complete) && startedBefore(pid, s.at)
}

// info is the job's full information.
func (j stateJob) info() *LaunchdInfo {
	return jobInfo(j.label, j.domain, jobPlist(j.label, j.files), j.files)
}

// OwnerOf is Owner for the job pid runs as, 0 when it is none, or one of a
// domain only launchd's whole state shows and that wasn't read.
func OwnerOf(pid int) int {
	stateMu.Lock()
	s := current
	stateMu.Unlock()
	job, isJob, known := s.jobFrom(pid)
	if !known || !isJob {
		return 0
	}
	return (&LaunchdInfo{Domain: job.domain}).Owner()
}

// Owner is the PID of the process launchd runs the job for, when it runs in
// that process's own domain (pid/<pid>): an app's XPC services and the
// extensions it hosts. 0 for any other job.
func (info *LaunchdInfo) Owner() int {
	pid, ok := strings.CutPrefix(info.Domain, "pid/")
	if !ok {
		return 0
	}
	n, _ := strconv.Atoi(pid)
	return n
}

// stateFiles is what the last state read says of the job pid runs as, when it
// is the one of label in domain.
func stateFiles(pid int, label, domain string) (jobFiles, bool) {
	stateMu.Lock()
	s := current
	stateMu.Unlock()
	job, isJob, known := s.jobFrom(pid)
	if !known || !isJob || job.label != label || job.domain != domain {
		return jobFiles{}, false
	}
	return job.files, true
}
