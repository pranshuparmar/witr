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
		{"service program running sh -c", []model.Process{systemd,
			{PID: 10, PPID: 1, Command: "myapp", Service: app},
			{PID: 11, PPID: 10, Command: "sh", Service: app},
			{PID: 12, PPID: 11, Command: "sleep", Service: app}}, "sh"},
	}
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
