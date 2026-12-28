package source

import (
	"fmt"
	"os"
	"path"
	"slices"
	"strings"

	procpkg "github.com/pranshuparmar/witr/internal/proc"
	"github.com/pranshuparmar/witr/pkg/model"
)

// Clues lists what the environment says about a process that witr can't trace
// all the way: one whose starter, or an ancestor's, has exited, or whose
// source is unknown or only the init that adopted it. What started a process
// leaves its variables behind in it (the script npm ran, the CI job, the
// terminal), so they can name what is gone from the chain. They are what the
// environment says, and any program can set its own, so they never decide the
// source. src is the source found, whose own name is no clue to it.
//
// The environment is that of the process whose starter exited, or, where it
// can't be read, of the nearest process below it that has one to read.
func Clues(ancestry []model.Process, src model.Source) []model.Clue {
	if len(ancestry) == 0 || src.Type == model.SourceContainer {
		return nil
	}
	from := gapAt(ancestry)
	bridged := false
	var above map[string]string
	switch {
	case from < 0:
		if src.Type != model.SourceUnknown && src.Type != model.SourceInit {
			return nil
		}
		from = len(ancestry) - 1
	case from > 0 && ancestry[from].SessionLeader != 0 && parentExitedAt(ancestry) < 0:
		// What the session's leader has too was set above it, where the
		// chain already shows what did, unless it is cut there.
		bridged = true
		above = environment(ancestry[from-1])
	}
	for _, p := range ancestry[from:] {
		env := environment(p)
		if len(env) == 0 {
			continue
		}
		clues := readClues(env)
		clues = slices.DeleteFunc(clues, func(c model.Clue) bool {
			if bridged && len(above) == 0 && sessionClue(c.Type) {
				return true
			}
			v, ok := above[c.Variable]
			return ok && v == env[c.Variable] || knownClue(c, env, src)
		})
		for i := range clues {
			clues[i].PID = p.PID
		}
		return clues
	}
	return nil
}

// gapAt returns the index of the last process in the chain whose starter has
// exited, whether or not the chain goes on above it, or -1.
func gapAt(ancestry []model.Process) int {
	for i := len(ancestry) - 1; i >= 0; i-- {
		if ancestry[i].ParentExited {
			return i
		}
	}
	return -1
}

// sessionClue reports whether clues of type t come with a session of their
// own: a terminal, tmux, sshd and launchd each start one for what they run.
// So the leader of a process's session has them too, and the chain shows it,
// even where its environment can't be read (macOS keeps its own shells'
// private).
func sessionClue(t model.ClueType) bool {
	switch t {
	case model.ClueMultiplexer, model.ClueTerminal, model.ClueSSH, model.ClueApp, model.ClueJob:
		return true
	}
	return false
}

// knownClue reports whether the source already says what c does.
func knownClue(c model.Clue, env map[string]string, src model.Source) bool {
	switch c.Type {
	case model.ClueSSH:
		return src.Type == model.SourceSSH
	case model.ClueMultiplexer:
		return src.Type == model.SourceShell && (strings.HasPrefix(src.Description, "tmux session") || strings.HasPrefix(src.Description, "screen session"))
	case model.ClueApp, model.ClueJob:
		return src.Type == model.SourceLaunchd && (src.Name == env[c.Variable] || src.Details["label"] == env[c.Variable])
	}
	return false
}

// environment is p's environment by name, without the variables that are
// empty.
func environment(p model.Process) map[string]string {
	env := make(map[string]string, len(p.Env))
	for _, entry := range p.Env {
		if k, v, ok := strings.Cut(entry, "="); ok && v != "" {
			env[k] = v
		}
	}
	return env
}

// readClues reads every clue env holds, the likeliest to be the nearest
// first.
func readClues(env map[string]string) []model.Clue {
	var clues []model.Clue
	add := func(t model.ClueType, variable, name string) {
		clues = append(clues, model.Clue{Type: t, Name: name, Variable: variable})
	}
	// Values are cut to a length that fits a line: an environment can hold
	// anything.
	val := func(name string) string { return clip(env[name]) }

	if event := val("npm_lifecycle_event"); event != "" {
		add(model.ClueScript, "npm_lifecycle_event", packageScript(event, val("npm_package_name"), env["npm_config_user_agent"]))
	}

	agents := len(clues)
	for _, a := range agentVariables {
		if env[a.variable] != "" && !slices.ContainsFunc(clues[agents:], func(c model.Clue) bool { return c.Name == a.name }) {
			add(model.ClueAgent, a.variable, a.name)
		}
	}
	if len(clues) == agents && env["AI_AGENT"] != "" {
		add(model.ClueAgent, "AI_AGENT", "AI agent "+val("AI_AGENT"))
	}

	for _, ci := range ciSystems {
		if env[ci.variable] == "" {
			continue
		}
		name := ci.name
		if job := val(ci.job); job != "" {
			name += " job " + job
		}
		if of := val(ci.of); of != "" {
			name += " of " + of
		}
		add(model.ClueCI, ci.variable, name)
	}

	if program := val("SUPERVISOR_PROCESS_NAME"); program != "" {
		if group := val("SUPERVISOR_GROUP_NAME"); group != "" && group != program {
			program = group + ":" + program
		}
		add(model.ClueManager, "SUPERVISOR_PROCESS_NAME", "supervisord program "+program)
	}
	if env["pm_id"] != "" && env["PM2_HOME"] != "" {
		name := "pm2 app " + val("pm_id")
		if app := val("name"); app != "" {
			name = "pm2 app " + app
		}
		add(model.ClueManager, "pm_id", name)
	}
	// macOS gives a job's processes its label; those of an app and of a
	// terminal say so instead ("application.<bundle>...", "0").
	if job := val("XPC_SERVICE_NAME"); job != "" && job != "0" && !strings.HasPrefix(job, "application.") {
		add(model.ClueJob, "XPC_SERVICE_NAME", "launchd job "+job)
	}

	if user := val("SUDO_USER"); user != "" {
		name := "sudo by " + user
		// Its program alone: arguments can hold what only root should see.
		// Nothing marks where they begin, so a path with a space in it, which
		// this cuts short, names no program.
		if program, _, _ := strings.Cut(env["SUDO_COMMAND"], " "); path.IsAbs(program) && isProgram(program) {
			name = fmt.Sprintf("sudo %s by %s", clip(path.Base(program)), user)
		}
		add(model.ClueSudo, "SUDO_USER", name)
	}
	if user := val("DOAS_USER"); user != "" {
		add(model.ClueSudo, "DOAS_USER", "doas by "+user)
	}

	if parts := strings.Split(env["TMUX"], ","); parts[0] != "" {
		name := "tmux session"
		if len(parts) == 3 && sessionID(parts[2]) {
			name += " $" + parts[2]
		}
		add(model.ClueMultiplexer, "TMUX", name)
	}
	if session := val("STY"); session != "" {
		add(model.ClueMultiplexer, "STY", "screen session "+session)
	}

	terminal := false
	if variable, name := terminalClue(env); name != "" {
		terminal = true
		add(model.ClueTerminal, variable, clip(name))
	}
	if client, _, _ := strings.Cut(env["SSH_CONNECTION"], " "); client != "" {
		add(model.ClueSSH, "SSH_CONNECTION", "ssh login from "+clip(client))
	}

	// A terminal is an app too, which its own variable names better.
	if !terminal {
		if app := val("__CFBundleIdentifier"); app != "" {
			add(model.ClueApp, "__CFBundleIdentifier", "app "+app)
		} else if entry := env["GIO_LAUNCHED_DESKTOP_FILE"]; entry != "" {
			add(model.ClueApp, "GIO_LAUNCHED_DESKTOP_FILE", "app "+clip(strings.TrimSuffix(path.Base(entry), ".desktop")))
		}
	}
	switch {
	case env["JPY_SESSION_NAME"] != "":
		add(model.ClueApp, "JPY_SESSION_NAME", "Jupyter notebook "+val("JPY_SESSION_NAME"))
	case env["JPY_PARENT_PID"] != "":
		add(model.ClueApp, "JPY_PARENT_PID", "Jupyter kernel")
	}
	return clues
}

// isProgram reports whether file is one. The path is one that a process gave,
// so mayLook is asked first. A variable for tests.
var isProgram = func(file string) bool {
	if !mayLook(file) {
		return false
	}
	fi, err := os.Stat(file)
	return err == nil && fi.Mode().IsRegular()
}

// mayLook is asked before witr looks at a path that a process's environment or
// title gave: on another user's disk, nobody may answer. A variable for tests.
var mayLook = procpkg.MayLook

// maxClueValue is how much of a variable's value a clue shows.
const maxClueValue = 80

func clip(s string) string {
	r := []rune(s)
	if len(r) <= maxClueValue {
		return s
	}
	return string(r[:maxClueValue-1]) + "…"
}

// packageScript names the package.json script that npm, or a package manager
// that sets npm's variables, ran: event is the script, and userAgent begins
// with the program ("pnpm/9.1.0 npm/? node/v22.1.0 linux x64"), where it is
// known. npx, and npm exec, name themselves in place of a script.
func packageScript(event, pkg, userAgent string) string {
	if event == "npx" {
		return "npx"
	}
	runner, _, _ := strings.Cut(userAgent, "/")
	if !slices.Contains([]string{"npm", "pnpm", "yarn", "bun"}, runner) {
		runner = "package"
	}
	name := fmt.Sprintf("%s script %q", runner, event)
	if pkg != "" {
		name += " of " + pkg
	}
	return name
}

// agentVariables are what AI coding agents set for the commands they run.
var agentVariables = []struct{ variable, name string }{
	{"CLAUDECODE", "Claude Code"},
	{"CODEX_THREAD_ID", "Codex"},
	{"CODEX_CI", "Codex"},
	{"CODEX_SANDBOX", "Codex"},
	{"GEMINI_CLI", "Gemini CLI"},
	{"CURSOR_AGENT", "Cursor's agent"},
	{"OPENCODE", "OpenCode"},
	{"COPILOT_CLI", "Copilot CLI"},
	{"AMP_CURRENT_THREAD_ID", "Amp"},
	{"AUGMENT_AGENT", "Augment"},
	{"CLINE_ACTIVE", "Cline"},
	{"GOOSE_TERMINAL", "Goose"},
	{"QWEN_CODE", "Qwen Code"},
}

// ciSystems are the variable that says a job runs in each, and those that
// name the job and what it is of.
var ciSystems = []struct{ variable, name, job, of string }{
	{"GITHUB_ACTIONS", "GitHub Actions", "GITHUB_JOB", "GITHUB_REPOSITORY"},
	{"GITLAB_CI", "GitLab CI", "CI_JOB_NAME", "CI_PROJECT_PATH"},
	{"JENKINS_URL", "Jenkins", "JOB_NAME", ""},
	{"BUILDKITE", "Buildkite", "BUILDKITE_LABEL", "BUILDKITE_PIPELINE_SLUG"},
	{"CIRCLECI", "CircleCI", "CIRCLE_JOB", "CIRCLE_PROJECT_REPONAME"},
	{"TF_BUILD", "Azure Pipelines", "SYSTEM_JOBDISPLAYNAME", "BUILD_DEFINITIONNAME"},
}

// terminalNames are the terminals whose TERM_PROGRAM isn't their name.
var terminalNames = map[string]string{
	"Apple_Terminal": "macOS Terminal",
	"iTerm.app":      "iTerm2",
	"WarpTerminal":   "Warp",
}

// ownTerminalVariables are set by terminals that don't set TERM_PROGRAM.
var ownTerminalVariables = []struct{ variable, name string }{
	{"KITTY_WINDOW_ID", "kitty"},
	{"ALACRITTY_WINDOW_ID", "Alacritty"},
	{"KONSOLE_VERSION", "Konsole"},
	{"GNOME_TERMINAL_SCREEN", "GNOME Terminal"},
	{"WT_SESSION", "Windows Terminal"},
}

// terminalClue is the terminal env names, and the variable that does. tmux
// sets TERM_PROGRAM too, hiding the terminal it was opened in.
func terminalClue(env map[string]string) (variable, name string) {
	switch program := env["TERM_PROGRAM"]; {
	case program == "tmux":
		return "", ""
	case terminalNames[program] != "":
		return "TERM_PROGRAM", terminalNames[program]
	case program != "":
		return "TERM_PROGRAM", program + " terminal"
	case strings.HasPrefix(env["TERMINAL_EMULATOR"], "JetBrains"):
		return "TERMINAL_EMULATOR", "JetBrains IDE's terminal"
	}
	for _, t := range ownTerminalVariables {
		if env[t.variable] != "" {
			return t.variable, t.name
		}
	}
	return "", ""
}
