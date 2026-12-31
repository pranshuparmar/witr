package target

import (
	"cmp"
	"path"
	"slices"
	"strconv"
	"strings"

	procpkg "github.com/pranshuparmar/witr/internal/proc"
	"github.com/pranshuparmar/witr/pkg/model"
)

// Match is one answer to a lookup that found several processes: a process,
// and the other matches that are part of the same program, which it started
// directly or through one another, or for a port (SharesSocket) which hold
// the same socket as it does.
type Match struct {
	Process      model.Process
	Under        []model.Process
	SharesSocket bool
	Fit          Fit // of Process, for a name (GroupFound)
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

// NeedsGroup reports whether pids, the processes a target matched, need Group
// to give the answer: when there are several, or when a name found only a
// container's conmon, which gives way to the container's program. Any other
// process found alone is the answer itself, without a list of every process.
func NeedsGroup(t model.Target, pids []int) bool {
	if len(pids) != 1 || t.Type != model.TargetName {
		return len(pids) > 1
	}
	return firstProgram(splitCmdlineTokens(procpkg.GetCmdline(pids[0]))) == "conmon"
}

// Group sorts the processes a target matched into separate programs.
func Group(t model.Target, pids []int) []Match {
	list, err := procpkg.SharedProcessSnapshot()
	if err != nil {
		list = nil
	}
	if t.Type == model.TargetPort {
		port, err := strconv.Atoi(strings.TrimSpace(t.Value))
		if err != nil {
			return GroupOwners(pids, nil, list)
		}
		return GroupOwners(pids, portHolders(port), list)
	}
	query := ""
	if t.Type == model.TargetName {
		query = strings.TrimSpace(t.Value)
	}
	return GroupMatches(stillRunning(pids, list, procpkg.Gone), query, list, procpkg.GetCmdline)
}

// GroupNamed sorts what FindName found into separate programs, the closest
// first.
func GroupNamed(name string, found []Found) []Match {
	if !NeedsGroup(model.Target{Type: model.TargetName}, pidsOf(found)) {
		return []Match{{Process: model.Process{PID: found[0].PID}, Fit: found[0].Fit}}
	}
	list, err := procpkg.SharedProcessSnapshot()
	if err != nil {
		list = nil
	}
	running := stillRunning(pidsOf(found), list, procpkg.Gone)
	found = slices.DeleteFunc(slices.Clone(found), func(f Found) bool { return !slices.Contains(running, f.PID) })
	return GroupFound(found, strings.TrimSpace(name), list, procpkg.GetCmdline)
}

// GroupOwners sorts a port's owners (socketOwners) into separate answers.
// Owners that hold one socket got it from the process that opened it, so
// when that one has exited or closed it, what it left behind is one server,
// not a choice between its workers: those with the same parent (whatever
// adopted them, or a master that closed its own copy) and the same name are
// one match. Another program holding the socket, such as a command a server
// started without closing it, stays a match of its own. holders has the
// processes holding each socket, and list is every running process.
func GroupOwners(pids []int, holders map[string][]int, list []model.Process) []Match {
	byPID := make(map[int]model.Process, len(list))
	for _, p := range list {
		byPID[p.PID] = p
	}
	together := func(a, b model.Process) bool {
		if a.PPID != b.PPID || a.Command != b.Command {
			return false
		}
		for _, group := range holders {
			if slices.Contains(group, a.PID) && slices.Contains(group, b.PID) {
				return true
			}
		}
		return false
	}
	var out []Match
	for _, pid := range pids {
		p, listed := byPID[pid]
		if !listed {
			out = append(out, Match{Process: model.Process{PID: pid}})
			continue
		}
		i := slices.IndexFunc(out, func(m Match) bool { return together(m.Process, p) })
		if i < 0 {
			out = append(out, Match{Process: p})
			continue
		}
		out[i].Under = append(out[i].Under, p)
		out[i].SharesSocket = true
	}
	return out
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
// match (sh -c "devserver --port 3000") isn't an answer and is left out, and
// neither is any other program that did no more than that: one told to run
// the match (flock /tmp/lock python3 app.py), or told only its name
// (carriesName: conmon -n app). A container's name finds its conmon even when
// the container's own program doesn't hold it; that program is the answer.
func GroupMatches(pids []int, query string, list []model.Process, cmdline func(int) string) []Match {
	return groupMatches(pids, query, list, cmdline, nil)
}

// GroupFound sorts what a name lookup found into separate programs, the
// closest first, as GroupMatches does. A process goes under one that started
// it only when the name fits that one as closely: git started by GitHub
// Desktop is what "git" means.
func GroupFound(found []Found, query string, list []model.Process, cmdline func(int) string) []Match {
	fits := make(map[int]Fit, len(found))
	for _, f := range found {
		fits[f.PID] = f.Fit
	}
	parent := make(map[int]int, len(list))
	for _, p := range list {
		parent[p.PID] = p.PPID
	}
	// contained reports whether pid is the program of a container of that
	// name, whose conmon gives way to it.
	contained := func(pid int) bool {
		conmon := parent[pid]
		if fits[conmon] != Container {
			return false
		}
		_, _, isExec := procpkg.ConmonContainer(cmdline(conmon))
		return !isExec
	}
	fit := func(pid int) Fit {
		if f, ok := fits[pid]; ok && (f < Container || !contained(pid)) {
			return f
		}
		return Container
	}
	out := groupMatches(pidsOf(found), query, list, cmdline, fit)
	if len(out) == 0 { // each only carried the name for another
		for _, f := range found {
			out = append(out, Match{Process: model.Process{PID: f.PID}})
		}
	}
	for i := range out {
		out[i].Fit = fit(out[i].Process.PID)
	}
	slices.SortStableFunc(out, func(a, b Match) int { return cmp.Compare(a.Fit, b.Fit) })
	return out
}

// Closest splits groups, as GroupFound gives them, into those with the
// closest fit and the rest.
func Closest(groups []Match) (best, others []Match) {
	i := slices.IndexFunc(groups, func(m Match) bool { return m.Fit != groups[0].Fit })
	if i < 0 {
		return groups, nil
	}
	return groups[:i], groups[i:]
}

// groupMatches is GroupMatches; fit, unless it's nil, is how closely the name
// fits each match.
func groupMatches(pids []int, query string, list []model.Process, cmdline func(int) string, fit func(int) Fit) []Match {
	byPID := make(map[int]model.Process, len(list))
	for _, p := range list {
		byPID[p.PID] = p
	}
	carrier := map[int]bool{} // only carry the name, for the match they started
	lower := strings.ToLower(query)
	if query != "" {
		pids = containerPrograms(pids, lower, list, byPID, carrier, cmdline)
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

	separate := map[int]bool{} // what they start is a program of its own
	started := map[int][]int{}
	for _, pid := range pids {
		if pp, ok := parent(pid); ok {
			started[pp] = append(started[pp], pid)
		}
	}
	for pid, matches := range started {
		name := programName(byPID[pid].Command)
		named := query == "" || strings.Contains(name, lower)
		if !launchers[name] {
			line := cmdline(pid)
			// An interpreter goes by the script it runs.
			named = named || strings.Contains(scriptOf(splitCmdlineTokens(line)), lower)
			switch {
			case startsOthers[name] || managesOthers(line):
				separate[pid] = true
			case named:
			case carriesName(name, line), len(matches) == 1 && runsCommand(line, cmdline(matches[0])):
				carrier[pid] = true
			}
			continue
		}
		switch {
		case named:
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
			if !carrier[pp] && (fit == nil || fit(pp) <= fit(pid)) {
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

// containerPrograms adds to pids the main program of each container whose name
// holds lower and whose conmon matched, so the conmon gives way to it. The
// conmons of programs `podman exec` started in such a container are marked as
// carriers: they matched by the same name.
func containerPrograms(pids []int, lower string, list []model.Process, byPID map[int]model.Process, carrier map[int]bool, cmdline func(int) string) []int {
	type exec struct {
		pid       int
		container string
	}
	var out []int
	var execs []exec
	found := map[string]bool{} // containers whose main program is known
	for _, pid := range pids {
		out = append(out, pid)
		conmon, ok := byPID[pid]
		if !ok || programName(conmon.Command) != "conmon" {
			continue
		}
		id, name, isExec := procpkg.ConmonContainer(cmdline(pid))
		if !strings.Contains(strings.ToLower(name), lower) {
			continue
		}
		if isExec {
			execs = append(execs, exec{pid, id})
			continue
		}
		if main, ok := firstStarted(conmon, list); ok {
			found[id] = true
			if !slices.Contains(pids, main) {
				out = append(out, main)
			}
		}
	}
	for _, e := range execs {
		if found[e.container] {
			carrier[e.pid] = true
		}
	}
	return out
}

// firstStarted is the first process p started that still runs. A container's
// conmon starts its main program, and may adopt others later.
func firstStarted(p model.Process, list []model.Process) (int, bool) {
	var first model.Process
	for _, c := range list {
		if c.PPID != p.PID || c.PID == p.PID || procpkg.ReusedParent(c, p) {
			continue
		}
		if first.PID == 0 || c.StartedAt.Before(first.StartedAt) || c.StartedAt.Equal(first.StartedAt) && c.PID < first.PID {
			first = c
		}
	}
	return first.PID, first.PID != 0
}

// carriers are the programs told what to call the program they start, on
// their command line or in their title, whatever that program is: a
// container's or a service's monitor, daemon(8), terminal multiplexers and
// npm, by its script where it's shown as node.
var carriers = map[string]bool{
	"conmon": true, "daemon": true, "runsv": true, "s6-supervise": true, "supervise": true,
	"tmux": true, "screen": true, "npm": true, "npm-cli.js": true, "npx-cli.js": true,
}

// carriesName reports whether a program that is one of carriers only carries
// the name a lookup matched. tmux's server calls itself "tmux: server".
func carriesName(name, cmdline string) bool {
	name, _, _ = strings.Cut(name, ":")
	words := splitCmdlineTokens(cmdline)
	return carriers[name] || carriers[firstProgram(words)] || carriers[scriptOf(words)]
}

// runsCommand reports whether the program with the command line parent was
// told to run child: parent ends with child's arguments (flock /tmp/lock
// python3 app.py, uv run app.py) and is another program. A server and its
// worker run the same one, though the worker may be given fewer options.
func runsCommand(parent, child string) bool {
	pw, cw := splitCmdlineTokens(parent), splitCmdlineTokens(child)
	if len(pw) < 2 || len(cw) < 2 {
		return false
	}
	// Joined, as the command may be one argument (tmux new 'python3 app.py').
	args := strings.Join(cw[1:], " ")
	if !strings.HasSuffix(" "+strings.Join(pw[1:], " "), " "+args) {
		return false
	}
	return firstProgram(pw) != firstProgram(cw) || scriptOf(pw) != scriptOf(cw)
}

// firstProgram is the program words, a command line's, start with, without
// its version: python and python3.12 are one.
func firstProgram(words []string) string {
	if len(words) == 0 {
		return ""
	}
	name := strings.TrimSuffix(programName(words[0]), ":")
	if cut := strings.TrimRight(name, "0123456789."); cut != "" {
		return cut
	}
	return name
}

// scriptOf is the file name of the script or the module that words, an
// interpreter's command line, run, or "" for any other program's.
func scriptOf(words []string) string {
	interp := firstProgram(words)
	switch interp {
	case "python", "node", "ruby", "perl":
	default:
		return ""
	}
	script, _, ok := procpkg.ScriptArg(interp, words[1:])
	if !ok {
		return ""
	}
	return programName(script)
}

// managesOthers reports whether a command line is a process manager's: run by
// an interpreter (python3 /usr/bin/supervisord), or pm2's daemon, which
// retitles itself "PM2 v5.3.0: God Daemon" and on Windows is node.exe
// ...\pm2\lib\Daemon.js.
func managesOthers(cmdline string) bool {
	lower := strings.ToLower(cmdline)
	return startsOthers[strings.ToLower(procpkg.CommandProgram(cmdline))] ||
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
			if strings.ContainsAny(w, "cs") { // -c, -lc: a command, not a script; -s: it's read from standard input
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
