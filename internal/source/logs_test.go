package source

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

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
	}{
		{"/var/log/backup.log", "/var/log/backup.err", "backup", "/var/log/backup.log (stdout), /var/log/backup.err (stderr)"},
		{"/var/log/backup.log", "/var/log/backup.log", "backup", "/var/log/backup.log"},
		{"/var/log/backup.log", "", "backup", "/var/log/backup.log (stdout)"},
		{"", "/var/log/backup.err", "backup", "/var/log/backup.err (stderr)"},
		{"", "", "backup", `/usr/bin/log show --last 1h --predicate 'process == "backup"'`},
		// The name is a predicate string in one shell word, whatever it holds.
		{"", "", "it's", `/usr/bin/log show --last 1h --predicate 'process == "it'\''s"'`},
		{"", "", `x'; touch ~/p; '`, `/usr/bin/log show --last 1h --predicate 'process == "x'\''; touch ~/p; '\''"'`},
		{"", "", `a"b\c`, `/usr/bin/log show --last 1h --predicate 'process == "a\"b\\c"'`},
		{"", "", "Caf\u00e9", "/usr/bin/log show --last 1h --predicate 'process == \"Caf\u00e9\"'"},
		{"", "", "", ""},
		// Output to /dev/null is discarded and the console isn't a file:
		// the unified log is where to look.
		{"/dev/null", "/dev/null", "sshd", `/usr/bin/log show --last 1h --predicate 'process == "sshd"'`},
		{"/dev/console", "/dev/console", "kernelmanagerd", `/usr/bin/log show --last 1h --predicate 'process == "kernelmanagerd"'`},
		{"/var/log/x.log", "/dev/null", "x", "/var/log/x.log (stdout)"},
	}
	for _, tt := range tests {
		if got := launchdLogs(tt.stdout, tt.stderr, tt.process); got != tt.want {
			t.Errorf("launchdLogs(%q, %q, %q) = %q, want %q", tt.stdout, tt.stderr, tt.process, got, tt.want)
		}
	}
}

func TestBsdRcLogs(t *testing.T) {
	if bsdRcLogs != "/var/log/messages" {
		t.Errorf("bsdRcLogs = %q, want /var/log/messages", bsdRcLogs)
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
		if got := supervisordLogs(tc.below); got != tc.want {
			t.Errorf("supervisordLogs(%+v) = %q, want %q", tc.below, got, tc.want)
		}
	}
}
