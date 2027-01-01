//go:build linux

package ending

import (
	"bytes"
	"cmp"
	"context"
	"errors"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/pranshuparmar/witr/internal/batch"
	procpkg "github.com/pranshuparmar/witr/internal/proc"
	"github.com/pranshuparmar/witr/internal/safefile"
	"github.com/pranshuparmar/witr/internal/source"
	"github.com/pranshuparmar/witr/internal/sysbin"
	"github.com/pranshuparmar/witr/pkg/model"
	"golang.org/x/sys/unix"
)

// journalTimeout bounds each query of the journal.
const journalTimeout = 5 * time.Second

// journal runs a query, oldest entry first. nil when there's no journalctl,
// or it can't answer.
func journal(args ...string) []entry {
	out, _ := journalSays(args...)
	return out
}

// journalSlow is set when the journal took longer to answer than witr waits, or
// had more than it reads.
var journalSlow atomic.Bool

// systemdSlow is set when systemd didn't answer about a unit.
var systemdSlow atomic.Bool

// journalSays is journal with what journalctl said on its error output.
func journalSays(args ...string) (entries []entry, said string) {
	ctx, cancel := context.WithTimeout(batch.Context(), journalTimeout)
	defer cancel()
	entries, said, ok := journalWithin(ctx, args...)
	if !ok {
		journalSlow.Store(true)
	}
	return entries, said
}

// journalctl is the command, a stand-in in tests.
var journalctl = func(ctx context.Context, args ...string) *exec.Cmd {
	return sysbin.CommandContext(ctx, "journalctl", args...)
}

// journalWithin runs a query while ctx lasts. Not ok when that wasn't enough,
// or the answer was too long.
func journalWithin(ctx context.Context, args ...string) (entries []entry, said string, ok bool) {
	// The latest first: with both --since and -n, systemd before 250 gives the
	// oldest otherwise. And a field over 4 KB is left out without --all.
	args = append([]string{"-q", "--no-pager", "--reverse", "--all", "-o", "json", "--output-fields=" + strings.Join(journalFields, ",")}, args...)
	cmd := journalctl(ctx, args...)
	var failure bytes.Buffer
	var answer entryReader
	cmd.Stdout, cmd.Stderr = &answer, &failure
	err := cmd.Run()
	if failed := (*exec.ExitError)(nil); errors.As(err, &failed) {
		said = failure.String()
	}
	slices.Reverse(answer.entries)
	return answer.entries, said, !answer.full && (err == nil || ctx.Err() == nil)
}

// at is a time as journalctl's --since and --until take it.
func at(t time.Time) string { return "@" + strconv.FormatInt(t.Unix(), 10) }

// machine is what every search of a Linux system's records shares.
type machine struct {
	boot     string
	booted   time.Time
	systemd  bool
	oom      []oomKill
	faults   []fault
	managers []int
}

// systemEndings searches systemd's units, the journal, the kernel's messages
// and the crash handlers' reports.
func systemEndings(s search) results {
	m := machine{booted: BootTime()}
	if data, err := os.ReadFile("/proc/sys/kernel/random/boot_id"); err == nil {
		m.boot = strings.ReplaceAll(strings.TrimSpace(string(data)), "-", "")
	}
	_, err := os.Stat("/run/systemd/system")
	m.systemd = err == nil
	users, more := userManagers()
	m.managers = append([]int{source.SystemManager}, users...)
	// An earlier question may have left these set (Previous).
	journalSlow.Store(false)
	systemdSlow.Store(false)
	since := m.booted
	if !s.since.IsZero() {
		since = s.since
	}

	var r results
	var wg sync.WaitGroup
	do := func(f func()) { wg.Add(1); go func() { defer wg.Done(); f() }() }
	// Without a time that was asked for, only what this start of the system has
	// counts, by its ID: a board without a clock of its own starts in 1970.
	recent := []string{"--since", at(since)}
	if m.boot != "" && since.Sub(m.booted).Abs() <= clockSteps {
		recent = append(recent, "_BOOT_ID="+m.boot)
	}
	var kernelFaults, dumps, apport []fault
	var unread time.Time
	do(func() {
		limit := kernelTimeout
		if s.everything() {
			limit = kernelTimeoutAll
		}
		var messages []entry
		messages, unread = kernelMessages(m.systemd, since, limit, recent...)
		m.oom, kernelFaults = parseOOMKills(messages), parseFaults(messages)
	})
	var cut []string // what there was too much of
	do(func() {
		if m.systemd {
			entries := journal(slices.Concat(recent, []string{"MESSAGE_ID=" + msgCoredump, coredumpSlice, "-n", itoa(maxDumps)})...)
			if dumps = parseCoredumps(entries); len(entries) >= maxDumps {
				cut = append(cut, "Only the last "+itoa(maxDumps)+" crashes that systemd-coredump recorded were read")
			}
		}
	})
	do(func() { apport = apportFaults(since) })
	var traces []entry // of the program or PID searched for
	do(func() { traces = m.traces(s) })
	wg.Wait()
	m.faults = mergeFaults(kernelFaults, apport, dumps)

	told := map[int]bool{} // PIDs whose end a unit's finding explains
	if m.systemd {
		r = m.units(s, traces, recent, told)
		r.notes = append(r.notes, cut...)
		if more {
			r.notes = append(r.notes, "Only "+itoa(maxManagers)+" users' own services were read: more users have some")
		}
		if !journalReadable() {
			r.notes = append(r.notes, "The system's journal wasn't read: only root and the adm and systemd-journal groups may (try sudo)")
		}
		if !unread.IsZero() {
			r.notes = append(r.notes, unreadNote(unread))
		}
		if journalSlow.Swap(false) {
			r.notes = append(r.notes, "The system's journal took too long to answer, or had too much, so some of what it has may be missing")
		}
	}
	if systemdSlow.Swap(false) {
		r.notes = append(r.notes, "systemd didn't answer about some of its services, so what it knows of them is missing")
	}
	if !m.systemd && s.everything() {
		r.notes = append(r.notes, "This system's services weren't read: witr knows how services ended only from systemd")
	}
	r.found = append(r.found, m.processes(s, traces, told, len(r.found) == 0)...)
	return r
}

// traces are the last entries that the program or the PID searched for wrote
// to the journal: they tell which unit it belonged to.
func (m machine) traces(s search) []entry {
	switch {
	case !m.systemd || s.everything():
		return nil
	case s.pid > 0:
		return journal("-b", "-n", itoa(outputRead), "_PID="+itoa(s.pid))
	}
	comm := s.name
	if len(comm) > 15 {
		comm = comm[:15] // as much as the kernel keeps
	}
	return journal("-n", "20", "_COMM="+comm)
}

// units looks for the units a search is about that aren't running.
func (m machine) units(s search, traces []entry, recent []string, told map[int]bool) results {
	// The unit each trace came from: "redis-server" is in redis.service.
	traced := map[int]string{}
	for _, e := range traces {
		switch {
		case strings.HasSuffix(e.get("_SYSTEMD_USER_UNIT"), ".service"):
			traced[atoi(e.get("_UID"))] = e.get("_SYSTEMD_USER_UNIT")
		case strings.HasSuffix(e.get("_SYSTEMD_UNIT"), ".service") && !strings.HasPrefix(e.get("_SYSTEMD_UNIT"), "user@"):
			traced[source.SystemManager] = e.get("_SYSTEMD_UNIT")
		}
	}
	var out results
	for _, manager := range m.managers {
		known := source.Units(manager, s.name)
		if len(known) == 0 && manager == source.SystemManager {
			out.notes = append(out.notes, "systemd didn't answer, so some of its services may be missing")
		}
		names := map[string]int{}
		var pids map[int]string
		if s.pid > 0 && len(traces) == 0 {
			// Nothing it wrote says which unit it was: systemd may know.
			var idle []string
			for n, u := range known {
				if strings.HasSuffix(n, ".service") && (u.Active == "failed" || u.Active == "inactive" && u.Load == "loaded") {
					idle = append(idle, n)
				}
			}
			pids = source.MainPIDs(idle, manager)
		}
		if n := pids[s.pid]; n != "" {
			names[n] = matchExact
		}
		hinted := map[string][]entry{}
		if n := traced[manager]; n != "" {
			names[n] = matchExact
			if s.pid == 0 {
				hinted[n] = traces
			}
		}
		for n, u := range known {
			bare, ok := strings.CutSuffix(n, ".service")
			if !ok || strings.HasSuffix(bare, "@") && s.name != n {
				continue
			}
			switch {
			case s.name != "":
				if s.only != nil && !slices.Contains(s.only, bare) {
					continue
				}
				if match := s.matches(n, bare); match > matchNone {
					names[n] = max(names[n], match)
					delete(hinted, n)
				}
			case s.everything():
				if _, failed := idleUnit(u); failed {
					names[n] = matchExact
				}
			}
		}
		if s.everything() {
			key, by := "UNIT", "_PID=1" // a field that nobody else can set
			if manager >= 0 {
				key, by = "USER_UNIT", "_UID="+itoa(manager)
			}
			for _, e := range journal(slices.Concat(recent, []string{"MESSAGE_ID=" + msgNoStart, by, "-n", itoa(maxNoStart)})...) {
				n := e.get(key)
				if strings.HasSuffix(n, ".service") && (unit{name: n, manager: manager}).fromManager(e) {
					names[n] = matchExact
				}
			}
		}
		if s.name != "" && len(names) == 0 && m.systemd {
			// systemd forgets a unit whose file is gone; the journal doesn't.
			for _, n := range forgotten(s.name, manager) {
				names[n] = matchExact
			}
		}
		if s.everything() && len(names) > maxUnits {
			out.notes = append(out.notes, "Only "+itoa(maxUnits)+" of "+itoa(len(names))+" failed services were read")
		}
		out.found = append(out.found, m.look(s, names, known, manager, hinted, told)...)
	}
	return out
}

// idleServices are the services that aren't running, of the system's manager
// and the users': those they have loaded, and without a name also those that
// there are only files of, as systemd unloads what is stopped.
func idleServices(name string) []idleService {
	if _, err := os.Stat("/run/systemd/system"); err != nil {
		return nil
	}
	var out []idleService
	users, _ := userManagers()
	for _, manager := range append([]int{source.SystemManager}, users...) {
		var units map[string]source.Unit
		if name != "" {
			units = source.LoadedUnits(manager, strings.TrimSuffix(name, ".service"))
		} else {
			units = source.Units(manager, "")
		}
		for _, n := range slices.Sorted(maps.Keys(units)) {
			if bare, ok := strings.CutSuffix(n, ".service"); ok {
				if idle, failed := idleUnit(units[n]); idle {
					out = append(out, idleService{name: bare, also: []string{n}, failed: failed})
				}
			}
		}
		if name != "" || len(units) == 0 {
			continue
		}
		for _, n := range unitFiles(manager) {
			if _, loaded := units[n]; !loaded {
				out = append(out, idleService{name: strings.TrimSuffix(n, ".service"), idle: func() bool {
					u, _ := source.UnitState(manager, n)
					idle, _ := idleUnit(u)
					return idle
				}})
			}
		}
	}
	return out
}

// unitFiles are the services that manager has a file of, by the folders'
// lists alone: systemd would read every file to say so. Those that generators
// make are Podman's Quadlets and old init scripts.
func unitFiles(manager int) []string {
	if manager == source.SystemManager {
		return servicesIn("/etc/systemd/system", "/run/systemd/system", "/run/systemd/generator", "/run/systemd/generator.late",
			"/usr/local/lib/systemd/system", "/usr/lib/systemd/system", "/lib/systemd/system")
	}
	own := "/run/user/" + strconv.Itoa(manager) + "/systemd/"
	folders := []string{own + "user", own + "generator", own + "generator.late",
		"/etc/systemd/user", "/run/systemd/user", "/usr/local/lib/systemd/user", "/usr/lib/systemd/user"}
	if u, err := sysbin.LookupUserID(strconv.Itoa(manager)); err == nil && u.HomeDir != "" {
		for _, f := range []string{".config/systemd/user", ".local/share/systemd/user"} {
			if f = filepath.Join(u.HomeDir, f); procpkg.MayLook(f) {
				folders = append(folders, f)
			}
		}
	}
	return servicesIn(folders...)
}

func servicesIn(folders ...string) []string {
	found := map[string]bool{}
	for _, folder := range folders {
		files, _ := os.ReadDir(folder)
		for _, f := range files {
			if bare, ok := strings.CutSuffix(f.Name(), ".service"); ok && !strings.HasSuffix(bare, "@") && !f.IsDir() {
				found[f.Name()] = true
			}
		}
	}
	return slices.Sorted(maps.Keys(found))
}

// idleUnit reports whether u, a service, exists but doesn't run, and whether
// it failed.
func idleUnit(u source.Unit) (idle, failed bool) {
	failed = u.Active == "failed" || strings.HasPrefix(u.Sub, "auto-restart") || u.Load == "bad-setting" || u.Load == "error"
	return failed || u.Active == "inactive" && u.Load == "loaded", failed
}

// maxUnits bounds how many units are looked at closely.
const maxUnits = 100

// look reads the units names that aren't running, several at a time. traced are
// those that only something the program searched for wrote names, with that.
func (m machine) look(s search, names map[string]int, known map[string]source.Unit, manager int, traced map[string][]entry, told map[int]bool) []found {
	order := make([]string, 0, len(names))
	for n := range names {
		order = append(order, n)
	}
	slices.SortFunc(order, func(a, b string) int {
		if d := names[b] - names[a]; d != 0 {
			return d
		}
		return strings.Compare(a, b)
	})
	order = order[:min(len(order), maxUnits)]

	endings := make([]*found, len(order))
	var wg sync.WaitGroup
	slots := make(chan struct{}, 6)
	for i, n := range order {
		wg.Add(1)
		go func() {
			defer wg.Done()
			slots <- struct{}{}
			defer func() { <-slots }()
			if e, ok := m.unitEnding(s, n, known[n], manager, traced[n]); ok {
				endings[i] = &found{Ending: e, match: names[n]}
			}
		}()
	}
	wg.Wait()
	var out []found
	at := map[string]int{} // a unit asked for by two of its names is one
	for _, f := range endings {
		if f == nil {
			continue
		}
		if i, twice := at[f.Name]; twice {
			out[i].match = max(out[i].match, f.match)
			continue
		}
		at[f.Name] = len(out)
		if f.PID > 0 {
			told[f.PID] = true
		}
		// Without a crash handler, the kernel names the thread that crashed.
		for _, c := range m.faults {
			// Systemd's word is the system's own, also where it doesn't have the PID.
			if f.State == model.EndCrashed && c.thread(fault{pid: cmp.Or(f.PID, -1), name: f.Command, signal: f.Signal, at: f.EndedAt}) {
				told[c.pid] = true
			}
		}
		out = append(out, *f)
	}
	return out
}

// unitEnding reads one unit, and explains why it isn't running, or for a
// search by PID how the run with that PID ended.
func (m machine) unitEnding(s search, name string, known source.Unit, manager int, traces []entry) (model.Ending, bool) {
	u := unit{name: name, manager: manager, load: known.Load, active: known.Active, sub: known.Sub, fileState: known.FileState,
		boot: m.boot, oom: m.oom, faults: m.faults}
	namespace := u.properties()
	if u.running() && s.pid == 0 {
		return model.Ending{}, false
	}
	u.read(s.pid)
	if s.pid > 0 {
		if u.running() || u.pid != s.pid && !slices.ContainsFunc(u.entries, func(e entry) bool { return !u.fromManager(e) && e.pid() == s.pid }) {
			e := u.owned(u.runEnding())
			if len(e.Chain) == 0 || e.EndedAt.IsZero() {
				return e, false // it was a process of a run that goes on
			}
			e.Notes = append(e.Notes, "Pid "+itoa(s.pid)+" was a process of that run, and nothing on record says whether it was the main one")
			e.Logs = source.UnitLogs(u.name, manager, namespace)
			if u.running() && u.mainPID > 0 {
				e.Notes = append(e.Notes, name+" runs again now, as pid "+itoa(u.mainPID))
			}
			return e, true
		}
	}
	if len(traces) > 0 && !u.runs(s.name, traces) {
		return model.Ending{}, false
	}
	e, ok := u.ending()
	e = u.owned(e)
	if u.alias != "" {
		e.Notes = append(e.Notes, u.alias+" is another name of it")
	}
	e.Logs = source.UnitLogs(u.name, manager, namespace)
	return e, ok
}

// lasting is how long a process of a unit must have been there, by what it
// wrote, to be more than a helper.
const lasting = 10 * time.Second

// runs reports whether program, which wrote traces, is what the unit runs: its
// main process, the program its file names, or one that was there for a while,
// as what a wrapper starts is. A helper that a script ran for a moment (cut,
// tee) doesn't make the unit the one that was asked for.
func (u unit) runs(program string, traces []entry) bool {
	if strings.EqualFold(baseName(u.program), program) {
		return true
	}
	first := map[int]time.Time{}
	last := map[int]entry{}
	for _, e := range traces {
		pid := e.pid()
		if pid > 0 && pid == u.pid {
			return true
		}
		if from, ok := first[pid]; !ok {
			first[pid] = e.at
		} else if e.at.Sub(from) >= lasting {
			return true
		}
		last[pid] = e
	}
	// One that writes a lot has written all of traces within seconds: whether it
	// was there before those, the journal knows.
	for i, pid := range slices.Backward(slices.SortedFunc(maps.Keys(last), func(a, b int) int { return last[a].at.Compare(last[b].at) })) {
		if len(last)-i > 3 {
			break
		}
		e := last[pid]
		before := []string{"-n", "1", "--until", at(e.at.Add(-lasting))}
		for _, field := range []string{"_PID", "_COMM", "_BOOT_ID", "_SYSTEMD_INVOCATION_ID"} {
			if v := e.get(field); v != "" {
				before = append(before, field+"="+v)
			}
		}
		if len(journal(before...)) > 0 {
			return true
		}
	}
	return false
}

// properties reads what systemd has on the unit, and returns the namespace of
// its journal.
func (u *unit) properties() (namespace string) {
	p, svc := source.UnitProperties(u.name, u.manager)
	if p == nil {
		u.silent = true
		systemdSlow.Store(true)
		return ""
	}
	if v := source.PropString(p, "ActiveState"); v != "" {
		u.load, u.active, u.sub = source.PropString(p, "LoadState"), v, source.PropString(p, "SubState")
	}
	if v := source.PropString(p, "UnitFileState"); v != "" {
		u.fileState = v
	}
	u.wentUp, u.wentDown = source.PropTime(p, "InactiveExitTimestamp"), source.PropTime(p, "InactiveEnterTimestamp")
	// Asked for by another name of it: the journal goes by its own.
	if id := source.PropString(p, "Id"); id != "" && id != u.name {
		u.name, u.alias = id, u.name
	}
	names, _ := p["Names"].([]string)
	u.also = slices.DeleteFunc(slices.Clone(names), func(n string) bool { return n == u.name })
	u.description, u.file = source.PropString(p, "Description"), source.PropString(p, "FragmentPath")
	if l, ok := p["LoadError"].([]any); ok && len(l) == 2 && u.load != "loaded" && u.load != "masked" {
		u.loadError, _ = l[1].(string)
	}
	if u.load == "not-found" {
		u.loadError = "" // it's gone, which the journal may explain
	}
	conditions, _ := p["Conditions"].([][]any)
	u.conditions = unmet(conditions)
	for _, key := range []string{"Requires", "Requisite", "BindsTo"} {
		needs, _ := p[key].([]string)
		for _, n := range needs {
			if q, _ := source.UnitProperties(n, u.manager); source.PropString(q, "ActiveState") == "failed" && !slices.Contains(u.failedNeeds, n) {
				u.failedNeeds = append(u.failedNeeds, n)
			}
		}
	}
	u.startedBy(p)
	if svc == nil {
		return ""
	}
	u.result = source.PropString(svc, "Result")
	u.mainPID = int(source.PropUint(svc, "MainPID"))
	u.pid = int(source.PropUint(svc, "ExecMainPID"))
	u.code, u.status = int(source.PropUint(svc, "ExecMainCode")), int(source.PropUint(svc, "ExecMainStatus"))
	u.started, u.exited = source.PropTime(svc, "ExecMainStartTimestamp"), source.PropTime(svc, "ExecMainExitTimestamp")
	u.restarts = int(source.PropUint(svc, "NRestarts"))
	if u.policy = source.PropString(svc, "Restart"); u.policy == "no" {
		u.policy = ""
	}
	if d := source.PropUint(svc, "RestartUSec"); d < uint64(time.Hour/time.Microsecond)*24 {
		u.restartDelay = time.Duration(d) * time.Microsecond
	}
	u.memoryMax = source.PropUint(svc, "MemoryMax")
	execs, _ := svc["ExecStart"].([][]any)
	u.program, u.cmdline = mainCommand(execs, u.pid)
	if filepath.IsAbs(u.program) && procpkg.MayLook(u.program) {
		_, err := os.Stat(u.program)
		u.missing = os.IsNotExist(err)
	}
	return source.PropString(svc, "LogNamespace")
}

// mainCommand is what a unit's main process, pid, was told to run, from
// systemd's list of its ExecStart= commands: a unit that runs once can have
// several, one after the other. The first when none of them was that process.
func mainCommand(execs [][]any, pid int) (program, cmdline string) {
	for i, c := range execs {
		if len(c) < 8 {
			continue
		}
		if ran, _ := c[7].(uint32); i > 0 && (pid <= 0 || int(ran) != pid) {
			continue
		}
		program, _ = c[0].(string)
		argv, _ := c[1].([]string)
		cmdline = strings.Join(argv, " ")
	}
	return program, cmdline
}

// unmet says which of a unit's conditions weren't met at its last start, from
// systemd's list: each one's kind, whether it starts with a "|" (of those, one
// is enough) or a "!", its value, and how it came out, 0 for not looked at.
func unmet(conditions [][]any) (out []string) {
	var either []string
	met := false
	for _, c := range conditions {
		if len(c) < 5 {
			continue
		}
		kind, _ := c[0].(string)
		trigger, _ := c[1].(bool)
		negate, _ := c[2].(bool)
		param, _ := c[3].(string)
		state, _ := c[4].(int32)
		if negate {
			param = "!" + param
		}
		switch {
		case trigger && state >= 0:
			met = true
		case trigger:
			either = append(either, kind+"="+param)
		case state < 0:
			out = append(out, kind+"="+param+" isn't met")
		}
	}
	if len(either) == 1 && !met {
		out = append(out, either[0]+" isn't met")
	} else if len(either) > 1 && !met {
		out = append(out, "none of "+strings.Join(either, ", ")+" is met")
	}
	return out
}

// startedBy works out what starts the unit.
func (u *unit) startedBy(p map[string]any) {
	by, _ := p["TriggeredBy"].([]string)
	if sched := source.TimerSchedule(by, u.manager); sched != "" {
		u.starts = append(u.starts, "on a timer: "+sched)
	}
	for _, t := range by {
		switch {
		case strings.HasSuffix(t, ".socket"):
			u.starts = append(u.starts, "when something connects to "+t)
		case strings.HasSuffix(t, ".path"):
			u.starts = append(u.starts, "when "+t+" sees a change")
		}
	}
	boot := "at boot"
	if u.manager >= 0 {
		boot = "at login"
	}
	for _, key := range []string{"WantedBy", "RequiredBy", "UpheldBy"} {
		names, _ := p[key].([]string)
		for _, n := range names {
			what := boot
			if !strings.HasSuffix(n, ".target") {
				what = "with " + n
			}
			if !slices.Contains(u.starts, what) {
				u.starts = append(u.starts, what)
			}
		}
	}
}

// read reads the unit's entries in the journal: what systemd says of it, and
// the last it wrote itself; for a PID, those of the run it was part of.
func (u *unit) read(pid int) {
	manager := []string{"_PID=1", "UNIT=" + u.name}
	own := []string{"_SYSTEMD_UNIT=" + u.name}
	if u.manager >= 0 {
		uid := "_UID=" + itoa(u.manager)
		manager, own = []string{uid, "USER_UNIT=" + u.name}, []string{uid, "_SYSTEMD_USER_UNIT=" + u.name}
	}
	if pid > 0 {
		run := ""
		for _, e := range journal(append([]string{"-b", "-n", "1", "_PID=" + itoa(pid)}, own...)...) {
			run = e.get("_SYSTEMD_INVOCATION_ID")
		}
		if run != "" {
			key := "INVOCATION_ID="
			if u.manager >= 0 {
				key = "USER_INVOCATION_ID="
			}
			manager, own = append(manager, key+run), append(own, "_SYSTEMD_INVOCATION_ID="+run)
		}
	}
	var wg sync.WaitGroup
	var said, wrote []entry
	wg.Add(2)
	go func() { defer wg.Done(); said = journal(append([]string{"-n", "60"}, manager...)...) }()
	go func() { defer wg.Done(); wrote = journal(append([]string{"-n", itoa(outputRead)}, own...)...) }()
	wg.Wait()
	u.entries = append(said, wrote...)
	slices.SortStableFunc(u.entries, func(a, b entry) int { return a.at.Compare(b.at) })

	// Who asked for it, when somebody did, is in sudo's and polkit's entries.
	t := u.exited
	if last := u.life().run; last != nil {
		if t = last.ended; !last.stopAsked.IsZero() {
			t = last.stopAsked
		}
	}
	if !t.IsZero() {
		u.requests = journal("--since", at(t.Add(-10*time.Second)), "--until", at(t.Add(2*time.Second)), "_COMM=sudo", "+", "_SYSTEMD_UNIT=polkit.service")
	}
}

// forgotten finds the units called name that the journal knows of, whose unit
// files are gone.
func forgotten(name string, manager int) []string {
	unitName := name
	if !strings.HasSuffix(unitName, ".service") {
		unitName += ".service"
	}
	match := []string{"_PID=1", "UNIT=" + unitName}
	if manager >= 0 {
		match = []string{"_UID=" + itoa(manager), "USER_UNIT=" + unitName}
	}
	if len(journal(append([]string{"-n", "1"}, match...)...)) == 0 {
		return nil
	}
	return []string{unitName}
}

// userManagers are the users whose service managers count: witr's own user's,
// or as root the user's who ran sudo, else everyone's, up to maxManagers; more
// says that there are others. A variable for tests.
var userManagers = func() (uids []int, more bool) {
	if uid := os.Geteuid(); uid != 0 {
		return []int{uid}, false
	}
	if uid, ok := sysbin.SudoUID(); ok {
		return []int{uid}, false
	}
	return managersIn("/run/user")
}

const maxManagers = 8

func managersIn(dir string) (uids []int, more bool) {
	dirs, _ := os.ReadDir(dir)
	for _, d := range dirs {
		uid, err := strconv.Atoi(d.Name())
		if err != nil || uid <= 0 {
			continue
		}
		if _, err := os.Stat(filepath.Join(dir, d.Name(), "systemd/private")); err != nil {
			continue
		}
		if len(uids) == maxManagers {
			return uids, true
		}
		uids = append(uids, uid)
	}
	return uids, false
}

// coredumpSlice is where systemd runs systemd-coredump, for the journal: anyone
// may log an entry that looks like one of its records, but not from there.
const coredumpSlice = `_SYSTEMD_SLICE=system-systemd\x2dcoredump.slice`

// How many records of crashes, and of starts that something else kept from
// happening, are read, the latest first.
const (
	maxDumps   = 2000
	maxNoStart = 5000
)

// journalReadable reports whether witr may read the system's journal, where
// there is one.
func journalReadable() bool {
	if os.Geteuid() == 0 {
		return true
	}
	files, _ := filepath.Glob("/var/log/journal/*/system.journal")
	more, _ := filepath.Glob("/run/log/journal/*/system.journal")
	for _, p := range append(files, more...) {
		if unix.Access(p, unix.R_OK) == nil {
			return true
		}
	}
	return false
}

// memoryKills are the kills for lack of memory since a time.
func memoryKills(since time.Time) []oomKill {
	_, err := os.Stat("/run/systemd/system")
	messages, _ := kernelMessages(err == nil, since, kernelTimeout, "--since", at(since))
	return parseOOMKills(messages)
}

// ringMessages reads the kernel's message buffer. Most systems let only root.
func ringMessages(since time.Time) []entry {
	fd, err := unix.Open("/dev/kmsg", unix.O_RDONLY|unix.O_NONBLOCK|unix.O_CLOEXEC, 0)
	if err != nil {
		return nil
	}
	defer func() { _ = unix.Close(fd) }()
	var now unix.Timespec
	if unix.ClockGettime(unix.CLOCK_MONOTONIC, &now) != nil {
		return nil
	}
	started := time.Now().Add(-time.Duration(now.Nano()))
	var out []entry
	buf := make([]byte, 16<<10)
	for range 100000 {
		n, err := unix.Read(fd, buf)
		if err == unix.EPIPE || err == unix.EINTR {
			continue // the buffer moved on meanwhile
		}
		if err != nil || n <= 0 {
			break
		}
		if e, ok := parseKmsg(string(buf[:n]), started); ok && !e.at.Before(since) {
			out = append(out, e)
		}
	}
	return out
}

// apportFaults reads the crashes that Ubuntu's Apport handled: its log has
// the PIDs, and its reports the rest. Only root and the adm group may.
func apportFaults(since time.Time) []fault {
	var logged []fault
	for _, p := range []string{"/var/log/apport.log.1", "/var/log/apport.log"} {
		if data, err := safefile.Tail(p, 256<<10); err == nil {
			logged = append(logged, parseApportLog(data)...)
		}
	}
	logged = slices.DeleteFunc(logged, func(f fault) bool { return f.at.Before(since) || f.exe == "" })
	reports, _ := filepath.Glob("/var/crash/*.crash")
	for _, p := range reports {
		if !procpkg.MayLook(p) { // anyone may mount something over a report of theirs
			continue
		}
		data, owner, err := readHead(p, 64<<10)
		if err != nil {
			continue
		}
		f, ok := parseApport(data)
		// Anyone may put a file here: one that isn't root's tells only of its
		// owner's programs.
		f.uid = itoa(owner)
		if !ok || f.at.Before(since) {
			continue
		}
		f.report = p
		near := func(l fault) bool { d := l.at.Sub(f.at); return l.exe == f.exe && -time.Minute < d && d < time.Minute }
		if i := slices.IndexFunc(logged, near); i >= 0 {
			logged[i].report = p
		} else {
			logged = append(logged, f)
		}
	}
	return logged
}

// readHead reads the first max bytes of a regular file.
func readHead(path string, max int) (data []byte, owner int, err error) {
	fd, err := unix.Open(path, unix.O_RDONLY|unix.O_NONBLOCK|unix.O_CLOEXEC|unix.O_NOFOLLOW, 0)
	if err != nil {
		return nil, 0, err
	}
	f := os.NewFile(uintptr(fd), path)
	defer func() { _ = f.Close() }()
	fi, err := f.Stat()
	if err != nil || !fi.Mode().IsRegular() {
		return nil, 0, os.ErrInvalid
	}
	if st, ok := fi.Sys().(*syscall.Stat_t); ok {
		owner = int(st.Uid)
	}
	buf := make([]byte, max)
	n, err := f.Read(buf)
	return bytes.Clone(buf[:n]), owner, err
}

// processes explains the ends that belong to no unit witr has explained:
// crashes, kills for lack of memory, and programs of which only the last
// words are known. alone says that no unit explains what is searched for.
func (m machine) processes(s search, traces []entry, told map[int]bool, alone bool) []found {
	// What runs now is read when there is an end to compare it with. The
	// snapshot has no command lines.
	list := sync.OnceValue(func() []model.Process { l, _ := listProcesses(); return l })
	now := sync.OnceValue(func() running { return runningNow(list()) })
	// Processes' start times are by today's clock, which can have been set
	// forward since something ended.
	kernelBoot := procpkg.BootTime()
	byToday := func(at time.Time, when moment) time.Time {
		if when.mono > 0 && when.boot == m.boot && kernelBoot.Sub(m.booted) > clockSteps {
			// The clock that only runs forward leaves out the time that the
			// computer slept, so this can be too early, too.
			return later(at, kernelBoot.Add(when.mono))
		}
		return at
	}
	containers := map[string][]model.Process{}
	// again is running.again, but of what ran in a container only that one's
	// processes can be it: another's of the same name is another program.
	again := func(e model.Ending, name, uid, inside string, ended time.Time) (again, unsure bool) {
		if inside == "" {
			// Another user's is another program: anyone can give theirs the name.
			// But a service's main process is that service's, which may have
			// ended as root, before it changed to its own user. The others in
			// it can be anyone's: cron.service has every user's jobs.
			service := strings.HasSuffix(e.Under, ".service") && !strings.HasPrefix(e.Under, "user@")
			mine := now().only(name, func(p model.Process) bool {
				return uid == "" || p.User == e.User || p.User == uid || service && isMain(p.PID, e.Under)
			})
			return mine.again(name, e.Cmdline, ended)
		}
		in, known := containers[inside]
		if !known {
			in = containerProcesses(inside, list())
			containers[inside] = in
		}
		if len(in) == 0 { // it's gone, and another container may have taken its place
			return now().only(name, func(p model.Process) bool { return inContainer(p.PID) }).again(name, e.Cmdline, ended)
		}
		if !slices.ContainsFunc(in, func(p model.Process) bool { return p.StartedAt.Before(ended.Add(-clockSteps)) }) {
			return true, false // the whole container has been started again
		}
		return runningNow(in).again(name, e.Cmdline, ended)
	}
	var out []found
	add := func(name string, pid int, uid string, e model.Ending, inside string, when moment, others ...string) {
		if cutName(name, s.name) {
			others = append(others, s.name)
		}
		match := s.matches(append(others, name)...)
		if pid > 0 && told[pid] || s.pid > 0 && pid != s.pid || s.name != "" && match == matchNone {
			return
		}
		if s.pid == 0 {
			again, unsure := again(e, name, uid, inside, byToday(e.EndedAt, when))
			if again {
				return
			}
			if unsure {
				e.Notes = append(e.Notes, mayRunAgain(name))
			}
		}
		told[pid] = true
		e.Type, e.Name, e.PID = model.SourceUnknown, name, pid
		out = append(out, found{Ending: e, match: match, inside: inside})
	}
	for _, f := range slices.Backward(m.faults) {
		e := model.Ending{State: model.EndCrashed, Command: f.name, Cmdline: f.cmdline, Signal: f.signal, EndedAt: f.at, Under: f.unit, User: userName(f.uid), Report: f.report}
		inside := cmp.Or(procpkg.CgroupContainer(f.group), procpkg.CgroupContainer(f.unit))
		if inside != "" {
			e.Under = containerText(inside)
		}
		if f.fromCoredumpctl {
			e.Report = "coredumpctl info " + itoa(f.pid)
		}
		what := "crashed"
		if f.signal != "" {
			what += " with " + f.signal
		}
		if f.detail != "" {
			what += ": " + f.detail
		}
		e.Chain = []model.EndStep{step(f.name, f.pid, what)}
		add(f.name, f.pid, f.uid, e, inside, f.when, baseName(f.exe))
	}
	for _, k := range slices.Backward(m.oom) {
		under, inside := cgroupOwner(k.group), procpkg.CgroupContainer(k.group)
		if inside != "" {
			under = containerText(inside)
		}
		add(k.name, k.pid, k.uid, model.Ending{State: model.EndKilled, Command: k.name, Signal: "SIGKILL", OutOfMemory: true, EndedAt: k.at,
			Under: under, User: userName(k.uid),
			Chain: []model.EndStep{happened(k.reason()), step("the kernel", 0, "killed "+k.victim())}}, inside, k.when)
	}
	// What ended without a word about how is only worth telling when nothing of
	// the name runs: a server's processes end all the time (sshd, cron).
	if len(out) == 0 && len(traces) > 0 && !(s.beside && len(now().called(traces[len(traces)-1].get("_COMM"))) > 0) {
		last := traces[len(traces)-1]
		pid := last.pid()
		e := model.Ending{State: model.EndEnded, Command: last.get("_COMM"), Cmdline: last.get("_CMDLINE"), User: userName(last.get("_UID")),
			Under: last.get("_SYSTEMD_UNIT"), Logs: "journalctl _PID=" + itoa(pid),
			Chain: []model.EndStep{step(last.get("_COMM"), pid, "last logged something "+agoText(last.at)), happened("nothing on record says how it ended")}}
		for _, t := range traces {
			if t.pid() == pid && t.get("_BOOT_ID") == last.get("_BOOT_ID") {
				e.LastOutput = append(e.LastOutput, t.message)
			}
		}
		if last.get("_BOOT_ID") != m.boot {
			e.Chain[1] = happened("the system has been restarted since")
			e.Logs += " _BOOT_ID=" + last.get("_BOOT_ID")
		}
		if _, err := os.Stat("/proc/" + itoa(pid)); (err != nil || last.get("_BOOT_ID") != m.boot) && (!strings.HasSuffix(e.Under, ".service") || alone) {
			add(e.Command, pid, last.get("_UID"), e, "", last.moment())
		}
	}
	return out
}

// listProcesses is procpkg.ListProcesses, and containerProcesses those of list
// that run in the container inside; variables for tests.
var (
	listProcesses      = procpkg.ListProcesses
	containerProcesses = func(inside string, list []model.Process) []model.Process {
		pids := make([]int, len(list))
		for i, p := range list {
			pids[i] = p.PID
		}
		in := procpkg.ContainerProcesses(&model.ContainerMatch{ID: inside}, pids)
		return slices.DeleteFunc(slices.Clone(list), func(p model.Process) bool { return !slices.Contains(in, p.PID) })
	}
)

// isMain reports whether a process is the main one of a system service; a
// variable for tests.
var isMain = func(pid int, service string) bool {
	data, _ := os.ReadFile("/proc/" + itoa(pid) + "/cgroup")
	return cgroupOwner(strings.TrimSpace(string(data))) == service && source.MainPIDs([]string{service}, source.SystemManager)[pid] == service
}

// inContainer reports whether a process runs in a container. It and readCgroup
// are variables for tests.
var (
	readCgroup  = procpkg.ReadCgroup
	inContainer = func(pid int) bool {
		groups, _ := readCgroup(pid)
		return slices.ContainsFunc(strings.Fields(groups), func(group string) bool { return procpkg.CgroupContainer(group) != "" })
	}
)

// cgroupOwner is the unit a cgroup belongs to: its last part that names one.
func cgroupOwner(group string) string {
	parts := strings.Split(group, "/")
	for _, p := range slices.Backward(parts) {
		if strings.HasSuffix(p, ".service") || strings.HasSuffix(p, ".scope") {
			return p
		}
	}
	return ""
}

// userName is the name of the user with uid, "" for none.
func userName(uid string) string {
	if uid == "" {
		return ""
	}
	if u, err := sysbin.LookupUserID(uid); err == nil {
		return u.Username
	}
	return uid
}

// portEndings: a socket unit that listens for a service is systemd's own
// listener, so a port nothing listens on is no unit's that witr knows of.
func portEndings(port int) results { return containerPorts(port) }

// previousRun explains the run of a unit before the one it's on, when systemd
// started it again by itself.
func previousRun(res model.Result) (*model.Ending, string) {
	if res.Source.Type != model.SourceSystemd || res.RestartCount == 0 {
		return nil, ""
	}
	name, manager := source.UnitOf(res.Process.PID)
	if name != res.Source.Name {
		return nil, ""
	}
	u := unit{name: name, manager: manager}
	u.properties()
	u.read(0)
	run := ""
	for _, e := range u.entries {
		if u.fromManager(e) && (e.id == msgExit || e.id == msgFailure || e.id == msgSuccess) && e.at.Before(res.Process.StartedAt.Add(time.Second)) {
			run = e.invocation()
		}
	}
	if run == "" {
		return nil, ""
	}
	// Its last words may be further back than the current run's many.
	key, own := "_SYSTEMD_UNIT=", []string{"-n", itoa(outputRead)}
	if manager >= 0 {
		key, own = "_SYSTEMD_USER_UNIT=", append(own, "_UID="+itoa(manager))
	}
	wrote := journal(append(own, key+name, "_SYSTEMD_INVOCATION_ID="+run)...)
	u.entries = slices.DeleteFunc(u.entries, func(e entry) bool { return !u.fromManager(e) || e.invocation() != run })
	u.entries = append(u.entries, wrote...)
	slices.SortStableFunc(u.entries, func(a, b entry) int { return a.at.Compare(b.at) })
	since := res.Process.StartedAt.Add(-24 * time.Hour)
	u.oom = memoryKills(since)
	u.faults = mergeFaults(apportFaults(since), parseCoredumps(journal("MESSAGE_ID="+msgCoredump, coredumpSlice, "--since", at(since), "-n", "200")))
	e := u.runEnding()
	return &e, ""
}

// owned adds whose unit it is, when it isn't the system's.
func (u unit) owned(e model.Ending) model.Ending {
	if u.manager >= 0 {
		e.User = userName(itoa(u.manager))
	}
	return e
}
