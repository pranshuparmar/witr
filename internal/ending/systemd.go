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
	manager int  // -1 for the system's, else a user's uid
	silent  bool // whether systemd didn't answer about it

	// From systemd, for as long as it keeps the unit: it forgets one that
	// stopped, isn't enabled and nothing refers to.
	load, active, sub, fileState string
	result                       string // why it failed: exit-code, signal, oom-kill, …
	loadError                    string
	description, file            string
	conditions                   []string // the conditions that weren't met
	mainPID                      int      // of its main process, when it runs again
	pid                          int      // of its last main process
	code, status                 int      // how that ended, as wait reports it
	started, exited              time.Time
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
	started, ended time.Time
	stopAsked      time.Time
	code, status   int
	result         string
	oom, gaveUp    bool
	oomd           bool   // systemd-oomd did it, not the kernel
	timedOut       string // the operation that took too long: start, stop
	restarts       int
	boot           string
	invocation     string
	output         []entry
}

// unitLife is what the journal has of a unit: its last run, and what came of
// starting it since.
type unitLife struct {
	run     *unitRun
	skipped string // the condition that wasn't met, when it was skipped last
	noStart string // why its last start failed: dependency, …
	at      time.Time
	boot    string // of the last entry about it
}

var (
	restartCounter = regexp.MustCompile(`restart counter is at (\d+)`)
	skippedFor     = regexp.MustCompile(`condition check(?:s)? \((.*)\)`)
	timedOut       = regexp.MustCompile(`: (?:State '(\w+)[\w-]*' timed out|(\w+) operation timed out)`)
)

// life reads the unit's entries.
func (u unit) life() unitLife {
	var l unitLife
	run := func(e entry) *unitRun {
		if l.run == nil {
			l.run = &unitRun{boot: e.get("_BOOT_ID")}
		}
		return l.run
	}
	for _, e := range u.entries {
		if boot := e.get("_BOOT_ID"); boot != l.boot {
			l.boot, l.skipped, l.noStart = boot, "", "" // it was tried before the system started again
		}
		if !u.fromManager(e) {
			r, id := l.run, e.get("_SYSTEMD_INVOCATION_ID")
			if r == nil || !r.ended.IsZero() && id != "" && id != r.invocation {
				// Its first words can come before systemd says it started.
				if r != nil {
					l.run = &unitRun{boot: l.boot, restarts: r.restarts, started: e.at}
				}
				r = run(e)
			}
			if id != "" && id != r.invocation {
				r.invocation, r.output = id, nil
			}
			r.output = append(r.output, e)
			continue
		}
		l.at = e.at
		switch e.id {
		case msgStarted:
			// A start that was skipped is logged as one, too.
			if m := skippedFor.FindStringSubmatch(e.message); m != nil {
				l.skipped = m[1]
				break
			} else if strings.HasPrefix(e.message, "Condition check resulted in ") { // systemd before 250
				l.skipped = "a condition of its unit file"
				break
			}
			l.skipped, l.noStart = "", ""
			if r := l.run; r != nil && r.ended.IsZero() && r.stopAsked.IsZero() && r.invocation != "" && r.invocation == e.invocation() {
				r.started = e.at
				break
			}
			next := &unitRun{started: e.at, boot: l.boot, invocation: e.invocation()}
			if l.run != nil {
				next.restarts = l.run.restarts
				if l.run.boot == l.boot && !l.run.stopAsked.IsZero() {
					next.restarts = 0
				}
			}
			l.run = next
		case msgStopping:
			if r := run(e); r.ended.IsZero() {
				r.stopAsked = e.at
			}
		case msgStopped:
			if r := run(e); r.ended.IsZero() {
				r.ended = e.at
			}
		case msgExit:
			if c := e.get("COMMAND"); c != "" && c != "ExecStart" {
				break
			}
			r := run(e)
			r.ended, r.status = e.at, atoi(e.get("EXIT_STATUS"))
			switch e.get("EXIT_CODE") {
			case "exited":
				r.code = waitExited
			case "killed":
				r.code = waitKilled
			case "dumped":
				r.code = waitDumped
			}
		case msgSuccess:
			r := run(e)
			r.result = "success"
			if r.ended.IsZero() {
				r.ended = e.at
			}
		case msgFailure:
			r := run(e)
			if r.result = e.get("UNIT_RESULT"); r.ended.IsZero() {
				r.ended = e.at
			}
		case msgOOM:
			run(e).oom = true
		case msgOOMD:
			run(e).oomd = true
		case msgRestart:
			if n := atoi(e.get("N_RESTARTS")); n > 0 {
				run(e).restarts = n
			}
		case msgSkipped:
			if m := skippedFor.FindStringSubmatch(e.message); m != nil {
				l.skipped = m[1]
			}
		case msgNoStart:
			l.noStart = e.get("JOB_RESULT")
		default:
			switch m := restartCounter.FindStringSubmatch(e.message); {
			case strings.Contains(e.message, "systemd-oomd killed"):
				run(e).oomd = true
			case m != nil:
				run(e).restarts = atoi(m[1])
			case strings.Contains(e.message, "Start request repeated too quickly"):
				run(e).gaveUp = true
			default:
				if m := timedOut.FindStringSubmatch(e.message); m != nil {
					run(e).timedOut = strings.ToLower(m[1] + m[2])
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
	ran := l.run != nil && (!l.run.started.IsZero() || !l.run.ended.IsZero()) || u.pid > 0 && !u.exited.IsZero()
	if ran {
		u.lastRun(&e, l, thisBoot)
	}

	switch {
	case u.load == "masked" || strings.HasPrefix(u.fileState, "masked"):
		e.State, e.Disabled = model.EndDisabled, true
		e.Chain = append(e.Chain, happened("it's masked, so systemd may not start it"))
	case u.loadError != "":
		e.State = model.EndFailed
		e.Chain = append(e.Chain, step("systemd", u.managerPID(), "can't load its unit file: "+u.loadError))
	case l.skipped != "" || len(u.conditions) > 0 && !ran:
		what := l.skipped
		if what == "" {
			what = strings.Join(u.conditions, ", ")
		}
		e.Chain = []model.EndStep{happened(what + " isn't met"), step("systemd", u.managerPID(), "skipped it")}
		e.State = model.EndNotStarted
	case l.noStart == "assert":
		e.State = model.EndFailed
		e.Chain = []model.EndStep{happened("a check of its unit file (Assert…=) failed"), step("systemd", u.managerPID(), "didn't start it")}
	case l.noStart == "dependency":
		e.Chain, e.State = nil, model.EndFailed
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
	case !ran && u.silent:
		return e, false // systemd would know, and the journal has nothing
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
	// cut short; both are about the same run unless the journal's is older.
	if u.pid > 0 && !u.exited.IsZero() && thisBoot || l.run == nil {
		e.PID, e.StartedAt, e.EndedAt = u.pid, u.started, u.exited
		code, status = u.code, u.status
		if u.result != "" {
			result = u.result
		}
		e.Restarts = max(e.Restarts, u.restarts)
	}
	e.Command, e.Cmdline = baseName(u.program), u.cmdline
	if e.PID == 0 && len(r.output) > 0 && samePID(r.output) {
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

	killed := u.oomOf(e.PID, e.StartedAt, e.EndedAt, result == "oom-kill")
	switch {
	case r.oomd:
		e.State, e.OutOfMemory, e.Signal = model.EndKilled, true, "SIGKILL"
		e.Chain = append(e.Chain, happened("the system was short of memory"), step("systemd-oomd", 0, "killed "+withPID(name, e.PID)))
	case !r.stopAsked.IsZero():
		e.State = model.EndStopped
		if q := lastRequest(u.requests, subject{service: u.name}, r.stopAsked); q != nil {
			e.Chain = append(e.Chain, happened(fmt.Sprintf("%s ran %q", q.user, q.command)))
		}
		e.Chain = append(e.Chain, step("systemd", u.managerPID(), "stopped it"))
		if result == "timeout" {
			e.Chain = append(e.Chain, happened("it didn't stop in time, and was killed"))
		}
		setExit(e, code, status)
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
	if r.gaveUp || result == "start-limit-hit" {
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
		if q := lastRequest(u.requests, subject{service: u.name, program: name, pid: e.PID}, e.EndedAt); q != nil {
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
		e.Chain = append(e.Chain, step(name, e.PID, exitText(status)))
	case result == "" || result == "success":
		e.State = model.EndStopped
		e.Chain = append(e.Chain, step("systemd", u.managerPID(), "counts it as finished"))
	default:
		e.State = model.EndFailed
		e.Chain = append(e.Chain, step("systemd", u.managerPID(), "couldn't start it ("+result+")"))
	}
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
