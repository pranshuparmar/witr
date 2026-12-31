package source

import (
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/pranshuparmar/witr/pkg/model"
)

func TestDetectShellWindowsCaseInsensitive(t *testing.T) {
	// Windows reports the shell with mixed casing (e.g. "Explorer.EXE"). Shell
	// detection must be case-insensitive, otherwise desktop-launched apps fall
	// through to SourceUnknown and pick up a spurious no-supervisor warning.
	for _, shell := range []string{"Explorer.EXE", "cmd.EXE", "PowerShell.exe"} {
		ancestry := []model.Process{
			{PID: 100, Command: shell},
			{PID: 200, PPID: 100, Command: "Claude.exe"},
		}
		if got := Detect(ancestry).Type; got != model.SourceShell {
			t.Errorf("Detect with %q ancestor = %v; want SourceShell", shell, got)
		}
		if slices.Contains(Warnings(ancestry, 0), "No known supervisor or service manager detected") {
			t.Errorf("%q ancestor should not raise the no-supervisor warning", shell)
		}
	}
}

// R3: macOS's framework Python (Apple's /usr/bin/python3, python.org's and
// Homebrew's) runs as "Python", the same tool Linux and FreeBSD name python3:
// what it starts is credited to it there too, even when what started Python
// itself has exited.
func TestDetectShellToolNameCaseInsensitive(t *testing.T) {
	for _, tool := range []string{"Python", "python3.12", "Node", "Ruby"} {
		ancestry := []model.Process{
			{PID: 1, Command: "launchd"},
			{PID: 100, PPID: 1, Command: tool, ParentExited: true},
			{PID: 200, PPID: 100, Command: "sleep"},
		}
		src := Detect(ancestry)
		if src.Type != model.SourceShell || src.Name != tool {
			t.Errorf("Detect under %q = %+v; want %q as a shell source", tool, src, tool)
		}
		if w := Warnings(ancestry, 0); slices.ContainsFunc(w, func(s string) bool { return strings.Contains(s, "can't be traced") }) {
			t.Errorf("under %q: warnings %q say the cause can't be traced", tool, w)
		}
	}
}

func TestDetectShellMultiplexerWithoutShell(t *testing.T) {
	// `tmux new -d cmd` runs cmd straight from the tmux server.
	for _, server := range []string{"tmux: server", "tmux", "SCREEN"} {
		ancestry := []model.Process{
			{PID: 1, Command: "systemd"},
			{PID: 50, PPID: 1, Command: server},
			{PID: 60, PPID: 50, Command: "job"},
		}
		src := Detect(ancestry)
		if src.Type != model.SourceShell || (src.Name != "tmux" && src.Name != "screen") || !strings.Contains(src.Description, "session") {
			t.Errorf("Detect under %q = %+v; want the multiplexer as a shell source", server, src)
		}
	}
}

// At the top of a chain nothing adopted the process, so the description
// doesn't claim anything did.
func TestDetectOrphanAtTopOfChain(t *testing.T) {
	src := Detect([]model.Process{{PID: 28220, PPID: 7404, Command: "app", ParentExited: true}})
	if want := "The process that started it (pid 7404) has exited"; src.Description != want {
		t.Errorf("description = %q, want %q", src.Description, want)
	}
}

func TestDetectWindowsSystemKernel(t *testing.T) {
	// A process rooted at the Windows System process (PID 4) is a kernel/system
	// process, not an unsupervised one. It must resolve to an init source and
	// must not raise the no-supervisor warning (the Memory Compression false
	// positive).
	ancestry := []model.Process{
		{PID: 4, Command: "System"},
		{PID: 4108, PPID: 4, Command: "Memory Compression"},
	}
	if got := Detect(ancestry).Type; got != model.SourceInit {
		t.Errorf("Detect with System (pid 4) root = %v; want SourceInit", got)
	}
	if slices.Contains(Warnings(ancestry, 0), "No known supervisor or service manager detected") {
		t.Errorf("System-rooted process should not raise the no-supervisor warning")
	}
}

func TestWarningsDetectsLDPreload(t *testing.T) {
	defer func(orig string) { envGOOS = orig }(envGOOS)
	envGOOS = "linux"
	p := []model.Process{
		{PID: 999999, Command: "pm2", Cmdline: "pm2"},
		{
			PID:        123,
			Command:    "bash",
			StartedAt:  time.Now(),
			User:       "bob",
			WorkingDir: "/home/bob",
			Env:        []string{"LD_PRELOAD=/tmp/libhack.so"},
		},
	}

	warnings := Warnings(p, 0)
	if !slices.Contains(warnings, "Process sets LD_PRELOAD (potential library injection)") {
		t.Fatalf("expected LD_PRELOAD warning, got: %v", warnings)
	}
}

func TestWarningsDetectsDYLDVars(t *testing.T) {
	defer func(orig string) { envGOOS = orig }(envGOOS)
	envGOOS = "darwin"
	p := []model.Process{
		{PID: 999999, Command: "pm2", Cmdline: "pm2"},
		{
			PID:        123,
			Command:    "zsh",
			StartedAt:  time.Now(),
			User:       "bob",
			WorkingDir: "/home/bob",
			Env: []string{
				"DYLD_LIBRARY_PATH=/tmp",
				"DYLD_INSERT_LIBRARIES=/tmp/inject.dylib",
			},
		},
	}

	warnings := Warnings(p, 0)
	want := "Process sets DYLD_* variables (potential library injection): DYLD_INSERT_LIBRARIES, DYLD_LIBRARY_PATH"
	if !slices.Contains(warnings, want) {
		t.Fatalf("expected DYLD warning %q, got: %v", want, warnings)
	}
}

func TestWarningsIgnoresEmptyPreloadVars(t *testing.T) {
	p := []model.Process{
		{PID: 999999, Command: "pm2", Cmdline: "pm2"},
		{
			PID:        123,
			Command:    "zsh",
			StartedAt:  time.Now(),
			User:       "bob",
			WorkingDir: "/home/bob",
			Env: []string{
				"LD_PRELOAD=",
				"DYLD_INSERT_LIBRARIES=",
			},
		},
	}

	warnings := Warnings(p, 0)
	if slices.Contains(warnings, "Process sets LD_PRELOAD (potential library injection)") {
		t.Fatalf("did not expect LD_PRELOAD warning, got: %v", warnings)
	}
	if slices.Contains(warnings, "Process sets DYLD_* variables (potential library injection): DYLD_INSERT_LIBRARIES") {
		t.Fatalf("did not expect DYLD warning, got: %v", warnings)
	}
}

// checks if the order of env vars warnings are deterministic
func FuzzEnvSuspiciousWarningsDeterministic(f *testing.F) {
	f.Add("LD_PRELOAD=/tmp/lib.so")
	f.Add("DYLD_LIBRARY_PATH=/tmp\nDYLD_INSERT_LIBRARIES=/tmp/inject.dylib")
	f.Add("DYLD_LIBRARY_PATH=\nLD_PRELOAD=")
	f.Add("")

	f.Fuzz(func(t *testing.T, input string) {
		parts := strings.Split(input, "\n")
		if len(parts) > 50 {
			parts = parts[:50]
		}
		for i := range parts {
			if len(parts[i]) > 200 {
				parts[i] = parts[i][:200]
			}
		}

		w1 := envSuspiciousWarnings(parts)
		w2 := envSuspiciousWarnings(parts)
		if !slices.Equal(w1, w2) {
			t.Fatalf("expected deterministic output, got %v vs %v", w1, w2)
		}
	})
}

func TestEnvSuspiciousWarnings(t *testing.T) {
	defer func(orig string) { envGOOS = orig }(envGOOS)
	tests := []struct {
		name string
		goos string
		env  []string
		want []string
	}{
		{
			name: "LD_PRELOAD",
			goos: "linux",
			env:  []string{"LD_PRELOAD=/tmp/libhack.so"},
			want: []string{"Process sets LD_PRELOAD (potential library injection)"},
		},
		{
			name: "LD_PRELOAD on FreeBSD",
			goos: "freebsd",
			env:  []string{"LD_PRELOAD=/tmp/libhack.so"},
			want: []string{"Process sets LD_PRELOAD (potential library injection)"},
		},
		{
			name: "LD_PRELOAD is inert on macOS and Windows",
			goos: "darwin",
			env:  []string{"LD_PRELOAD=/tmp/libhack.so"},
			want: nil,
		},
		{
			name: "nothing on Windows",
			goos: "windows",
			env:  []string{"LD_PRELOAD=/tmp/libhack.so", "DYLD_INSERT_LIBRARIES=/tmp/inject.dylib"},
			want: nil,
		},
		{
			name: "DYLD is inert on Linux",
			goos: "linux",
			env:  []string{"DYLD_INSERT_LIBRARIES=/tmp/inject.dylib"},
			want: nil,
		},
		{
			name: "DYLD keys sorted and deduped",
			goos: "darwin",
			env: []string{
				"DYLD_LIBRARY_PATH=/tmp",
				"DYLD_INSERT_LIBRARIES=/tmp/inject.dylib",
				"DYLD_LIBRARY_PATH=/tmp", // dup
			},
			want: []string{
				"Process sets DYLD_* variables (potential library injection): DYLD_INSERT_LIBRARIES, DYLD_LIBRARY_PATH",
			},
		},
		{
			name: "ignores empty values (current behavior)",
			goos: "linux",
			env:  []string{"LD_PRELOAD=", "DYLD_INSERT_LIBRARIES="},
			want: nil,
		},
		{
			name: "value with '=' still counts",
			goos: "linux",
			env:  []string{"LD_PRELOAD=a=b"},
			want: []string{"Process sets LD_PRELOAD (potential library injection)"},
		},
		{
			name: "no '=' ignored",
			goos: "linux",
			env:  []string{"LD_PRELOAD"},
			want: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			envGOOS = tt.goos
			got := envSuspiciousWarnings(tt.env)
			if !slices.Equal(got, tt.want) {
				t.Fatalf("got %v, want %v", got, tt.want)
			}
		})
	}
}

// attempts to cause a panic when checking for env vars
func FuzzWarningsNoPanic(f *testing.F) {
	f.Add("LD_PRELOAD=/tmp/lib.so")
	f.Add("DYLD_INSERT_LIBRARIES=/tmp/inject.dylib")
	f.Add("NOT_AN_ENV")

	f.Fuzz(func(t *testing.T, entry string) {
		if len(entry) > 2000 {
			entry = entry[:2000]
		}
		p := []model.Process{
			{
				PID:        123,
				Command:    "test",
				Cmdline:    "test",
				StartedAt:  time.Now(),
				User:       "bob",
				WorkingDir: "/home/bob",
				Env:        []string{entry},
			},
		}

		_ = Warnings(p, 0)
	})
}

func TestWarningsDetectsDeletedExecutable(t *testing.T) {
	p := []model.Process{
		{
			PID:        123,
			Command:    "nginx",
			StartedAt:  time.Now(),
			ExeDeleted: true,
		},
	}

	warnings := Warnings(p, 0)
	want := "Process is running from a deleted binary (potential library injection or pending update)"
	if !slices.Contains(warnings, want) {
		t.Fatalf("expected deleted binary warning, got: %v", warnings)
	}
}

// A container's own warnings and notes: restarts past 5, and no healthcheck
// where the runtime reports health (Docker, Podman).
func TestContainerWarnings(t *testing.T) {
	tests := []struct {
		m           model.ContainerMatch
		want, notes []string
	}{
		{model.ContainerMatch{Runtime: "docker", Health: "healthy", RestartCount: 5}, nil, nil},
		{model.ContainerMatch{Runtime: "podman", RestartCount: 6}, []string{"Container has restarted 6 times"}, []string{"no container healthcheck"}},
		{model.ContainerMatch{Runtime: "crictl"}, nil, nil},
	}
	for _, tc := range tests {
		if got := ContainerWarnings(&tc.m); !slices.Equal(got, tc.want) {
			t.Errorf("ContainerWarnings(%+v) = %v, want %v", tc.m, got, tc.want)
		}
		if got := ContainerNotes(&tc.m); !slices.Equal(got, tc.notes) {
			t.Errorf("ContainerNotes(%+v) = %v, want %v", tc.m, got, tc.notes)
		}
	}
}

// A snap's own systemd service (the lxd daemon) is explained by systemd; a
// snap app started any other way is the snap's.
func TestSnapServiceKeepsSystemd(t *testing.T) {
	defer func(orig func([]model.Process) bool) { inSnapService = orig }(inSnapService)
	chain := []model.Process{{PID: 1, Command: "systemd"}, {PID: 7204, PPID: 1, Command: "lxd", Container: "snap: lxd"}}

	inSnapService = func([]model.Process) bool { return false }
	if src := detectContainer(chain); src == nil || src.Name != "snap" {
		t.Errorf("snap app: source %+v, want the snap", src)
	}
	inSnapService = func(a []model.Process) bool { return a[len(a)-1].PID == 7204 }
	if src := detectContainer(chain); src != nil {
		t.Errorf("snap service: source %+v, want none from containers (systemd's)", src)
	}
	chain[1].Container, chain[1].Env = "", []string{"SNAP_NAME=lxd"}
	if src := detectContainer(chain); src != nil {
		t.Errorf("snap service by its environment: source %+v, want systemd's", src)
	}
}

// A snap's or Flatpak app's environment variables, which every program it
// starts inherits, don't make a process the app's: only the sandbox the
// process reader found (its Container) does.
func TestInheritedSandboxVariables(t *testing.T) {
	shell := model.Process{PID: 300, PPID: 1, Command: "bash"}
	for _, env := range [][]string{{"SNAP_NAME=firefox"}, {"FLATPAK_ID=org.gimp.GIMP"}} {
		chain := []model.Process{{PID: 1, Command: "systemd"}, shell, {PID: 301, PPID: 300, Command: "sleep", Env: env}}
		if src := detectContainer(chain); src != nil {
			t.Errorf("%v alone: source %+v, want none", env, src)
		}
	}
	chain := []model.Process{{PID: 1, Command: "systemd"}, {PID: 301, PPID: 1, Command: "gimp", Container: "flatpak: org.gimp.GIMP"}}
	if src := detectContainer(chain); src == nil || src.Name != "flatpak" {
		t.Errorf("a Flatpak app: source %+v, want flatpak", src)
	}
}

// Shells that run on Unix count with or without ".exe" (Git Bash's bash.exe),
// Windows' own only with it, so a program named cmd or explorer elsewhere
// isn't one.
func TestIsShellExe(t *testing.T) {
	for name, want := range map[string]bool{
		"bash": true, "bash.exe": true, "zsh.exe": true, "sh.exe": true,
		"mksh": true, "nu": true, "nu.exe": true, "elvish": true, "xonsh": true, "pwsh": true, "pwsh.exe": true,
		"cmd.exe": true, "powershell.exe": true, "explorer.exe": true,
		"cmd": false, "explorer": false, "python.exe": false, "bashful.exe": false,
	} {
		if got := isShell(name); got != want {
			t.Errorf("isShell(%q) = %v, want %v", name, got, want)
		}
	}
}

// What a user starts from any of the shells is that shell's, not the
// terminal's or the desktop's above it.
func TestDetectShellNearest(t *testing.T) {
	for _, shell := range []string{"bash", "mksh", "nu", "nu.exe", "elvish", "xonsh", "pwsh"} {
		chain := []model.Process{
			{PID: 100, Command: "explorer.exe"},
			{PID: 200, PPID: 100, Command: "alacritty.exe"},
			{PID: 300, PPID: 200, Command: shell},
			{PID: 400, PPID: 300, Command: "caddy"},
		}
		if src := detectShell(chain); src == nil || src.Name != shell || src.Label != "" {
			t.Errorf("started from %s: got %+v, want the shell %s", shell, src, shell)
		}
	}
}

// Xonsh runs as Python where a script's process isn't named after the script,
// and is the shell there too. Another Python script stays a script, though it
// has a file of that name as an argument.
func TestDetectXonshRunByPython(t *testing.T) {
	for _, tc := range []struct{ command, cmdline, name, label string }{
		{"python3.12", "/usr/local/bin/python3.12 /usr/local/bin/xonsh", "xonsh", ""},
		{"python3.12", "/usr/local/bin/python3.12 -u /usr/local/bin/xonsh --no-rc", "xonsh", ""},
		{"Python", "/Library/Developer/CommandLineTools/Library/Frameworks/Python3.framework/Versions/3.9/Resources/Python.app/Contents/MacOS/Python /Users/me/venv/bin/xonsh --no-rc", "xonsh", ""},
		{"python.exe", "python.exe xonsh.exe", "xonsh", ""},
		{"python3", "python3 -m xonsh", "xonsh", ""},
		{"Python", "xonsh --no-rc", "xonsh", ""},                           // Homebrew's, which renames itself
		{"xonsh --no-rc -", "xonsh --no-rc -c caddy", "xonsh", ""},         // the same on Linux
		{"python3.12", "python3: xonsh --no-rc (python3.12)", "xonsh", ""}, // and on FreeBSD
		{"vim", "vim xonsh", "vim", "editor"},
		{"python3", "python3 /srv/app.py /usr/bin/xonsh", "python3", "script"},
		{"python3", "python3", "python3", "script"},
	} {
		chain := []model.Process{
			{PID: 200, Command: "alacritty"},
			{PID: 300, PPID: 200, Command: tc.command, Cmdline: tc.cmdline},
			{PID: 400, PPID: 300, Command: "caddy"},
		}
		if src := detectShell(chain); src == nil || src.Name != tc.name || src.Label != tc.label {
			t.Errorf("started from %s: got %+v, want %s %q", tc.cmdline, src, tc.name, tc.label)
		}
		if got := shellName(chain[1]); (got != "") != (tc.label == "") {
			t.Errorf("shellName(%s) = %q", tc.cmdline, got)
		}
	}
}

// A server run from a #! script whose process is named after its interpreter
// (FreeBSD, macOS) is the app server, not a tool the user ran.
func TestDetectInterpreterRunningSupervisor(t *testing.T) {
	gunicorn := "/usr/local/bin/python3.12 /usr/local/bin/gunicorn app:app"
	ancestry := []model.Process{
		{PID: 2147483600, PPID: 1, Command: "python3.12", Cmdline: gunicorn},
		{PID: 2147483601, PPID: 2147483600, Command: "python3.12", Cmdline: gunicorn},
	}
	if src := detectShell(ancestry); src != nil {
		t.Errorf("gunicorn's worker: got shell %q", src.Name)
	}
	if src := detectSupervisor(ancestry); src == nil || src.Name != "gunicorn" {
		t.Errorf("gunicorn's worker: got %+v, want supervisor gunicorn", src)
	}
	// gunicorn -D retitles its processes; FreeBSD puts the program's name first.
	for _, title := range []string{"python3.12: gunicorn: master [app:app]", "gunicorn: master [app:app]"} {
		retitled := []model.Process{
			{PID: 2147483600, PPID: 1, Command: "python3.12", Cmdline: title},
			{PID: 2147483601, PPID: 2147483600, Command: "python3.12", Cmdline: strings.Replace(title, "master", "worker", 1)},
		}
		if src := detectShell(retitled); src != nil {
			t.Errorf("%q: got shell %q", title, src.Name)
		}
		if src := detectSupervisor(retitled); src == nil || src.Name != "gunicorn" {
			t.Errorf("%q: got %+v, want supervisor gunicorn", title, src)
		}
	}
	// A script that isn't a server's is still the user's tool.
	ancestry[0].Cmdline = "/usr/local/bin/python3.12 ./build.py"
	if src := detectShell(ancestry); src == nil || src.Name != "python3.12" || src.Label != "script" {
		t.Errorf("a script's child: got %+v, want shell python3.12, a script", src)
	}
}

// A shell source's program that isn't a shell says what it is, for the
// Source line; its type stays shell.
func TestShellLabel(t *testing.T) {
	for base, want := range map[string]string{
		"bash": "", "zsh": "", "pwsh.exe": "", "tmux: server": "", "build.sh": "",
		"python3": "script", "Python": "script", "python3.12": "script", "node": "script", "nodejs": "script", "ruby": "script", "java.exe": "runtime",
		"make": "tool", "npm": "tool", "cargo": "tool", "go": "tool",
		"code": "editor", "nvim": "editor", "Code.exe": "editor",
		"kitty": "terminal", "gnome-terminal-": "terminal",
	} {
		if got := ShellLabel(base); got != want {
			t.Errorf("ShellLabel(%q) = %q, want %q", base, got, want)
		}
	}
}

// R4: when what started one of the target's ancestors exited, not what
// started the target, the description and the warning name that ancestor.
// The target's own case keeps its wording.
func TestOrphanWordingNamesTheAncestor(t *testing.T) {
	above := []model.Process{
		{PID: 1, Command: "launchd"},
		{PID: 100, PPID: 1, Command: "relay", ParentExited: true},
		{PID: 200, PPID: 100, Command: "sleep"},
	}
	own := []model.Process{
		{PID: 1, Command: "launchd"},
		{PID: 200, PPID: 1, Command: "sleep", ParentExited: true},
	}
	initSrc := model.Source{Type: model.SourceInit, Name: "init"}
	for _, tt := range []struct {
		name            string
		chain           []model.Process
		unknown, inited string
		warning         string
	}{
		{"ancestor's parent exited", above,
			"The process that started relay (pid 100) has exited; what remains above relay only adopted it",
			"relay (pid 100) was adopted by init after the process that started it exited",
			"The process that started relay (pid 100) has exited, so what started this process can't be traced"},
		{"target's own parent exited", own,
			orphanedDescription, adoptedByInitDescription,
			"Original parent process has exited, so what started this process can't be traced"},
	} {
		if got := forOrphan(model.Source{}, tt.chain).Description; got != tt.unknown {
			t.Errorf("%s: unknown source description = %q, want %q", tt.name, got, tt.unknown)
		}
		if got := forOrphan(initSrc, tt.chain).Description; got != tt.inited {
			t.Errorf("%s: init source description = %q, want %q", tt.name, got, tt.inited)
		}
		if runtime.GOOS != "windows" { // unknown sources aren't warned about there
			if w := Warnings(tt.chain, 0, model.SourceUnknown); !slices.Contains(w, tt.warning) {
				t.Errorf("%s: warnings = %q, want %q", tt.name, w, tt.warning)
			}
		}
	}
}

// Windows doesn't reparent orphans, so a chain can start at an ancestor whose
// parent exited: that ancestor is named too.
func TestDetectOrphanAncestorAtTopOfChain(t *testing.T) {
	src := Detect([]model.Process{
		{PID: 28220, PPID: 7404, Command: "app", ParentExited: true},
		{PID: 28230, PPID: 28220, Command: "worker"},
	})
	if want := "The process (pid 7404) that started app (pid 28220) has exited"; src.Description != want {
		t.Errorf("description = %q, want %q", src.Description, want)
	}
	src = Detect([]model.Process{
		{PID: 28220, Command: "app", ParentExited: true},
		{PID: 28230, PPID: 28220, Command: "worker"},
	})
	if want := "The process that started app (pid 28220) has exited"; src.Description != want {
		t.Errorf("description without a parent pid = %q, want %q", src.Description, want)
	}
	// PID 1 can be out of witr's sight (a FreeBSD jail); it didn't exit.
	src = Detect([]model.Process{{PID: 28220, PPID: 1, Command: "app", ParentExited: true}})
	if want := "The process that started it has exited"; src.Description != want {
		t.Errorf("description below a hidden PID 1 = %q, want %q", src.Description, want)
	}
}

// A kernel thread is the kernel's own: its source is the kernel's process at
// the root of its chain, not unknown, and nothing warns that no supervisor
// started it.
func TestKernelThreadSource(t *testing.T) {
	chains := [][]model.Process{
		{{PID: 2, Command: "kthreadd", User: "root", Kernel: true}},
		{{PID: 2, Command: "kthreadd", User: "root", Kernel: true}, {PID: 93, PPID: 2, Command: "kswapd0", User: "root", WorkingDir: "/", Kernel: true}},
	}
	for _, chain := range chains {
		src := Detect(chain)
		if src.Type != model.SourceInit || src.Name != "kthreadd" || Untraced(src.Type) {
			t.Errorf("Detect(%s) = %+v, want init kthreadd", chain[len(chain)-1].Command, src)
		}
		for _, w := range Warnings(chain, 0) {
			if strings.Contains(w, "supervisor") || strings.Contains(w, "working directory") {
				t.Errorf("%s: unexpected warning %q", chain[len(chain)-1].Command, w)
			}
		}
	}
	// A chain from PID 2 that isn't the kernel's (inside a PID namespace,
	// PID 2 is an ordinary process) gets no kernel source.
	if src := Detect([]model.Process{{PID: 2, Command: "sh"}, {PID: 9, PPID: 2, Command: "sleep"}}); src.Type == model.SourceInit {
		t.Errorf("an ordinary PID 2 chain got %+v", src)
	}
}
