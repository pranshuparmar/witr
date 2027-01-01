package source

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/pranshuparmar/witr/pkg/model"
)

func clueNames(clues []model.Clue) []string {
	var names []string
	for _, c := range clues {
		names = append(names, c.Name)
	}
	return names
}

// programs makes files the only programs there are.
func programs(t *testing.T, files ...string) {
	t.Helper()
	orig := isProgram
	isProgram = func(file string) bool { return slices.Contains(files, file) }
	t.Cleanup(func() { isProgram = orig })
}

// The path in SUDO_COMMAND is whatever a process says it is, so witr doesn't
// look at it on a disk whose owner could leave it waiting.
func TestIsProgram(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "service")
	if err := os.WriteFile(file, nil, 0o755); err != nil {
		t.Fatal(err)
	}
	defer func(f func(string) bool) { mayLook = f }(mayLook)
	mayLook = func(string) bool { return true }
	if !isProgram(file) || isProgram(dir) || isProgram(file+"-gone") {
		t.Errorf("isProgram: file %v, folder %v, missing %v; want only the file", isProgram(file), isProgram(dir), isProgram(file+"-gone"))
	}
	asked := ""
	mayLook = func(path string) bool { asked = path; return false }
	if isProgram(file) || asked != file {
		t.Errorf("a file witr may not look at counts as a program (asked about %q)", asked)
	}
}

func TestReadClues(t *testing.T) {
	programs(t, "/usr/sbin/service")
	for _, tt := range []struct {
		name string
		env  []string
		want []string
	}{
		{"npm script", []string{"npm_lifecycle_event=dev", "npm_package_name=my-app", "npm_config_user_agent=npm/11.6.2 node/v24.1.0 darwin arm64 workspaces/false"}, []string{`npm script "dev" of my-app`}},
		{"pnpm script, package without a name", []string{"npm_lifecycle_event=dev", "npm_package_name=", "npm_config_user_agent=pnpm/9.1.0 npm/? node/v22.1.0 linux x64"}, []string{`pnpm script "dev"`}},
		{"npx, named after the folder it ran in", []string{"npm_lifecycle_event=npx", "npm_package_name=my-app", "npm_command=exec"}, []string{"npx"}},
		{"agent", []string{"CLAUDECODE=1", "AI_AGENT=claude-code_2-1_agent"}, []string{"Claude Code"}},
		{"one agent, several variables", []string{"CODEX_CI=1", "CODEX_THREAD_ID=0199"}, []string{"Codex"}},
		{"agent witr doesn't know", []string{"AI_AGENT=some-agent"}, []string{"AI agent some-agent"}},
		{"GitHub Actions", []string{"CI=true", "GITHUB_ACTIONS=true", "GITHUB_JOB=build", "GITHUB_REPOSITORY=octo/app", "GITHUB_TOKEN=secret"}, []string{"GitHub Actions job build of octo/app"}},
		{"GitLab CI", []string{"GITLAB_CI=true", "CI_JOB_NAME=test", "CI_PROJECT_PATH=group/app"}, []string{"GitLab CI job test of group/app"}},
		{"Jenkins", []string{"JENKINS_URL=https://ci.example.com/", "JOB_NAME=app/main", "BUILD_NUMBER=7"}, []string{"Jenkins job app/main"}},
		{"CI alone names no system", []string{"CI=true"}, nil},
		{"supervisord", []string{"SUPERVISOR_ENABLED=1", "SUPERVISOR_PROCESS_NAME=worker_00", "SUPERVISOR_GROUP_NAME=worker"}, []string{"supervisord program worker:worker_00"}},
		{"pm2", []string{"PM2_HOME=/home/a/.pm2", "pm_id=0", "name=api"}, []string{"pm2 app api"}},
		{"sudo, without its arguments", []string{"SUDO_USER=alice", "SUDO_COMMAND=/usr/sbin/service app start --token=secret"}, []string{"sudo service by alice"}},
		{"sudo of a path with a space", []string{"SUDO_USER=alice", "SUDO_COMMAND=/Applications/Visual Studio Code.app/Contents/MacOS/Electron --wait"}, []string{"sudo by alice"}},
		{"tmux in a terminal", []string{"TMUX=/tmp/tmux-1000/default,4242,3", "TERM_PROGRAM=tmux", "SSH_CONNECTION=203.0.113.7 51000 192.0.2.1 22"}, []string{"tmux session $3", "ssh login from 203.0.113.7"}},
		{"screen", []string{"STY=4242.work"}, []string{"screen session 4242.work"}},
		{"macOS Terminal, which is an app too", []string{"TERM_PROGRAM=Apple_Terminal", "__CFBundleIdentifier=com.apple.Terminal", "XPC_SERVICE_NAME=0"}, []string{"macOS Terminal"}},
		{"VS Code or a fork of it", []string{"TERM_PROGRAM=vscode"}, []string{"vscode terminal"}},
		{"JetBrains", []string{"TERMINAL_EMULATOR=JetBrains-JediTerm"}, []string{"JetBrains IDE's terminal"}},
		{"Windows Terminal", []string{"WT_SESSION=1b2c"}, []string{"Windows Terminal"}},
		{"macOS app", []string{"__CFBundleIdentifier=com.example.App", "XPC_SERVICE_NAME=application.com.example.App.1.2"}, []string{"app com.example.App"}},
		{"launchd job", []string{"XPC_SERVICE_NAME=com.example.backup"}, []string{"launchd job com.example.backup"}},
		{"desktop entry", []string{"GIO_LAUNCHED_DESKTOP_FILE=/usr/share/applications/org.gnome.Builder.desktop"}, []string{"app org.gnome.Builder"}},
		{"notebook", []string{"JPY_PARENT_PID=77", "JPY_SESSION_NAME=/home/a/plot.ipynb"}, []string{"Jupyter notebook /home/a/plot.ipynb"}},
		{"several, the nearest first", []string{"TERM_PROGRAM=ghostty", "CLAUDECODE=1", "npm_lifecycle_event=dev"}, []string{`package script "dev"`, "Claude Code", "ghostty terminal"}},
		{"nothing", []string{"PATH=/usr/bin", "HOME=/root", "broken"}, nil},
	} {
		p := model.Process{PID: 300, PPID: 1, Command: "x", ParentExited: true, Env: tt.env}
		clues := Clues([]model.Process{{PID: 1, Command: "init"}, p}, model.Source{Type: model.SourceUnknown})
		if got := clueNames(clues); !slices.Equal(got, tt.want) {
			t.Errorf("%s: clues %q, want %q", tt.name, got, tt.want)
		}
		for _, c := range clues {
			if c.PID != 300 || c.Type == "" || !slices.ContainsFunc(tt.env, func(e string) bool { return strings.HasPrefix(e, c.Variable+"=") }) {
				t.Errorf("%s: clue %+v doesn't name its process, type and variable", tt.name, c)
			}
		}
	}
	long := Clues([]model.Process{{PID: 300, ParentExited: true, Env: []string{"npm_lifecycle_event=" + strings.Repeat("é", 5000)}}}, model.Source{Type: model.SourceUnknown})
	if n := len([]rune(long[0].Name)); n > 120 {
		t.Errorf("a variable of 5000 characters makes a clue of %d", n)
	}
}

// Clues are for what the chain doesn't show: whose environment is read, and
// when none is needed.
func TestCluesFrom(t *testing.T) {
	programs(t, "/usr/local/sbin/appd")
	npm := []string{"npm_lifecycle_event=dev", "npm_config_user_agent=npm/11.6.2", "TERM_PROGRAM=ghostty"}
	adoptedShell := model.Process{PID: 10, PPID: 1, Command: "zsh", ParentExited: true}
	top := model.Process{PID: 1, Command: "init"}
	unknown, shell := model.Source{Type: model.SourceUnknown}, model.Source{Type: model.SourceShell, Name: "zsh"}
	orphan := model.Process{PID: 20, PPID: 1, Command: "node", ParentExited: true, Env: npm}
	hidden := orphan
	hidden.Env = nil
	traced := orphan
	traced.SessionLeader = 10
	for _, tt := range []struct {
		name  string
		chain []model.Process
		src   model.Source
		want  []string
		pid   int
	}{
		{"its own", []model.Process{top, orphan}, unknown, []string{`npm script "dev"`, "ghostty terminal"}, 20},
		// What the orphan itself set for the target is in the chain already.
		{"the orphan above it", []model.Process{top, orphan, {PID: 21, PPID: 20, Command: "sh", Env: []string{"CLAUDECODE=1"}}}, unknown, []string{`npm script "dev"`, "ghostty terminal"}, 20},
		{"the orphan's can't be read", []model.Process{top, hidden, {PID: 21, PPID: 20, Command: "sh", Env: []string{"CLAUDECODE=1"}}}, unknown, []string{"Claude Code"}, 21},
		{"nothing in any", []model.Process{top, hidden}, unknown, nil, 0},
		{"what its session's leader has too", []model.Process{top, {PID: 10, Command: "zsh", Env: []string{"TERM_PROGRAM=ghostty"}}, traced}, shell, []string{`npm script "dev"`}, 20},
		{"a leader whose environment can't be read", []model.Process{top, {PID: 10, Command: "zsh"}, traced}, shell, []string{`npm script "dev"`}, 20},
		{"a leader that is an orphan too", []model.Process{top, {PID: 10, PPID: 1, Command: "zsh", ParentExited: true, Env: []string{"TERM_PROGRAM=ghostty"}}, traced}, shell, []string{`npm script "dev"`, "ghostty terminal"}, 20},
		{"one whose environment can't be read", []model.Process{top, adoptedShell, traced}, shell, []string{`npm script "dev"`, "ghostty terminal"}, 20},
		{"leader with another value", []model.Process{top, {PID: 10, Command: "zsh", Env: []string{"TERM_PROGRAM=other"}}, traced}, shell, []string{`npm script "dev"`, "ghostty terminal"}, 20},
		{"a whole chain", []model.Process{top, {PID: 10, Command: "zsh"}, {PID: 20, PPID: 10, Env: npm}}, shell, nil, 0},
		{"init's child", []model.Process{top, {PID: 20, PPID: 1, Env: []string{"SUDO_USER=alice", "SUDO_COMMAND=/usr/local/sbin/appd"}}}, model.Source{Type: model.SourceInit}, []string{"sudo appd by alice"}, 20},
		{"a container's", []model.Process{top, orphan}, model.Source{Type: model.SourceContainer}, nil, 0},
	} {
		clues := Clues(tt.chain, tt.src)
		if got := clueNames(clues); !slices.Equal(got, tt.want) {
			t.Errorf("%s: clues %q, want %q", tt.name, got, tt.want)
		}
		if len(clues) > 0 && clues[0].PID != tt.pid {
			t.Errorf("%s: read from %d, want %d", tt.name, clues[0].PID, tt.pid)
		}
	}
	// The source says it already.
	env := []string{"__CFBundleIdentifier=com.example.App", "SSH_CONNECTION=203.0.113.7 1 2 3"}
	app := model.Process{PID: 20, PPID: 1, ParentExited: true, Env: env}
	if got := clueNames(Clues([]model.Process{top, app}, model.Source{Type: model.SourceLaunchd, Name: "com.example.App"})); !slices.Equal(got, []string{"ssh login from 203.0.113.7"}) {
		t.Errorf("an app's own process: clues %q", got)
	}
	tmux := model.Process{PID: 20, PPID: 1, ParentExited: true, Env: []string{"TMUX=/tmp/tmux-1000/default,42,0", "CLAUDECODE=1"}}
	if got := clueNames(Clues([]model.Process{top, tmux}, model.Source{Type: model.SourceShell, Name: "bash", Description: "tmux session 'work'"})); !slices.Equal(got, []string{"Claude Code"}) {
		t.Errorf("a process in tmux: clues %q", got)
	}
	if got := clueNames(Clues([]model.Process{top, app}, model.Source{Type: model.SourceSSH})); !slices.Equal(got, []string{"app com.example.App"}) {
		t.Errorf("an ssh session's process: clues %q", got)
	}
}
