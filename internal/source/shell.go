package source

import (
	"context"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/pranshuparmar/witr/internal/batch"
	procpkg "github.com/pranshuparmar/witr/internal/proc"
	"github.com/pranshuparmar/witr/pkg/model"
)

// isShell reports whether name (a lowercased command basename) is an interactive
// shell or desktop launcher — a signal that a process was started by a user or
// script rather than a service manager. Shells that run on Unix count with
// ".exe" too (Git Bash's bash.exe, MSYS2, Cygwin, nu.exe); Windows' own only
// with it.
func isShell(name string) bool {
	switch name {
	case "cmd.exe", "powershell.exe", "explorer.exe":
		return true
	}
	switch strings.TrimSuffix(name, ".exe") {
	case "bash", "zsh", "sh", "fish", "csh", "tcsh", "ksh", "mksh", "dash", "ash", "nu", "elvish", "xonsh", "pwsh":
		return true
	}
	return false
}

// shellName is the name of the shell that p is, or "" when it isn't one,
// whatever its case (Windows has "Explorer.EXE" and "PowerShell.exe"). Every
// check for a shell in a chain goes through it. Xonsh is a Python script,
// which only Linux names a process after: elsewhere it runs as Python, and its
// command line tells it from other scripts. With the setproctitle module, as
// Homebrew's has, that is "xonsh" and its options, and Linux names the process
// after all of it ("xonsh --no-rc").
func shellName(p model.Process) string {
	base := filepath.Base(p.Command)
	if isShell(strings.ToLower(base)) {
		return base
	}
	if slices.Contains(managerNames(p), "xonsh") {
		return "xonsh"
	}
	return ""
}

// runtimes run a program they're given, for a user or for a service alike.
var runtimes = map[string]bool{
	"python":  true,
	"python3": true,
	"node":    true,
	"ruby":    true,
	"perl":    true,
	"php":     true,
	"go":      true,
	"java":    true,
	"cargo":   true,
	"npm":     true,
	"yarn":    true,
	"make":    true,
}

// buildTools are the runtimes that run a project's commands rather than a
// script.
var buildTools = map[string]bool{"go": true, "cargo": true, "npm": true, "yarn": true, "make": true}

// isRuntime reports whether name (as toolName gives it) is a runtime,
// counting interpreters named with a version (python3.12, nodejs).
func isRuntime(name string) bool {
	return runtimes[name] || strings.HasPrefix(name, "python") || strings.HasPrefix(name, "node")
}

// userTools are programs only a user runs: a process they start is the
// user's. Each is an editor or a terminal.
var userTools = map[string]string{
	"code":   "editor",
	"cursor": "editor",
	"vim":    "editor",
	"nvim":   "editor",
	"emacs":  "editor",
	"nano":   "editor",

	"gnome-terminal-": "terminal",
	"kitty":           "terminal",
	"alacritty":       "terminal",
	"wezterm":         "terminal",
	"konsole":         "terminal",
}

// ShellLabel says what a shell source's program is when it isn't a shell
// ("script" for python3, "editor" for code), for the Source line; "" for a
// shell, a multiplexer or anything else. Source.Type stays shell, as the
// JSON contract has it.
func ShellLabel(base string) string {
	name := toolName(base)
	switch {
	case isShell(name), multiplexer(base) != "":
		return ""
	case buildTools[name]:
		return "tool"
	case name == "java":
		return "runtime" // it runs a jar or a class, not a script
	case isRuntime(name):
		return "script"
	}
	return userTools[name]
}

func detectShell(ancestry []model.Process) *model.Source {
	// Scan from the end (target) backwards to find the closest shell OR user tool
	// This ensures we get the direct parent rather than an ancestor
	for i := len(ancestry) - 2; i >= 0; i-- {
		if name := shellName(ancestry[i]); name != "" {
			if serviceWrapper(ancestry, i) {
				return nil
			}
			src := &model.Source{
				Type: model.SourceShell,
				Name: name,
			}
			enrichMultiplexer(src, ancestry)
			return src
		}

		// A command run directly in a tmux or screen window, with no shell in
		// between, was started by the multiplexer.
		base := filepath.Base(ancestry[i].Command)
		if name := multiplexer(base); name != "" {
			src := &model.Source{
				Type: model.SourceShell,
				Name: name,
			}
			enrichMultiplexer(src, ancestry)
			return src
		}

		if runsSupervisor(ancestry[i]) {
			continue
		}

		name := toolName(base)
		if isRuntime(name) && serviceWrapper(ancestry, i) {
			return nil
		}
		if isRuntime(name) || userTools[name] != "" {
			src := &model.Source{
				Type:  model.SourceShell,
				Name:  base,
				Label: ShellLabel(base),
			}
			enrichMultiplexer(src, ancestry)
			return src
		}
	}
	return nil
}

// toolName is base as tools are matched: whatever its case (macOS's framework
// Python runs as "Python") and, for Windows, without a common executable
// extension.
func toolName(base string) string {
	name := strings.ToLower(base)
	for _, ext := range []string{".exe", ".cmd", ".bat", ".com"} {
		if trimmed, ok := strings.CutSuffix(name, ext); ok {
			return trimmed
		}
	}
	return name
}

// serviceWrapper reports whether the shell or runtime at ancestry[i] is part
// of a service's own process: the script or interpreter a service runs its
// program through, rather than a shell a user started. It walks up through
// the shells and runtimes above i; the last is the walk's top, and the
// process above that is what started it. Terminals, editors and
// multiplexers stop the walk, so their shells stay the user's (#4), as does
// a shell in a session of its own under a runtime (a terminal that runtime
// hosts). A chain whose starter exited stops there too: what's above only
// adopted it, so it is the service's only when adoptedService says so. A
// shell or runtime that another program of the service started is the
// service's when serviceCommand says so. A chain can also start below a
// process witr can't read: PID 1, which counts as there (withInit), or a
// user's systemd, whose services adoptedService knows.
func serviceWrapper(ancestry []model.Process, i int) bool {
	chain := withInit(ancestry)
	i += len(chain) - len(ancestry)
	ancestry = chain
	top := i
	for {
		if ancestry[top].Orphaned() {
			return adoptedService(ancestry[top])
		}
		if top == 0 || !wrapperLink(ancestry[top-1]) {
			break
		}
		// A shell in a session of its own was opened in a terminal, such as
		// code-server's, whatever runs that terminal, unless it has none.
		p, starter := ancestry[top], ancestry[top-1]
		if shellName(p) != "" && !p.NoTerminal &&
			p.Session != 0 && starter.Session != 0 && p.Session != starter.Session {
			return false
		}
		top--
	}
	if top == 0 {
		return hiddenParent(ancestry[0]) && adoptedService(ancestry[0])
	}
	return ownService(ancestry, top) || serviceCommand(ancestry, top, i)
}

// serviceCommand reports whether the shells and runtimes from ancestry[top]
// down to ancestry[i] run a command for a service's program above them:
// PostgreSQL's archive_command, an at job, a CI runner's step. A shell a user
// types into has a terminal, even one a service hosts (a web terminal), so
// none of the processes from the service's own down to i may have one, and
// none may be a multiplexer, an editor or a terminal, whose commands are the
// user's.
func serviceCommand(ancestry []model.Process, top, i int) bool {
	for _, p := range ancestry[top : i+1] {
		if !p.NoTerminal {
			return false
		}
	}
	for j := top - 1; j > 0; j-- {
		p := ancestry[j]
		base := filepath.Base(p.Command)
		if !p.NoTerminal || multiplexer(base) != "" || userTools[toolName(base)] != "" {
			return false
		}
		if p.Orphaned() {
			return adoptedService(p) && sameService(p, ancestry[top])
		}
		if ownService(ancestry, j) {
			return sameService(p, ancestry[top])
		}
	}
	return false
}

// wrapperLink reports whether p is a shell or runtime the walk in
// serviceWrapper goes through. Linux names a #! script's process after the
// script, so a shell script counts by its command line's first word; other
// #! scripts don't, as a terminal can be one (Terminator is Python's). An
// interpreter running a supervisor is the supervisor, which stops the walk.
func wrapperLink(p model.Process) bool {
	if runsSupervisor(p) {
		return false
	}
	base := filepath.Base(p.Command)
	if shellName(p) != "" || isRuntime(toolName(base)) {
		return true
	}
	fields := procpkg.SplitCommandLine(p.Cmdline)
	return len(fields) > 0 && isShell(strings.ToLower(filepath.Base(fields[0])))
}

// multiplexer returns "tmux" or "screen" when base is that multiplexer's
// process name (the tmux server shows as "tmux: server"), or "".
func multiplexer(base string) string {
	switch {
	case base == "tmux" || strings.HasPrefix(base, "tmux:"):
		return "tmux"
	case base == "screen" || strings.HasPrefix(base, "SCREEN"):
		return "screen"
	}
	return ""
}

// enrichMultiplexer checks if tmux or screen is in the ancestry and adds
// session details to the source description.
func enrichMultiplexer(src *model.Source, ancestry []model.Process) {
	for i := 0; i < len(ancestry)-1; i++ {
		base := filepath.Base(ancestry[i].Command)

		switch multiplexer(base) {
		case "tmux":
			desc := "tmux session"
			// TMUX holds the server's socket, its pid and the session id
			// ("/tmp/tmux-1000/default,12345,3"), not the session's name.
			// When the server isn't asked or can't answer, the id is what
			// witr has: tmux takes it as -t '$3'.
			parts := strings.Split(findEnvVar(ancestry, "TMUX"), ",")
			if len(parts) == 3 && parts[0] != "" && sessionID(parts[2]) {
				if name := tmuxNames.Get(parts[0]+","+parts[2], func() string { return tmuxSessionName(parts[0], parts[2]) }); name != "" {
					desc = fmt.Sprintf("tmux session '%s'", name)
				} else {
					desc = "tmux session $" + parts[2]
					if dir := tmuxOpenFolder(parts[0]); dir != "" {
						desc += ", name not read: other users can change " + dir
					}
				}
			}
			src.Description = desc
			return
		case "screen":
			session := findEnvVar(ancestry, "STY")
			desc := "screen session"
			if session != "" {
				desc = fmt.Sprintf("screen session '%s'", session)
			}
			src.Description = desc
			return
		}
	}
}

// sessionID reports whether s is a tmux session id as TMUX holds it: digits.
func sessionID(s string) bool {
	if s == "" || len(s) > 10 {
		return false
	}
	for _, c := range s {
		if c < '0' || c > '9' {
			return false
		}
	}
	return true
}

// tmuxNames shares session names across a batch run, keyed by socket and id.
var tmuxNames batch.Memo[string, string]

// tmuxSessionName asks the tmux server on socket for the name of session id,
// or returns "" when it can't. The socket comes from TMUX in the process's
// environment, which its user sets as they like: tmuxClient decides whether
// and as whom to connect.
var tmuxSessionName = func(socket, id string) string {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	cmd := tmuxClient(ctx, socket, "display-message", "-p", "-t", "$"+id, "#{session_name}")
	if cmd == nil {
		return ""
	}
	out, err := cmd.Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

// findEnvVar searches the ancestry chain (target first) for an environment variable.
func findEnvVar(ancestry []model.Process, key string) string {
	for i := len(ancestry) - 1; i >= 0; i-- {
		for _, entry := range ancestry[i].Env {
			k, v, ok := strings.Cut(entry, "=")
			if ok && k == key {
				return v
			}
		}
	}
	return ""
}

// runsSupervisor reports whether p is an interpreter running a supervisor's or
// app server's script. FreeBSD and macOS name a #! script's process after its
// interpreter (python3.12 for /usr/local/bin/gunicorn), which isn't a tool the
// user ran.
func runsSupervisor(p model.Process) bool {
	for _, name := range managerNames(p) {
		if _, ok := knownSupervisors[name]; ok {
			return true
		}
	}
	return false
}
