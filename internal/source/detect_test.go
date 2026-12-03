package source

import (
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

func TestEnrichSocketInfo(t *testing.T) {
	tests := []struct {
		state           string
		wantExplanation string
		wantWorkaround  string // empty means no workaround should be set
	}{
		{
			state:           "TIME_WAIT",
			wantExplanation: "The local OS is holding the port in a protocol-wait state to ensure all packets are received.",
			wantWorkaround:  "Wait ~60s for the OS to release it, or enable SO_REUSEADDR in your code.",
		},
		{
			state:           "CLOSE_WAIT",
			wantExplanation: "The remote end has closed the connection, but the local application hasn't responded.",
			wantWorkaround:  "This usually indicates a resource leak in the application. Restart the process.",
		},
		{
			state:           "LISTEN",
			wantExplanation: "The process is actively waiting for incoming connections.",
			wantWorkaround:  "", // no workaround for a healthy listener
		},
		{
			state:           "ESTABLISHED",
			wantExplanation: "The connection is active and data can be transferred.",
			wantWorkaround:  "",
		},
		{
			state:           "FIN_WAIT_1",
			wantExplanation: "The connection is in the process of being closed.",
			wantWorkaround:  "",
		},
		{
			state:           "FIN_WAIT_2",
			wantExplanation: "The connection is in the process of being closed.",
			wantWorkaround:  "",
		},
	}

	for _, tt := range tests {
		si := &model.SocketInfo{State: tt.state}
		EnrichSocketInfo(si)
		if si.Explanation != tt.wantExplanation {
			t.Errorf("state %s: got explanation %q, want %q", tt.state, si.Explanation, tt.wantExplanation)
		}
		if si.Workaround != tt.wantWorkaround {
			t.Errorf("state %s: got workaround %q, want %q", tt.state, si.Workaround, tt.wantWorkaround)
		}
	}
}

// TestEnrichSocketInfoUnknownState ensures unknown states pass through
// without panic and without populating either string. Forward-compatible
// states added by newer kernels (e.g. NEW_SYN_RECV) must not corrupt the
// record.
func TestEnrichSocketInfoUnknownState(t *testing.T) {
	si := &model.SocketInfo{State: "MYSTERY"}
	EnrichSocketInfo(si)
	if si.Explanation != "" || si.Workaround != "" {
		t.Errorf("unknown state should leave fields blank, got explanation=%q workaround=%q",
			si.Explanation, si.Workaround)
	}
}

// TestEnrichSocketInfoNilSafe ensures EnrichSocketInfo is safe to call on a
// nil pointer (some callers pass *SocketInfo conditionally).
func TestEnrichSocketInfoNilSafe(t *testing.T) {
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("EnrichSocketInfo(nil) panicked: %v", r)
		}
	}()
	EnrichSocketInfo(nil)
}

// A container's own warnings: restarts past 5, and no healthcheck where the
// runtime reports health (Docker, Podman).
func TestContainerWarnings(t *testing.T) {
	tests := []struct {
		m    model.ContainerMatch
		want []string
	}{
		{model.ContainerMatch{Runtime: "docker", Health: "healthy", RestartCount: 5}, nil},
		{model.ContainerMatch{Runtime: "podman", RestartCount: 6}, []string{"Container has restarted 6 times", "Container has no healthcheck configured"}},
		{model.ContainerMatch{Runtime: "crictl"}, nil},
	}
	for _, tc := range tests {
		if got := ContainerWarnings(&tc.m); !slices.Equal(got, tc.want) {
			t.Errorf("ContainerWarnings(%+v) = %v, want %v", tc.m, got, tc.want)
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

// Unix shells count with or without ".exe" (Git Bash's bash.exe), Windows'
// own only with it, so a program named cmd or explorer elsewhere isn't one.
func TestIsShellExe(t *testing.T) {
	for name, want := range map[string]bool{
		"bash": true, "bash.exe": true, "zsh.exe": true, "sh.exe": true,
		"cmd.exe": true, "powershell.exe": true, "explorer.exe": true,
		"cmd": false, "explorer": false, "python.exe": false, "bashful.exe": false,
	} {
		if got := isShell(name); got != want {
			t.Errorf("isShell(%q) = %v, want %v", name, got, want)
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
	if src := detectShell(ancestry); src == nil || src.Name != "python3.12" {
		t.Errorf("a script's child: got %+v, want shell python3.12", src)
	}
}
