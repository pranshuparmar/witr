package ending

import (
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/pranshuparmar/witr/internal/launchd"
	procpkg "github.com/pranshuparmar/witr/internal/proc"
	"github.com/pranshuparmar/witr/pkg/model"
)

// A crash of a job that has run again, or ended in another way, since isn't
// what's down now.
func TestCrashesSince(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root has no jobs of its own")
	}
	gui := "gui/" + strconv.Itoa(os.Geteuid())
	at := time.Date(2026, 12, 24, 10, 0, 1, 0, time.Local)
	exit := "2026-12-24 10:00:01.000000 (" + gui + "/com.example.web [107]) <Notice>: exited due to SIGSEGV | sent by exc handler[107], ran for 1000ms\n"
	later := "2026-12-24 10:05:00.000000 (" + gui + "/com.example.web [120]) <Notice>: Successfully spawned web[120] because speculative\n"
	web := crash{pid: 107, name: "Python", path: "/usr/bin/Python", parentPID: 1, job: "com.example.web", signal: "SIGSEGV", at: at}
	with := func(set func(*crash)) crash { c := web; set(&c); return c }
	exited := launchd.JobState{Loaded: true, Exited: true, Program: "/usr/bin/web"}
	for _, tt := range []struct {
		name, log string
		loaded    *launchd.LoadedJob
		state     launchd.JobState
		c         crash
		newer     bool // whether one of the same job and signal came before it
		want      bool
	}{
		{"running again", exit, &launchd.LoadedJob{PID: 120}, exited, web, false, true},
		{"finished since", exit, &launchd.LoadedJob{}, exited, web, false, true},
		{"failed since", exit, &launchd.LoadedJob{Status: 3}, exited, web, false, true},
		{"killed since", exit, &launchd.LoadedJob{Status: -9}, exited, web, false, true},
		{"the last to end", exit, &launchd.LoadedJob{Status: -11}, exited, web, false, false},
		{"crashed again since", exit, &launchd.LoadedJob{Status: -11}, exited, web, true, true},
		{"loaded again, and not run since", exit, &launchd.LoadedJob{}, launchd.JobState{Loaded: true}, web, false, false},
		{"the same, with a later run that only the log has", exit + later, &launchd.LoadedJob{}, launchd.JobState{Loaded: true}, web, false, false},
		{"unloaded", exit, nil, launchd.JobState{}, web, false, false},
		{"unloaded after another run", exit + later, nil, launchd.JobState{}, web, false, true},
		{"an app that was quit after another run", exit + later, nil, launchd.JobState{}, with(func(c *crash) { c.path = "/Applications/Web.app/Contents/MacOS/Web" }), false, false},
		{"not in the log, by another name", "", &launchd.LoadedJob{PID: 120}, exited, web, false, false},
		{"not in the log, by its program", "", &launchd.LoadedJob{PID: 120}, exited, with(func(c *crash) { c.name = "web" }), false, true},
		{"a child of the job's", exit, &launchd.LoadedJob{PID: 120}, exited, with(func(c *crash) { c.pid, c.parentPID = 108, 107 }), false, false},
		{"a child whose parent has gone", exit, &launchd.LoadedJob{PID: 120}, exited, with(func(c *crash) { c.pid = 108 }), false, false},
		{"one of a job's many", exit, &launchd.LoadedJob{PID: 120}, exited, with(func(c *crash) { c.job += ".E85B4AA5-57B6-4F6E-9D0A-3C1B2A4D5E6F" }), false, false},
		{"no job's", exit, &launchd.LoadedJob{PID: 120}, exited, with(func(c *crash) { c.job = "com.example.other" }), false, false},
		// The entry of a memory report has no label: launchd's log has it, and
		// the program has to be that job's.
		{"killed for memory, and running again", exit, &launchd.LoadedJob{PID: 120}, exited, crash{pid: 107, name: "web", signal: "SIGKILL", at: at}, false, true},
		{"killed for memory, the last to end", exit, &launchd.LoadedJob{Status: -9}, exited, crash{pid: 107, name: "web", signal: "SIGKILL", at: at}, false, false},
		{"another program killed for memory", exit, &launchd.LoadedJob{PID: 120}, exited, crash{pid: 107, name: "db", signal: "SIGKILL", at: at}, false, false},
		{"killed for memory at another time", exit, &launchd.LoadedJob{PID: 120}, exited, crash{pid: 107, name: "web", signal: "SIGKILL", at: at.Add(-time.Hour)}, false, false},
	} {
		entries := launchd.ParseLog([]byte(tt.log))
		loaded := map[string]launchd.LoadedJob{}
		if tt.loaded != nil {
			loaded[gui+"/com.example.web"] = *tt.loaded
		}
		o := newJobsSince(loaded, launchd.Histories(entries), entries)
		o.state = func(string, string) launchd.JobState { return tt.state }
		if tt.newer {
			o.over(with(func(c *crash) { c.pid, c.name = 119, "web" }))
		}
		if got := o.over(tt.c); got != tt.want {
			t.Errorf("%s: %v", tt.name, got)
		}
	}
}

// The next run may start in the second in which the last one wrote its last
// words, and one of its two output files may have none.
func TestLastWords(t *testing.T) {
	dir := t.TempDir()
	at := time.Now().Add(-time.Minute).Truncate(time.Second)
	write := func(name, text string, after time.Duration) string {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(path, at.Add(after), at.Add(after)); err != nil {
			t.Fatal(err)
		}
		return path
	}
	errs, out := write("err", "no such table\n", 400*time.Millisecond), write("out", "serving\n", 300*time.Millisecond)
	old, newer := write("old", "earlier\n", -time.Hour), write("newer", "started\n", 700*time.Millisecond)
	empty := write("empty", "\n", 400*time.Millisecond)
	e := model.Ending{StartedAt: at.Add(-12 * time.Second), EndedAt: at.Add(500 * time.Millisecond)}
	next := at.Add(600 * time.Millisecond)
	for _, tt := range []struct {
		name  string
		paths []string
		want  string
	}{
		{"in the same second", []string{errs, out}, "no such table"},
		{"nothing of this run in the first", []string{old, out}, "serving"},
		{"written by the next run too", []string{newer, out}, "serving"},
		{"only by the next run", []string{newer, newer}, ""},
		{"no files", []string{"", ""}, ""},
		{"nothing written to the first", []string{empty, out}, "serving"},
	} {
		if lines, _ := lastWords(tt.paths, e, next); strings.Join(lines, "|") != tt.want {
			t.Errorf("%s: %q", tt.name, lines)
		}
	}
	self := startOf(launchd.JobRun{PID: os.Getpid(), Start: at.Add(-time.Hour)})
	if d := time.Since(self); d < 0 || d > 10*time.Minute || self.Equal(self.Truncate(time.Second)) {
		t.Errorf("this process started at %v", self)
	}
	if got := startOf(launchd.JobRun{PID: 1 << 30, Start: at}); !got.Equal(at) {
		t.Errorf("a process that has gone started at %v", got)
	}
}

// macOS's own jobs end all the time, and only their crashes are listed: launchd
// isn't asked about each of the others.
func TestOwnJobsNotAsked(t *testing.T) {
	s := search{since: procpkg.BootTime()}
	crashes, kills, _ := readReports(s)
	jobs := launchd.Histories(launchd.ReadLog(s.since))
	old := stateOf
	t.Cleanup(func() { stateOf = old })
	stateOf = func(domain, label string) (launchd.JobState, *launchd.LaunchdInfo) {
		if strings.HasPrefix(label, "com.apple.") && !reported(jobs[domain+"/"+launchd.CleanLabel(label)], crashes, kills) {
			t.Errorf("asked about %s/%s", domain, label)
		}
		return launchd.JobState{}, nil
	}
	systemEndings(s)
}

// Beside what runs, only the services that failed are explained: launchd isn't
// asked about the hundreds of others that have the word.
func TestOnlyTheFailedAsked(t *testing.T) {
	old := stateOf
	t.Cleanup(func() { stateOf = old })
	stateOf = func(domain, label string) (launchd.JobState, *launchd.LaunchdInfo) {
		t.Errorf("asked about %s/%s", domain, label)
		return launchd.JobState{}, nil
	}
	if r := systemEndings(search{name: "apple", soon: true, called: true, only: []string{"com.example.apple"}}); len(r.found) > 0 {
		t.Errorf("found %d", len(r.found))
	}
}

// The run before this one says why it was started again, unless the system went
// down in between, or somebody asked for it.
func TestRunBefore(t *testing.T) {
	const log = `2026-12-24 08:00:00.000000 (gui/501/com.example.web [10]) <Notice>: Successfully spawned web[10] because speculative
2026-12-24 08:50:00.000000 (gui/501/com.example.web [10]) <Notice>: exited due to SIGTERM | sent by launchd[1], ran for 3000000ms
2026-12-24 09:10:00.000000 (gui/501/com.example.web [20]) <Notice>: Successfully spawned web[20] because speculative
2026-12-24 09:20:00.000000 (gui/501/com.example.web [20]) <Notice>: exited due to SIGKILL | sent by zsh[90], ran for 600000ms
2026-12-24 09:20:01.000000 (gui/501/com.example.web [30]) <Notice>: Successfully spawned web[30] because keepalive
2026-12-24 09:30:00.000000 (gui/501/com.example.web [30]) <Notice>: legacy-stop service: caller = launchctl[91]<-zsh[90], value = 0x0
2026-12-24 09:30:01.000000 (gui/501/com.example.web [30]) <Notice>: exited due to SIGTERM | sent by launchd[1], ran for 600000ms
2026-12-24 09:30:02.000000 (gui/501/com.example.web [40]) <Notice>: Successfully spawned web[40] because keepalive
`
	h := launchd.Histories(launchd.ParseLog([]byte(log)))["gui/501/com.example.web"]
	at := func(h, m, s int) time.Time { return time.Date(2026, 12, 24, h, m, s, 0, time.Local) }
	for _, tt := range []struct {
		name          string
		pid           int
		start, booted time.Time
		want          int
	}{
		{"killed", 30, at(9, 20, 1), at(9, 0, 0), 20},
		{"ended by the shutdown", 20, at(9, 10, 0), at(9, 0, 0), 0},
		{"the same, without one", 20, at(9, 10, 0), at(7, 0, 0), 10},
		{"stopped", 40, at(9, 30, 2), at(9, 0, 0), 0},
		{"the first", 10, at(8, 0, 0), at(7, 0, 0), 0},
		{"another process of the PID", 30, at(9, 25, 0), at(9, 0, 0), 0},
	} {
		got := 0
		if prev, _ := runBefore(h, tt.pid, tt.start, tt.booted); prev != nil {
			got = prev.PID
		}
		if got != tt.want {
			t.Errorf("%s: %d, want %d", tt.name, got, tt.want)
		}
	}
	killed, asLogged := h.Runs[1], launchd.JobState{Loaded: true, Exited: true, Signal: "SIGKILL"}
	failed := launchd.JobRun{PID: 5, Exit: &launchd.LogEntry{Kind: launchd.LogExited, Code: 3}}
	for _, tt := range []struct {
		name string
		run  launchd.JobRun
		st   launchd.JobState
		want bool
	}{
		{"who sent the signal", killed, asLogged, true},
		{"failed, as launchd remembers", failed, launchd.JobState{Loaded: true, Exited: true, Code: 3}, false},
		{"failed, and launchd remembers a kill", failed, asLogged, true},
	} {
		if got := onlyLog(&tt.run, tt.st); got != tt.want {
			t.Errorf("%s: only the log tells: %v", tt.name, got)
		}
	}
}

// A job starts at login or at boot when launchd loads it by itself.
func TestJobStarts(t *testing.T) {
	for _, tt := range []struct{ plist, domain, want string }{
		{"/Users/x/Library/LaunchAgents/com.example.web.plist", "gui/501", "at login"},
		{"/Applications/Web.app/Contents/Library/LaunchAgents/com.example.web.plist", "gui/501", "at login"},
		{"/Library/LaunchDaemons/com.example.web.plist", "system", "at boot"},
		{"/opt/homebrew/opt/web/sh.brew.web.plist", "gui/501", "when it's loaded"},
		{"/Users/x/src/web.plist", "system", "when it's loaded"},
		{"", "gui/501", "at login"},
	} {
		if got := jobStarts(&launchd.LaunchdInfo{PlistPath: tt.plist, Domain: tt.domain, RunAtLoad: true}, true, false, "com.example.web"); strings.Join(got, "|") != tt.want {
			t.Errorf("%s in %s: %q, want %q", tt.plist, tt.domain, got, tt.want)
		}
	}
}

// Of a job disabled as user/501/com.example.web, the log has nothing else under
// that name when it's loaded in gui/501: that's one job, not two.
func TestElsewhere(t *testing.T) {
	loaded := map[string]launchd.LoadedJob{"gui/501/com.example.web": {PID: 7}, "system/com.example.db": {}}
	seen := map[string]bool{"gui/501/com.example.off": true}
	for _, tt := range []struct {
		domain, label string
		want          bool
	}{
		{"user/501", "com.example.web", true},
		{"user/501", "com.example.off", true},
		{"user/501", "com.example.db", false},
		{"user/502", "com.example.web", false},
		{"system", "com.example.db", false},
	} {
		if got := elsewhere(&launchd.JobHistory{Domain: tt.domain, Label: tt.label}, loaded, seen); got != tt.want {
			t.Errorf("%s/%s: %v", tt.domain, tt.label, got)
		}
	}
}

// A job whose plist is installed but not loaded is one that isn't running too,
// once for both of the labels that a Homebrew service can have; macOS's own
// aren't listed, nor one that runs under the label in its plist.
func TestInstalledServices(t *testing.T) {
	oldLoaded, oldPlists, oldBrew := loadedJobs, jobPlists, brewFolders
	t.Cleanup(func() { loadedJobs, jobPlists, brewFolders = oldLoaded, oldPlists, oldBrew })
	brew := t.TempDir()
	for _, f := range []string{"redis/sh.brew.redis.plist", "nginx/sh.brew.nginx.plist"} {
		path := filepath.Join(brew, "opt", f)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	brewFolders = []string{brew}
	agents := t.TempDir()
	plist := func(file, label string) launchd.JobPlist {
		path := filepath.Join(agents, file+".plist")
		if err := os.WriteFile(path, []byte("<plist><dict><key>Label</key><string>"+label+"</string></dict></plist>"), 0o644); err != nil {
			t.Fatal(err)
		}
		return launchd.JobPlist{Path: path, Label: file, Domains: []string{"gui/501"}}
	}
	plists := []launchd.JobPlist{
		plist("com.example.ledger", "com.example.ledger"),
		plist("com.example.web", "com.example.web"),
		plist("com.example.named", "com.example.otherwise"),
		plist("homebrew.mxcl.nginx", "homebrew.mxcl.nginx"),
		{Path: "/System/Library/LaunchDaemons/ssh.plist", Label: "ssh", Domains: []string{"system"}},
	}
	jobPlists = func() []launchd.JobPlist { return plists }
	jobs := []launchd.LoadedJob{{Label: "com.example.web"}, {Label: "com.example.otherwise", PID: 40}, {Label: "com.apple.other", PID: 41}}
	loadedJobs = func(domain string) []launchd.LoadedJob {
		if domain != "system" {
			return nil
		}
		return jobs
	}
	any := func(string) bool { return true }
	if got, want := IdleNames(any), []string{"com.example.web", "com.example.ledger", "homebrew.mxcl.nginx", "sh.brew.redis"}; !slices.Equal(got, want) {
		t.Errorf("idle: %q, want %q", got, want)
	}
	if got := IdleNames(func(n string) bool { return n == "redis" || n == "ledger" || n == "ssh" }); !slices.Equal(got, []string{"ledger", "redis"}) {
		t.Errorf("by the short names: %q", got)
	}
	jobs = nil // launchd didn't answer: they may all run
	if got := IdleNames(any); len(got) != 0 {
		t.Errorf("without launchd: %q", got)
	}
}
