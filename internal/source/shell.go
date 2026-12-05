package source

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/pranshuparmar/witr/internal/batch"
	"github.com/pranshuparmar/witr/pkg/model"
)

// isShell reports whether name (a lowercased command basename) is an interactive
// shell or desktop launcher — a signal that a process was started by a user or
// script rather than a service manager. Shared by detectShell and detectInit so
// both agree on the definition. Unix shells count with ".exe" too (Git Bash's
// bash.exe, MSYS2, Cygwin); Windows' own only with it.
func isShell(name string) bool {
	switch name {
	case "cmd.exe", "powershell.exe", "pwsh.exe", "explorer.exe":
		return true
	}
	switch strings.TrimSuffix(name, ".exe") {
	case "bash", "zsh", "sh", "fish", "csh", "tcsh", "ksh", "dash", "ash":
		return true
	}
	return false
}

var userTools = map[string]bool{
	// Runtimes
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

	// Editors / IDEs
	"code":   true,
	"cursor": true,
	"vim":    true,
	"nvim":   true,
	"emacs":  true,
	"nano":   true,

	// Terminals
	"gnome-terminal-": true,
	"kitty":           true,
	"alacritty":       true,
	"wezterm":         true,
	"konsole":         true,
}

func detectShell(ancestry []model.Process) *model.Source {
	// Scan from the end (target) backwards to find the closest shell OR user tool
	// This ensures we get the direct parent rather than an ancestor
	for i := len(ancestry) - 2; i >= 0; i-- {
		cmd := ancestry[i].Command
		base := filepath.Base(cmd)

		// Windows reports executables with inconsistent casing (e.g.
		// "Explorer.EXE", "PowerShell.exe"), so match shell names
		// case-insensitively.
		if isShell(strings.ToLower(base)) {
			src := &model.Source{
				Type: model.SourceShell,
				Name: base,
			}
			enrichMultiplexer(src, ancestry)
			return src
		}

		// A command run directly in a tmux or screen window, with no shell in
		// between, was started by the multiplexer.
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

		// Tools are matched whatever their case (macOS's framework Python runs
		// as "Python") and, for Windows, without a common executable
		// extension.
		lookupName := strings.ToLower(base)
		for _, ext := range []string{".exe", ".cmd", ".bat", ".com"} {
			if strings.HasSuffix(lookupName, ext) {
				lookupName = strings.TrimSuffix(lookupName, ext)
				break
			}
		}

		if userTools[lookupName] {
			src := &model.Source{
				Type: model.SourceShell,
				Name: base,
			}
			enrichMultiplexer(src, ancestry)
			return src
		}

		// Prefix matches for interpreters with versions or paths
		if strings.HasPrefix(lookupName, "python") || strings.HasPrefix(lookupName, "node") {
			src := &model.Source{
				Type: model.SourceShell,
				Name: base,
			}
			enrichMultiplexer(src, ancestry)
			return src
		}
	}
	return nil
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
