package source

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/pranshuparmar/witr/internal/proc"
	"github.com/pranshuparmar/witr/pkg/model"
)

func TestSupervisorLogs(t *testing.T) {
	if got := supervisorLogs("pm2"); got != "pm2 logs" {
		t.Errorf("supervisorLogs(pm2) = %q, want \"pm2 logs\"", got)
	}
	// Other supervisors need the program's name, which isn't known.
	for _, label := range []string{"supervisord", "runit", "s6", "gunicorn"} {
		if got := supervisorLogs(label); got != "" {
			t.Errorf("supervisorLogs(%s) = %q, want none", label, got)
		}
	}
}

func TestLaunchdLogs(t *testing.T) {
	tests := []struct {
		stdout, stderr, process, want string
		pid                           int
		whose                         string
	}{
		{"/var/log/backup.log", "/var/log/backup.err", "backup", "/var/log/backup.log (stdout), /var/log/backup.err (stderr)", 0, ""},
		{"/var/log/backup.log", "/var/log/backup.log", "backup", "/var/log/backup.log (stdout, stderr)", 0, ""},
		{"/var/log/backup.log", "", "backup", "/var/log/backup.log (stdout)", 0, ""},
		{"", "/var/log/backup.err", "backup", "/var/log/backup.err (stderr)", 0, ""},
		{"", "", "backup", `/usr/bin/log show --last 1h --predicate 'process == "backup"'`, 0, ""},
		// The name is a predicate string in one shell word, whatever it holds.
		{"", "", "it's", `/usr/bin/log show --last 1h --predicate 'process == "it'\''s"'`, 0, ""},
		{"", "", `x'; touch ~/p; '`, `/usr/bin/log show --last 1h --predicate 'process == "x'\''; touch ~/p; '\''"'`, 0, ""},
		{"", "", `a"b\c`, `/usr/bin/log show --last 1h --predicate 'process == "a\"b\\c"'`, 0, ""},
		{"", "", "Caf\u00e9", "/usr/bin/log show --last 1h --predicate 'process == \"Caf\u00e9\"'", 0, ""},
		{"", "", "", "", 0, ""},
		// Output to /dev/null is discarded and the console isn't a file:
		// the unified log is where to look.
		{"/dev/null", "/dev/null", "sshd", `/usr/bin/log show --last 1h --predicate 'process == "sshd"'`, 0, ""},
		{"/dev/console", "/dev/console", "kernelmanagerd", `/usr/bin/log show --last 1h --predicate 'process == "kernelmanagerd"'`, 0, ""},
		{"/var/log/x.log", "/dev/null", "x", "/var/log/x.log (stdout)", 0, ""},
		// A running process's own messages, by its PID: a name is shared.
		{"", "", "Python", `/usr/bin/log show --last 1h --predicate 'processIdentifier == 4242'`, 4242, ""},
		{"/var/log/x.log", "", "x", "/var/log/x.log (stdout)", 4242, ""},
		// A process the job's own started: the files are the job's.
		{"/var/log/x.log", "/var/log/x.err", "worker", "/var/log/x.log (its job's stdout), /var/log/x.err (its job's stderr)", 4243, "its job's "},
		{"/var/log/x.log", "/var/log/x.log", "worker", "/var/log/x.log (its job's stdout, stderr)", 4243, "its job's "},
	}
	for _, tt := range tests {
		if got := launchdLogs(tt.stdout, tt.stderr, tt.whose, tt.process, tt.pid); got != tt.want {
			t.Errorf("launchdLogs(%q, %q, %q, %d) = %q, want %q", tt.stdout, tt.stderr, tt.process, tt.pid, got, tt.want)
		}
	}
}

func TestWindowsServiceLogs(t *testing.T) {
	if !strings.HasPrefix(windowsServiceLogs, "Event Viewer") {
		t.Errorf("windowsServiceLogs = %q, want it to point to Event Viewer", windowsServiceLogs)
	}
}

// pm2's pid files name an app by a mangled name and its id; the id is what
// pm2 logs can be given.
func TestPm2AppID(t *testing.T) {
	posixShell(t)
	home := t.TempDir()
	pids := filepath.Join(home, "pids")
	if err := os.Mkdir(pids, 0o755); err != nil {
		t.Fatal(err)
	}
	for name, content := range map[string]string{
		"web-app-0.pid": "6132\n", "worker-12.pid": "7001", "notes.txt": "6132", "odd.pid": "6132",
	} {
		if err := os.WriteFile(filepath.Join(pids, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for pid, want := range map[int]string{6132: "0", 7001: "12", 9999: ""} {
		if got := pm2AppID(home, pid); got != want {
			t.Errorf("pm2AppID(%d) = %q, want %q", pid, got, want)
		}
	}
	if got := pm2AppID(filepath.Join(home, "missing"), 6132); got != "" {
		t.Errorf("no pids folder: %q", got)
	}

	daemon := model.Process{Cmdline: "PM2 v5.4.3: God Daemon (" + home + ")"}
	app := []model.Process{{PID: 6132, Command: "node"}}
	if got, want := pm2Logs(daemon, app), "PM2_HOME="+shellWord(home)+" pm2 logs 0"; got != want {
		t.Errorf("pm2Logs = %q, want %q", got, want)
	}
}

// PM2_HOME is set unless the daemon's home is the one a plain "pm2 logs" reads:
// ~/.pm2 of whoever runs witr. Another user's ~/.pm2 is another home.
func TestPm2LogsHome(t *testing.T) {
	orig := ownPM2Home
	ownPM2Home = func() string { return "/home/alice/.pm2" }
	defer func() { ownPM2Home = orig }()
	posixShell(t)
	for home, want := range map[string]string{
		"/home/alice/.pm2":   "pm2 logs",
		"/home/alice/.pm2/":  "pm2 logs",
		"/home/deploy/.pm2":  "PM2_HOME=/home/deploy/.pm2 pm2 logs",
		"/srv/pm2 home":      "PM2_HOME='/srv/pm2 home' pm2 logs",
		"/home/alice/custom": "PM2_HOME=/home/alice/custom pm2 logs",
	} {
		daemon := model.Process{Cmdline: "PM2 v5.4.3: God Daemon (" + home + ")"}
		if got := pm2Logs(daemon, nil); got != want {
			t.Errorf("home %q: %q, want %q", home, got, want)
		}
	}
}

// PowerShell takes the typographic single quotes as quotes too: each is
// doubled, so a name can't end the string early.
func TestPowerShellWordTypographicQuotes(t *testing.T) {
	for in, want := range map[string]string{
		"x\u2019; calc.exe; \u2019x": "'x\u2019\u2019; calc.exe; \u2019\u2019x'",
		"a\u2018b\u201ac\u201bd":     "'a\u2018\u2018b\u201a\u201ac\u201b\u201bd'",
		"it's":                       "'it''s'",
		"web":                        "web",
		"web,api":                    "'web,api'", // an array unquoted
	} {
		if got := powerShellWord(in, false); got != want {
			t.Errorf("powerShellWord(%q) = %q, want %q", in, got, want)
		}
	}
}

// On Windows the Logs command is written for PowerShell.
func TestPm2LogsPowerShell(t *testing.T) {
	orig, origShell := ownPM2Home, windowsShell
	ownPM2Home = func() string { return `C:\Users\alice\.pm2` }
	windowsShell = true
	defer func() { ownPM2Home, windowsShell = orig, origShell }()
	daemon := model.Process{Cmdline: `node.exe C:\npm\node_modules\pm2\lib\Daemon.js`, Env: []string{`PM2_HOME=C:\pm2 home's`}}
	app := model.Process{Env: []string{"name=web app", "pm_id=0"}}
	want := `$env:PM2_HOME='C:\pm2 home''s'; pm2 logs 'web app'`
	if got := pm2Logs(daemon, []model.Process{app}); got != want {
		t.Errorf("pm2Logs = %q, want %q", got, want)
	}
	if got := pm2Logs(model.Process{}, []model.Process{{Env: []string{"name=api", "pm_id=1"}}}); got != "pm2 logs api" {
		t.Errorf("pm2Logs in the default home = %q, want %q", got, "pm2 logs api")
	}
}

// supervisord's programs are named for supervisorctl as their environment
// says, group:name in a group, with the supervisord to ask.
func TestSupervisordLogs(t *testing.T) {
	defer func(f func(model.Process, string, string) (programLogs, bool)) { keptLogs = f }(keptLogs)
	keptLogs = func(model.Process, string, string) (programLogs, bool) { return programLogs{}, false }
	env := func(kv ...string) []model.Process { return []model.Process{{PID: 9, Env: kv}} }
	for _, tc := range []struct {
		below []model.Process
		want  string
	}{
		{env("SUPERVISOR_PROCESS_NAME=web", "SUPERVISOR_GROUP_NAME=web", "SUPERVISOR_SERVER_URL=unix:///run/supervisor.sock"),
			"supervisorctl -s unix:///run/supervisor.sock tail web"},
		{env("SUPERVISOR_PROCESS_NAME=worker_01", "SUPERVISOR_GROUP_NAME=worker", "SUPERVISOR_SERVER_URL=http://127.0.0.1:9001"),
			"supervisorctl -s http://127.0.0.1:9001 tail worker:worker_01"},
		{env("SUPERVISOR_PROCESS_NAME=my app", "SUPERVISOR_GROUP_NAME=my app"), "supervisorctl tail 'my app'"},
		// zsh reads an unquoted =web as the path of a command named web.
		{env("SUPERVISOR_PROCESS_NAME==web", "SUPERVISOR_GROUP_NAME==web"), "supervisorctl tail '=web'"},
		{append([]model.Process{{PID: 8}}, env("SUPERVISOR_PROCESS_NAME=child", "SUPERVISOR_GROUP_NAME=child")...), "supervisorctl tail child"},
		{env("PATH=/usr/bin"), ""},
		{nil, ""},
	} {
		wantStderr := ""
		if tc.want != "" {
			wantStderr = tc.want + " stderr"
		}
		if got, stderr := supervisordLogs(model.Process{}, tc.below); got != tc.want || stderr != wantStderr {
			t.Errorf("supervisordLogs(%+v) = %q, %q, want %q, %q", tc.below, got, stderr, tc.want, wantStderr)
		}
	}
}

// A stream supervisord says it keeps no log of (stderr_logfile=NONE) has no
// command: supervisorctl would only answer "no log file". It's asked about
// the program by the name supervisorctl takes.
func TestSupervisordLogsKept(t *testing.T) {
	defer func(f func(model.Process, string, string) (programLogs, bool)) { keptLogs = f }(keptLogs)
	below := []model.Process{{PID: 9, Env: []string{"SUPERVISOR_PROCESS_NAME=web_00", "SUPERVISOR_GROUP_NAME=web", "SUPERVISOR_SERVER_URL=unix:///run/s.sock"}}}
	const cmd = "supervisorctl -s unix:///run/s.sock tail web:web_00"
	two := proc.Streams{Stdout: proc.Stream{Kind: proc.StreamPipe, ID: "pipe:1"}, Stderr: proc.Stream{Kind: proc.StreamPipe, ID: "pipe:2"}}
	for _, tc := range []struct {
		kept           programLogs
		stdout, stderr string
		line           string
	}{
		{programLogs{true, true}, cmd, cmd + " stderr", cmd + " (stdout), " + cmd + " stderr (stderr)"},
		{programLogs{true, false}, cmd, "", cmd},
		{programLogs{false, true}, "", cmd + " stderr", cmd + " stderr"},
		{programLogs{false, false}, "", "", ""},
	} {
		keptLogs = func(d model.Process, url, name string) (programLogs, bool) {
			if d.PID != 5 || url != "unix:///run/s.sock" || name != "web:web_00" {
				t.Errorf("asked pid %d at %s about %s", d.PID, url, name)
			}
			return tc.kept, true
		}
		stdout, stderr := supervisordLogs(model.Process{PID: 5}, below)
		if stdout != tc.stdout || stderr != tc.stderr {
			t.Errorf("%+v: %q, %q, want %q, %q", tc.kept, stdout, stderr, tc.stdout, tc.stderr)
		}
		src := model.Source{Type: model.SourceSupervisor, Name: "supervisord", Logs: stdout, StderrLogs: stderr}
		if got := OutputLogs(src, two, proc.Streams{}); got != tc.line {
			t.Errorf("%+v: Logs line %q, want %q", tc.kept, got, tc.line)
		}
	}
}

func TestOutputLogs(t *testing.T) {
	file := func(path, id string) proc.Stream { return proc.Stream{Kind: proc.StreamFile, Path: path, ID: id} }
	journal := proc.Stream{Kind: proc.StreamJournal, ID: "8:100"}
	devNull := proc.Stream{Kind: proc.StreamOther, ID: "5:4"}
	pipe := func(id string) proc.Stream { return proc.Stream{Kind: proc.StreamPipe, ID: id} }
	unit := model.Source{Type: model.SourceSystemd, Name: "app.service", Logs: "journalctl -u app.service", StdoutTo: "journal", StderrTo: "inherit"}
	withOutput := func(stdout, stderr string) model.Source {
		s := unit
		s.StdoutTo, s.StderrTo = stdout, stderr
		return s
	}
	shell := model.Source{Type: model.SourceShell, Name: "bash"}
	cron := model.Source{Type: model.SourceCron, Name: "cron", Logs: "journalctl -u cron.service"}
	supervisord := model.Source{Type: model.SourceSupervisor, Name: "supervisord", Logs: "supervisorctl tail web", StderrLogs: "supervisorctl tail web stderr"}
	noStderr := model.Source{Type: model.SourceSupervisor, Name: "supervisord", Logs: "supervisorctl tail web"}
	job := model.Source{Type: model.SourceLaunchd, Name: "com.example.app", Logs: "/var/log/app.log (stdout)", OtherLogs: "log show"}
	container := model.Source{Type: model.SourceContainer, Name: "web", Logs: "docker logs web"}
	kept := proc.Streams{Stdout: pipe("12:20"), Stderr: pipe("12:21")}
	tests := []struct {
		name string
		src  model.Source
		s    proc.Streams
		want string
	}{
		{"container", container, proc.Streams{Stdout: pipe("12:20"), Stderr: pipe("12:21")}, "docker logs web"},
		{"container, stdout to a file", container, proc.Streams{Stdout: file("/data/out.log", "1:7"), Stderr: pipe("12:21")}, "/data/out.log (stdout), docker logs web (stderr)"},
		{"container, both to files", container, proc.Streams{Stdout: file("/data/out.log", "1:7"), Stderr: file("/data/err.log", "1:8")}, "/data/out.log (stdout), /data/err.log (stderr)"},
		{"container, a pipe of its own", container, proc.Streams{Stdout: pipe("12:30"), Stderr: file("/data/err.log", "1:8")}, "/data/err.log (stderr)"},
		{"container, discarded", container, proc.Streams{Stdout: devNull, Stderr: file("/data/err.log", "1:8")}, "/data/err.log (stderr)"},
		{"container without logs", model.Source{Type: model.SourceContainer, Name: "web"}, proc.Streams{Stdout: file("/data/out.log", "1:7"), Stderr: pipe("12:21")}, "/data/out.log (stdout)"},
		{"journal", unit, proc.Streams{Stdout: journal, Stderr: journal}, "journalctl -u app.service"},
		{"unreadable", unit, proc.Streams{}, "journalctl -u app.service"},
		{"both to one file", unit, proc.Streams{Stdout: file("/var/log/app.log", "1:2"), Stderr: file("/var/log/app.log", "1:2")}, "/var/log/app.log (stdout, stderr)"},
		{"stdout to a file", unit, proc.Streams{Stdout: file("/var/log/app.log", "1:2"), Stderr: journal}, "/var/log/app.log (stdout), journalctl -u app.service (stderr)"},
		{"two files", unit, proc.Streams{Stdout: file("/var/log/a.log", "1:2"), Stderr: file("/var/log/a.err", "1:3")}, "/var/log/a.log (stdout), /var/log/a.err (stderr)"},
		// nginx: stdout discarded, stderr its error.log.
		{"stderr to a file", unit, proc.Streams{Stdout: devNull, Stderr: file("/var/log/nginx/error.log", "1:4")}, "/var/log/nginx/error.log (stderr)"},
		// Discarded output doesn't mean no logs: daemons use syslog.
		{"discarded", unit, proc.Streams{Stdout: devNull, Stderr: devNull}, "journalctl -u app.service"},
		{"deleted", unit, proc.Streams{Stdout: proc.Stream{Kind: proc.StreamFile, Path: "/var/log/app.log", Via: "/proc/42/fd/1", Deleted: true, ID: "1:2"}, Stderr: journal},
			"/proc/42/fd/1 (stdout; /var/log/app.log, deleted), journalctl -u app.service (stderr)"},
		{"deleted, no path to it", shell, proc.Streams{Stdout: proc.Stream{Kind: proc.StreamFile, Path: "/var/log/app.log", Deleted: true, ID: "1:2"}}, "/var/log/app.log (stdout; deleted)"},
		{"deleted, no name left", shell, proc.Streams{Stdout: proc.Stream{Kind: proc.StreamFile, Deleted: true, ID: "1:2"}, Stderr: proc.Stream{Kind: proc.StreamFile, Deleted: true, ID: "1:2"}}, "a deleted file (stdout, stderr)"},
		{"two deleted, no names left", shell, proc.Streams{Stdout: proc.Stream{Kind: proc.StreamFile, Deleted: true, ID: "1:2"}, Stderr: proc.Stream{Kind: proc.StreamFile, Deleted: true, ID: "1:3"}}, "a deleted file (stdout), a deleted file (stderr)"},
		{"private /tmp", unit, proc.Streams{Stdout: proc.Stream{Kind: proc.StreamFile, Path: "/tmp/app.log", Via: "/proc/42/fd/1", ID: "1:2"}, Stderr: proc.Stream{Kind: proc.StreamFile, Path: "/tmp/app.log", Via: "/proc/42/fd/2", ID: "1:2"}},
			"/proc/42/fd/1 (stdout, stderr; its own /tmp/app.log)"},
		// Another user's service: systemd says a file, not which.
		{"unit's file", withOutput("append", "inherit"), proc.Streams{}, "the file set by StandardOutput= (stdout, stderr)"},
		{"unit's file, stderr to the journal", withOutput("file", "journal"), proc.Streams{}, "the file set by StandardOutput= (stdout), journalctl -u app.service (stderr)"},
		{"unit's stderr file", withOutput("journal", "truncate"), proc.Streams{}, "journalctl -u app.service (stdout), the file set by StandardError= (stderr)"},
		{"nohup", shell, proc.Streams{Stdout: file("/home/u/nohup.out", "1:5"), Stderr: file("/home/u/nohup.out", "1:5")}, "/home/u/nohup.out (stdout, stderr)"},
		{"terminal", shell, proc.Streams{Stdout: proc.Stream{Kind: proc.StreamOther}, Stderr: proc.Stream{Kind: proc.StreamOther}}, ""},
		// The journal stream of a service the process isn't credited to.
		{"journal, not systemd's", shell, proc.Streams{Stdout: journal, Stderr: journal}, ""},
		{"cron job's file", cron, proc.Streams{Stdout: file("/var/log/job.log", "1:6"), Stderr: file("/var/log/job.log", "1:6")}, "/var/log/job.log (stdout, stderr)"},
		// Output cron mails isn't in its log.
		{"cron job's stdout", cron, proc.Streams{Stdout: file("/var/log/job.log", "1:6"), Stderr: pipe("12:1")}, "/var/log/job.log (stdout)"},
		{"cron job, mailed", cron, proc.Streams{Stdout: pipe("12:1"), Stderr: pipe("12:1")}, "journalctl -u cron.service"},
		// supervisord: one pipe is redirect_stderr, two keep stderr apart.
		{"supervisord, one pipe", supervisord, proc.Streams{Stdout: pipe("12:7"), Stderr: pipe("12:7")}, "supervisorctl tail web"},
		{"supervisord, two pipes", supervisord, proc.Streams{Stdout: pipe("12:7"), Stderr: pipe("12:8")}, "supervisorctl tail web (stdout), supervisorctl tail web stderr (stderr)"},
		{"supervisord, unreadable", supervisord, proc.Streams{}, "supervisorctl tail web"},
		{"supervisord, no stderr log", noStderr, proc.Streams{Stdout: file("/data/out.log", "1:7"), Stderr: pipe("12:8")}, "/data/out.log (stdout)"},
		// A launchd job's own process that left the job's files.
		{"launchd, the job's file", job, proc.Streams{Stdout: file("/var/log/app.log", "1:9"), Stderr: devNull}, "/var/log/app.log (stdout)"},
		{"launchd, moved to a file", job, proc.Streams{Stdout: file("/data/own.log", "1:9"), Stderr: devNull}, "/data/own.log (stdout)"},
		{"launchd, moved to /dev/null", job, proc.Streams{Stdout: devNull, Stderr: devNull}, "log show"},
		{"launchd, moved to a pipe", job, proc.Streams{Stdout: pipe("12:7"), Stderr: devNull}, "log show"},
		{"launchd, unreadable", job, proc.Streams{}, "/var/log/app.log (stdout)"},
	}
	for _, tt := range tests {
		if got := OutputLogs(tt.src, tt.s, kept); got != tt.want {
			t.Errorf("%s: OutputLogs() = %q, want %q", tt.name, got, tt.want)
		}
	}
	// docker run -t: the container's streams are one terminal; docker exec -t
	// gives its process another.
	tty := func(id string) proc.Stream { return proc.Stream{Kind: proc.StreamTerminal, ID: id} }
	kept = proc.Streams{Stdout: tty("80:3"), Stderr: tty("80:3")}
	for _, tt := range []struct {
		stderr proc.Stream
		kept   proc.Streams
		want   string
	}{
		{tty("80:3"), kept, "/data/out.log (stdout), docker logs web (stderr)"},
		{tty("80:4"), kept, "/data/out.log (stdout)"},
		// The main process's streams can't be read.
		{pipe("12:21"), proc.Streams{}, "/data/out.log (stdout), docker logs web (stderr)"},
	} {
		s := proc.Streams{Stdout: file("/data/out.log", "1:7"), Stderr: tt.stderr}
		if got := OutputLogs(container, s, tt.kept); got != tt.want {
			t.Errorf("OutputLogs(stderr %+v, kept %+v) = %q, want %q", tt.stderr, tt.kept, got, tt.want)
		}
	}
}
