package source

import (
	"strings"
	"testing"

	"github.com/pranshuparmar/witr/pkg/model"
)

// A process whose starter exited but whose session's leader still runs was
// started from there, so its source is found above the gap as in any chain.
// Without the leader, the same process is of unknown origin.
func TestDetectThroughSessionLeader(t *testing.T) {
	top := model.Process{PID: 1, Command: "init"}
	app := model.Process{PID: 900300, PPID: 1, Command: "vite", ParentExited: true, SessionLeader: 900100}
	for _, tt := range []struct {
		name  string
		chain []model.Process
		want  model.SourceType
		as    string
	}{
		{"a terminal's shell", []model.Process{top,
			{PID: 900090, PPID: 1, Command: "xterm"},
			{PID: 900100, PPID: 900090, Command: "bash"}, app}, model.SourceShell, "bash"},
		{"ssh", []model.Process{top,
			{PID: 900080, PPID: 1, Command: "sshd"},
			{PID: 900100, PPID: 900080, Command: "bash"}, app}, model.SourceSSH, "sshd"},
		{"cron", []model.Process{top,
			{PID: 900080, PPID: 1, Command: "cron"},
			{PID: 900100, PPID: 900080, Command: "sh"}, app}, model.SourceCron, "cron"},
		{"what it started", []model.Process{top,
			{PID: 900090, PPID: 1, Command: "xterm"},
			{PID: 900100, PPID: 900090, Command: "bash"}, app,
			{PID: 900301, PPID: 900300, Command: "esbuild"}}, model.SourceShell, "bash"},
	} {
		src := Detect(tt.chain)
		if src.Type != tt.want || !strings.HasPrefix(src.Name, tt.as) && tt.want != model.SourceSSH {
			t.Errorf("%s: source is %+v, want %s (%s)", tt.name, src, tt.as, tt.want)
		}
		if w := Warnings(tt.chain, 0); len(w) != 0 {
			t.Errorf("%s: warnings %q, want none", tt.name, w)
		}
	}

	// The leader is an orphan of its own: the gap that matters is above it.
	chain := []model.Process{top, {PID: 900100, PPID: 1, Command: "relay", ParentExited: true}, app}
	src := Detect(chain)
	switch src.Type {
	case model.SourceInit:
		if !strings.HasPrefix(src.Description, "relay (pid 900100) was adopted by init") {
			t.Errorf("an orphaned leader: source is %+v, want init to have adopted the leader", src)
		}
	case model.SourceUnknown: // where this machine's PID 1 is systemd
		if !strings.HasPrefix(src.Description, "The process that started relay (pid 900100) has exited") {
			t.Errorf("an orphaned leader: source is %+v, want the leader's starter gone", src)
		}
	default:
		t.Errorf("an orphaned leader: source is %+v, want init or unknown", src)
	}
	chain = chain[1:]
	chain[0].PPID = 900099
	src = Detect(chain)
	if src.Type != model.SourceUnknown || src.Description != "The process (pid 900099) that started relay (pid 900100) has exited" {
		t.Errorf("an orphaned leader with nothing above it: source is %+v", src)
	}
	if w := Warnings(chain, 0); len(w) != 1 || !strings.Contains(w[0], "relay (pid 900100)") {
		t.Errorf("an orphaned leader with nothing above it: warnings %q", w)
	}
}
