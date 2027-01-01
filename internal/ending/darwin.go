//go:build darwin

package ending

import (
	"cmp"
	"errors"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"time"

	"github.com/pranshuparmar/witr/internal/launchd"
	procpkg "github.com/pranshuparmar/witr/internal/proc"
	"github.com/pranshuparmar/witr/internal/safefile"
	"github.com/pranshuparmar/witr/pkg/model"
	"golang.org/x/sys/unix"
)

// idleServices are the launchd jobs that aren't running, loaded or only
// installed, apps' aside: a lookup goes by the app's name.
func idleServices(string) []idleService {
	up, loaded := map[string]bool{}, map[string]bool{}
	var idle []launchd.LoadedJob
	for _, d := range launchd.UserDomains() {
		for _, j := range loadedJobs(d) {
			loaded[launchd.CleanLabel(j.Label)] = true
			switch {
			case j.PID > 0:
				up[launchd.CleanLabel(j.Label)] = true
			case !launchd.IsApp(j.Label):
				idle = append(idle, j)
			}
		}
	}
	var out []idleService
	for _, j := range idle {
		if label := launchd.CleanLabel(j.Label); !up[label] { // one of its processes may run
			s := idleJob(label)
			s.failed = j.Status != 0
			out = append(out, s)
		}
	}
	return append(out, installedServices(loaded)...)
}

func idleJob(label string) idleService {
	last := lastPart(label)
	s := idleService{name: label, also: append(launchd.Labels(label)[1:], last)}
	if !strings.HasPrefix(label, "com.apple.") {
		s.short = []string{last} // Homebrew's sh.brew.nginx is nginx to people
	}
	return s
}

// installedServices are the jobs that launchd hasn't loaded, by their plists:
// those in its folders, macOS's own aside, and those of Homebrew's formulae. They
// go by the file's name, which is the label by custom; one that is alike gets its
// plist read, as its job may be loaded under the label in there.
func installedServices(loaded map[string]bool) []idleService {
	if len(loaded) == 0 {
		return nil // launchd didn't answer: any of them may run
	}
	var out []idleService
	seen := maps.Clone(loaded)
	add := func(label string, own func() string) {
		if slices.ContainsFunc(launchd.Labels(label), func(l string) bool { return seen[l] }) {
			return
		}
		seen[label] = true
		s := idleJob(label)
		s.idle = func() bool { return !loaded[launchd.CleanLabel(own())] }
		out = append(out, s)
	}
	for _, p := range jobPlists() {
		if !strings.HasPrefix(p.Path, "/System/") {
			add(p.Label, p.OwnLabel)
		}
	}
	for _, p := range brewServices(brewFolders...) {
		label := strings.TrimSuffix(filepath.Base(p), ".plist")
		add(label, func() string { return label })
	}
	return out
}

// loadedJobs is launchd.LoadedJobs, jobPlists launchd.JobPlists, and brewFolders
// are where Homebrew is; variables for tests.
var (
	loadedJobs  = launchd.LoadedJobs
	jobPlists   = launchd.JobPlists
	brewFolders = []string{"/opt/homebrew", "/usr/local"}
)

// stateOf is launchd.StateOf. A variable for tests.
var stateOf = launchd.StateOf

// systemEndings searches launchd's jobs, its log, and macOS's crash and
// memory reports.
func systemEndings(s search) results {
	booted := procpkg.BootTime()
	entries := launchd.ReadLog(s.since)
	jobs := launchd.Histories(entries)
	crashes, kills, notes := readReports(s)
	r := results{notes: notes}
	if s.pid > 0 {
		// The same PID before the system started was another process.
		crashes = slices.DeleteFunc(crashes, func(c crash) bool { return c.at.Before(booted) })
		kills = slices.DeleteFunc(kills, func(k memoryKill) bool { return k.at.Before(booted) })
	}
	seen := map[string]bool{} // domain/label of the jobs looked at
	told := map[int]bool{}    // PIDs whose end a job's finding explains

	add := func(domain, label, plist string, h *launchd.JobHistory, loaded, brew bool, match int) {
		key := domain + "/" + launchd.CleanLabel(label)
		if seen[key] {
			return
		}
		seen[key] = true
		j := job{domain: domain, label: label, history: h, booted: booted}
		if s.everything() && j.macOSOwn() && !reported(h, crashes, kills) {
			return // worthListing leaves it out, and there are a hundred of them to ask launchd about
		}
		var info *launchd.LaunchdInfo
		if loaded {
			j.state, info = stateOf(domain, label)
		}
		if j.disabled = launchd.IsDisabled(domain, label); j.disabled {
			j.disable = launchd.LastDisable(jobs, domain, label)
		}
		if h != nil {
			if run := h.Last(booted); run != nil {
				j.crash, j.killed = reportOf(run.PID, run.EndedAt(), crashes, kills)
			}
		}
		run, other := j.last()
		if run != nil && j.crash == nil && j.killed == nil {
			j.crash, j.killed = reportOf(run.PID, run.EndedAt(), crashes, kills)
		}
		e, ok := j.ending()
		if s.pid > 0 && (run == nil || e.PID > 0 && e.PID != s.pid) {
			return // that process wasn't the job's last, as launchd has it
		}
		if ok && e.PID > 0 {
			told[e.PID] = true
		}
		if !ok || (s.everything() || s.called) && !worthListing(e, j) {
			if ok && s.everything() {
				if d := j.doubt(e, s.since, func() *launchd.JobHistory { return launchd.AllHistories()[key] }); d != "" {
					r.unlisted = append(r.unlisted, d)
				}
			}
			return
		}
		if plist == "" && info != nil {
			plist = info.PlistPath
		}
		e.File = plist
		if brew {
			e.Chain = []model.EndStep{happened("Homebrew has it as a service that isn't loaded")}
		}
		r.found = append(r.found, found{Ending: e, match: match, loaded: j.state.Loaded && !j.disabled, other: other, domain: domain, more: func(e *model.Ending) { jobDetails(e, info, plist, brew) }})
	}

	wanted := func(label, program string, pid int, ended time.Time) int {
		if s.pid > 0 {
			if pid == s.pid && !ended.IsZero() && !ended.Before(booted) {
				return matchExact
			}
			return matchNone
		}
		if s.only != nil && !slices.Contains(s.only, launchd.CleanLabel(label)) {
			return matchNone // launchd takes some milliseconds to tell of each
		}
		return s.matches(s.jobNames(label, program)...)
	}

	loaded := map[string]launchd.LoadedJob{}
	for _, d := range launchd.UserDomains() {
		for _, l := range launchd.LoadedJobs(d) {
			loaded[d+"/"+l.Label] = l
		}
	}
	if len(loaded) == 0 {
		r.notes = append(r.notes, "launchd didn't answer, so some of its jobs may be missing")
	}
	// asked are the jobs of which the log has no run, only a request, which may
	// have named the user's other domain than the one that the job is in.
	var asked []func()
	for _, key := range slices.Sorted(maps.Keys(jobs)) {
		h := jobs[key]
		label := h.Label
		_, isLoaded := loaded[h.Domain+"/"+label]
		if job := launchd.CleanLabel(label); !launchd.IsApp(label) {
			// One of the job's processes, which had a label of its own, may
			// have been the last to log something.
			if _, ok := loaded[h.Domain+"/"+job]; ok {
				label, isLoaded = job, true
			}
		}
		run := h.Last(booted)
		match := matchNone
		if run != nil {
			match = wanted(h.Label, run.Program, run.PID, run.EndedAt())
			if s.pid > 0 && match == matchNone && isLoaded && slices.ContainsFunc(h.Runs, func(r launchd.JobRun) bool { return r.PID == s.pid && !r.Instance }) {
				// The log's last end may not be the one launchd remembers.
				if st, _ := launchd.StateOf(h.Domain, label); st.Exited {
					if as := h.LastAs(st, booted); as != nil && as.PID == s.pid {
						match = matchExact
					}
				}
			}
		} else if s.pid == 0 {
			match = wanted(h.Label, "", 0, time.Time{})
		}
		switch {
		case run == nil && !isLoaded && match > matchNone:
			asked = append(asked, func() {
				if !elsewhere(h, loaded, seen) {
					add(h.Domain, label, "", h, false, false, match)
				}
			})
		case match > matchNone || s.everything() && run != nil && h.Running(booted) == 0 && !run.EndedAt().Before(s.since):
			add(h.Domain, label, "", h, isLoaded, false, match)
		}
	}
	// A job's own label comes before those of its processes, which have an ID
	// after it.
	for _, key := range slices.Sorted(maps.Keys(loaded)) {
		l := loaded[key]
		domain := strings.TrimSuffix(key, "/"+l.Label)
		h := jobs[domain+"/"+launchd.CleanLabel(l.Label)]
		if match := wanted(l.Label, "", 0, time.Time{}); l.PID == 0 && (match > matchNone || s.everything() && l.Status != 0) {
			add(domain, l.Label, "", h, true, false, match)
		}
	}
	if s.name != "" {
		// Jobs that launchd has no trace of: never loaded, or disabled.
		for _, p := range launchd.JobPlists() {
			match := wanted(p.Label, "", 0, time.Time{})
			if match == matchNone || anyLoaded(loaded, p) {
				continue
			}
			p.Label = p.OwnLabel()
			domain, isLoaded := p.Domains[0], false
			for _, d := range p.Domains {
				if _, ok := loaded[d+"/"+p.Label]; ok {
					domain, isLoaded = d, true
					break
				}
			}
			add(domain, p.Label, p.Path, jobs[domain+"/"+launchd.CleanLabel(p.Label)], isLoaded, false, match)
		}
		for _, f := range asked {
			f()
		}
		domains := launchd.UserDomains()
		known := func(label string) bool { // loaded, or a finding already
			return slices.ContainsFunc(domains, func(d string) bool {
				_, isLoaded := loaded[d+"/"+label]
				return isLoaded || seen[d+"/"+label]
			})
		}
		for _, p := range brewServices(brewFolders...) {
			label := strings.TrimSuffix(filepath.Base(p), ".plist")
			if match := wanted(label, "", 0, time.Time{}); match > matchNone && !slices.ContainsFunc(launchd.Labels(label), known) {
				add(domains[0], label, p, nil, false, true, match)
			}
		}
		r.found = ownLabelFirst(r.found, s.name)
	}
	sayWhose(r.found, launchd.UserDomains(), procpkg.UserName)

	var now running
	since := func(crash) bool { return false }
	if (s.everything() || s.beside) && len(crashes)+len(kills) > 0 {
		list, _ := procpkg.ListProcesses()
		now = runningNow(list)
		since = newJobsSince(loaded, jobs, entries).over
	}
	for _, c := range crashes {
		match := s.matches(c.name, baseName(c.path))
		again, unsure := now.again(c.name, "", c.at)
		if since(c) || told[c.pid] || s.pid > 0 && c.pid != s.pid || s.name != "" && match == matchNone || again {
			continue
		}
		told[c.pid] = true // its newest report is the one that counts
		e := model.Ending{Type: model.SourceUnknown, Name: c.name, Under: c.under()}
		crashed(&e, &c)
		if unsure {
			e.Notes = append(e.Notes, mayRunAgain(c.name))
		}
		r.found = append(r.found, found{Ending: e, match: match, more: func(e *model.Ending) { e.Logs = logWindow(e) }})
	}
	for _, k := range kills {
		match := s.matches(k.name)
		again, unsure := now.again(k.name, "", k.at)
		if since(crash{pid: k.pid, name: k.name, signal: "SIGKILL", at: k.at}) || told[k.pid] || s.pid > 0 && k.pid != s.pid || s.name != "" && match == matchNone || again {
			continue
		}
		told[k.pid] = true
		e := model.Ending{Type: model.SourceUnknown, Name: k.name, State: model.EndKilled, PID: k.pid, Command: k.name,
			OutOfMemory: true, EndedAt: k.at, Report: k.file,
			Chain: []model.EndStep{happened(k.why), step("macOS", 0, "killed "+withPID(k.name, k.pid))}}
		if unsure {
			e.Notes = append(e.Notes, mayRunAgain(k.name))
		}
		r.found = append(r.found, found{Ending: e, match: match})
	}
	slices.Sort(r.unlisted)
	r.unlisted = slices.Compact(r.unlisted)
	return r
}

// elsewhere reports whether the job of h, of which the log has only a request,
// is loaded in the user's other domain, or looked at there already.
func elsewhere(h *launchd.JobHistory, loaded map[string]launchd.LoadedJob, seen map[string]bool) bool {
	key := launchd.OtherDomain(h.Domain) + "/" + launchd.CleanLabel(h.Label)
	_, isLoaded := loaded[key]
	return isLoaded || seen[key]
}

// worthListing reports whether `witr down` should mention a job. macOS's own
// jobs exit with errors, and end one another, as a matter of course: only
// their crashes say something. A job that runs again now isn't down.
func worthListing(e model.Ending, j job) bool {
	return e.State.Bad() && (!j.macOSOwn() || e.State == model.EndCrashed && e.Report != "" || e.OutOfMemory)
}

// jobsSince tells which crashes are history: those of the process of a launchd
// job that has run again, or ended in another way, since.
type jobsSince struct {
	loaded map[string]launchd.LoadedJob // by domain/label
	jobs   map[string]*launchd.JobHistory
	exits  map[int][]launchd.LogEntry // the ends in launchd's log, by PID
	state  func(domain, label string) launchd.JobState
	// newer are the ends asked about, by the job's label and the signal.
	newer map[string]bool
}

func newJobsSince(loaded map[string]launchd.LoadedJob, jobs map[string]*launchd.JobHistory, entries []launchd.LogEntry) *jobsSince {
	exits := map[int][]launchd.LogEntry{}
	for _, e := range entries {
		if e.Kind == launchd.LogExited || e.Kind == launchd.LogReason {
			exits[e.PID] = append(exits[e.PID], e)
		}
	}
	state := func(domain, label string) launchd.JobState { st, _ := launchd.StateOf(domain, label); return st }
	return &jobsSince{loaded, jobs, exits, state, map[string]bool{}}
}

// over reports whether c, a crash or a kill for memory, which has no job's
// label, is history. To be asked about the newest of them first. Any user can
// add lines to launchd's log, so what it says only counts where launchd itself
// has nothing: which process was the job's own, and what became of a job that
// isn't loaded any more.
func (o *jobsSince) over(c crash) bool {
	label := c.job
	var logged *launchd.LogEntry
	for i, x := range o.exits[c.pid] {
		if d := x.At.Sub(c.at); (label == "" || x.Label == label) && -time.Minute < d && d < time.Minute {
			logged = &o.exits[c.pid][i]
		}
	}
	killed := label == ""
	if killed && logged != nil {
		label = logged.Label
	}
	// One of several processes of a job says nothing of the others, and an
	// app's goes by the app's name.
	if label == "" || launchd.CleanLabel(label) != label || !killed && c.parentPID != 1 {
		return false
	}
	isLoaded, over, own := false, true, logged != nil && !killed
	for _, domain := range launchd.UserDomains() {
		l, ok := o.loaded[domain+"/"+label]
		if !ok {
			continue
		}
		isLoaded = true
		if !own { // a child of the job's counts as the job's too
			if baseName(o.state(domain, label).Program) != c.name {
				return false
			}
		}
		switch {
		case l.PID > 0:
		case l.Status == 0: // or it never ran since it was loaded
			over = over && o.state(domain, label).Exited
		case l.Signal() == c.signal:
			over = over && o.newer[label+" "+c.signal]
		}
	}
	if isLoaded {
		o.newer[label+" "+c.signal] = true
		return over
	}
	if killed || !own || strings.Contains(c.path, ".app/") {
		return false // an app isn't loaded any more once it has ended
	}
	h := o.jobs[logged.Domain+"/"+label]
	return h != nil && slices.Contains(launchd.UserDomains(), logged.Domain) && slices.ContainsFunc(h.Runs, func(r launchd.JobRun) bool {
		return !r.Instance && r.PID != c.pid && r.StartedAt().After(c.at.Add(-clockSteps))
	})
}

func anyLoaded(loaded map[string]launchd.LoadedJob, p launchd.JobPlist) bool {
	return slices.ContainsFunc(p.Domains, func(d string) bool { _, ok := loaded[d+"/"+p.Label]; return ok })
}

// reportOf finds the crash report, or the memory report's entry, of the
// process pid that ended at a time. PIDs are used again, so the two times
// have to be close; a report is written within moments of the crash.
func reportOf(pid int, ended time.Time, crashes []crash, kills []memoryKill) (*crash, *memoryKill) {
	near := func(t time.Time) bool { d := t.Sub(ended); return -time.Minute < d && d < time.Minute }
	for i := range crashes {
		if c := &crashes[i]; c.pid == pid && near(c.at) {
			return c, nil
		}
	}
	for i := range kills {
		if k := &kills[i]; k.pid == pid && near(k.at) {
			return nil, k
		}
	}
	return nil, nil
}

// reported reports whether one of the runs in h, which may be nil, has a crash
// report, or an entry in a memory report.
func reported(h *launchd.JobHistory, crashes []crash, kills []memoryKill) bool {
	return h != nil && slices.ContainsFunc(h.Runs, func(r launchd.JobRun) bool {
		c, k := reportOf(r.PID, r.EndedAt(), crashes, kills)
		return c != nil || k != nil
	})
}

// under is what the crashed process ran under, as its report says.
func (c crash) under() string {
	s := ""
	if c.parent != "" && c.parentPID > 1 {
		s = withPID(c.parent, c.parentPID)
	}
	if c.job != "" {
		if s != "" {
			s += ", "
		}
		s += "launchd job " + launchd.CleanLabel(c.job)
	}
	return s
}

// jobDetails reads what is shown of a job beside why it isn't running.
func jobDetails(e *model.Ending, info *launchd.LaunchdInfo, plist string, brew bool) {
	loaded := info != nil
	if !loaded && plist != "" {
		info, _ = launchd.ParsePlist(plist)
	}
	if info == nil {
		e.Logs = logWindow(e)
		return
	}
	if e.Command == "" {
		e.Command = baseName(jobProgram(info))
	}
	if p := jobProgram(info); filepath.IsAbs(p) && (e.State.Bad() || e.State == model.EndNotStarted) {
		if _, err := os.Stat(p); os.IsNotExist(err) {
			e.Chain = append([]model.EndStep{happened(p + " doesn't exist")}, e.Chain...)
		}
	}
	if e.Description = info.Comment; loaded {
		e.Description = cmp.Or(info.Comment, info.DomainDescription())
	}
	e.Starts = jobStarts(info, loaded, brew, e.Name)
	if info.KeepAlive != "" {
		e.RestartPolicy = "KeepAlive: " + info.KeepAlive
	}
	stdout, stderr := info.StandardOutPath, info.StandardErrorPath
	for _, p := range slices.Compact([]string{stderr, stdout}) {
		if errors.Is(unix.Access(p, unix.R_OK), fs.ErrPermission) {
			e.Notes = append(e.Notes, p+" wasn't read (try sudo)")
			continue
		}
		if lines, mixed := writtenBy(p, e.StartedAt, e.EndedAt); len(lines) > 0 {
			e.LastOutput, e.OutputMixed = append(e.LastOutput, lines...), mixed
			break
		}
	}
	if e.Logs = outputFiles(stdout, stderr); e.Logs == "" {
		e.Logs = logWindow(e)
	}
}

func jobProgram(info *launchd.LaunchdInfo) string {
	if info.Program == "" && len(info.ProgramArguments) > 0 {
		return info.ProgramArguments[0]
	}
	return info.Program
}

// jobStarts says what starts a job: loading it, which happens at login for an
// agent and at boot for a daemon, unless its plist is elsewhere; its schedule;
// or files that change.
func jobStarts(info *launchd.LaunchdInfo, loaded, brew bool, label string) []string {
	var out []string
	if brew {
		return []string{"by hand: brew services start " + lastPart(label)}
	}
	if info.RunAtLoad {
		switch folder := filepath.Base(filepath.Dir(info.PlistPath)); {
		case info.PlistPath != "" && !slices.Contains([]string{"LaunchAgents", "LaunchDaemons", "LaunchAngels"}, folder):
			// launchd loads none from there by itself: somebody did.
			out = append(out, "when it's loaded")
		case folder == "LaunchDaemons" || info.Domain == "system":
			out = append(out, "at boot")
		default:
			out = append(out, "at login")
		}
	}
	info.RunAtLoad = false
	out = append(out, info.FormatTriggers()...)
	if len(out) == 0 && loaded && info.KeepAlive == "" {
		out = []string{"on demand"}
	}
	return out
}

// writtenBy is the end of a job's output file, when the run between two times
// was the last to write to it. The file outlives the runs: mixed says that
// it's older than this one, so that only its last line is this run's for sure.
func writtenBy(path string, started, ended time.Time) (lines []string, mixed bool) {
	if path == "" || strings.HasPrefix(path, "/dev/") {
		return nil, false
	}
	fi, err := os.Stat(path)
	if err != nil || fi.ModTime().Before(started) || !ended.IsZero() && fi.ModTime().After(ended.Add(2*time.Second)) {
		return nil, false
	}
	data, err := safefile.Tail(path, 64<<10)
	if err != nil {
		return nil, false
	}
	text := strings.TrimRight(string(data), "\n")
	if text == "" {
		return nil, false // the job's other file may have more
	}
	lines = strings.Split(text, "\n")
	born := time.Time{}
	if st, ok := fi.Sys().(*syscall.Stat_t); ok {
		born = time.Unix(st.Birthtimespec.Unix())
	}
	return lines, len(lines) > 1 && (started.IsZero() || born.Before(started.Add(-100*time.Millisecond)))
}

// outputFiles is the Logs line for a job with output files.
func outputFiles(stdout, stderr string) string {
	drop := func(p string) string {
		if strings.HasPrefix(p, "/dev/") {
			return ""
		}
		return p
	}
	stdout, stderr = drop(stdout), drop(stderr)
	switch {
	case stdout != "" && stdout == stderr:
		return stdout + " (stdout, stderr)"
	case stdout != "" && stderr != "":
		return stdout + " (stdout), " + stderr + " (stderr)"
	case stdout != "":
		return stdout + " (stdout)"
	case stderr != "":
		return stderr + " (stderr)"
	}
	return ""
}

// logWindow is the command for what the unified log has of the ended process.
func logWindow(e *model.Ending) string {
	if e.PID == 0 || e.EndedAt.IsZero() {
		return ""
	}
	const layout = "2006-01-02 15:04:05"
	from := e.EndedAt.Add(-time.Minute)
	if e.StartedAt.After(from) {
		from = e.StartedAt
	}
	return "/usr/bin/log show --start '" + from.Local().Format(layout) + "' --end '" +
		e.EndedAt.Local().Add(2*time.Second).Format(layout) + "' --predicate 'processIdentifier == " + itoa(e.PID) + "'"
}

// maxReports is how many reports are read at most, the newest first.
const maxReports = 60

// maxReport bounds the size of one: a crash of a process with hundreds of
// threads takes a few megabytes.
const maxReport = 16 << 20

// readReports reads the crash and memory reports a search may need, newest
// first: those of the user whose jobs count, and the system's.
func readReports(s search) (crashes []crash, kills []memoryKill, notes []string) {
	type file struct {
		path string
		at   time.Time
	}
	var files []file
	dirs := []string{"/Library/Logs/DiagnosticReports"}
	if home := launchd.UserHome(); home != "" {
		dirs = append(dirs, filepath.Join(home, "Library", "Logs", "DiagnosticReports"))
	}
	for _, dir := range dirs {
		for _, d := range []string{dir, filepath.Join(dir, "Retired")} {
			entries, err := os.ReadDir(d)
			if errors.Is(err, fs.ErrPermission) {
				notes = append(notes, d+" wasn't read: it has crash reports, which only administrators may see (try sudo)")
			}
			for _, e := range entries {
				name := e.Name()
				if !strings.HasSuffix(name, ".ips") || strings.HasPrefix(name, "ExcUserFault_") {
					continue
				}
				if fi, err := e.Info(); err == nil && !fi.ModTime().Before(s.since) {
					files = append(files, file{filepath.Join(d, name), fi.ModTime()})
				}
			}
		}
	}
	slices.SortFunc(files, func(a, b file) int { return b.at.Compare(a.at) })
	if len(files) > maxReports && s.everything() {
		notes = append(notes, "Only the newest "+itoa(maxReports)+" of "+itoa(len(files))+" crash and memory reports were read")
	}
	for _, f := range files[:min(len(files), maxReports)] {
		data, err := safefile.Read(f.path, maxReport)
		if err != nil {
			continue
		}
		if c, ok := parseCrash(data); ok {
			c.file = f.path
			crashes = append(crashes, c)
			continue
		}
		for _, k := range parseMemoryKills(data) {
			k.file = f.path
			kills = append(kills, k)
		}
	}
	return crashes, kills, notes
}

// portEndings: launchd holds the sockets of loaded jobs itself, so a port
// nothing listens on is no job's.
func portEndings(port int) results { return containerPorts(port) }

// previousRun explains the run of a job before the one it's on, for a job
// that launchd keeps running (KeepAlive).
func previousRun(res model.Result) (*model.Ending, string) {
	booted := procpkg.BootTime()
	if res.Source.Type != model.SourceLaunchd || res.Source.Details["keepalive"] == "" || res.Process.StartedAt.Sub(booted) < 2*time.Minute {
		return nil, ""
	}
	for _, h := range launchd.HistoriesOf(res.Source.Name) {
		prev, now := runBefore(h, res.Process.PID, res.Process.StartedAt, booted)
		if prev == nil {
			continue
		}
		crashes, kills, _ := readReports(search{since: prev.EndedAt().Add(-time.Minute)})
		j := job{domain: h.Domain, label: h.Label, booted: booted}
		j.crash, j.killed = reportOf(prev.PID, prev.EndedAt(), crashes, kills)
		e := model.Ending{Type: model.SourceLaunchd, Name: launchd.CleanLabel(h.Label), State: model.EndNotStarted}
		j.lastRun(&e, prev)
		st, info := stateOf(h.Domain, h.Label)
		if j.crash == nil && j.killed == nil && onlyLog(prev, st) {
			e.Notes = append(e.Notes, onlyLogged)
		}
		// Its last words are in its output file, unless this run has
		// written there since.
		if info != nil && len(e.LastOutput) == 0 {
			e.LastOutput, e.OutputMixed = lastWords([]string{info.StandardErrorPath, info.StandardOutPath}, e, startOf(*now))
		}
		return &e, ""
	}
	return nil, ""
}

// runBefore is the job's run before now, the one that is the process pid since
// started. nil when that isn't on record, when somebody asked for its end, and
// for one from before the system started: the shutdown ended that.
func runBefore(h *launchd.JobHistory, pid int, started, booted time.Time) (prev, now *launchd.JobRun) {
	for i := 1; i < len(h.Runs); i++ {
		if now = &h.Runs[i]; now.PID != pid || now.Start.Sub(started).Abs() > 10*time.Second {
			continue
		}
		if prev = &h.Runs[i-1]; prev.Exit == nil || prev.Stop != nil || prev.EndedAt().Before(booted) {
			break
		}
		return prev, now
	}
	return nil, nil
}

// onlyLog reports whether launchd's log alone tells who or what ended run, or
// that it ended so: launchd, which is in state st, remembers it otherwise.
func onlyLog(run *launchd.JobRun, st launchd.JobState) bool {
	by := sender(run.Exit)
	return !st.EndedAs(run.Exit) || by.PID > 0 && by.PID != run.PID
}

// lastWords is the end of the first of paths, a job's output files, that e's
// run was the last to write to: the next one began at a time.
func lastWords(paths []string, e model.Ending, next time.Time) (lines []string, mixed bool) {
	for _, p := range paths {
		if fi, err := os.Stat(p); err == nil && fi.ModTime().Before(next) {
			if lines, mixed = writtenBy(p, e.StartedAt, e.EndedAt); len(lines) > 0 {
				return lines, mixed
			}
		}
	}
	return nil, false
}

// startOf is when the process of a run started, to the microsecond: launchd
// often starts a job again within the second in which it ended.
func startOf(r launchd.JobRun) time.Time {
	if kp, err := unix.SysctlKinfoProc("kern.proc.pid", r.PID); err == nil && int(kp.Proc.P_pid) == r.PID {
		return time.Unix(kp.Proc.P_starttime.Unix())
	}
	return r.Start
}
