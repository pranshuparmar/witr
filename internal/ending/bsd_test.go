package ending

import (
	"fmt"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/pranshuparmar/witr/pkg/model"
)

// Lines as FreeBSD 15's /var/log/messages and auth.log have them.
const bsdMessages = `Dec 24 17:40:46 freebsd kernel: pid 54848 (sh), jid 0, uid 0: exited on signal 11 (core dumped)
Dec 24 18:01:31 freebsd kernel: pid 56048 (webd), jid 0, uid 0: exited on signal 11 (no core dump - other error)
Dec 24 18:02:00 freebsd kernel: [4120] pid 56100 (postgres), jid 3, uid 770, was killed: failed to reclaim memory
Dec 24 18:02:01 freebsd kernel: pid 56101 (java), jid 0, uid 0, was killed: a thread waited too long to allocate a page
Dec 24 18:02:02 freebsd webd[56102]: pid 1 (init), jid 0, uid 0: exited on signal 9
<13>1 2026-12-24T18:02:03 not this format
Dec 26 09:00:00 freebsd kernel: pid 100 (old), jid 0, uid 0: exited on signal 10
`

const bsdAuth = `Dec 24 18:03:40 freebsd sudo[56490]: alice : PWD=/home/alice ; USER=root ; COMMAND=/usr/sbin/service webd status
Dec 24 18:03:47 freebsd sudo[56498]: alice : PWD=/home/alice ; USER=root ; COMMAND=/usr/sbin/service webd stop
Dec 24 18:03:50 freebsd doas[56500]: bob ran command service webd onestop as root from /home/bob
Dec 24 18:03:51 freebsd sshd[56501]: alice : COMMAND=/usr/sbin/service webd stop
`

func TestBSDKernelEnds(t *testing.T) {
	now := time.Date(2026, 12, 24, 19, 0, 0, 0, time.Local)
	ends := parseKernelEnds(parseSyslog([]byte(bsdMessages), now))
	var got []string
	for _, k := range ends {
		e := model.Ending{}
		k.put(&e)
		got = append(got, string(e.State)+": "+chainText(e.Chain))
	}
	want := []string{
		"crashed: sh (pid 54848) crashed with SIGSEGV, and left a core dump",
		"crashed: webd (pid 56048) crashed with SIGSEGV",
		"killed: the system ran out of memory → the kernel killed postgres (pid 56100) (failed to reclaim memory)",
		"killed: the system ran out of memory → the kernel killed java (pid 56101) (a thread waited too long to allocate a page)",
		"crashed: old (pid 100) crashed with SIGBUS",
	}
	if len(got) != len(want) {
		t.Fatalf("got %d ends, want %d: %q", len(got), len(want), got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("got  %s\nwant %s", got[i], want[i])
		}
	}
	if y := ends[4].at.Year(); y != 2025 {
		t.Errorf("a line from later in the year than now is of %d, want the year before", y)
	}
	if ends[2].jail != 3 {
		t.Errorf("jail %d, want 3", ends[2].jail)
	}
}

func TestRcServiceEnding(t *testing.T) {
	now := time.Date(2026, 12, 24, 19, 0, 0, 0, time.Local)
	ends := parseKernelEnds(parseSyslog([]byte(bsdMessages), now))[:4]
	at := func(h, m int) time.Time { return time.Date(2026, 12, 24, h, m, 0, 0, time.Local) }
	requests := parseRequests(parseSyslog([]byte(bsdAuth), now), subject{service: "webd"})
	if len(requests) != 2 || requests[0].command != "sudo service webd stop" || requests[1].user != "bob" || requests[1].command != "doas service webd onestop" {
		t.Fatalf("requests: %+v", requests)
	}
	if q := parseRequests(parseSyslog([]byte(strings.ReplaceAll(bsdAuth, "webd onestop", "webd restart")), now), subject{service: "webd", starts: true}); len(q) != 2 || q[1].verb != "restart" {
		t.Fatalf("requests: %+v", q)
	}
	ask := func(verb string, minutes int) request {
		return request{at: time.Now().Add(-time.Duration(minutes) * time.Minute), user: "alice", command: "sudo service webd " + verb, verb: verb}
	}
	long := time.Now().Add(-time.Hour)
	crash := []kernelEnd{{pid: 56048, name: "webd", signal: "SIGSEGV", at: long}}
	base := rcService{name: "webd", program: "/usr/local/sbin/webd", variable: "webd_enable", enabled: true, pidfile: "/var/run/webd.pid", daemon: true}
	type test struct {
		name  string
		set   func(*rcService)
		state model.EndState
		want  string
		of    int // the PID of the crash that it tells of
		note  string
	}
	const again = "FreeBSD keeps no record of when a service is started, so it may have run again since"
	tests := []test{
		{"crash", func(s *rcService) { s.ends, s.stale, s.staleSince = ends, 56048, at(18, 1) }, model.EndCrashed, "webd (pid 56048) crashed with SIGSEGV", 56048, ""},
		{"crash in its own jail", func(s *rcService) {
			s.ends, s.stale, s.staleSince = []kernelEnd{{pid: 56048, name: "webd", jail: 5, signal: "SIGSEGV", at: at(18, 1)}}, 56048, at(18, 1)
		}, model.EndCrashed, "webd (pid 56048) crashed with SIGSEGV", 56048, ""},
		{"a crash in another jail", func(s *rcService) {
			s.ends = []kernelEnd{{pid: 56048, name: "webd", jail: 5, signal: "SIGSEGV", at: at(18, 1)}}
		}, model.EndEnded, "it's set to start at boot, but isn't running → nothing on record says why", 0, ""},
		// Stopping what has crashed does nothing, and anybody can log that they did.
		{"crash, then a stop", func(s *rcService) {
			s.ends, s.stale, s.staleSince, s.requests = crash, 56048, long.Add(-time.Hour), []request{ask("stop", 5)}
		}, model.EndCrashed, "webd (pid 56048) crashed with SIGSEGV", 56048, `auth.log says alice ran "sudo service webd stop" 5 min ago, after that`},
		{"an earlier run's crash", func(s *rcService) { s.ends, s.stale, s.staleSince = ends, 57000, at(18, 30) }, model.EndEnded,
			"/var/run/webd.pid still names pid 57000, which is gone → nothing on record says how it ended", 0, ""},
		{"stopped", func(s *rcService) { s.ends, s.requests = crash, []request{ask("start", 9), ask("stop", 5)} }, model.EndStopped,
			`auth.log says alice ran "sudo service webd stop" 5 min ago → nothing on record has started it since`, 56048, "webd (pid 56048) crashed with SIGSEGV 60 min ago, before that"},
		{"started again", func(s *rcService) { s.ends, s.requests = crash, []request{ask("stop", 9), ask("start", 5)} }, model.EndEnded,
			`auth.log says alice ran "sudo service webd start" 5 min ago → nothing on record says how it ended`, 56048, "webd (pid 56048) crashed with SIGSEGV 60 min ago, before that"},
		{"started again, off the record", func(s *rcService) {
			s.stale, s.staleSince, s.requests = 57000, time.Now().Add(-time.Minute), []request{ask("stop", 5)}
		}, model.EndEnded, "/var/run/webd.pid still names pid 57000, which is gone → nothing on record says how it ended", 0, ""},
		{"crashed after a stop", func(s *rcService) { s.ends, s.requests = crash, []request{ask("stop", 90)} }, model.EndCrashed, "webd (pid 56048) crashed with SIGSEGV", 56048, again},
		{"another user's program", func(s *rcService) {
			s.ends, s.uid = []kernelEnd{{pid: 9, name: "webd", uid: "1001", signal: "SIGSEGV", at: long}}, "0"
		}, model.EndEnded,
			"it's set to start at boot, but isn't running → nothing on record says why", 0, ""},
		{"a helper's crash", func(s *rcService) { s.ends, s.stale, s.staleSince = crash, 57000, long.Add(-time.Hour) }, model.EndEnded,
			"/var/run/webd.pid still names pid 57000, which is gone → nothing on record says how it ended", 0, ""},
		{"its pidfile is gone", func(s *rcService) { s.ends, s.daemon, s.removed = crash, false, true }, model.EndEnded,
			"it's set to start at boot, but isn't running → nothing on record says why", 56048,
			"webd (pid 56048) crashed with SIGSEGV 60 min ago, and may have been it: it has no pidfile, so that was before it wrote one, or it has run again since"},
		{"its pidfile can't be read", func(s *rcService) { s.ends, s.daemon, s.unread = crash, false, true }, model.EndCrashed,
			"webd (pid 56048) crashed with SIGSEGV", 56048, again},
		{"crashed as it was started, before it had a pidfile", func(s *rcService) {
			s.daemon, s.removed, s.requests = false, true, []request{ask("start", 5)}
			s.ends = []kernelEnd{{pid: 56048, name: "webd", signal: "SIGSEGV", at: s.requests[0].at}}
		}, model.EndCrashed, "webd (pid 56048) crashed with SIGSEGV", 56048, again},
		{"crashed without a pidfile, then stopped", func(s *rcService) {
			s.ends, s.daemon, s.removed, s.requests = crash, false, true, []request{ask("stop", 5)}
		}, model.EndStopped, `auth.log says alice ran "sudo service webd stop" 5 min ago → nothing on record has started it since`, 0, ""},
		{"enabled", func(*rcService) {}, model.EndEnded, "it's set to start at boot, but isn't running → nothing on record says why", 0,
			"FreeBSD records a stop only when it was asked for through sudo or doas, so it may have been stopped on purpose"},
		{"not enabled", func(s *rcService) { s.enabled = false }, model.EndNotStarted, "it isn't enabled in rc.conf (webd_enable)", 0, ""},
		{"no setting", func(s *rcService) { s.enabled, s.variable = false, "" }, model.EndNotStarted, "nothing on record has started it", 0, ""},
	}
	daemonRun := func(program string) func(*rcService) {
		return func(s *rcService) {
			s.program = program
			s.ends = []kernelEnd{{pid: 812, name: baseName(program), uid: "0", signal: "SIGSEGV", at: long}}
		}
	}
	tests = append(tests, []test{
		{"what daemon(8) runs", daemonRun("/usr/local/bin/ghostd"), model.EndCrashed, "ghostd (pid 812) crashed with SIGSEGV", 812, again},
		{"what daemon(8) runs is node", daemonRun("/usr/local/bin/node"), model.EndEnded, "it's set to start at boot, but isn't running → nothing on record says why", 812, ""},
	}...)
	for _, tt := range tests {
		s := base
		tt.set(&s)
		e, of := s.ending()
		if got := chainText(e.Chain); got != tt.want || e.State != tt.state {
			t.Errorf("%s:\n got [%s] %s\nwant [%s] %s", tt.name, e.State, got, tt.state, tt.want)
		}
		// A crash that it doesn't tell of is a finding of its own.
		pid := 0
		if of != nil {
			pid = of.pid
		}
		if pid != tt.of || tt.note != "" && !slices.Contains(e.Notes, tt.note) {
			t.Errorf("%s: tells of pid %d, want %d; notes %q", tt.name, pid, tt.of, e.Notes)
		}
	}
}

// The kernel names node, not what it ran: the crash may have been the
// service's, or somebody else's.
func TestRcServiceMayHaveCrashed(t *testing.T) {
	s := rcService{name: "app", program: "/usr/local/bin/node", variable: "app_enable", enabled: true, pidfile: "/var/run/app.pid", daemon: true, uid: "1001",
		ends: []kernelEnd{{pid: 812, name: "node", uid: "1001", signal: "SIGSEGV", at: time.Now().Add(-5 * time.Minute)}, {pid: 813, name: "node", uid: "0", signal: "SIGBUS", at: time.Now()}}}
	const want = "node (pid 812) crashed with SIGSEGV 5 min ago, and may have been it: the kernel doesn't say what it ran"
	if e, _ := s.ending(); len(e.Notes) != 1 || e.Notes[0] != want || e.PID != 0 {
		t.Errorf("notes %q, pid %d", e.Notes, e.PID)
	}
	// One that isn't enabled may never have run.
	s.enabled = false
	if e, _ := s.ending(); e.State != model.EndNotStarted || len(e.Notes) != 1 || !strings.Contains(e.Notes[0], ", and may have been it, if somebody started it by hand: ") {
		t.Errorf("not enabled: [%s] notes %q", e.State, e.Notes)
	}
	s.enabled = true
	s.stale, s.staleSince = 812, time.Now().Add(-time.Hour)
	if e, _ := s.ending(); e.State != model.EndCrashed || e.PID != 812 {
		t.Errorf("its pidfile names the one that crashed: [%s] %s", e.State, chainText(e.Chain))
	}
}

func TestRcServiceAmong(t *testing.T) {
	list := []model.Process{
		{Command: "node", Cmdline: "/usr/local/bin/node /srv/app/server.js"},
		{Command: "daemon", Cmdline: "daemon: /usr/local/bin/other[812] (daemon)"},
		{Command: "webd", Cmdline: "webd: master"},
		{Command: "vi", Cmdline: "vi -R /etc/x /usr/local/sbin/ghostd"},
		{Command: "python3.11", Cmdline: "python3.11 /usr/local/bin/appd -f"},
		{PID: 7, Command: "mined", Cmdline: "/usr/local/sbin/mined", User: "mallory"},
		{PID: 8, Command: "daemon", Cmdline: "daemon: /usr/local/bin/titled[9] (daemon)", User: "mallory"},
		{PID: 10, Command: "daemon", Cmdline: "daemon: /usr/local/bin/ours[11] (daemon)", User: "root"},
	}
	pipe := rcService{program: filepath.Join(t.TempDir(), "fifo"), pidfile: "/x", unread: true}
	if runtime.GOOS == "windows" {
		pipe.program = "/" // no FIFOs there; a folder isn't a program either
	} else if err := exec.Command("mkfifo", pipe.program).Run(); err != nil {
		t.Fatal(err)
	}
	jailed := func(pid int) bool { return pid == 7 }
	script := filepath.Join(t.TempDir(), "ordersbin")
	if err := os.WriteFile(script, []byte("#!/bin/sh\nexec orders\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct {
		name      string
		s         rcService
		up, known bool
	}{
		{"what a daemon's title names", rcService{program: "/usr/local/bin/other", pidfile: "/x", unread: true}, true, true},
		{"the start of what a daemon's title names", rcService{program: "/usr/local/bin/oth", pidfile: "/x"}, false, true},
		{"a script that may have become another program", rcService{program: script, pidfile: "/x", unread: true}, false, false},
		{"a script whose pidfile is gone", rcService{program: script, pidfile: "/x"}, false, true},
		{"by its name", rcService{program: "/usr/local/sbin/webd"}, true, true},
		{"a script", rcService{program: "/usr/local/bin/appd"}, true, true},
		{"named in another's arguments", rcService{program: "/usr/local/sbin/ghostd"}, false, true},
		{"gone, with a pidfile witr may not read", rcService{program: "/usr/local/sbin/gone", pidfile: "/x", unread: true}, false, true},
		{"node with its script", rcService{program: "/usr/local/bin/node", args: []string{"--x", "/srv/app/server.js"}}, true, true},
		{"node with another", rcService{program: "/usr/local/bin/node", args: []string{"/srv/b.js"}, pidfile: "/x"}, false, true},
		{"node, but a pidfile witr may not read", rcService{program: "/usr/local/bin/node", args: []string{"/srv/b.js"}, pidfile: "/x", unread: true}, false, false},
		{"node, and the script doesn't say what", rcService{program: "/usr/local/bin/node", args: []string{"--x"}}, false, false},
		{"daemon with its name", rcService{name: "other", program: "/usr/sbin/daemon", pidfile: "/x"}, true, true},
		{"daemon with another", rcService{name: "app", program: "/usr/sbin/daemon", pidfile: "/x"}, false, true},
		{"no program", rcService{name: "netif"}, false, false},
		{"a pipe in place of its program", pipe, false, false},
		{"anybody's, when nothing says whose it is", rcService{program: "/usr/local/sbin/mined"}, true, true},
		{"its own user's", rcService{program: "/usr/local/sbin/mined", user: "mallory", stale: 5}, true, true},
		{"another user's", rcService{program: "/usr/local/sbin/mined", user: "web", uid: "80"}, false, true},
		{"another's than root's, who can change it, without a pidfile", rcService{program: "/usr/local/sbin/mined", user: "root", uid: "0"}, false, false},
		{"another user's, with a pidfile witr may not read", rcService{program: "/usr/local/sbin/mined", user: "root", unread: true}, false, false},
		{"anybody's, while its pidfile names one that's gone", rcService{program: "/usr/local/sbin/mined", stale: 5}, false, true},
		{"in another jail", rcService{program: "/usr/local/sbin/mined", jailed: jailed}, false, true},
		{"another user's daemon(8)", rcService{program: "/usr/local/bin/titled", user: "web"}, false, true},
		{"root's daemon(8), of a service of another user", rcService{program: "/usr/local/bin/ours", user: "web"}, true, true},
	} {
		if up, known := tt.s.among(list); up != tt.up || known != tt.known {
			t.Errorf("%s: %v, %v", tt.name, up, known)
		}
	}
}

func TestRcSettings(t *testing.T) {
	set := map[string]string{}
	rcSettings(set, []byte("# webd_enable=\"NO\"\nwebd_enable=\"YES\"\nsshd_enable=NO # not now\nx_flags='-a -b'\n"))
	rcSettings(set, []byte("sshd_enable=\"yes\"\n"))
	if !rcYes(set["webd_enable"]) || !rcYes(set["sshd_enable"]) || rcYes(set["none_enable"]) {
		t.Errorf("%v", set)
	}
}

func TestConfirmedKernelEnds(t *testing.T) {
	now := time.Date(2026, 12, 24, 19, 0, 0, 0, time.Local)
	booted := time.Date(2026, 12, 24, 17, 0, 0, 0, time.Local)
	ends := parseKernelEnds(parseSyslog([]byte(`Dec 24 16:00:00 freebsd kernel: pid 1 (before), jid 0, uid 0: exited on signal 11
Dec 24 18:00:00 freebsd kernel: pid 2 (early), jid 0, uid 0: exited on signal 11
Dec 24 18:01:00 freebsd kernel: pid 3 (real), jid 0, uid 0: exited on signal 11 (core dumped)
Dec 24 18:02:00 freebsd kernel: pid 4 (forged), jid 0, uid 0: exited on signal 11
Dec 24 18:03:00 freebsd kernel[77]: pid 5 (logger), jid 0, uid 0: exited on signal 11
`), now))
	// What reaches the console is in the buffer too, with a higher number.
	const said = "<6>pid 3 (real), jid 0, uid 0: exited on signal 11 (core dumped)\n<118>pid 4 (forged), jid 0, uid 0: exited on signal 11\n"
	names := func(buffer string) string {
		var out []string
		for _, k := range confirmed(ends, buffer, booted) {
			out = append(out, k.name)
		}
		return strings.Join(out, " ")
	}
	for name, tt := range map[string]struct{ buffer, want string }{
		"all since the start": {"---<<BOOT>>---\nCopyright\n" + said, "before real"},
		"only the latest":     {said, "before early real"},
		"none of it":          {"", "before early real forged"},
	} {
		if got := names(tt.buffer); got != tt.want {
			t.Errorf("%s: %q, want %q", name, got, tt.want)
		}
	}
	// Without the buffer, that any user can have written the lines is a note.
	for _, tt := range []struct {
		name   string
		ends   []kernelEnd
		buffer string
		want   bool
	}{
		{"not read", ends, "", true},
		{"read", ends, said, false},
		{"not read, and only one from before the start", ends[:1], "", false},
		{"not read, and nothing found", nil, "", false},
	} {
		if got := unconfirmed(tt.ends, tt.buffer, booted); (got != "") != tt.want {
			t.Errorf("%s: %q", tt.name, got)
		}
	}
}

// A service's own settings are in a file, or in the files of a folder, called
// what its script calls itself, and are read after rc.conf.
func TestRcConfOf(t *testing.T) {
	base, local := t.TempDir(), t.TempDir()
	old := rcConfDirs
	t.Cleanup(func() { rcConfDirs = old })
	rcConfDirs = []string{base, local, filepath.Join(base, "none")}
	write := func(path, text string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write(filepath.Join(base, "mysql"), "mysql_enable=\"YES\"\nmysql_user=\"db\"\n")
	write(filepath.Join(local, "mysql"), "mysql_user=\"other\"\n")
	write(filepath.Join(base, "web", "10-on"), "web_enable=YES\n")
	write(filepath.Join(base, "web", "20-off"), "web_enable=\"NO\"\n")
	write(filepath.Join(base, "own", ".10-on.swp"), "own_enable=YES\n")
	for name, want := range map[string]map[string]string{
		"mysql":        {"mysql_enable": "YES", "mysql_user": "other"},
		"web":          {"web_enable": "NO"},
		"own":          {}, // an editor's hidden file
		"mysql-server": {},
	} {
		if got := rcConfOf(name); !maps.Equal(got, want) {
			t.Errorf("rcConfOf(%s) = %v, want %v", name, got, want)
		}
	}
}

func TestLoggedBy(t *testing.T) {
	started := time.Date(2026, 12, 24, 18, 0, 0, 0, time.Local)
	lines := []logLine{{started.Add(-time.Hour), "webd", 70, "Error: address already in use: port 8080"}, {started, "other", 80, "hello"}}
	for i := range 30 {
		lines = append(lines, logLine{started.Add(time.Duration(i) * time.Second), "webd", 80, fmt.Sprint("request ", i)})
	}
	for _, tt := range []struct {
		name        string
		e           model.Ending
		n           int
		first, last string
	}{
		{"an unknown start", model.Ending{Command: "webd"}, outputLines, "request 10", "request 29"},
		{"a known start", model.Ending{Command: "webd", StartedAt: started}, 30, "request 0", "request 29"},
		{"a known end", model.Ending{Command: "webd", PID: 80, StartedAt: started, EndedAt: started.Add(3 * time.Second)}, 7, "hello", "request 5"},
		{"another program", model.Ending{Command: "none"}, 0, "", ""},
		{"a PID that another program had before", model.Ending{Command: "webd", PID: 80, EndedAt: started.Add(3 * time.Second)}, 6, "request 0", "request 5"},
		{"a script's", model.Ending{Command: "python3.11", PID: 80, EndedAt: started.Add(3 * time.Second)}, 7, "hello", "request 5"},
	} {
		got := loggedBy(&tt.e, lines)
		if len(got) != tt.n || tt.n > 0 && (got[0] != tt.first || got[len(got)-1] != tt.last) {
			t.Errorf("%s: %d lines, %q", tt.name, len(got), got)
		}
	}
}

// What an earlier run said isn't why this one ended.
func TestLastLogged(t *testing.T) {
	old := portHolder
	t.Cleanup(func() { portHolder = old })
	portHolder = func(int) (holder, bool) { return holder{name: "nginx", pid: 9, what: "holds"}, true }
	at := time.Date(2026, 12, 24, 18, 0, 0, 0, time.Local)
	lines := []logLine{{at, "webd", 70, "bind 0.0.0.0:80: address already in use"}, {at.Add(time.Hour), "webd", 80, "serving"}}
	for _, tt := range []struct {
		name  string
		pid   int
		lines []logLine
		want  string
	}{
		{"an earlier run's, maybe", 0, lines, ""},
		{"the last line", 0, lines[:1], "nginx (pid 9) holds port 80"},
		{"its own", 70, lines, "nginx (pid 9) holds port 80"},
	} {
		e := model.Ending{Command: "webd", PID: tt.pid, State: model.EndFailed}
		lastLogged(&e, tt.lines)
		if addObstacle(&e); chainText(e.Chain) != tt.want {
			t.Errorf("%s: %q, want %q", tt.name, chainText(e.Chain), tt.want)
		}
	}
}

func TestLogsAs(t *testing.T) {
	for _, tt := range []struct {
		program, tag string
		want         bool
	}{
		{"webd", "webd", true},
		{"smtpd", "postfix/smtpd", true},
		{"cron", "/usr/sbin/cron", true},
		{"sshd-session", "sshd", true},
		{"sh", "sshd", true}, // it runs anything
		{"ssh", "sshd", false},
		{"nginx", "cron", false},
		{"a-very-long-program", "a-very-long-programs-tag", true},
		{"webd", "", false},
	} {
		if got := logsAs(tt.program, tt.tag); got != tt.want {
			t.Errorf("%s as %s: %v", tt.program, tt.tag, got)
		}
	}
}

// syslog.conf sends most lines to messages and daemon.log both.
func TestMergeLogs(t *testing.T) {
	at := time.Date(2026, 12, 24, 18, 0, 0, 0, time.Local)
	line := func(s int, text string) logLine {
		return logLine{at.Add(time.Duration(s) * time.Second), "webd", 80, text}
	}
	messages := []logLine{line(1, "bind failed"), line(1, "bind failed"), line(3, "giving up")}
	daemon := []logLine{line(0, "starting"), line(1, "bind failed"), line(1, "bind failed"), line(1, "bind failed"), line(2, "retrying"), line(3, "giving up")}
	var got []string
	for _, l := range mergeLogs(messages, daemon) {
		got = append(got, l.message)
	}
	if want := "starting|bind failed|bind failed|bind failed|retrying|giving up"; strings.Join(got, "|") != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
