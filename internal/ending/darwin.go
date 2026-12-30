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

// idleServices are the loaded launchd jobs that aren't running, apps' aside: a
// lookup goes by the app's name.
func idleServices(string) []idleService {
	up := map[string]bool{}
	var idle []launchd.LoadedJob
	for _, d := range launchd.UserDomains() {
		for _, j := range launchd.LoadedJobs(d) {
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
			s := idleService{name: label, also: []string{lastPart(label)}, failed: j.Status != 0}
			if !strings.HasPrefix(label, "com.apple.") {
				s.short = s.also // Homebrew's sh.brew.nginx is nginx to people
			}
			out = append(out, s)
		}
	}
	return out
}

// lastPart is what a job's label ends with: db of com.example.db.
func lastPart(label string) string { return label[strings.LastIndexByte(label, '.')+1:] }

// systemEndings searches launchd's jobs, its log, and macOS's crash and
// memory reports.
func systemEndings(s search) results {
	booted := procpkg.BootTime()
	jobs := launchd.Histories(launchd.ReadLog(s.since))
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
		var info *launchd.LaunchdInfo
		if loaded {
			j.state, info = launchd.StateOf(domain, label)
		}
		j.disabled = launchd.IsDisabled(domain, label)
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
		r.found = append(r.found, found{Ending: e, match: match, loaded: j.state.Loaded && !j.disabled, other: other, more: func(e *model.Ending) { jobDetails(e, info, plist, brew) }})
	}

	names := func(label, program string) []string {
		clean := launchd.CleanLabel(label)
		return []string{clean, lastPart(clean), program}
	}
	wanted := func(label, program string, pid int, ended time.Time) int {
		if s.pid > 0 {
			if pid == s.pid && !ended.IsZero() && !ended.Before(booted) {
				return matchExact
			}
			return matchNone
		}
		return s.matches(names(label, program)...)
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
		if match > matchNone || s.everything() && run != nil && h.Running(booted) == 0 && !run.EndedAt().Before(s.since) {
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
			if match := wanted(p.Label, "", 0, time.Time{}); match > matchNone && !anyLoaded(loaded, p) {
				add(p.Domains[0], p.Label, p.Path, jobs[p.Domains[0]+"/"+p.Label], false, false, match)
			}
		}
		for _, p := range brewServices() {
			label := strings.TrimSuffix(filepath.Base(p), ".plist")
			domain := launchd.UserDomains()[0]
			_, inSystem := loaded["system/"+label]
			if match := wanted(label, "", 0, time.Time{}); match > matchNone && !inSystem && !seen[domain+"/"+label] {
				add(domain, label, p, nil, false, true, match)
			}
		}
	}

	var now running
	if s.everything() && len(crashes)+len(kills) > 0 {
		list, _ := procpkg.ListProcesses()
		now = runningNow(list)
	}
	for _, c := range crashes {
		match := s.matches(c.name, baseName(c.path))
		again, unsure := now.again(c.name, "", c.at)
		if told[c.pid] || s.pid > 0 && c.pid != s.pid || s.name != "" && match == matchNone || again {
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
		if told[k.pid] || s.pid > 0 && k.pid != s.pid || s.name != "" && match == matchNone || again {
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

// worthListing reports whether `witr down` should mention a job. macOS's own
// jobs exit with errors, and end one another, as a matter of course: only
// their crashes say something. A job that runs again now isn't down.
func worthListing(e model.Ending, j job) bool {
	return e.State.Bad() && (!j.macOSOwn() || e.State == model.EndCrashed && e.Report != "" || e.OutOfMemory)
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
// agent and at boot for a daemon, its schedule, or files that change.
func jobStarts(info *launchd.LaunchdInfo, loaded, brew bool, label string) []string {
	var out []string
	if brew {
		return []string{"by hand: brew services start " + strings.TrimPrefix(label, "homebrew.mxcl.")}
	}
	if info.RunAtLoad {
		if strings.HasSuffix(filepath.Dir(info.PlistPath), "LaunchDaemons") || info.Domain == "system" {
			out = append(out, "at boot")
		} else {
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
	data, err := safefile.Tail(path, 16<<10)
	if err != nil {
		return nil, false
	}
	lines = strings.Split(strings.TrimRight(string(data), "\n"), "\n")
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

// brewServices lists the launchd plists of installed Homebrew formulae, which
// `brew services` loads from there.
func brewServices() []string {
	var out []string
	for _, prefix := range []string{"/opt/homebrew", "/usr/local"} {
		found, _ := filepath.Glob(prefix + "/opt/*/homebrew.mxcl.*.plist")
		for _, p := range found {
			base := filepath.Base(p) // an alias (redis@7 -> redis) links to the same formula
			if !slices.ContainsFunc(out, func(q string) bool { return filepath.Base(q) == base }) {
				out = append(out, p)
			}
		}
	}
	return out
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
func previousRun(res model.Result) *model.Ending {
	booted := procpkg.BootTime()
	if res.Source.Type != model.SourceLaunchd || res.Source.Details["keepalive"] == "" || res.Process.StartedAt.Sub(booted) < 2*time.Minute {
		return nil
	}
	for _, h := range launchd.AllHistories() {
		for i, r := range h.Runs {
			if i == 0 || r.PID != res.Process.PID || r.Start.Sub(res.Process.StartedAt).Abs() > 10*time.Second {
				continue
			}
			prev := h.Runs[i-1]
			if prev.Exit == nil || prev.Stop != nil {
				return nil
			}
			crashes, kills, _ := readReports(search{since: prev.EndedAt().Add(-time.Minute)})
			j := job{domain: h.Domain, label: h.Label, booted: booted}
			j.crash, j.killed = reportOf(prev.PID, prev.EndedAt(), crashes, kills)
			e := model.Ending{Type: model.SourceLaunchd, Name: launchd.CleanLabel(h.Label), State: model.EndNotStarted}
			j.lastRun(&e, &prev)
			// Its last words are in its output file, unless this run has
			// written there since.
			if _, info := launchd.StateOf(h.Domain, h.Label); info != nil && len(e.LastOutput) == 0 {
				for _, p := range []string{info.StandardErrorPath, info.StandardOutPath} {
					if fi, err := os.Stat(p); err == nil && fi.ModTime().Before(res.Process.StartedAt) {
						e.LastOutput, e.OutputMixed = writtenBy(p, e.StartedAt, e.EndedAt)
						break
					}
				}
			}
			return &e
		}
	}
	return nil
}
