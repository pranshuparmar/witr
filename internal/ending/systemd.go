package ending

import (
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	procpkg "github.com/pranshuparmar/witr/internal/proc"
	"github.com/pranshuparmar/witr/pkg/model"
)

// unit is what systemd, the journal and the kernel's log know of a unit that
// isn't running.
type unit struct {
	name    string
	alias   string   // the one of its other names that it was asked for by
	also    []string // all of those: mysql.service of mariadb.service
	manager int      // -1 for the system's, else a user's uid
	silent  bool     // whether systemd didn't answer about it

	// From systemd, for as long as it keeps the unit: it forgets one that
	// stopped, isn't enabled and nothing refers to.
	load, active, sub, fileState string
	result                       string // why it failed: exit-code, signal, oom-kill, …
	loadError                    string
	description, file            string
	conditions                   []string // the conditions that weren't met, each as "… isn't met"
	mainPID                      int      // of its main process, when it runs again
	pid                          int      // of its last main process
	code, status                 int      // how that ended, as wait reports it
	started, exited              time.Time
	wentUp, wentDown             time.Time // when the unit itself last left the inactive or failed state, and was last back
	restarts                     int
	policy                       string        // Restart=
	restartDelay                 time.Duration // RestartSec=
	program                      string        // the first ExecStart='s program
	cmdline                      string        // and its arguments
	missing                      bool          // that isn't there
	memoryMax                    uint64
	failedNeeds                  []string // the units it needs that failed
	starts                       []string

	entries  []entry // the journal's, its own and systemd's about it
	requests []entry // sudo's and polkit's
	oom      []oomKill
	faults   []fault
	boot     string // this boot's ID, as the journal has it
}

// CLD_EXITED, CLD_KILLED and CLD_DUMPED: how a process ended, in systemd's
// ExecMainCode.
const (
	waitExited = 1
	waitKilled = 2
	waitDumped = 3
)

// unitRun is the last run of a unit, as the journal tells it.
type unitRun struct {
	began          time.Time // the first that's on record of it
	started, ended time.Time
	starting       bool // whether started is when systemd began to start it
	stopAsked      time.Time
	code, status   int
	result         string
	oom, gaveUp    bool
	oomd           bool   // systemd-oomd did it, not the kernel
	timedOut       string // the operation that took too long: start, stop
	restarts       int
	again          bool // systemd starts it again by itself
	boot           string
	invocation     string
	output         []entry
	// before is the command around its program that failed, such as
	// ExecStartPre, and how; "" when the program itself had failed by then.
	before                   string
	beforeCode, beforeStatus int
}

// unitLife is what the journal has of a unit: its last run, and what came of
// starting it since.
type unitLife struct {
	run       *unitRun
	skipped   string // the condition that wasn't met, when it was skipped last: "… isn't met"
	noStart   string // why its last start failed: dependency, …
	noStartAt time.Time
	at        time.Time
	boot      string // of the last entry about it
}

var (
	restartCounter = regexp.MustCompile(`restart counter is at (\d+)`)
	skippedFor     = regexp.MustCompile(`condition check(?:s)? \((.*)\)`)
	timedOut       = regexp.MustCompile(`: (?:State '(\w+)[\w-]*' timed out|(\w+)[\w-]* operation timed out)`)
)

// skipReason is why systemd skipped a start, by its message about it; "" when
// it isn't one. Several conditions of which one is enough have a message of
// their own.
func skipReason(message string) string {
	switch m := skippedFor.FindStringSubmatch(message); {
	case m != nil:
		return m[1] + " isn't met"
	case strings.Contains(message, "no trigger condition checks were met"):
		return "none of the conditions that would start it is met"
	case strings.HasPrefix(message, "Condition check resulted in "): // systemd before 250
		return someCondition
	}
	return ""
}

const someCondition = "a condition of its unit file isn't met"

// life reads the unit's entries.
func (u unit) life() unitLife {
	var l unitLife
	past := map[string]bool{} // the invocations of earlier runs
	begin := func(e entry, id string) *unitRun {
		next := &unitRun{began: e.at, boot: l.boot, invocation: id}
		if r := l.run; r != nil {
			past[r.invocation] = r.invocation != ""
			if r.again && r.boot == l.boot {
				next.restarts = r.restarts
			}
		}
		l.run, l.skipped, l.noStart = next, "", ""
		return next
	}
	// about is the run that an entry is about. Each start has an invocation ID of
	// its own, so one that failed before systemd could say that it started the
	// unit is a run, too, not the end of the run before it.
	about := func(e entry, id string) *unitRun {
		switch r := l.run; {
		case r != nil && (id == "" || id == r.invocation):
			return r
		case r != nil && r.invocation == "" && r.ended.IsZero():
			r.invocation = id
			return r
		}
		return begin(e, id)
	}
	for _, e := range u.entries {
		if boot := e.get("_BOOT_ID"); boot != l.boot {
			l.boot, l.skipped, l.noStart = boot, "", "" // it was tried before the system started again
		}
		if !u.fromManager(e) {
			if u.manager < 0 && e.get("_SYSTEMD_USER_UNIT") != "" {
				continue // of a unit in user@1000.service, whose runs aren't its own
			}
			id := e.get("_SYSTEMD_INVOCATION_ID")
			if past[id] {
				continue // of what an earlier run left
			}
			// Its first words can come before systemd says it started.
			r := l.run
			if r == nil || id != "" && id != r.invocation {
				if r = about(e, id); r.started.IsZero() {
					r.started = e.at
				}
			}
			r.output = append(r.output, e)
			continue
		}
		id := e.invocation()
		if past[id] {
			continue
		}
		l.at = e.at
		switch e.id {
		case msgStarting, msgStarted:
			// A start that was skipped is logged as one, too.
			if why := skipReason(e.message); why != "" {
				if l.skipped == "" || why != someCondition {
					l.skipped = why
				}
				break
			}
			// One that runs only for a while is logged as started when it has
			// finished, which can be after its end.
			if r := l.run; id == "" && r != nil && (!r.ended.IsZero() || !r.stopAsked.IsZero()) && !strings.HasPrefix(e.message, "Finished ") {
				begin(e, id)
			}
			r := about(e, id)
			if l.skipped, l.noStart = "", ""; r.ended.IsZero() && !r.starting {
				r.started, r.starting = e.at, e.id == msgStarting
			}
		case msgStopping:
			if r := about(e, id); r.ended.IsZero() {
				r.stopAsked = e.at
			}
		case msgStopped:
			if r := about(e, id); r.ended.IsZero() {
				r.ended = e.at
			}
		case msgExit:
			r := about(e, id)
			code, status := 0, atoi(e.get("EXIT_STATUS"))
			switch e.get("EXIT_CODE") {
			case "exited":
				code = waitExited
			case "killed":
				code = waitKilled
			case "dumped":
				code = waitDumped
			}
			switch c := e.get("COMMAND"); c {
			case "", "ExecStart":
				r.ended, r.code, r.status = e.at, code, status
			case "ExecCondition", "ExecStartPre", "ExecStartPost":
				// One that worked is only logged by a systemd that logs all. And
				// what waits for a program that has failed fails after it.
				worked := func(code, status int) bool { return code == waitExited && status == 0 }
				if !worked(code, status) && (r.code == 0 || worked(r.code, r.status)) {
					r.before, r.beforeCode, r.beforeStatus = c, code, status
				}
			}
		case msgSuccess:
			r := about(e, id)
			r.result = "success"
			if r.ended.IsZero() {
				r.ended = e.at
			}
		case msgFailure:
			r := about(e, id)
			if r.result = e.get("UNIT_RESULT"); r.ended.IsZero() {
				r.ended = e.at
			}
		case msgOOM:
			about(e, id).oom = true
		case msgOOMD:
			about(e, id).oomd = true
		case msgRestart:
			r := about(e, id)
			r.again = true
			if n := atoi(e.get("N_RESTARTS")); n > 0 {
				r.restarts = n
			}
		case msgSkipped:
			if e.get("UNIT_RESULT") == "exec-condition" {
				about(e, id)
				l.skipped = "its ExecCondition= command said not to start it"
			} else if why := skipReason(e.message); why != "" {
				l.skipped = why
			}
		case msgNoStart:
			l.noStart, l.noStartAt = e.get("JOB_RESULT"), e.at
		default:
			switch m := restartCounter.FindStringSubmatch(e.message); {
			case strings.Contains(e.message, "systemd-oomd killed"):
				about(e, id).oomd = true
			case m != nil:
				r := about(e, id)
				r.again, r.restarts = true, atoi(m[1])
			case strings.Contains(e.message, "Start request repeated too quickly"):
				about(e, id).gaveUp = true
			default:
				if m := timedOut.FindStringSubmatch(e.message); m != nil {
					about(e, id).timedOut = strings.ToLower(m[1] + m[2])
				}
			}
		}
	}
	return l
}

func (e entry) invocation() string {
	if id := e.get("USER_INVOCATION_ID"); id != "" {
		return id
	}
	return e.get("INVOCATION_ID")
}

// fromManager reports whether the entry is systemd's own about the unit,
// not a program's that says it is.
func (u unit) fromManager(e entry) bool {
	if u.manager < 0 {
		return e.get("_PID") == "1" && e.get("UNIT") == u.name
	}
	return e.get("USER_UNIT") == u.name && e.get("_COMM") == "systemd" && e.get("_UID") == strconv.Itoa(u.manager)
}

// running reports whether the unit is up: it has a process, or systemd counts
// it as active.
func (u unit) running() bool {
	switch u.active {
	case "active", "reloading", "refreshing", "deactivating":
		return u.sub != "exited"
	case "activating":
		return !strings.HasPrefix(u.sub, "auto-restart")
	}
	return false
}

// stale reports whether the main process that systemd remembers is of a run
// before the last start, which then failed before its program ran. Without the
// journal, nothing else says so. A unit that systemd starts again by itself
// leaves the failed state for the wait before that, right after its process
// ended: for one that waits, was stopped then or was started again too often,
// that process is the last there was, if it ended in the way that systemd gives
// as the unit's result.
func (u unit) stale() bool {
	if u.active != "failed" || u.result == "start-limit-hit" || !u.exited.Before(u.wentUp) {
		return false
	}
	return u.restarts == 0 || u.wentUp.Sub(u.exited) > longStop || !u.endedAs(u.result)
}

// longStop is about the most that passes between the end of a unit's main
// process and the wait before its next start: what systemd gives the others, and
// ExecStopPost=, to end.
const longStop = 2 * time.Minute

// endedAs reports whether the main process that systemd remembers can be what
// gave the unit that result.
func (u unit) endedAs(result string) bool {
	switch result {
	case "exit-code":
		return u.code == waitExited // with 0 too: then its ExecStopPost= failed
	case "signal":
		return u.code == waitKilled
	case "core-dump":
		return u.code == waitDumped
	}
	return true
}

// ending explains why the unit isn't running; false when it is, or when that
// can't be told.
func (u unit) ending() (model.Ending, bool) {
	e := model.Ending{Type: model.SourceSystemd, Name: u.name, Description: u.description, File: u.file,
		State: model.EndNotStarted, Starts: u.starts, RestartPolicy: u.policy,
		Disabled: u.fileState == "disabled" && len(u.starts) == 0}
	if u.description == u.name {
		e.Description = ""
	}
	if u.running() {
		return e, false
	}
	l := u.life()
	if l.boot != "" && u.boot != "" && l.boot != u.boot {
		l.skipped, l.noStart = "", ""
	}
	thisBoot := l.run != nil && (l.run.boot == u.boot || u.boot == "" || l.run.boot == "")
	never := e // without a run before
	ran := l.run != nil && (!l.run.started.IsZero() || !l.run.ended.IsZero()) || u.pid > 0 && !u.exited.IsZero() && !u.stale()
	if ran {
		u.lastRun(&e, l, thisBoot)
	}

	switch {
	case u.load == "masked" || strings.HasPrefix(u.fileState, "masked"):
		e.State, e.Disabled = model.EndDisabled, true
		e.Chain = append(e.Chain, happened("it's masked, so systemd may not start it"))
	case u.loadError != "":
		if !thisBoot { // that run has nothing to do with why it isn't running now
			e = never
		}
		e.State = model.EndFailed
		e.Chain = append(e.Chain, step("systemd", u.managerPID(), "can't load its unit file: "+u.loadError))
	case l.skipped != "" || len(u.conditions) > 0 && !ran:
		what := l.skipped
		if what == "" {
			what = strings.Join(u.conditions, ", ")
		}
		if e.EndedAt.IsZero() { // what began is the start that was skipped
			e = never
		}
		e.Chain = []model.EndStep{happened(what), step("systemd", u.managerPID(), "skipped it")}
		e.State = model.EndNotStarted
	case l.noStart == "assert":
		e = never
		e.State, e.EndedAt = model.EndFailed, l.noStartAt
		e.Chain = []model.EndStep{happened("a check of its unit file (Assert…=) failed"), step("systemd", u.managerPID(), "didn't start it")}
	case l.noStart == "dependency":
		e = never
		e.State, e.EndedAt = model.EndFailed, l.noStartAt
		for _, n := range u.failedNeeds {
			e.Chain = append(e.Chain, happened(n+", which it needs, failed"))
		}
		if len(e.Chain) == 0 {
			e.Chain = append(e.Chain, happened("a unit it needs failed"))
		}
		e.Chain = append(e.Chain, step("systemd", u.managerPID(), "didn't start it"))
	case strings.HasPrefix(u.sub, "auto-restart"):
		e.State = model.EndRestarting
		what := "starts it again"
		if u.restartDelay > 0 {
			what += " after " + spell(u.restartDelay)
		}
		e.Chain = append(e.Chain, step("systemd", u.managerPID(), what))
	case ran && !thisBoot && l.run != nil && u.exited.IsZero():
		if l.run.ended.IsZero() || !l.run.stopAsked.IsZero() {
			// Everything stops when the system goes down.
			e.State = model.EndStopped
			if last := len(e.Chain) - 1; last >= 0 && !slices.ContainsFunc(e.Chain, func(s model.EndStep) bool { return strings.Contains(s.What, " ran ") }) {
				e.Chain = []model.EndStep{happened("the system went down")}
			}
		}
		e.Chain = append(e.Chain, happened("nothing has started it since the system started again"))
	case !ran && (u.silent || u.load == "not-found" && u.active != "failed"):
		return e, false // systemd would know, or there is no such unit, and the journal has nothing
	case !ran && u.active == "failed":
		e.State, e.EndedAt = model.EndFailed, u.wentDown
		e.Chain = append(e.Chain, step("systemd", u.managerPID(), "couldn't start it"+inBrackets(u.result)))
	case !ran:
		e.Chain = append(e.Chain, happened("nothing on record has started it"))
	}
	return e, true
}

// runEnding explains how one run ended, of a unit that may run again now: the
// entries are that run's alone.
func (u unit) runEnding() model.Ending {
	e := model.Ending{Type: model.SourceSystemd, Name: u.name, Description: u.description, File: u.file, State: model.EndEnded, RestartPolicy: u.policy}
	l := u.life()
	if l.run != nil {
		u.pid = 0 // systemd's own account is of a later run
		u.lastRun(&e, l, true)
	}
	return e
}

func (u unit) managerPID() int {
	if u.manager < 0 {
		return 1
	}
	return 0
}

// lastRun puts the unit's last run into e.
func (u unit) lastRun(e *model.Ending, l unitLife, thisBoot bool) {
	r := l.run
	if r == nil {
		r = &unitRun{}
	}
	e.StartedAt, e.EndedAt, e.Restarts = r.started, r.ended, r.restarts
	code, status, result := r.code, r.status, r.result
	// What systemd remembers counts over the journal, which may have been
	// cut short; both are about the same run unless the journal's is older, or
	// newer: a start that failed before its program ran.
	newer := !r.began.IsZero() && u.exited.Before(r.began.Add(-clockSteps))
	if u.pid > 0 && !u.exited.IsZero() && thisBoot && !newer && !u.stale() || l.run == nil {
		e.PID, e.StartedAt, e.EndedAt = u.pid, u.started, u.exited
		code, status = u.code, u.status
		if u.result != "" && (u.result != "success" || result == "") {
			result = u.result // `systemctl reset-failed` makes it a success
		}
		e.Restarts = max(e.Restarts, u.restarts)
	}
	e.Command, e.Cmdline = baseName(u.program), u.cmdline
	if e.PID == 0 && r.before == "" && len(r.output) > 0 && samePID(r.output) {
		e.PID = r.output[0].pid()
	}
	for _, o := range r.output {
		if e.PID > 0 && o.pid() == e.PID && o.get("_CMDLINE") != "" {
			e.Cmdline = o.get("_CMDLINE")
		}
		e.LastOutput = append(e.LastOutput, o.message)
	}
	name := e.Command
	if name == "" {
		name = strings.TrimSuffix(u.name, ".service")
	}

	tooOften := r.gaveUp || result == "start-limit-hit"
	killed := u.oomOf(e.PID, e.StartedAt, e.EndedAt, result == "oom-kill")
	switch {
	case r.oomd:
		e.State, e.OutOfMemory, e.Signal = model.EndKilled, true, "SIGKILL"
		e.Chain = append(e.Chain, happened("the system was short of memory"), step("systemd-oomd", 0, "killed "+withPID(name, e.PID)))
	case !r.stopAsked.IsZero():
		e.State = model.EndStopped
		if q := lastRequest(u.requests, subject{service: u.name, also: u.also}, r.stopAsked); q != nil {
			e.Chain = append(e.Chain, happened(fmt.Sprintf("%s ran %q", q.user, q.command)))
		}
		e.Chain = append(e.Chain, step("systemd", u.managerPID(), "stopped it"))
		if result == "timeout" {
			e.Chain = append(e.Chain, happened("it didn't stop in time, and was killed"))
		}
		setExit(e, code, status)
		if tooOften { // it was stopped to be started again
			e.State = model.EndFailed
			e.Chain = append(e.Chain, step("systemd", u.managerPID(), "didn't start it again, as it was started too often in a short time"))
		}
		return
	case killed != nil || result == "oom-kill":
		e.State, e.OutOfMemory = model.EndKilled, true
		e.Chain = append(e.Chain, u.oomSteps(killed, name, e.PID)...)
		if killed == nil || e.PID == 0 || killed.pid == e.PID || code == 0 {
			e.Signal = "SIGKILL"
			break
		}
		// Another process of it was killed, and its main one ended then.
		setExit(e, code, status)
		if code == waitExited {
			e.Chain = append(e.Chain, step(name, e.PID, exitText(status)))
		} else {
			e.Chain = append(e.Chain, step(name, e.PID, "was ended by "+e.Signal))
		}
	case r.before != "" && result == "timeout":
		e.State = model.EndFailed
		what := "ended it"
		if r.before == "ExecStartPost" && e.PID > 0 {
			what = "ended " + withPID(name, e.PID)
		}
		e.Chain = append(e.Chain, happened("its "+r.before+"= command took too long"), step("systemd", u.managerPID(), what))
	case r.before != "":
		e.State = model.EndFailed
		how := exitText(r.beforeStatus)
		if r.beforeCode != waitExited {
			how = "was ended by " + linuxSignal(r.beforeStatus)
		}
		e.Chain = append(e.Chain, happened("its "+r.before+"= command "+how))
		switch {
		case r.before == "ExecCondition" && (result == "exec-condition" || result == "success"):
			e.State = model.EndNotStarted
			e.Chain = append(e.Chain, step("systemd", u.managerPID(), "skipped it"))
		case r.before == "ExecStartPost" && e.PID > 0:
			e.Chain = append(e.Chain, step("systemd", u.managerPID(), "ended "+withPID(name, e.PID)))
		default:
			e.Chain = append(e.Chain, step("systemd", u.managerPID(), "didn't start it"))
		}
	case result == "watchdog":
		e.State = model.EndKilled
		e.Chain = append(e.Chain, happened("it didn't report to systemd in time"), step("systemd", u.managerPID(), "killed "+withPID(name, e.PID)))
		setExit(e, code, status)
	case result == "timeout":
		e.State = model.EndFailed
		what := "it took too long"
		if r.timedOut != "" && r.timedOut != "stop" {
			what += " to start"
		}
		e.Chain = append(e.Chain, happened(what), step("systemd", u.managerPID(), "ended "+withPID(name, e.PID)))
		setExit(e, code, status)
	default:
		u.exitSteps(e, name, code, status, result)
	}
	if r.oom && !e.OutOfMemory {
		e.Notes = append(e.Notes, "During that run the kernel killed another process of it for lack of memory")
	}
	if tooOften {
		what := "gave up on starting it again"
		if e.Restarts > 0 {
			what = "gave up after " + count(e.Restarts, "restart")
		}
		e.Chain = append(e.Chain, step("systemd", u.managerPID(), what))
	}
}

// exitSteps explains a main process that ended on its own, or by a signal
// from somebody systemd doesn't know.
func (u unit) exitSteps(e *model.Ending, name string, code, status int, result string) {
	setExit(e, code, status)
	f := u.faultOf(e.PID, e.EndedAt)
	switch {
	case code == waitDumped || code == waitKilled && ownFault(e.Signal) || f != nil:
		e.State = model.EndCrashed
		what := "crashed"
		if e.Signal != "" {
			what += " with " + e.Signal
		}
		if f != nil {
			e.Report = f.report
			if f.detail != "" {
				what += ": " + f.detail
			}
			if f.fromCoredumpctl {
				e.Report = "coredumpctl info " + strconv.Itoa(f.pid)
			}
		}
		e.Chain = append(e.Chain, step(name, e.PID, what))
	case code == waitKilled:
		if e.State = model.EndStopped; e.Signal == "SIGKILL" || result != "success" {
			e.State = model.EndKilled
		}
		if q := lastRequest(u.requests, subject{service: u.name, also: u.also, program: name, pid: e.PID}, e.EndedAt); q != nil {
			e.Chain = append(e.Chain, happened(fmt.Sprintf("%s ran %q", q.user, q.command)))
		} else {
			e.Notes = append(e.Notes, unknownSender)
		}
		e.Chain = append(e.Chain, step(name, e.PID, "was ended by "+e.Signal))
	case code == waitExited && status == 0 && (result == "" || result == "success"):
		e.State = model.EndExited
		e.Chain = append(e.Chain, step(name, e.PID, "finished, with exit code 0"))
	case code == waitExited && status >= 200 && result == "exit-code" && execFailures[status] != "":
		// systemd's own codes, for a program it couldn't start.
		e.State = model.EndFailed
		if status == 203 && u.missing {
			e.Chain = append(e.Chain, happened(u.program+" doesn't exist"))
		}
		e.Chain = append(e.Chain, step("systemd", u.managerPID(), "couldn't start it: "+execFailures[status]+" (code "+strconv.Itoa(status)+")"))
	case code == waitExited:
		e.State = model.EndFailed
		if status == 0 {
			e.Chain = append(e.Chain, step(name, e.PID, "exited with code 0"), step("systemd", u.managerPID(), "counts that as a failure ("+result+")"))
			break
		}
		if result == "success" {
			e.State = model.EndExited
			e.Chain = append(e.Chain, step(name, e.PID, exitText(status)), step("systemd", u.managerPID(), "counts that as a success"))
			break
		}
		e.Chain = append(e.Chain, step(name, e.PID, exitText(status)))
	case result == "" || result == "success":
		e.State = model.EndStopped
		e.Chain = append(e.Chain, step("systemd", u.managerPID(), "counts it as finished"))
	default:
		e.State = model.EndFailed
		e.Chain = append(e.Chain, step("systemd", u.managerPID(), "couldn't start it"+inBrackets(result)))
	}
}

func inBrackets(s string) string {
	if s == "" {
		return ""
	}
	return " (" + s + ")"
}

// unknownSender is the note for a signal whose sender no record names.
const unknownSender = "Nothing on record says who sent the signal"

// setExit records how the main process ended.
func setExit(e *model.Ending, code, status int) {
	switch code {
	case waitExited:
		e.ExitCode = ptr(status)
	case waitKilled, waitDumped:
		if e.Signal = linuxSignal(status); e.Signal == "" {
			e.Signal = "signal " + strconv.Itoa(status)
		}
	}
}

// linuxSignal names a signal by its number on Linux.
func linuxSignal(n int) string {
	switch n {
	case 7:
		return "SIGBUS"
	case 10:
		return "SIGUSR1"
	case 12:
		return "SIGUSR2"
	case 24:
		return "SIGXCPU"
	case 25:
		return "SIGXFSZ"
	case 31:
		return "SIGSYS"
	}
	return signalOf(n)
}

// execFailures says what systemd was at when it couldn't start a program, by
// the exit code it uses for that.
var execFailures = map[int]string{
	200: "its working folder", 203: "its program", 206: "its OOM score", 208: "its input", 209: "its output",
	210: "its root folder", 214: "its scheduling", 216: "its group", 217: "its user", 218: "its capabilities",
	219: "its cgroup", 222: "its error output", 224: "its PAM session", 225: "its network namespace",
	226: "its file system namespace", 228: "its system call filter", 229: "its SELinux context", 231: "its AppArmor profile",
	233: "its runtime folder", 238: "its state folder", 239: "its cache folder", 240: "its logs folder",
	241: "its configuration folder", 243: "its credentials",
}

// oomOf finds the kernel's kill that ended the unit's run: of its main process
// pid, or of another one right before the end. With any, systemd says that one
// did it, however long the rest took to stop.
func (u unit) oomOf(pid int, from, to time.Time, any bool) *oomKill {
	for i := len(u.oom) - 1; i >= 0; i-- {
		k := &u.oom[i]
		mine := pid > 0 && k.pid == pid ||
			slices.Contains(strings.Split(k.group, "/"), u.name) && (any || pid == 0 || !to.IsZero() && to.Sub(k.at) < 5*time.Second)
		if mine && !k.at.Before(from.Add(-time.Second)) && (to.IsZero() || !k.at.After(to.Add(5*time.Second))) {
			return k
		}
	}
	return nil
}

func (u unit) faultOf(pid int, at time.Time) *fault {
	for i := len(u.faults) - 1; i >= 0; i-- {
		f := &u.faults[i]
		if d := f.at.Sub(at); f.pid == pid && pid > 0 && d > -30*time.Second && d < 30*time.Second {
			return f
		}
	}
	return nil
}

// oomSteps explains a kill for lack of memory: whose limit was reached, or
// that the whole system had none left.
func (u unit) oomSteps(k *oomKill, name string, pid int) []model.EndStep {
	if k == nil {
		return []model.EndStep{happened("it ran out of memory"), step("the kernel", 0, "killed "+withPID(name, pid))}
	}
	why := k.reason()
	if baseName(k.limit) == u.name && u.memoryMax > 0 && u.memoryMax < 1<<62 {
		why = "it went over its memory limit of " + bytesText(int64(u.memoryMax))
	}
	return []model.EndStep{happened(why), step("the kernel", 0, "killed "+k.victim())}
}

// reason is why the kernel killed something, without the units' help.
func (k oomKill) reason() string {
	if k.limit == "" {
		return "the system ran out of memory"
	}
	whose := strings.TrimPrefix(baseName(k.limit), "/")
	if id := procpkg.CgroupContainer(k.limit); id != "" {
		whose = containerText(id)
	}
	return whose + " went over its memory limit"
}

// victim names what was killed, and the memory it had.
func (k oomKill) victim() string {
	s := withPID(k.name, k.pid)
	if k.rss > 0 {
		s += ", which had " + bytesText(k.rss)
	}
	return s
}

// bytesText is an amount of memory, as "61 MB" or "12.3 GB".
func bytesText(n int64) string {
	switch {
	case n >= 10<<30:
		return fmt.Sprintf("%.0f GB", float64(n)/(1<<30))
	case n >= 1<<30:
		return fmt.Sprintf("%.1f GB", float64(n)/(1<<30))
	case n >= 1<<20:
		return fmt.Sprintf("%d MB", n>>20)
	}
	return fmt.Sprintf("%d kB", n>>10)
}

func count(n int, what string) string {
	if n == 1 {
		return "1 " + what
	}
	return strconv.Itoa(n) + " " + what + "s"
}

// spell is a short time: "100 ms", "10 s", "5 min".
func spell(d time.Duration) string {
	switch {
	case d < time.Second:
		return fmt.Sprintf("%d ms", d.Milliseconds())
	case d < 2*time.Minute:
		return strconv.FormatFloat(d.Round(100*time.Millisecond).Seconds(), 'f', -1, 64) + " s"
	}
	if d >= 2*time.Hour {
		return count(int(d.Hours()), "hour")
	}
	return fmt.Sprintf("%d min", int(d.Minutes()))
}

func samePID(entries []entry) bool {
	return !slices.ContainsFunc(entries, func(e entry) bool { return e.pid() != entries[0].pid() })
}
