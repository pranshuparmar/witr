package source

import (
	"strings"
	"testing"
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
