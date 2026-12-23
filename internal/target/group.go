package target

import (
	"path"
	"slices"
	"strings"

	procpkg "github.com/pranshuparmar/witr/internal/proc"
	"github.com/pranshuparmar/witr/pkg/model"
)

// Match is one answer to a lookup that found several processes: a process,
// and the other matches that are part of the same program, which it started
// directly or through one another.
type Match struct {
	Process model.Process
	Under   []model.Process
}

// startsOthers are the programs that start others of every kind: init
// systems, the kernel, Windows' service hosts and process managers. A match
// one of them started is a program of its own, whatever it's called
// (systemd-journald, a Python app under a Python supervisord).
var startsOthers = map[string]bool{
	"systemd": true, "init": true, "launchd": true, "kthreadd": true, "kernel": true,
	"wininit": true, "services": true, "svchost": true,
	"supervisord": true, "circusd": true, "monit": true, "god": true, "nssm": true, "pm2": true,
}

// Group sorts the processes a name or a file matched into separate programs.
// Other targets' matches each stay one of their own: a port's owners are
// already told apart by socket.
func Group(t model.Target, pids []int) []Match {
	if t.Type != model.TargetName && t.Type != model.TargetFile {
		return GroupMatches(pids, "", nil, procpkg.GetCmdline)
	}
	list, err := procpkg.SharedProcessSnapshot()
	if err != nil {
		list = nil
	}
	query := ""
	if t.Type == model.TargetName {
		query = strings.TrimSpace(t.Value)
	}
	return GroupMatches(stillRunning(pids, list, procpkg.Gone), query, list, procpkg.GetCmdline)
}

// stillRunning leaves out the matches that exited before list was taken (a
// worker that ended meanwhile), unless none is left.
func stillRunning(pids []int, list []model.Process, gone func(int) bool) []int {
	if list == nil {
		return pids
	}
	left := slices.DeleteFunc(slices.Clone(pids), func(pid int) bool {
		listed := slices.ContainsFunc(list, func(p model.Process) bool { return p.PID == pid })
		return !listed && gone(pid)
	})
	if len(left) == 0 {
		return pids
	}
	return left
}

// GroupMatches sorts pids, the processes a lookup matched, into separate
// programs, in the order given: a match that another match started goes under
// that one. query is the name looked up, "" for a file's holders; list is
// every running process and cmdline gives a process's command line.
//
// A shell or a wrapper (sudo, env) starts whatever it's told to, so nothing
// goes under it, unless it runs a script of the name looked up: then it is
// that program. One that matched only because it was told to run another
// match (sh -c "devserver --port 3000") isn't an answer and is left out.
func GroupMatches(pids []int, query string, list []model.Process, cmdline func(int) string) []Match {
	byPID := make(map[int]model.Process, len(list))
	for _, p := range list {
		byPID[p.PID] = p
	}
	matched := make(map[int]bool, len(pids))
	for _, pid := range pids {
		matched[pid] = true
	}
	// parent is the match that started pid, if one did.
	parent := func(pid int) (int, bool) {
		p, ok := byPID[pid]
		if !ok || p.PPID == pid || !matched[p.PPID] {
			return 0, false
		}
		pp, ok := byPID[p.PPID]
		return p.PPID, ok && !procpkg.ReusedParent(p, pp)
	}

	lower := strings.ToLower(query)
	carrier := map[int]bool{}  // only carry the name, for the match they started
	separate := map[int]bool{} // what they start is a program of its own
	started := map[int]bool{}
	for _, pid := range pids {
		if pp, ok := parent(pid); ok {
			started[pp] = true
		}
	}
	for pid := range started {
		name := programName(byPID[pid].Command)
		if !launchers[name] {
			separate[pid] = startsOthers[name] || managesOthers(cmdline(pid))
			continue
		}
		switch {
		case query == "" || strings.Contains(name, lower):
			separate[pid] = true
		case !strings.Contains(strings.ToLower(shellScript(name, cmdline(pid))), lower):
			carrier[pid] = true
		}
	}

	top := func(pid int) int {
		seen := map[int]bool{pid: true}
		for at := pid; ; {
			pp, ok := parent(at)
			if !ok || seen[pp] || separate[pp] {
				return pid
			}
			seen[pp] = true
			at = pp
			if !carrier[pp] {
				pid = pp
			}
		}
	}

	process := func(pid int) model.Process {
		if p, ok := byPID[pid]; ok {
			return p
		}
		return model.Process{PID: pid}
	}
	var out []Match
	index := map[int]int{}
	group := func(pid int) int {
		i, ok := index[pid]
		if !ok {
			i = len(out)
			index[pid] = i
			out = append(out, Match{Process: process(pid)})
		}
		return i
	}
	for _, pid := range pids {
		if carrier[pid] {
			continue
		}
		t := top(pid)
		i := group(t)
		if t != pid {
			out[i].Under = append(out[i].Under, process(pid))
		}
	}
	return out
}

// managesOthers reports whether a command line is a process manager's: run by
// an interpreter (python3 /usr/bin/supervisord), or pm2's daemon, which
// retitles itself "PM2 v5.3.0: God Daemon" and on Windows is node.exe
// ...\pm2\lib\Daemon.js.
func managesOthers(cmdline string) bool {
	lower := strings.ToLower(cmdline)
	return startsOthers[strings.ToLower(commandProgram(cmdline))] ||
		strings.HasPrefix(lower, "pm2 v") ||
		strings.Contains(strings.ReplaceAll(lower, `\`, "/"), "/pm2/lib/daemon.js")
}

// shellScript is the script a shell runs (bash /opt/backup.sh, cmd /c
// deploy.bat, powershell -File deploy.ps1), or "" when it's interactive, was
// given a command (sh -c), or shell isn't one.
func shellScript(shell, cmdline string) string {
	words := splitCmdlineTokens(cmdline)
	if len(words) < 2 {
		return ""
	}
	words = words[1:]
	switch shell {
	case "cmd":
		for i, w := range words[:len(words)-1] {
			if strings.EqualFold(w, "/c") || strings.EqualFold(w, "/k") {
				script := strings.TrimSpace(words[i+1])
				if ext := strings.ToLower(path.Ext(script)); ext == ".bat" || ext == ".cmd" {
					return script
				}
			}
		}
		return ""
	case "powershell", "pwsh":
		for i, w := range words[:len(words)-1] {
			if strings.EqualFold(w, "-file") || strings.EqualFold(w, "-f") {
				return words[i+1]
			}
		}
		return ""
	case "sh", "bash", "zsh", "fish", "dash", "ash", "ksh", "mksh", "csh", "tcsh", "nu", "elvish", "xonsh":
	default:
		return ""
	}
	for i := 0; i < len(words); i++ {
		w := words[i]
		switch {
		case w == "--":
		case w == "-o", w == "+o", w == "-O", w == "+O", w == "--rcfile", w == "--init-file":
			i++ // its value
		case strings.HasPrefix(w, "--"), strings.HasPrefix(w, "+"):
		case strings.HasPrefix(w, "-"):
			if strings.Contains(w, "c") { // -c, -lc: a command, not a script
				return ""
			}
			if strings.HasSuffix(w, "o") { // -euo pipefail
				i++
			}
		default:
			return w
		}
	}
	return ""
}
