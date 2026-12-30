//go:build !windows

package proc

import (
	"fmt"
	"runtime"
	"slices"
	"strings"

	"github.com/pranshuparmar/witr/internal/batch"
	"github.com/pranshuparmar/witr/pkg/model"
)

// onlyStarts are the programs that start others and never leave them a socket
// they don't hold themselves: shells and small inits open none, nor do sleep
// and tail, which scripts end in to keep a container running, and process
// managers keep the ones they pass on (supervisord's fcgi-program).
var onlyStarts = map[string]bool{
	"sh": true, "bash": true, "dash": true, "ash": true, "ksh": true, "mksh": true, "zsh": true, "fish": true, "busybox": true,
	"init": true, "tini": true, "docker-init": true, "dumb-init": true, "catatonit": true,
	"runit": true, "runit-init": true, "runsvdir": true, "openrc-init": true, "s6-svscan": true,
	"supervisord": true, "circusd": true, "monit": true,
	"sleep": true, "tail": true,
}

// markLeftWorkers finds the processes of chain that a server left behind with
// its other workers when it was killed. A daemon that put itself in the
// background is adopted by init as they are, but it's alone, while these hold
// one listening socket together, which the process that started them opened.
//
// It also marks the parent of those that adopted can't tell from the
// adopter's own children: a server that a container's PID 1 started, or the
// script that PID 1 was, stays in PID 1's session, and so do its workers.
// They aren't PID 1's when it doesn't hold their socket and can't have
// opened it: it's a program that opens none for others (onlyStarts), or the
// workers were forked by another program than the one it runs (forkedBelow).
// On macOS a job and what it starts stay in launchd's session the same way.
func markLeftWorkers(chain []model.Process) {
	for i := range chain {
		p := &chain[i]
		var parent model.Process
		switch {
		case p.SessionLeader != 0:
			parent.PID = p.PPID // it adopted p, but isn't in the chain
		case i > 0:
			parent = chain[i-1]
		case p.ParentExited && p.PPID == 1:
			parent.PID = 1 // it adopted p, but witr can't read it
		default:
			continue
		}
		if !p.ParentExited && !mayBeAdopted(*p, parent) {
			continue
		}
		program := strings.TrimPrefix(CommandProgram(parent.Cmdline), "-") // a login shell's "-sh"
		// On macOS most processes are launchd's own, many with the same name,
		// and forkedBelow tells them without the lsof runs listenerHolders needs.
		if runtime.GOOS == "darwin" && !p.ParentExited && !onlyStarts[program] && !forkedApart(*p, parent, nil) {
			continue
		}
		workers := sameProgram(*p, parent.PID)
		if len(workers) == 0 {
			continue
		}
		holders, unknown := holdersOnce(*p, append(workers, parent.PID))
		if !p.ParentExited {
			if slices.Contains(holders, parent.PID) || slices.Contains(unknown, parent.PID) ||
				!onlyStarts[program] && !forkedApart(*p, parent, holders) {
				continue
			}
		}
		holders = slices.DeleteFunc(holders, func(pid int) bool { return pid == parent.PID })
		if len(holders) > 0 {
			p.ParentExited = true
			p.LeftWorkers = len(holders)
		}
	}
}

// holdersOnce is listenerHolders, asked once in a run about the same
// processes: each process below p has p in its own chain, and on macOS every
// answer takes two runs of lsof.
func holdersOnce(p model.Process, pids []int) (holders, unknown []int) {
	key := fmt.Sprint(p.PID, slices.Sorted(slices.Values(pids)))
	h := knownHolders.Get(key, func() holding {
		holders, unknown := listenerHolders(p, pids)
		return holding{holders, unknown}
	})
	return slices.Clone(h.holders), h.unknown // the caller takes some out
}

type holding struct{ holders, unknown []int }

var knownHolders batch.Memo[string, holding]

// forkedApart is forkedBelow; a variable for tests.
var forkedApart = forkedBelow

// mayBeAdopted reports whether child can be an orphan that parent adopted
// though both are in one session. A session leader is a program started on
// its own.
func mayBeAdopted(child, parent model.Process) bool {
	known := child.Session > 0 || runtime.GOOS == "linux"
	return known && child.Session != child.PID && adopts(parent)
}

// allProcesses is SharedProcessSnapshot; a variable for tests.
var allProcesses = SharedProcessSnapshot

// sameProgram lists the other processes with p's name that have the parent
// parentPID, leaving out the leader of p's session: it may be what started p.
func sameProgram(p model.Process, parentPID int) []int {
	list, err := allProcesses()
	if err != nil {
		return nil
	}
	i := slices.IndexFunc(list, func(q model.Process) bool { return q.PID == p.PID })
	if i < 0 {
		return nil
	}
	var pids []int
	for _, q := range list {
		if q.PPID == parentPID && q.Command == list[i].Command && q.PID != p.PID && q.PID != p.Session {
			pids = append(pids, q.PID)
		}
	}
	return pids
}
