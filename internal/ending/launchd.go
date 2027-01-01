package ending

import (
	"cmp"
	"fmt"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/pranshuparmar/witr/internal/launchd"
	"github.com/pranshuparmar/witr/pkg/model"
)

// brewServices lists the launchd plists of the formulae installed in
// Homebrew's folders, which `brew services` loads from there, one for each
// formula: one that has both labels goes by the newer.
func brewServices(folders ...string) []string {
	var out []string
	have := map[string]bool{}
	for _, folder := range folders {
		for _, prefix := range launchd.BrewPrefixes {
			found, _ := filepath.Glob(filepath.Join(folder, "opt", "*", prefix+"*.plist"))
			for _, p := range found {
				// An alias (redis@7 -> redis) links to the same formula.
				if formula := lastPart(strings.TrimSuffix(filepath.Base(p), ".plist")); !have[formula] {
					have[formula] = true
					out = append(out, p)
				}
			}
		}
	}
	return out
}

func lastPart(label string) string { return launchd.LastPart(label) }

// jobNames are what a search takes for the names of the job labelled label,
// which runs program. The other label that a Homebrew service can have counts
// only as a whole: what is labelled sh.brew.redis isn't called homebrew.
func (s search) jobNames(label, program string) []string {
	clean := launchd.CleanLabel(label)
	names := []string{clean, lastPart(clean), program}
	for _, other := range launchd.Labels(clean)[1:] {
		if strings.EqualFold(other, strings.TrimSpace(s.name)) {
			names = append(names, other)
		}
	}
	return names
}

// ownLabelFirst takes the jobs that name, a Homebrew service's label, found by
// their other label out of what was found, when a job that is loaded has name
// itself: that one is meant.
func ownLabelFirst(all []found, name string) []found {
	name = strings.TrimSpace(name)
	if !slices.ContainsFunc(all, func(f found) bool { return f.loaded && strings.EqualFold(f.Name, name) }) {
		return all
	}
	return slices.DeleteFunc(all, func(f found) bool {
		return slices.ContainsFunc(launchd.Labels(f.Name)[1:], func(l string) bool { return strings.EqualFold(l, name) })
	})
}

// sayWhose adds to the jobs in all whose they are, where the label alone
// doesn't say: several have it, as the system's and a user's can, or it's in
// none of own, the domains that count as the reader's, and so may run for them.
// userName names a user.
func sayWhose(all []found, own []string, userName func(uid uint32) string) {
	same := map[string]int{}
	for _, f := range all {
		if f.domain != "" {
			same[f.Name]++
		}
	}
	for i := range all {
		f := &all[i]
		if whose := ownerOf(f.domain, userName); whose != "" && (same[f.Name] > 1 || !slices.Contains(own, f.domain)) {
			f.Notes = append(f.Notes, "It's "+whose+" ("+f.domain+")")
		}
	}
}

// ownerOf says whose job one in domain is (system, gui/501, user/89), "" for a
// domain of another kind.
func ownerOf(domain string, userName func(uid uint32) string) string {
	if domain == "system" {
		return "the system's job"
	}
	kind, id, _ := strings.Cut(domain, "/")
	uid, err := strconv.ParseUint(id, 10, 32)
	if kind != "gui" && kind != "user" || err != nil {
		return ""
	}
	return "a job of the user " + userName(uint32(uid))
}

// job is what launchd knows of a job that isn't running.
type job struct {
	domain, label string
	state         launchd.JobState
	history       *launchd.JobHistory // nil when the log has nothing of it
	disabled      bool
	disable       *launchd.LogEntry // the request to disable it, nil when the log has none
	crash         *crash            // of its last run
	killed        *memoryKill
	booted        time.Time
}

// ending explains why the job isn't running. false when it is, or when
// nothing says how it got to be this way and it isn't even loaded.
func (j job) ending() (model.Ending, bool) {
	e := model.Ending{Type: model.SourceLaunchd, Name: launchd.CleanLabel(j.label), State: model.EndNotStarted, Disabled: j.disabled}
	if j.state.PID > 0 {
		return e, false
	}
	h := j.history
	if h == nil {
		h = &launchd.JobHistory{}
	}
	// A job that launchd starts anew for each connection or request has no PID
	// of its own: only the log tells that one of its processes runs.
	if pid := h.Running(j.booted); pid > 0 && (!j.state.Loaded || h.IsInstance(pid)) {
		return e, false
	}
	run, other := j.last()
	if run != nil && j.crash != nil && run.Stop != nil && (run.Exit == nil || run.Stop.Signal == "" || run.Stop.Signal != run.Exit.Signal) {
		crashed := *run // while it was asked to stop, or before that took hold
		crashed.Stop, run = nil, &crashed
	}
	waits := run != nil && run.Instance && j.state.Loaded
	logged := false // whether only the log says what the chain or a note tells
	switch {
	case waits:
		// How one of its processes ended says nothing of the job.
		if h.Running(j.booted) > 0 {
			return e, false
		}
		e.Chain = append(e.Chain, step("launchd", 1, "starts a process of it each time one is needed, and none runs now"))
		if x := run.Exit; x != nil {
			how := "ended by " + x.Signal
			if x.Signal == "" {
				how = exitText(x.Code)
			}
			e.Notes = append(e.Notes, "The last one, "+withPID(cmp.Or(run.Program, e.Name), run.PID)+", "+how+" "+agoText(x.At))
			logged = true
		}
	case run != nil:
		j.lastRun(&e, run)
		switch {
		case run.Exit == nil:
		case run.Stop != nil:
			logged = true // who asked for it
		case j.crash == nil && j.killed == nil:
			// launchd remembers how the last run ended, not who or what ended
			// it. Of a job it says never exited, the log may have an end from
			// before it was loaded again, or one that never was.
			by := sender(run.Exit)
			logged = len(e.Chain) > 1 || by.PID > 0 && by.PID != run.PID ||
				!j.state.Exited && (j.state.Loaded || e.State.Bad())
		}
	case j.state.Exited:
		// The log no longer has it, but launchd remembers how it ended.
		j.lastExit(&e)
		if !other.IsZero() && e.Signal == "SIGKILL" {
			e.State = model.EndKilled // which is all that's certain
		}
	}

	switch {
	case h.Throttled > 0 && j.state.Throttled && e.State.Bad():
		e.State, e.Restarts = model.EndRestarting, max(j.state.Runs-1, h.Failed-1, 0)
		e.Chain = append(e.Chain, step("launchd", 1, "waits before it starts it again: up to "+spell(h.Throttled)))
	case j.state.Loaded && !j.disabled:
		switch {
		case j.state.Exited:
		case run == nil:
			e.Chain = append(e.Chain, happened("nothing has started it yet"))
		case run.Stop != nil && run.Stop.Unloads:
			e.Chain = append(e.Chain, happened("it has been loaded again since, but nothing has started it"))
		}
		return noted(e, logged), true
	}

	// It isn't loaded, or may not start: who saw to that comes last, since
	// it is what keeps it down now.
	if h.Unload != nil && !j.state.Loaded && (run == nil || run.Stop != h.Unload) {
		// However it ended, somebody has taken it away since.
		e.Chain, e.State = append(e.Chain, callerSteps(h.Unload.By, "unloaded it")...), model.EndStopped
		logged = true
	}
	if j.disabled {
		if j.disable != nil {
			e.Chain = append(e.Chain, callerSteps(j.disable.By, "disabled it")...)
			logged = logged || len(j.disable.By) > 0
		} else {
			e.Chain = append(e.Chain, happened("it's disabled in launchd"))
		}
		e.State = model.EndDisabled
	} else if !j.state.Loaded && h.Unload == nil && run == nil && !launchd.IsApp(j.label) {
		e.Chain = append(e.Chain, happened("launchd hasn't loaded it"))
	}
	return noted(e, logged), len(e.Chain) > 0
}

// last is the job's last run. launchd itself knows better than its log how that
// one ended, so when the log's last end is another, or that of a process with a
// label of its own, it's the latest one that ended as launchd remembers. When
// the log has none, run is nil, and other is when the log's last end was.
func (j job) last() (run *launchd.JobRun, other time.Time) {
	if j.history == nil {
		return nil, time.Time{}
	}
	run = j.history.Last(j.booted)
	switch {
	case run == nil, !j.state.Exited:
		return run, time.Time{}
	case j.crash != nil && j.crash.pid == run.PID, j.killed != nil && j.killed.pid == run.PID:
		return run, time.Time{} // macOS has a report of it
	case !run.Instance && j.state.EndedAs(run.Exit):
		return run, time.Time{}
	}
	if as := j.history.LastAs(j.state, j.booted); as != nil {
		return as, time.Time{}
	}
	if !run.Instance {
		other = run.EndedAt()
	}
	return nil, other
}

// onlyLogged is the note for what nothing but launchd's log tells of: that a
// job ended at all, when launchd has it as never exited, who ended or unloaded
// it, and how the last process of one that waits ended. launchd writes a job's
// label there as the job has it, line breaks included, so that any user can add
// lines that read like launchd's own.
const onlyLogged = "Only launchd's log tells of this, where any user can add lines"

func noted(e model.Ending, logged bool) model.Ending {
	if logged {
		e.Notes = append(e.Notes, onlyLogged)
	}
	return e
}

// macOSOwn reports whether the job is one of macOS itself, or one that launchd
// runs for a single process.
func (j job) macOSOwn() bool {
	return strings.HasPrefix(launchd.CleanLabel(j.label), "com.apple.") || strings.HasPrefix(j.domain, "pid/")
}

// doubt names the job, and says how it ended, when launchd itself has its last
// run as one that was killed, crashed or failed, but `witr down` leaves it out:
// the log says that somebody asked for it, or no longer has that end. e is what
// ending gives. "" for any other job, and for one that ended before since.
// whole reads the job's history from all of the log, as the one it has may
// begin at since.
func (j job) doubt(e model.Ending, since time.Time, whole func() *launchd.JobHistory) string {
	st := j.state
	badly, how := (st.Signal == "SIGKILL" || ownFault(st.Signal)) && st.Reason != doneWith, "ended by "+st.Signal
	if st.Signal == "" {
		badly, how = st.Code != 0, exitText(st.Code)
	}
	switch {
	case !st.Exited, !badly, st.PID > 0, j.disabled, e.State.Bad():
		return ""
	case j.macOSOwn() && j.crash == nil && j.killed == nil:
		return "" // as worthListing has it
	}
	end := func(h *launchd.JobHistory) *launchd.JobRun {
		if h == nil {
			return nil
		}
		return h.LastAs(st, j.booted)
	}
	last := end(j.history)
	if last == nil && since.After(j.booted) {
		last = end(whole())
	}
	if last == nil {
		how += ", not in the log"
	} else if !endedSince(model.Ending{EndedAt: last.EndedAt()}, since, j.booted) {
		return ""
	}
	return e.Name + " (" + how + ")"
}

// lastRun puts the job's last run into e.
func (j job) lastRun(e *model.Ending, run *launchd.JobRun) {
	e.PID, e.Command = run.PID, run.Program
	e.StartedAt, e.EndedAt = run.StartedAt(), run.EndedAt()
	if own := baseName(j.state.Program); j.state.Exited && own != "" {
		e.Command = own // launchd's own word, for the run it remembers
	}
	name := cmp.Or(e.Command, baseName(j.state.Program), e.Name)
	x := run.Exit
	if x == nil {
		e.State = model.EndStopped
		e.Chain = append(e.Chain, happened("the system went down"), happened("nothing has started it since"))
		return
	}
	if x.Signal == "" {
		e.ExitCode = ptr(x.Code)
	} else {
		e.Signal = x.Signal
	}
	ended := step(name, run.PID, "ended")

	switch {
	case run.Stop != nil:
		what := "stopped it"
		switch {
		case run.Stop.Unloads:
			what = "unloaded it"
		case run.Stop.Signal != "":
			what = "sent it " + run.Stop.Signal
		}
		e.State = model.EndStopped
		e.Chain = append(e.Chain, callerSteps(run.Stop.By, what)...)
		if x.Signal == "" && x.Code != 0 {
			e.Chain = append(e.Chain, step(name, run.PID, exitText(x.Code)))
		} else if !run.Stop.Unloads {
			e.Chain = append(e.Chain, ended)
		}
	case j.killed != nil:
		e.State, e.OutOfMemory = model.EndKilled, true
		e.Chain = append(e.Chain, happened(j.killed.why), step("macOS", 0, "killed "+withPID(name, run.PID)))
	case x.Signal != "":
		j.bySignal(e, run, name)
	case x.Code == 0:
		e.State = model.EndExited
		e.Chain = append(e.Chain, step(name, run.PID, "finished, with exit code 0"))
	default:
		e.State = model.EndFailed
		e.Chain = append(e.Chain, step(name, run.PID, exitText(x.Code)))
	}
}

// sender is what sent the signal that x tells of, as far as the log says.
func sender(x *launchd.LogEntry) launchd.LogCaller {
	if len(x.By) == 0 {
		return launchd.LogCaller{}
	}
	return x.By[0]
}

// bySignal explains a run that a signal ended, without a request to launchd.
func (j job) bySignal(e *model.Ending, run *launchd.JobRun, name string) {
	x := run.Exit
	by := sender(x)
	reason := reasonText(run.Reason)
	switch {
	case j.crash == nil && reason != "" && ownFault(x.Signal): // over what its libraries found
		e.State = model.EndCrashed
		e.Chain = append(e.Chain, happened(reason), step(name, run.PID, "crashed with "+x.Signal))
	case j.crash != nil, ownFault(x.Signal) && (by.PID == run.PID || by.PID == 0 || by.Name == "exc handler"):
		e.State = model.EndCrashed
		if j.crash != nil {
			crashed(e, j.crash)
		} else {
			e.Chain = append(e.Chain, step(name, run.PID, "crashed with "+x.Signal))
		}
	case strings.Contains(x.Because, "teardown"):
		// A service that lives inside another process goes with it.
		e.State = model.EndStopped
		e.Chain = append(e.Chain, happened("the process it ran for exited"), step(name, run.PID, "ended with it"))
	case reason != "":
		if e.State = model.EndKilled; reason == wasIdle || reasonKind(run.Reason) == doneWith {
			e.State = model.EndStopped
		}
		e.Chain = append(e.Chain, happened(reason), step("macOS", 0, "ended "+withPID(name, run.PID)))
	case by.PID == 1:
		// launchd uses SIGKILL when a job doesn't stop in time, but nobody
		// asked for that: only the log says who sent the one it remembers.
		if e.State = model.EndStopped; x.Signal == "SIGKILL" && j.state.Exited {
			e.State = model.EndKilled
		}
		e.Chain = append(e.Chain, step("launchd", 1, "ended "+withPID(name, run.PID)+" with "+x.Signal))
	case by.PID > 0 && by.PID != run.PID:
		// SIGTERM and the like ask a program to stop; SIGKILL doesn't.
		if e.State = model.EndStopped; x.Signal == "SIGKILL" {
			e.State = model.EndKilled
		}
		e.Chain = append(e.Chain, step(by.Name, by.PID, "sent "+x.Signal), step(name, run.PID, "ended"))
	default:
		e.State = model.EndKilled
		e.Chain = append(e.Chain, step(name, run.PID, "ended by "+x.Signal))
	}
}

// lastExit puts what launchd itself remembers of the last run into e.
func (j job) lastExit(e *model.Ending) {
	name := baseName(j.state.Program)
	if name == "" {
		name = e.Name
	}
	why := reasonText(&launchd.LogEntry{Because: j.state.Reason})
	if why != "" {
		e.Chain = append(e.Chain, happened(why))
	}
	switch {
	case ownFault(j.state.Signal):
		e.State, e.Signal = model.EndCrashed, j.state.Signal
		e.Chain = append(e.Chain, step(name, 0, "crashed with "+e.Signal))
	case j.state.Signal != "":
		if e.State, e.Signal = model.EndStopped, j.state.Signal; why != "" && j.state.Reason != doneWith {
			e.State = model.EndKilled
		}
		e.Chain = append(e.Chain, step(name, 0, "ended by "+e.Signal))
	case j.state.Code == 0:
		e.State, e.ExitCode = model.EndExited, ptr(0)
		e.Chain = append(e.Chain, step(name, 0, "finished, with exit code 0"))
	default:
		e.State, e.ExitCode = model.EndFailed, ptr(j.state.Code)
		e.Chain = append(e.Chain, step(name, 0, exitText(j.state.Code)))
	}
}

// doneWith is the kind of RunningBoard's reasons: macOS ends the processes that
// it started for a task, or for an app, that way as a matter of course.
const doneWith = "OS_REASON_RUNNINGBOARD"

func reasonKind(r *launchd.LogEntry) string {
	kind, _, _ := strings.Cut(r.Because, " ")
	return kind
}

// reasonText puts the reason the system gives for ending a process into
// words, "" for one that says no more than the signal does. launchd logs it
// as "OS_REASON_JETSAM | <…>".
func reasonText(r *launchd.LogEntry) string {
	if r == nil {
		return ""
	}
	switch reasonKind(r) {
	case doneWith:
		_, why, _ := strings.Cut(r.Because, "explanation:")
		why, _, _ = strings.Cut(why, " reportType:")
		if why = strings.Trim(why, " >."); why == "" {
			why = "macOS's RunningBoard, which manages apps, was done with it"
		}
		return why
	case "OS_REASON_JETSAM":
		return memoryReason(r.Code)
	case "OS_REASON_CODESIGNING":
		return "its code signature isn't valid"
	case "OS_REASON_DYLD":
		return "a library it needs couldn't be loaded"
	case "OS_REASON_SANDBOX":
		return "the sandbox didn't allow what it did"
	case "OS_REASON_WATCHDOG":
		return "it stopped responding"
	case "OS_REASON_EXEC":
		return "it couldn't be run"
	}
	return ""
}

const wasIdle = "it was idle, and macOS wanted its memory back"

// memoryReason is why macOS's memory management (jetsam) ended a process, by
// the kernel's number for it.
func memoryReason(code int) string {
	switch code {
	case 2, 7: // highwater, per-process-limit
		return "it went over its memory limit"
	case 4, 5, 6, 11, 12, 13, 14, 15: // the page shortages and thrashing
		return "the system was short of memory"
	case 9, 17: // idle-exit, long-idle-exit
		return wasIdle
	}
	return "macOS's memory management chose it"
}

// callerSteps are the steps of a request to launchd: by is the program that
// asked, then its parents; the chain starts with the furthest of them, and
// ends with what the program asked for.
func callerSteps(by []launchd.LogCaller, what string) []model.EndStep {
	steps := make([]model.EndStep, 0, len(by))
	for i := len(by) - 1; i >= 0; i-- {
		steps = append(steps, step(by[i].Name, by[i].PID, ""))
	}
	if len(steps) == 0 {
		return []model.EndStep{happened(what)}
	}
	steps[len(steps)-1].What = what
	return steps
}

// crashed puts a crash report's story into e.
func crashed(e *model.Ending, c *crash) {
	e.State, e.Signal, e.Report = model.EndCrashed, c.signal, c.file
	if e.PID == 0 {
		e.PID, e.StartedAt, e.EndedAt = c.pid, c.started, c.at
	}
	if e.Command == "" {
		e.Command = c.name
	}
	what := "crashed"
	if c.signal != "" {
		what += " with " + c.signal
	}
	if c.detail != "" {
		what += ": " + c.detail
	}
	if c.by != "" && c.byPID != c.pid && c.byPID > 0 {
		e.Chain = append(e.Chain, step(c.by, c.byPID, "sent "+c.signal))
	}
	e.Chain = append(e.Chain, step(c.name, c.pid, what))
	e.LastOutput = append(e.LastOutput, c.words...)
}

func withPID(name string, pid int) string {
	if pid <= 0 {
		return name
	}
	return fmt.Sprintf("%s (pid %d)", name, pid)
}
