package source

import (
	"strings"
	"testing"

	"github.com/pranshuparmar/witr/pkg/model"
)

// PIDs above Linux's pid_max and odd (never a Windows PID), so lookups of the
// manager's own source find nothing on any test host.
const (
	cronPID  = 5000001
	childPID = 5000003
	jobPID   = 5000005
)

// posixShell writes Logs commands for a POSIX shell, whatever the test host.
func posixShell(t *testing.T) {
	t.Helper()
	orig := windowsShell
	windowsShell = false
	t.Cleanup(func() { windowsShell = orig })
}

func TestDetectJobManager(t *testing.T) {
	orig := ownPM2Home
	ownPM2Home = func() string { return "/home/deploy/.pm2" }
	defer func() { ownPM2Home = orig }()
	posixShell(t)
	tests := []struct {
		name     string
		chain    []model.Process
		wantType model.SourceType
		wantName string
		wantPID  string
		wantLogs string
	}{
		{
			name: "Linux cron job through sh -c",
			chain: []model.Process{
				{PID: 1, Command: "systemd"},
				{PID: cronPID, Command: "cron", Cmdline: "/usr/sbin/cron -f -P"},
				{PID: childPID, Command: "cron", Cmdline: "/usr/sbin/CRON -f -P"},
				{PID: 9002, Command: "sh", Cmdline: "/bin/sh -c /opt/backup.sh"},
				{PID: jobPID, Command: "backup.sh", Cmdline: "/bin/bash /opt/backup.sh"},
			},
			wantType: model.SourceCron, wantName: "cron", wantPID: "5000001",
		},
		{
			name: "supervisord run as a module by macOS's framework Python",
			chain: []model.Process{
				{PID: 1, Command: "launchd"},
				{PID: cronPID, Command: "Python", Cmdline: "/opt/homebrew/Frameworks/Python.framework/Versions/3.14/Resources/Python.app/Contents/MacOS/Python -m supervisor.supervisord -n"},
				{PID: jobPID, Command: "node", Cmdline: "node app.js"},
			},
			wantType: model.SourceSupervisor, wantName: "supervisord", wantPID: "5000001",
		},
		{
			name: "supervisord behind a Python option that takes a value",
			chain: []model.Process{
				{PID: 1, Command: "systemd"},
				{PID: cronPID, Command: "python3", Cmdline: "python3 -W ignore /usr/bin/supervisord -n"},
				{PID: jobPID, Command: "node", Cmdline: "node app.js"},
			},
			wantType: model.SourceSupervisor, wantName: "supervisord", wantPID: "5000001",
		},
		{
			name: "macOS cron job run directly",
			chain: []model.Process{
				{PID: 1, Command: "launchd"},
				{PID: cronPID, Command: "cron", Cmdline: "/usr/sbin/cron"},
				{PID: childPID, Command: "cron", Cmdline: "/usr/sbin/cron"},
				{PID: jobPID, Command: "sleep", Cmdline: "sleep 600"},
			},
			wantType: model.SourceCron, wantName: "cron", wantPID: "5000001",
		},
		{
			name: "a child of a cron job's script",
			chain: []model.Process{
				{PID: 1, Command: "systemd"},
				{PID: cronPID, Command: "crond", Cmdline: "/usr/sbin/crond -n"},
				{PID: childPID, Command: "crond", Cmdline: "/usr/sbin/crond -n"},
				{PID: 702, Command: "python3", Cmdline: "/usr/bin/python3 /opt/report.py"},
				{PID: jobPID, Command: "rsync", Cmdline: "rsync -a /srv /backup"},
			},
			wantType: model.SourceCron, wantName: "crond", wantPID: "5000001",
		},
		{
			name: "pm2 app under the retitled daemon",
			chain: []model.Process{
				{PID: 1, Command: "systemd"},
				{PID: cronPID, Command: "PM2 v5.3.1: God", Cmdline: "PM2 v5.3.1: God Daemon (/home/deploy/.pm2)"},
				{PID: jobPID, Command: "node", Cmdline: "node /srv/app/server.js"},
			},
			wantType: model.SourceSupervisor, wantName: "pm2", wantPID: "5000001", wantLogs: "pm2 logs",
		},
		{
			// pm2 puts the app's name in its environment; a home other than a
			// ~/.pm2 needs PM2_HOME, or pm2 logs reads the wrong one.
			name: "pm2 app with its name, under a daemon with its own home",
			chain: []model.Process{
				{PID: 1, Command: "launchd"},
				{PID: cronPID, Command: "node", Cmdline: "PM2 v5.4.3: God Daemon (/Users/alice/work dir/p)"},
				{PID: childPID, Command: "node", Cmdline: "node /srv/app.js", Env: []string{"PATH=/usr/bin", "name=web app", "pm_id=0"}},
				{PID: jobPID, Command: "ffmpeg", Cmdline: "ffmpeg -i x"},
			},
			wantType: model.SourceSupervisor, wantName: "pm2", wantPID: "5000001",
			wantLogs: "PM2_HOME='/Users/alice/work dir/p' pm2 logs 'web app'",
		},
		{
			// "name" alone is any program's variable, not pm2's.
			name: "pm2 app whose environment isn't pm2's",
			chain: []model.Process{
				{PID: 1, Command: "systemd"},
				{PID: cronPID, Command: "PM2 v5.3.1: God", Cmdline: "PM2 v5.3.1: God Daemon (/home/deploy/.pm2)"},
				{PID: jobPID, Command: "node", Cmdline: "node /srv/app/server.js", Env: []string{"name=x"}},
			},
			wantType: model.SourceSupervisor, wantName: "pm2", wantPID: "5000001", wantLogs: "pm2 logs",
		},
		{
			// A daemon whose command line wasn't retitled (as on Windows) is
			// known by the script it runs, and its home by its environment.
			name: "pm2 daemon known by its script, with PM2_HOME in its environment",
			chain: []model.Process{
				{PID: 1, Command: "systemd"},
				{PID: cronPID, Command: "node", Cmdline: "node /usr/lib/node_modules/pm2/lib/Daemon.js", Env: []string{"PM2_HOME=/srv/pm2home"}},
				{PID: jobPID, Command: "node", Cmdline: "node /srv/app.js", Env: []string{"name=api", "pm_id=3"}},
			},
			wantType: model.SourceSupervisor, wantName: "pm2", wantPID: "5000001",
			wantLogs: "PM2_HOME=/srv/pm2home pm2 logs api",
		},
		{
			name: "supervisord run by its interpreter",
			chain: []model.Process{
				{PID: 1, Command: "launchd"},
				{PID: cronPID, Command: "Python", Cmdline: "/opt/homebrew/opt/python/Python -u /opt/homebrew/bin/supervisord -n"},
				{PID: childPID, Command: "gunicorn", Cmdline: "/srv/venv/bin/python3 /srv/venv/bin/gunicorn app:app"},
				{PID: jobPID, Command: "gunicorn", Cmdline: "/srv/venv/bin/python3 /srv/venv/bin/gunicorn app:app"},
			},
			wantType: model.SourceSupervisor, wantName: "supervisord", wantPID: "5000001",
		},
		{
			name: "runit service",
			chain: []model.Process{
				{PID: 1, Command: "runit"},
				{PID: 2, Command: "runsvdir", Cmdline: "runsvdir -P /etc/service"},
				{PID: cronPID, Command: "runsv", Cmdline: "runsv nginx"},
				{PID: jobPID, Command: "nginx", Cmdline: "nginx: master process"},
			},
			wantType: model.SourceSupervisor, wantName: "runit", wantPID: "5000001",
		},
		{
			name: "nssm on Windows",
			chain: []model.Process{
				{PID: 700, Command: "services.exe"},
				{PID: cronPID, Command: "nssm.exe", Cmdline: `C:\tools\nssm.exe`},
				{PID: jobPID, Command: "app.exe", Cmdline: `C:\app\app.exe`},
			},
			wantType: model.SourceSupervisor, wantName: "nssm", wantPID: "5000001",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			src := detectJobManager(tc.chain)
			if src == nil {
				t.Fatal("no job manager found")
			}
			if src.Type != tc.wantType || src.Name != tc.wantName || src.Details["pid"] != tc.wantPID {
				t.Errorf("got %s %q pid %s, want %s %q pid %s", src.Type, src.Name, src.Details["pid"], tc.wantType, tc.wantName, tc.wantPID)
			}
			if !strings.Contains(src.Description, "(pid "+tc.wantPID+")") {
				t.Errorf("description %q should name the manager", src.Description)
			}
			if tc.wantLogs != "" && src.Logs != tc.wantLogs {
				t.Errorf("logs = %q, want %q", src.Logs, tc.wantLogs)
			}
		})
	}
}

func TestDetectJobManagerNone(t *testing.T) {
	tests := []struct {
		name  string
		chain []model.Process
	}{
		{"the cron daemon itself", []model.Process{
			{PID: 1, Command: "systemd"},
			{PID: cronPID, Command: "cron", Cmdline: "/usr/sbin/cron -f"},
		}},
		{"a manager above an SSH session", []model.Process{
			{PID: 1, Command: "systemd"},
			{PID: 2, Command: "supervisord", Cmdline: "/usr/bin/python3 /usr/bin/supervisord"},
			{PID: 3, Command: "sshd: alice@pts/0", Cmdline: "sshd: alice@pts/0"},
			{PID: 4, Command: "bash", Cmdline: "-bash"},
			{PID: jobPID, Command: "make", Cmdline: "make"},
		}},
		{"a manager above a tmux server", []model.Process{
			{PID: 1, Command: "systemd"},
			{PID: 2, Command: "monit", Cmdline: "/usr/bin/monit -I"},
			{PID: 3, Command: "tmux: server", Cmdline: "tmux new -d"},
			{PID: jobPID, Command: "top", Cmdline: "top"},
		}},
		{"an app server's worker", []model.Process{
			{PID: 1, Command: "systemd"},
			{PID: 2, Command: "gunicorn", Cmdline: "/srv/venv/bin/python3 /srv/venv/bin/gunicorn app:app"},
			{PID: jobPID, Command: "gunicorn", Cmdline: "/srv/venv/bin/python3 /srv/venv/bin/gunicorn app:app"},
		}},
		{"the systemd user manager", []model.Process{
			{PID: 1, Command: "systemd"},
			{PID: 2, Command: "systemd", Cmdline: "/lib/systemd/systemd --user"},
			{PID: jobPID, Command: "pipewire", Cmdline: "/usr/bin/pipewire"},
		}},
		// On runit and s6 systems the gettys and display managers are
		// services: a login's processes are the user's, not runit's.
		{"a console login under runit", []model.Process{
			{PID: 1, Command: "runit"},
			{PID: 2, Command: "runsvdir", Cmdline: "runsvdir -P /run/runit/service"},
			{PID: 3, Command: "runsv", Cmdline: "runsv agetty-tty1"},
			{PID: 4, Command: "login", Cmdline: "login -- alice"},
			{PID: 5, Command: "bash", Cmdline: "-bash"},
			{PID: jobPID, Command: "python3", Cmdline: "python3 app.py"},
		}},
		{"a desktop session under runit", []model.Process{
			{PID: 1, Command: "runit"},
			{PID: 3, Command: "runsv", Cmdline: "runsv lightdm"},
			{PID: 4, Command: "lightdm", Cmdline: "lightdm"},
			{PID: 5, Command: "xfce4-terminal", Cmdline: "xfce4-terminal"},
			{PID: 6, Command: "bash", Cmdline: "bash"},
			{PID: jobPID, Command: "make", Cmdline: "make"},
		}},
		{"an argument that names a manager", []model.Process{
			{PID: 1, Command: "systemd"},
			{PID: 2, Command: "bash", Cmdline: "bash"},
			{PID: 3, Command: "vim", Cmdline: "vim god cron"},
			{PID: jobPID, Command: "gopls", Cmdline: "gopls"},
		}},
	}
	for _, tc := range tests {
		if src := detectJobManager(tc.chain); src != nil {
			t.Errorf("%s: got %+v, want no job manager", tc.name, *src)
		}
	}
}

// What runs the manager itself is told as context.
func TestRunBy(t *testing.T) {
	tests := []struct {
		src     model.Source
		how     string
		service string
	}{
		{model.Source{Type: model.SourceSystemd, Name: "cron.service"}, "systemd runs as cron.service", "cron.service"},
		{model.Source{Type: model.SourceSystemd, Name: "init.scope"}, "", ""},
		{model.Source{Type: model.SourceLaunchd, Name: "com.vix.cron"}, "launchd runs as com.vix.cron", "com.vix.cron"},
		{model.Source{Type: model.SourceLaunchd, Name: "launchd"}, "", ""},
		{model.Source{Type: model.SourceBsdRc, Name: "cron", Details: map[string]string{"service": "cron"}}, "rc.d runs as cron", "cron"},
		// Matched by its name alone: it may have been started by hand.
		{model.Source{Type: model.SourceBsdRc, Name: "monit"}, "rc.d runs as monit, going by the name", "monit"},
		{model.Source{Type: model.SourceWindowsService, Name: "MyApp"}, "runs as the Windows service MyApp", "MyApp"},
		{model.Source{Type: model.SourceSupervisor, Name: "supervisord", Details: map[string]string{"pid": "900"}}, "supervisord (pid 900) started", ""},
		{model.Source{Type: model.SourceShell, Name: "bash", Description: "tmux session 'work'"}, "was started from bash (tmux session 'work')", ""},
		{model.Source{Type: model.SourceInit, Name: "init"}, "", ""},
		// The generic detectors find the manager itself, with no pid, where
		// no service manager runs it: that adds nothing.
		{model.Source{Type: model.SourceCron, Name: "cron"}, "", ""},
		{model.Source{Type: model.SourceSupervisor, Name: "runit"}, "", ""},
	}
	for _, tc := range tests {
		how, service := runBy(tc.src)
		if how != tc.how || service != tc.service {
			t.Errorf("runBy(%s %q) = %q, %q; want %q, %q", tc.src.Type, tc.src.Name, how, service, tc.how, tc.service)
		}
	}
}

// A cron job is credited to cron before its shell, the SSH session check or
// the init system.
func TestDetectCronJob(t *testing.T) {
	chain := []model.Process{
		{PID: 1, Command: "systemd"},
		{PID: cronPID, Command: "cron", Cmdline: "/usr/sbin/cron -f"},
		{PID: childPID, Command: "cron", Cmdline: "/usr/sbin/CRON -f"},
		{PID: jobPID, Command: "backup.sh", Cmdline: "/bin/bash /opt/backup.sh", Exe: "/usr/bin/bash", Service: "cron.service", WorkingDir: "/root"},
	}
	src := Detect(chain)
	if src.Type != model.SourceCron || !strings.HasPrefix(src.Description, "Started by cron (pid 5000001)") {
		t.Fatalf("Detect = %+v, want cron", src)
	}
}

// A cron job on FreeBSD points to /var/log/cron, where syslog sends cron's
// messages; rc.d itself names no logs.
func TestCronLogsOnRcD(t *testing.T) {
	runner := model.Source{Type: model.SourceBsdRc, Name: "cron"}
	got := cronLogs(runner)
	if got != "/var/log/cron" {
		t.Errorf("cron job logs under rc.d = %q, want /var/log/cron", got)
	}
	if got := cronLogs(model.Source{Type: model.SourceSystemd, Name: "cron.service", Logs: "journalctl -u cron.service"}); got != "journalctl -u cron.service" {
		t.Errorf("cron job logs under systemd = %q", got)
	}
}

// A program supervisord starts in "/" by default isn't suspicious for it.
func TestWarningsSupervisorRootWorkingDir(t *testing.T) {
	chain := []model.Process{
		{PID: 1, Command: "systemd"},
		{PID: cronPID, Command: "supervisord", Cmdline: "/usr/bin/python3 /usr/bin/supervisord -n"},
		{PID: jobPID, Command: "worker", Cmdline: "/srv/worker", WorkingDir: "/"},
	}
	for _, w := range Warnings(chain, 0, model.SourceSupervisor) {
		if strings.Contains(w, "working directory") {
			t.Errorf("unexpected warning %q", w)
		}
	}
}
