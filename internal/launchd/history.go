package launchd

import (
	"slices"
	"strconv"
	"strings"
	"time"
)

// JobRun is one run of a job in launchd's log.
type JobRun struct {
	PID     int
	Program string
	Start   time.Time // zero when the log begins after it
	Seen    time.Time // of such a run, when the log first has it before its end
	Because string    // launchd's reason for starting it
	Exit    *LogEntry // nil while it runs, or when the system went down first; a LogReason when launchd has only that
	Reason  *LogEntry // the system's own reason for ending it
	Stop    *LogEntry // the request to stop it that came before the end
	// Instance says that launchd started it beside the job, under a label of
	// its own: a process for each connection to Remote Login, or each user of
	// an XPC service.
	Instance bool
}

// EndedAt is when the run ended, zero when the log doesn't say.
func (r JobRun) EndedAt() time.Time {
	if r.Exit == nil {
		return time.Time{}
	}
	return r.Exit.At
}

// StartedAt is when the run started: as logged, else counted back from its
// end, which says how long it ran.
func (r JobRun) StartedAt() time.Time {
	if r.Start.IsZero() && r.Exit != nil && r.Exit.RanFor > 0 {
		return r.Exit.At.Add(-r.Exit.RanFor)
	}
	return r.Start
}

// JobHistory is what launchd's log says of one job, or of one app, whose
// every instance has a label of its own.
type JobHistory struct {
	Domain string
	Label  string // as last logged
	Runs   []JobRun
	// Unload and Disable are the last requests to unload and to disable it,
	// nil once it has started, or was enabled, again.
	Unload  *LogEntry
	Disable *LogEntry
	Failed  int // how many runs in a row ended badly, the last included
	// Throttled is how long launchd holds the next start back.
	Throttled time.Duration
}

// maxRuns is how many of a job's last runs a history keeps, of those that ended
// and of those that didn't, and as many of the processes with a label of their
// own.
const maxRuns = 5

// Histories sorts the log's entries by job.
func Histories(entries []LogEntry) map[string]*JobHistory {
	jobs := map[string]*JobHistory{}
	for i := range entries {
		e := &entries[i]
		key := e.Domain + "/" + CleanLabel(e.Label)
		h := jobs[key]
		if h == nil {
			h = &JobHistory{Domain: e.Domain}
			jobs[key] = h
		}
		h.Label = e.Label
		h.add(e)
	}
	return jobs
}

// OtherDomain is a user's other domain: user/501 for gui/501, and the other way
// round. "" for a domain that isn't a user's.
func OtherDomain(domain string) string {
	switch kind, id, _ := strings.Cut(domain, "/"); kind {
	case "gui":
		return "user/" + id
	case "user":
		return "gui/" + id
	}
	return ""
}

// LastDisable is the last request to disable the job label in domain, nil for
// none on record. launchd has one list of what is disabled for both domains of
// a user, and logs the one that was named.
func LastDisable(jobs map[string]*JobHistory, domain, label string) *LogEntry {
	var last *LogEntry
	for _, d := range []string{domain, OtherDomain(domain)} {
		if h := jobs[d+"/"+CleanLabel(label)]; h != nil && h.Disable != nil && (last == nil || h.Disable.At.After(last.At)) {
			last = h.Disable
		}
	}
	return last
}

func (h *JobHistory) add(e *LogEntry) {
	switch e.Kind {
	case LogSpawned:
		h.Runs = append(h.Runs, JobRun{PID: e.PID, Program: e.Program, Start: e.At, Because: e.Because, Instance: isInstance(e.Label)})
		h.trim(isInstance(e.Label), false)
		h.Unload, h.Throttled = nil, 0
	case LogExited:
		for i := range h.Runs { // the reason of the same end came first
			if r := &h.Runs[i]; r.PID == e.PID && r.Exit != nil && r.Exit.Kind == LogReason && e.At.Sub(r.Exit.At) < stopWait {
				r.Exit = e
				return
			}
		}
		r := h.run(e.PID)
		if r == nil {
			h.Runs = append(h.Runs, JobRun{PID: e.PID, Instance: isInstance(e.Label)})
			r = &h.Runs[len(h.Runs)-1]
		}
		h.end(r, e)
	case LogReason:
		if r := h.ending(e); r != nil {
			r.Reason = e
			h.end(r, e.exit())
		}
	case LogStopped:
		if r := h.ending(e); r != nil {
			r.Stop = e
		}
		if e.Unloads {
			h.Unload, h.Throttled = e, 0
		}
	case LogDisabled:
		h.Disable = e
	case LogEnabled:
		h.Disable = nil
	case LogThrottled:
		h.Throttled = e.Wait
	case LogRemoved:
		h.Throttled = 0
	}
}

// end puts e, how r ended, into it.
func (h *JobHistory) end(r *JobRun, e *LogEntry) {
	r.Exit = e
	if r.Stop != nil && !r.Stop.ends(e) {
		r.Stop = nil
	}
	if r.Stop == nil && (e.Signal != "" || e.Code != 0) {
		h.Failed++
	} else {
		h.Failed = 0
	}
	h.trim(r.Instance, true)
}

// ending is the run that e, an entry about how a process of the job is to end,
// is about: one that the log began after, too. nil for an entry that has no
// PID, or that of a run whose end the log already has.
func (h *JobHistory) ending(e *LogEntry) *JobRun {
	if r := h.run(e.PID); r != nil || e.PID <= 0 {
		return r
	}
	for _, r := range h.Runs {
		if r.PID == e.PID && e.At.Sub(r.EndedAt()) < stopWait {
			return nil
		}
	}
	h.Runs = append(h.Runs, JobRun{PID: e.PID, Seen: e.At, Instance: isInstance(e.Label)})
	h.trim(isInstance(e.Label), false)
	return h.run(e.PID)
}

// stopWait is how long a job may take to end after it was asked to: launchd
// itself waits 20 seconds, unless the job's plist says otherwise.
const stopWait = 2 * time.Minute

// ends reports whether e, a request to signal, stop or unload a job, is what
// its exit came of: a signal that programs handle, such as SIGHUP, may have
// been sent hours before.
func (e *LogEntry) ends(exit *LogEntry) bool {
	switch {
	case e.Unloads, e.Signal != "" && e.Signal == exit.Signal:
		return true
	case exit.At.Sub(e.At) > stopWait:
		return false
	}
	switch e.Signal {
	case "", "SIGTERM", "SIGINT", "SIGQUIT", "SIGKILL", "SIGABRT":
		return true
	}
	return false
}

// run is the job's run as pid that hasn't ended, or the last one for an entry
// without a PID (a job that is unloaded once its process has gone).
func (h *JobHistory) run(pid int) *JobRun {
	for i := len(h.Runs) - 1; i >= 0; i-- {
		if r := &h.Runs[i]; r.PID == pid && r.Exit == nil {
			return r
		}
	}
	return nil
}

// trim drops the oldest run of a kind that has more than maxRuns: by time, not
// by its place in the log, and those that ended apart from those that didn't,
// so that lines somebody adds don't push the last real end out.
func (h *JobHistory) trim(instance, ended bool) {
	n, oldest := 0, -1
	for i := range h.Runs {
		r := &h.Runs[i]
		if r.Instance != instance || (r.Exit != nil) != ended {
			continue
		}
		if n++; oldest < 0 || r.at().Before(h.Runs[oldest].at()) {
			oldest = i
		}
	}
	if n > maxRuns {
		h.Runs = slices.Delete(h.Runs, oldest, oldest+1)
	}
}

// LastAs is the job's own run since booted that ended last of those that ended
// as st, launchd's memory of the last one, has it; nil for none.
func (h *JobHistory) LastAs(st JobState, booted time.Time) *JobRun {
	var last *JobRun
	for i := range h.Runs {
		r := &h.Runs[i]
		if r.Instance || r.Exit == nil || r.Exit.At.Before(booted) || !st.EndedAs(r.Exit) {
			continue
		}
		if last == nil || !r.Exit.At.Before(last.Exit.At) {
			last = r
		}
	}
	return last
}

// Last is the run that ended last, nil when none has. A run from before
// booted without an end on record ended when the system went down.
func (h *JobHistory) Last(booted time.Time) *JobRun {
	var last *JobRun
	for i := range h.Runs {
		r := &h.Runs[i]
		if r.Exit == nil && !r.at().Before(booted) {
			continue
		}
		if last == nil || !r.at().Before(last.at()) {
			last = r
		}
	}
	return last
}

func (r *JobRun) at() time.Time {
	switch {
	case r.Exit != nil:
		return r.Exit.At
	case r.Start.IsZero():
		return r.Seen
	}
	return r.Start
}

// Running is the PID of a run since booted that hasn't ended, 0 for none. One
// that maxRuns others of its kind have followed is over, whatever the log lacks.
func (h *JobHistory) Running(booted time.Time) int {
	seen := map[bool]int{}
	for i := len(h.Runs) - 1; i >= 0; i-- {
		r := h.Runs[i]
		if seen[r.Instance]++; seen[r.Instance] <= maxRuns && r.Exit == nil && !r.at().Before(booted) {
			return r.PID
		}
	}
	return 0
}

// IsInstance reports whether the process pid, which hasn't ended, had a label of
// its own: launchd runs one for each connection or request of such a job.
func (h *JobHistory) IsInstance(pid int) bool {
	r := h.run(pid)
	return r != nil && r.Instance
}

// CleanLabel is how a job's label reads to a person: an app's launchd label
// ("application.com.apple.Terminal.1152921500311915999.1152921500311916004")
// loses its "application." prefix and instance numbers, and any job's its
// instance's UUID ("com.apple.mdworker.shared.0E000000-0700-0000-0000-000000000000").
func CleanLabel(label string) string {
	rest, app := strings.CutPrefix(label, "application.")
	parts := strings.Split(rest, ".")
	for len(parts) > 1 && (isUUID(parts[len(parts)-1]) || app && isNumber(parts[len(parts)-1])) {
		parts = parts[:len(parts)-1]
	}
	return strings.Join(parts, ".")
}

// isInstance reports whether label is that of one of a job's processes: the
// job's own with a UUID after it.
func isInstance(label string) bool { return !IsApp(label) && CleanLabel(label) != label }

// IsApp reports whether label is the one launchd gives an app it was asked to
// open.
func IsApp(label string) bool { return strings.HasPrefix(label, "application.") }

func isNumber(part string) bool {
	_, err := strconv.ParseUint(part, 10, 64)
	return err == nil
}

// isUUID reports whether part reads "8B626215-8817-4D00-B9E7-0EB28D9A0536".
func isUUID(part string) bool {
	if len(part) != 36 {
		return false
	}
	for i, c := range part {
		switch i {
		case 8, 13, 18, 23:
			if c != '-' {
				return false
			}
		default:
			if !strings.ContainsRune("0123456789abcdefABCDEF", c) {
				return false
			}
		}
	}
	return true
}

// JobState is what `launchctl print` says of a loaded job.
type JobState struct {
	Loaded    bool
	PID       int // its running process
	Program   string
	Runs      int
	Code      int    // the last exit code, when Exited and Signal is ""
	Signal    string // the last run's signal, "SIGKILL"
	Reason    string // the kind of the system's reason for ending it, "OS_REASON_DYLD", which launchd has in place of a signal
	Exited    bool   // launchd knows how the last run ended
	Throttled bool   // its next start is held back
}

// EndedAs reports whether launchd remembers the job's last run ending as x, an
// entry of its log, says. It remembers a signal or an exit code, never both.
func (st JobState) EndedAs(x *LogEntry) bool {
	if !st.Exited || x == nil {
		return false
	}
	if st.Reason != "" && x.Kind == LogReason && x.Because != st.Reason {
		return false
	}
	return x.Signal == st.Signal && (x.Signal != "" || x.Code == st.Code)
}

// parseJobState reads the state of a job from `launchctl print
// <domain>/<label>`. Only the top level counts: nested blocks have states of
// their own.
func parseJobState(out string) JobState {
	st := JobState{Loaded: true}
	for line := range strings.Lines(out) {
		if !strings.HasPrefix(line, "\t") || strings.HasPrefix(line, "\t\t") {
			continue
		}
		k, v, ok := strings.Cut(strings.TrimSpace(line), " = ")
		if !ok {
			continue
		}
		switch k {
		case "pid":
			st.PID, _ = strconv.Atoi(v)
		case "program":
			st.Program = v
		case "runs":
			st.Runs, _ = strconv.Atoi(v)
		case "state":
			st.Throttled = v == "spawn scheduled"
		case "last exit code": // "3", "78: EX_CONFIG", "(never exited)"
			n, _, _ := strings.Cut(v, ":")
			if code, err := strconv.Atoi(n); err == nil {
				st.Code, st.Exited = code, true
			}
		case "last exit reason": // "OS_REASON_DYLD"
			st.Reason, _, _ = strings.Cut(v, " ")
			st.Signal, st.Exited = reasonSignal(st.Reason), true
		case "last terminating signal": // "Killed: 9"
			_, n, ok := cutLast(v, ": ")
			if sig, err := strconv.Atoi(n); ok && err == nil {
				st.Signal, st.Exited = signalNumber(sig), true
			}
		}
	}
	return st
}

// parseDisabled reads `launchctl print-disabled`: lines of
// `"com.example.job" => disabled`, which older systems write as `=> true`.
func parseDisabled(out string) map[string]bool {
	jobs := map[string]bool{}
	for line := range strings.Lines(out) {
		name, state, ok := cutLast(strings.TrimSpace(line), " => ")
		if !ok || len(name) < 2 || name[0] != '"' || name[len(name)-1] != '"' {
			continue
		}
		if state == "disabled" || state == "true" {
			jobs[name[1:len(name)-1]] = true
		}
	}
	return jobs
}
