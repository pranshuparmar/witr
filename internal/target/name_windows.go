//go:build windows

package target

import (
	"fmt"
	"os"
	"strings"

	procpkg "github.com/pranshuparmar/witr/internal/proc"
)

// ResolveName matches running processes by name (and, when needed, command
// line). The first pass uses ToolHelp32 (instant, no PowerShell) and matches
// against the executable basename. If nothing matches and the user wants
// fuzzy/exact-token matching that includes the command line, only then do we
// pay for per-PID PEB reads — bounded to candidates that survive a cheap
// pre-filter.
func ResolveName(name string, exact bool) ([]int, error) {
	procs, err := procpkg.ListProcessSnapshot()
	if err != nil {
		return nil, fmt.Errorf("enumerate processes: %w", err)
	}

	lowerName := strings.ToLower(name)
	skip, nameOnly := callerChain()
	// So is witr's own console host: the conhost.exe Windows starts for a
	// console program that got a console of its own.
	self := os.Getpid()
	for _, p := range procs {
		if p.PPID == self && strings.EqualFold(p.Command, "conhost.exe") {
			skip[p.PID] = true
		}
	}

	// Pass 1: name-only match against the executable basename. This is
	// equivalent to what `Get-CimInstance Win32_Process | Select Name`
	// returned and covers the typical `witr chrome.exe` case.
	var pids []int
	var nameMatched bool
	for _, p := range procs {
		if skip[p.PID] {
			continue
		}
		exeLower := strings.ToLower(p.Command)
		var match bool
		if exact {
			// "-x notepad" finds notepad.exe, as typing it at a prompt does.
			match = exeLower == lowerName || exeLower == lowerName+".exe"
		} else {
			match = strings.Contains(exeLower, lowerName)
		}
		if match {
			pids = append(pids, p.PID)
			nameMatched = true
		}
	}
	if nameMatched {
		return pids, nil
	}

	// A service goes by its own name and the one the Services console shows,
	// which its program often doesn't have: Spooler runs spoolsv.exe.
	if pid := procpkg.ServicePID(name); pid > 0 && !skip[pid] {
		return []int{pid}, nil
	}

	// Pass 2: cmdline match. Resolving the command line on Windows requires
	// reading each candidate's PEB, which is more expensive than the snapshot
	// scan. Only do it when the names gave nothing, and bound the
	// work by skipping witr's callers.
	for _, p := range procs {
		if skip[p.PID] || nameOnly[p.PID] {
			continue
		}
		// Best-effort PEB read; if denied (e.g. SYSTEM-owned), skip.
		info, err := procpkg.GetProcessDetailedInfo(p.PID)
		if err != nil {
			continue
		}
		cmdLower := strings.ToLower(info.CommandLine)
		var match bool
		if exact {
			match = MatchesExactToken(cmdLower, lowerName) ||
				!strings.HasSuffix(lowerName, ".exe") && MatchesExactToken(cmdLower, lowerName+".exe")
		} else {
			match = strings.Contains(cmdLower, lowerName)
		}
		if match {
			pids = append(pids, p.PID)
		}
	}

	if len(pids) == 0 {
		return nil, NotFound("no process found matching: %s", name)
	}
	return pids, nil
}
