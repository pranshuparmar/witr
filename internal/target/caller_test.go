package target

import (
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/pranshuparmar/witr/pkg/model"
)

func TestSplitCallerChain(t *testing.T) {
	chain := func(cmds ...string) []model.Process {
		var out []model.Process
		for i, c := range cmds {
			pid := (i + 1) * 10
			if i == 0 {
				pid = 1
			}
			c, orphan := strings.CutPrefix(c, "?")
			out = append(out, model.Process{PID: pid, Command: c, ParentExited: orphan})
		}
		return out
	}
	tests := []struct {
		name           string
		chain          []model.Process
		self           int
		skip, nameOnly []int
	}{
		{"sudo from a shell over ssh", chain("systemd", "sshd", "bash", "sudo", "witr"), 50, []int{50, 40, 30}, []int{1, 20}},
		{"macOS Terminal login shell", chain("launchd", "Terminal", "login", "-zsh", "witr"), 50, []int{50, 40}, []int{1, 20, 30}},
		{"Windows Terminal", chain("wininit.exe", "explorer.exe", "WindowsTerminal.exe", "pwsh.exe", "witr.exe"), 50, []int{50, 40}, []int{1, 20, 30}},
		{"PID 1 is a shell", chain("sh", "witr"), 20, []int{20}, []int{1}},
		{"a shell above a program", chain("systemd", "bash", "python3", "witr"), 40, []int{40}, []int{1, 20, 30}},
		{"tmux", chain("systemd", "tmux: server", "bash", "env", "witr"), 50, []int{50, 40, 30}, []int{1, 20}},
		{"a script whose starter exited", chain("systemd", "bash", "?sh", "witr"), 40, []int{40, 30}, []int{1, 20}},
		{"witr's own starter exited", chain("systemd", "bash", "?witr"), 30, []int{30}, []int{1, 20}},
		{"go run", chain("launchd", "-zsh", "go", "witr"), 40, []int{40, 30, 20}, []int{1}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			skip, nameOnly := splitCallerChain(tt.chain, tt.self)
			if got := slices.Sorted(maps.Keys(skip)); !slices.Equal(got, slices.Sorted(slices.Values(tt.skip))) {
				t.Errorf("skip = %v, want %v", got, tt.skip)
			}
			if got := slices.Sorted(maps.Keys(nameOnly)); !slices.Equal(got, slices.Sorted(slices.Values(tt.nameOnly))) {
				t.Errorf("nameOnly = %v, want %v", got, tt.nameOnly)
			}
		})
	}
}

// The Xonsh that witr runs from is left out where its process is named after
// Python too; another Python script isn't.
func TestSplitCallerChainXonsh(t *testing.T) {
	for cmdline, want := range map[string]bool{
		"/usr/local/bin/python3.12 /usr/local/bin/xonsh": true,
		"python3 -m xonsh":                    true,
		"xonsh --no-rc":                       true, // Homebrew's, which renames itself
		"python3: xonsh --no-rc (python3.12)": true, // the same on FreeBSD
		"python3 /srv/app.py xonsh":           false,
		"/usr/local/bin/python3.12 /srv/app":  false,
	} {
		skip, nameOnly := splitCallerChain([]model.Process{
			{PID: 1, Command: "launchd"},
			{PID: 20, Command: "python3.12", Cmdline: cmdline},
			{PID: 30, Command: "witr"},
		}, 30)
		if skip[20] != want || nameOnly[20] == want {
			t.Errorf("witr run by %q: left out %v, want %v", cmdline, skip[20], want)
		}
	}
}

func TestProgramName(t *testing.T) {
	for in, want := range map[string]string{
		"bash": "bash", "-zsh": "zsh", "/bin/sh": "sh", `C:\Windows\System32\cmd.exe`: "cmd",
		"PWSH.EXE": "pwsh", " sudo ": "sudo", "tmux: server": "tmux: server",
	} {
		if got := programName(in); got != want {
			t.Errorf("programName(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestUntruncated(t *testing.T) {
	tests := []struct {
		comm, argv0 string
		max         int
		want        string
	}{
		{"nginx", "nginx: master process", 15, "nginx"},
		{"containerd-shim", "/usr/bin/containerd-shim-runc-v2", 15, "containerd-shim-runc-v2"},
		{"containerd-shim", "containerd-shim-runc-v2", 15, "containerd-shim-runc-v2"},
		{"kube-controller", "/usr/bin/python3", 15, "kube-controller"},
		{"witre2e-longname-ov", "/tmp/x/witre2e-longname-over19", 19, "witre2e-longname-over19"},
		{"witre2e-longname", "/tmp/x/witre2e-longname-over19", 19, "witre2e-longname"},
	}
	for _, tt := range tests {
		if got := untruncated(tt.comm, tt.argv0, tt.max); got != tt.want {
			t.Errorf("untruncated(%q, %q, %d) = %q, want %q", tt.comm, tt.argv0, tt.max, got, tt.want)
		}
	}
}
