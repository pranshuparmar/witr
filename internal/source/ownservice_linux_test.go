//go:build linux

package source

import (
	"testing"

	"github.com/pranshuparmar/witr/pkg/model"
)

// A service's own wrapper script or interpreter leaves the source to systemd
// (#280); a shell a user runs in a terminal, tmux or a login session stays
// the shell's, wherever they run (#4).
func TestDetectShellServiceWrapper(t *testing.T) {
	defer func(f func(model.Process) int) { unitMainPID = f }(unitMainPID)
	// The services' main processes, as systemd tracks them: the forking
	// service's script, and code-server's node for the nohup job.
	unitMainPID = func(p model.Process) int {
		if p.Service == "forking.service" {
			return 20
		}
		return 10
	}
	systemd := model.Process{PID: 1, Command: "systemd"}
	user := model.Process{PID: 900, PPID: 1, Command: "systemd", Cmdline: "/usr/lib/systemd/systemd --user"}
	const app = "app.service"
	tests := []struct {
		name      string
		chain     []model.Process
		wantShell string
	}{
		{"sh -c", []model.Process{systemd,
			{PID: 10, PPID: 1, Command: "sh", Cmdline: "/bin/sh -c sleep 600; :", Service: app},
			{PID: 11, PPID: 10, Command: "sleep", Service: app}}, ""},
		{"bash script.sh", []model.Process{systemd,
			{PID: 10, PPID: 1, Command: "bash", Cmdline: "/bin/bash /srv/start.sh", Service: app},
			{PID: 11, PPID: 10, Command: "sleep", Service: app}}, ""},
		{"#! shell script running node", []model.Process{systemd,
			{PID: 10, PPID: 1, Command: "start.sh", Cmdline: "/bin/sh /srv/start.sh", Service: app},
			{PID: 11, PPID: 10, Command: "node", Cmdline: "node server.js", Service: app},
			{PID: 12, PPID: 11, Command: "node", Cmdline: "node worker.js", Service: app}}, ""},
		{"npm start", []model.Process{systemd,
			{PID: 10, PPID: 1, Command: "npm", Cmdline: "npm start", Service: app},
			{PID: 11, PPID: 10, Command: "sh", Cmdline: "sh -c node server.js", Service: app},
			{PID: 12, PPID: 11, Command: "node", Service: app}}, ""},
		{"user service", []model.Process{systemd, user,
			{PID: 10, PPID: 900, Command: "python3", Cmdline: "python3 /srv/app.py", Service: app},
			{PID: 11, PPID: 10, Command: "ffmpeg", Service: app}}, ""},

		{"tmux.service", []model.Process{systemd, user,
			{PID: 10, PPID: 900, Command: "tmux: server", Service: "tmux.service"},
			{PID: 11, PPID: 10, Command: "zsh", Service: "tmux.service"},
			{PID: 12, PPID: 11, Command: "sleep", Service: "tmux.service"}}, "zsh"},
		{"kitty at login", []model.Process{systemd, user,
			{PID: 10, PPID: 900, Command: "kitty", Service: "app-kitty@autostart.service"},
			{PID: 11, PPID: 10, Command: "zsh", Service: "app-kitty@autostart.service"},
			{PID: 12, PPID: 11, Command: "sleep", Service: "app-kitty@autostart.service"}}, "zsh"},
		{"kitty running a program", []model.Process{systemd, user,
			{PID: 10, PPID: 900, Command: "kitty", Service: "app-kitty@autostart.service"},
			{PID: 11, PPID: 10, Command: "htop", Service: "app-kitty@autostart.service"}}, "kitty"},
		{"Terminator, a Python #! script", []model.Process{systemd, user,
			{PID: 10, PPID: 900, Command: "terminator", Cmdline: "/usr/bin/python3 /usr/bin/terminator", Service: "app-terminator.service"},
			{PID: 11, PPID: 10, Command: "bash", Service: "app-terminator.service"},
			{PID: 12, PPID: 11, Command: "sleep", Service: "app-terminator.service"}}, "bash"},
		{"login session", []model.Process{systemd,
			{PID: 10, PPID: 1, Command: "bash"},
			{PID: 11, PPID: 10, Command: "sleep"}}, "bash"},
		{"nohup job adopted by systemd", []model.Process{systemd,
			{PID: 15, PPID: 1, Command: "sh", Service: app, ParentExited: true},
			{PID: 16, PPID: 15, Command: "sleep", Service: app}}, "sh"},
		{"a Type=forking service's script, run with &", []model.Process{systemd,
			{PID: 20, PPID: 1, Command: "sh", Cmdline: "sh /srv/wrap.sh", Service: "forking.service", ParentExited: true},
			{PID: 21, PPID: 20, Command: "sleep", Service: "forking.service"}}, ""},
		{"terminal in code-server", []model.Process{systemd,
			{PID: 10, PPID: 1, Command: "node", Cmdline: "node /usr/lib/code-server", Service: app, Session: 10},
			{PID: 11, PPID: 10, Command: "bash", Service: app, Session: 11},
			{PID: 12, PPID: 11, Command: "sleep", Service: app, Session: 11}}, "bash"},
		{"service program's shell, with a terminal or not known", []model.Process{systemd,
			{PID: 10, PPID: 1, Command: "myapp", Service: app},
			{PID: 11, PPID: 10, Command: "sh", Service: app},
			{PID: 12, PPID: 11, Command: "sleep", Service: app}}, "sh"},
		{"service program running sh -c", noTerminal(systemd,
			model.Process{PID: 10, PPID: 1, Command: "postgres", Service: app},
			model.Process{PID: 11, PPID: 10, Command: "postgres", Service: app},
			model.Process{PID: 12, PPID: 11, Command: "sh", Cmdline: "sh -c cp a b", Service: app},
			model.Process{PID: 13, PPID: 12, Command: "cp", Service: app}), ""},
		{"service program running python3 through sh", noTerminal(systemd, user,
			model.Process{PID: 10, PPID: 900, Command: "runner", Service: app},
			model.Process{PID: 11, PPID: 10, Command: "sh", Service: app, Session: 11},
			model.Process{PID: 12, PPID: 11, Command: "python3", Service: app, Session: 11},
			model.Process{PID: 13, PPID: 12, Command: "sleep", Service: app, Session: 11}), ""},
		{"a Type=forking service's program running sh -c", noTerminal(systemd,
			model.Process{PID: 20, PPID: 1, Command: "daemon", Service: "forking.service", ParentExited: true},
			model.Process{PID: 21, PPID: 20, Command: "sh", Service: "forking.service"},
			model.Process{PID: 22, PPID: 21, Command: "sleep", Service: "forking.service"}), ""},
		{"a program systemd only adopted running sh -c", noTerminal(systemd,
			model.Process{PID: 15, PPID: 1, Command: "daemon", Service: app, ParentExited: true},
			model.Process{PID: 16, PPID: 15, Command: "sh", Service: app},
			model.Process{PID: 17, PPID: 16, Command: "sleep", Service: app}), "sh"},
		{"node running sh -c in a session of its own", noTerminal(systemd,
			model.Process{PID: 10, PPID: 1, Command: "node", Service: app, Session: 10},
			model.Process{PID: 11, PPID: 10, Command: "sh", Service: app, Session: 11},
			model.Process{PID: 12, PPID: 11, Command: "sleep", Service: app, Session: 11}), ""},
		{"a command typed in a service's web terminal", []model.Process{systemd,
			{PID: 10, PPID: 1, Command: "ttyd", Service: app, NoTerminal: true},
			{PID: 11, PPID: 10, Command: "bash", Service: app},
			{PID: 12, PPID: 11, Command: "setsid", Service: app},
			{PID: 13, PPID: 12, Command: "sh", Service: app, NoTerminal: true},
			{PID: 14, PPID: 13, Command: "sleep", Service: app, NoTerminal: true}}, "sh"},
		{"an at job in a session of its own", noTerminal(systemd,
			model.Process{PID: 10, PPID: 1, Command: "atd", Service: "atd.service"},
			model.Process{PID: 11, PPID: 10, Command: "sh"},
			model.Process{PID: 12, PPID: 11, Command: "sleep"}), "sh"},
		{"tmux run-shell", noTerminal(systemd, user,
			model.Process{PID: 10, PPID: 900, Command: "tmux: server", Service: "tmux.service"},
			model.Process{PID: 11, PPID: 10, Command: "sh", Service: "tmux.service"},
			model.Process{PID: 12, PPID: 11, Command: "sleep", Service: "tmux.service"}), "sh"},
		{"an editor's task", noTerminal(systemd, user,
			model.Process{PID: 10, PPID: 900, Command: "code", Service: "app-code@1.service"},
			model.Process{PID: 11, PPID: 10, Command: "sh", Service: "app-code@1.service"},
			model.Process{PID: 12, PPID: 11, Command: "make", Service: "app-code@1.service"},
			model.Process{PID: 13, PPID: 12, Command: "cc", Service: "app-code@1.service"}), "make"},
	}
	// Where hidepid hides systemd, each chain starts at systemd's child.
	for _, tt := range tests {
		tt.name, tt.chain = tt.name+", PID 1 hidden", tt.chain[1:]
		tests = append(tests, tt)
	}
	// It hides a user's own systemd too, and cron.
	tests = append(tests, []struct {
		name      string
		chain     []model.Process
		wantShell string
	}{
		{"user service, its manager hidden", []model.Process{
			{PID: 10, PPID: 900, Command: "sh", Cmdline: "sh /srv/app.sh", Service: app},
			{PID: 11, PPID: 10, Command: "sleep", Service: app}}, ""},
		{"cron job, cron hidden", []model.Process{
			{PID: 30, PPID: 900, Command: "sh", Cmdline: "sh -c backup", Service: "cron.service"},
			{PID: 31, PPID: 30, Command: "backup", Service: "cron.service"}}, "sh"},
	}...)
	for _, tt := range tests {
		src := detectShell(tt.chain)
		switch {
		case tt.wantShell == "" && src != nil:
			t.Errorf("%s: source %+v, want none (systemd's)", tt.name, *src)
		case tt.wantShell != "" && (src == nil || src.Name != tt.wantShell):
			t.Errorf("%s: source %+v, want %s (shell)", tt.name, src, tt.wantShell)
		}
	}
}

// noTerminal is chain with no process in a terminal.
func noTerminal(chain ...model.Process) []model.Process {
	for i := range chain {
		chain[i].NoTerminal = true
	}
	return chain
}
