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
		{"", "", "backup", `log show --last 1h --predicate 'process == "backup"'`},
		{"", "", "", ""},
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
