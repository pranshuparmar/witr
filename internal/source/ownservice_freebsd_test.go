//go:build freebsd

package source

import (
	"testing"

	"github.com/pranshuparmar/witr/pkg/model"
)

// An rc.d service's own wrapper leaves the source to rc.d (#280), whether its
// pidfile names the wrapper or the daemon(8) that runs it (daemon -P).
func TestDetectShellRcWrapper(t *testing.T) {
	initProc := model.Process{PID: 1, Command: "init"}
	tests := []struct {
		name      string
		chain     []model.Process
		wantShell string
	}{
		{"pidfile names the script", []model.Process{initProc,
			{PID: 10, PPID: 1, Command: "sh", Cmdline: "/bin/sh /usr/local/libexec/app.sh", Service: "app"},
			{PID: 11, PPID: 10, Command: "sleep"}}, ""},
		{"pidfile names daemon(8)", []model.Process{initProc,
			{PID: 10, PPID: 1, Command: "daemon", Exe: "/usr/sbin/daemon", Service: "app"},
			{PID: 11, PPID: 10, Command: "sh", Cmdline: "/bin/sh /usr/local/libexec/app.sh"},
			{PID: 12, PPID: 11, Command: "sleep"}}, ""},
		{"daemon(8) of no service", []model.Process{initProc,
			{PID: 10, PPID: 1, Command: "daemon", Exe: "/usr/sbin/daemon"},
			{PID: 11, PPID: 10, Command: "sh"},
			{PID: 12, PPID: 11, Command: "sleep"}}, "sh"},
		{"service's program running sh -c", []model.Process{initProc,
			{PID: 10, PPID: 1, Command: "postgres", Service: "postgresql", NoTerminal: true},
			{PID: 11, PPID: 10, Command: "sh", NoTerminal: true},
			{PID: 12, PPID: 11, Command: "cp", NoTerminal: true}}, ""},
		{"service's web terminal", []model.Process{initProc,
			{PID: 10, PPID: 1, Command: "ttyd", Service: "ttyd", NoTerminal: true},
			{PID: 11, PPID: 10, Command: "sh"},
			{PID: 12, PPID: 11, Command: "sleep"}}, "sh"},
		{"login shell", []model.Process{initProc,
			{PID: 10, PPID: 1, Command: "login"},
			{PID: 11, PPID: 10, Command: "sh"},
			{PID: 12, PPID: 11, Command: "sleep"}}, "sh"},
		{"script rc.d ran with &", []model.Process{initProc,
			{PID: 10, PPID: 1, Command: "sh", Cmdline: "sh /usr/local/libexec/app.sh", Service: "app", ParentExited: true},
			{PID: 11, PPID: 10, Command: "sleep"}}, ""},
		// mysql-server: daemon -c -f became mysqld_safe; the pidfile names
		// mysqld below it.
		{"pidfile names the program below", []model.Process{initProc,
			{PID: 10, PPID: 1, Command: "sh", Cmdline: "/bin/sh /usr/local/bin/mysqld_safe --basedir=/usr/local"},
			{PID: 11, PPID: 10, Command: "mysqld", Service: "mysql-server"}}, ""},
		{"wrapper run from a terminal", []model.Process{initProc,
			{PID: 9, PPID: 1, Command: "sshd"},
			{PID: 10, PPID: 9, Command: "sh", Cmdline: "/bin/sh /usr/local/bin/mysqld_safe"},
			{PID: 11, PPID: 10, Command: "mysqld", Service: "mysql-server"}}, "sh"},
		{"nohup job adopted by init", []model.Process{initProc,
			{PID: 10, PPID: 1, Command: "sh", ParentExited: true},
			{PID: 11, PPID: 10, Command: "sleep"}}, "sh"},
	}
	// A jail hides init, so there each chain starts at init's child.
	for _, tt := range tests {
		tt.name, tt.chain = tt.name+", in a jail", tt.chain[1:]
		tests = append(tests, tt)
	}
	for _, tt := range tests {
		src := detectShell(tt.chain)
		switch {
		case tt.wantShell == "" && src != nil:
			t.Errorf("%s: source %+v, want none (rc.d's)", tt.name, *src)
		case tt.wantShell != "" && (src == nil || src.Name != tt.wantShell):
			t.Errorf("%s: source %+v, want %s (shell)", tt.name, src, tt.wantShell)
		}
	}
}
