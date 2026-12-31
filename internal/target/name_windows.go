//go:build windows

package target

import (
	"fmt"
	"os"
	"slices"
	"strings"

	procpkg "github.com/pranshuparmar/witr/internal/proc"
	"github.com/pranshuparmar/witr/pkg/model"
)

// FindName finds the processes name fits in any way, the closest first.
// Names come from ToolHelp32 (instant, no PowerShell). A command line means
// reading the process's PEB, which costs more, so only programs that run a
// script are asked for theirs, and the others only when no process's name or
// script has the name.
func FindName(name string) ([]Found, error) {
	procs, err := procpkg.ListProcessSnapshot()
	if err != nil {
		return nil, fmt.Errorf("enumerate processes: %w", err)
	}
	l := lookup{name: name, services: procpkg.ServicePIDs}
	l.skip, l.nameOnly = windowsCallers(procs)
	l.pipeline = pipelineMates
	l.candidates = candidatesOf(procs)
	found := withServices(name, l.find())
	if !slices.ContainsFunc(found, func(f Found) bool { return f.Fit.Explains() && f.Fit.ByName() }) {
		for i, c := range l.candidates {
			if c.Cmdline == "" && !l.skip[c.PID] && !l.nameOnly[c.PID] {
				l.candidates[i].Cmdline = commandLine(c.PID)
			}
		}
		found = l.find()
	}
	if len(found) == 0 {
		return nil, NameNotFound(name)
	}
	return found, nil
}

// candidates are the running processes as a name lookup sees them at first.
func candidates() ([]Candidate, error) {
	procs, err := procpkg.ListProcessSnapshot()
	return candidatesOf(procs), err
}

func candidatesOf(procs []model.Process) []Candidate {
	out := make([]Candidate, len(procs))
	for i, p := range procs {
		out[i] = Candidate{PID: p.PID, Names: []string{p.Command}}
		if runsScripts(p.Command) {
			out[i].Cmdline = commandLine(p.PID)
		}
	}
	return out
}

// commandLine is pid's command line, "" where Windows denies it (a service's,
// for a user).
func commandLine(pid int) string {
	info, err := procpkg.GetProcessDetailedInfo(pid)
	if err != nil {
		return ""
	}
	return info.CommandLine
}

// runsScripts reports whether a program is an interpreter or a shell.
func runsScripts(exe string) bool {
	switch firstProgram([]string{exe}) {
	case "python", "node", "ruby", "perl", "cmd", "powershell", "pwsh",
		"sh", "bash", "zsh", "fish", "dash", "ash", "ksh", "mksh", "csh", "tcsh", "nu", "elvish", "xonsh":
		return true
	}
	return false
}

// windowsCallers is callerChain with witr's own console host: the conhost.exe
// Windows starts for a console program that got a console of its own.
func windowsCallers(procs []model.Process) (skip, nameOnly map[int]bool) {
	skip, nameOnly = callerChain()
	self := os.Getpid()
	for _, p := range procs {
		if p.PPID == self && strings.EqualFold(p.Command, "conhost.exe") {
			skip[p.PID] = true
		}
	}
	return skip, nameOnly
}

// resolveExact finds processes whose whole name is name, or when there are
// none, those with it as a whole argument, as on every OS. "-x notepad" finds
// notepad.exe, as typing it at a prompt does.
func resolveExact(name string) ([]int, error) {
	procs, err := procpkg.ListProcessSnapshot()
	if err != nil {
		return nil, fmt.Errorf("enumerate processes: %w", err)
	}
	lower := strings.ToLower(name)
	skip, nameOnly := windowsCallers(procs)
	var byName, byCmdline []int
	for _, p := range procs {
		if exe := strings.ToLower(p.Command); !skip[p.PID] && (exe == lower || exe == lower+".exe") {
			byName = append(byName, p.PID)
		}
	}
	services := procpkg.ServicePIDs(name) // a service's name in any case
	if len(services)+len(byName) == 0 {
		for _, p := range procs {
			if skip[p.PID] || nameOnly[p.PID] {
				continue
			}
			line := strings.ToLower(commandLine(p.PID))
			if MatchesExactToken(line, lower) || !strings.HasSuffix(lower, ".exe") && MatchesExactToken(line, lower+".exe") {
				byCmdline = append(byCmdline, p.PID)
			}
		}
		byCmdline = outsidePipeline(byCmdline, skip, nil) // Windows has no list to go by
	}
	return mergeExact(name, services, byName, byCmdline)
}
