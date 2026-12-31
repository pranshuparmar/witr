package target

import (
	"os"
	"strings"

	procpkg "github.com/pranshuparmar/witr/internal/proc"
	"github.com/pranshuparmar/witr/pkg/model"
)

// launchers are the programs that sit between the user and witr: shells,
// privilege changers and wrappers that run the command they're given.
var launchers = map[string]bool{
	"sh": true, "bash": true, "zsh": true, "fish": true, "dash": true, "ash": true,
	"ksh": true, "mksh": true, "csh": true, "tcsh": true, "nu": true, "elvish": true,
	"xonsh": true, "cmd": true, "powershell": true, "pwsh": true,
	"sudo": true, "doas": true, "su": true, "runuser": true, "pkexec": true,
	"env": true, "nohup": true, "timeout": true, "time": true, "nice": true,
	"ionice": true, "stdbuf": true, "setsid": true, "script": true, "watch": true,
	"xargs": true, "go": true,
}

// CallerChain says which processes a name lookup treats differently. skip
// holds witr and the launchers directly above it, so `witr bash` run from bash
// doesn't list that bash. nameOnly holds the rest of witr's ancestry: those
// match by their own name, but never through a command line that carries
// witr's arguments (`sudo witr nginx`, `tmux new 'witr nginx'`). So a
// terminal, tmux, a desktop or PID 1 above them is found like any other
// process: `witr launchd` finds launchd.
func CallerChain() (skip, nameOnly map[int]bool) { return callerChain() }

// callerChain is CallerChain.
func callerChain() (skip, nameOnly map[int]bool) {
	self := os.Getpid()
	chain, err := procpkg.ResolveAncestry(self)
	if err != nil {
		return map[int]bool{self: true}, map[int]bool{}
	}
	return splitCallerChain(chain, self)
}

// SplitCallerChain is splitCallerChain, for the playground's fixture
// generator, whose witr runs from a simulated shell.
func SplitCallerChain(chain []model.Process, self int) (skip, nameOnly map[int]bool) {
	return splitCallerChain(chain, self)
}

// splitCallerChain does callerChain's work on an ancestry ordered from the
// root down to witr.
func splitCallerChain(chain []model.Process, self int) (skip, nameOnly map[int]bool) {
	skip = map[int]bool{self: true}
	nameOnly = map[int]bool{}
	launching := true
	for i := len(chain) - 1; i >= 0; i-- {
		p := chain[i]
		if p.PID == self {
			launching = !p.ParentExited // what's above it isn't directly above
			continue
		}
		if launching && p.PID != 1 && launches(p) {
			skip[p.PID] = true
			launching = !p.ParentExited
			continue
		}
		launching = false
		nameOnly[p.PID] = true
	}
	return skip, nameOnly
}

// launches reports whether p is one of the launchers. Xonsh is a Python
// script, which only Linux names a process after, so its command line tells:
// "python3 /usr/local/bin/xonsh", or "xonsh" alone where it has the
// setproctitle module, as Homebrew's does.
func launches(p model.Process) bool {
	if launchers[programName(p.Command)] {
		return true
	}
	words := splitCmdlineTokens(p.Cmdline)
	return scriptOf(words) == "xonsh" || firstProgram(words) == "xonsh"
}

// programName is a command's program, as launchers names it: the base name,
// lowercased, without a login shell's leading dash or Windows' ".exe".
func programName(command string) string {
	name := OwnName(strings.ToLower(strings.TrimSpace(command)))
	if i := strings.LastIndexAny(name, `/\`); i >= 0 {
		name = name[i+1:]
	}
	name = strings.TrimPrefix(name, "-")
	return strings.TrimSuffix(name, ".exe")
}

// OwnName is the part of a process's name, in lower case, that a lookup
// matches. npm calls itself what it was told to do ("npm exec vite"), which
// says no more about npm than a shell's command line does about the shell.
func OwnName(name string) string {
	if strings.HasPrefix(name, "npm ") {
		return "npm"
	}
	return name
}
