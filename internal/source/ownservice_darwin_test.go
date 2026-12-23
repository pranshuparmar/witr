//go:build darwin

package source

import (
	"testing"

	"github.com/pranshuparmar/witr/pkg/model"
)

// A launchd job's own wrapper leaves the source to launchd (#280). launchd is
// asked only about a shell it started, so an orphan it adopted, which has no
// job, and a Terminal shell, which it never asks about, stay shells.
func TestDetectShellLaunchdWrapper(t *testing.T) {
	defer func(orig func(int) bool) { launchdJob = orig }(launchdJob)
	var asked []int
	launchdJob = func(pid int) bool {
		asked = append(asked, pid)
		return pid == 10
	}
	launchd := model.Process{PID: 1, Command: "launchd"}
	tests := []struct {
		name      string
		chain     []model.Process
		wantShell string
		wantAsked []int
	}{
		{"job's sh", []model.Process{launchd,
			{PID: 10, PPID: 1, Command: "bash", Cmdline: "/bin/sh -c /bin/sleep 602; :"},
			{PID: 11, PPID: 10, Command: "sleep"}}, "", []int{10}},
		{"job's node workers", []model.Process{launchd,
			{PID: 10, PPID: 1, Command: "node", Cmdline: "node server.js"},
			{PID: 11, PPID: 10, Command: "node", Cmdline: "node worker.js"}}, "", []int{10}},
		{"job's program running sh -c", []model.Process{launchd,
			{PID: 10, PPID: 1, Command: "postgres", NoTerminal: true},
			{PID: 11, PPID: 10, Command: "sh", NoTerminal: true},
			{PID: 12, PPID: 11, Command: "sleep", NoTerminal: true}}, "", []int{10}},
		{"program in a terminal running sh -c", []model.Process{launchd,
			{PID: 10, PPID: 1, Command: "ttyd", NoTerminal: true},
			{PID: 11, PPID: 10, Command: "zsh"},
			{PID: 12, PPID: 11, Command: "sleep"}}, "zsh", nil},
		{"orphan launchd adopted", []model.Process{launchd,
			{PID: 20, PPID: 1, Command: "sh", Cmdline: "/bin/sh -c sleep 603"},
			{PID: 21, PPID: 20, Command: "sleep"}}, "sh", []int{20}},
		{"orphan marked as such", []model.Process{launchd,
			{PID: 10, PPID: 1, Command: "sh", ParentExited: true},
			{PID: 21, PPID: 10, Command: "sleep"}}, "sh", nil},
		{"Terminal shell", []model.Process{launchd,
			{PID: 30, PPID: 1, Command: "Terminal"},
			{PID: 31, PPID: 30, Command: "login"},
			{PID: 32, PPID: 31, Command: "zsh"},
			{PID: 33, PPID: 32, Command: "sleep"}}, "zsh", nil},
	}
	for _, tt := range tests {
		asked = nil
		src := detectShell(tt.chain)
		switch {
		case tt.wantShell == "" && src != nil:
			t.Errorf("%s: source %+v, want none (launchd's)", tt.name, *src)
		case tt.wantShell != "" && (src == nil || src.Name != tt.wantShell):
			t.Errorf("%s: source %+v, want %s (shell)", tt.name, src, tt.wantShell)
		}
		if len(asked) != len(tt.wantAsked) || len(asked) > 0 && asked[0] != tt.wantAsked[0] {
			t.Errorf("%s: asked launchd about %v, want %v", tt.name, asked, tt.wantAsked)
		}
	}
}
