//go:build linux || darwin || freebsd

package target

import (
	"os"
	"slices"
	"time"

	"golang.org/x/sys/unix"

	procpkg "github.com/pranshuparmar/witr/internal/proc"
)

// pipelineSpread is how far apart a shell starts the programs of a pipeline
// at most.
const pipelineSpread = 2 * time.Second

// pipeUser is what pipeline goes by for one process.
type pipeUser struct {
	parent int
	pipes  []procpkg.PipeEnd
	closed bool // its descriptors can't be read
}

// startOf is when a process started, zero when it can't be read.
func startOf(pid int) time.Time {
	p, err := procpkg.ReadProcess(pid)
	if err != nil {
		return time.Time{}
	}
	return p.StartedAt
}

// pipelineMates are those of pids that get witr's output (witr nginx | grep
// nginx): their command lines say what the user looks for, not what they are.
// launchers are witr and the programs that launched it, such as sudo or a
// script.
func pipelineMates(launchers map[int]bool, pids []int) map[int]bool {
	sessions := map[int]bool{} // sudo may give witr one of its own
	for pid := range launchers {
		if s, err := unix.Getsid(pid); err == nil {
			sessions[s] = true
		}
	}
	procs := make(map[int]pipeUser, len(pids))
	for _, pid := range pids {
		u := pipeUser{parent: procpkg.ParentPID(pid)}
		if s, err := unix.Getsid(pid); err == nil && sessions[s] {
			u.pipes, err = procpkg.PipeEnds(pid)
			u.closed = err != nil
		}
		procs[pid] = u
	}
	return pipeline(os.Getpid(), launchers, procs, startOf)
}

// pipeline follows the pipes from witr's output to whatever reads it,
// directly or through others, and to what those started. A service that the
// same script started may write to the same pipe as witr, but doesn't read
// it.
func pipeline(witr int, launchers map[int]bool, procs map[int]pipeUser, started func(pid int) time.Time) map[int]bool {
	// What started witr may read its output too, as a CI runner does. It has
	// started much else.
	above := map[int]bool{}
	captured := map[string]bool{} // the pipes those read
	for pid := witr; pid > 0 && !above[pid]; pid = procs[pid].parent {
		above[pid] = true
		for _, e := range procs[pid].pipes {
			captured[e.ID] = captured[e.ID] || !e.Write
		}
	}
	output := map[string]bool{} // the pipes witr's output is in
	var heads []int             // what a shell started at the head of a pipeline
	for pid := range launchers {
		for _, e := range procs[pid].pipes {
			if e.Write && (e.FD == 1 || e.FD == 2) {
				output[e.ID] = true
				if !captured[e.ID] {
					heads = append(heads, pid)
				}
			}
		}
	}
	if len(heads) > 0 { // through others whose pipes can't be read (su alice -c "witr nginx" | tee)
		for pid := range launchers {
			if procs[pid].closed {
				heads = append(heads, pid)
			}
		}
	}
	mates := map[int]bool{}
	if len(output) == 0 {
		return mates
	}
	reads := func(p pipeUser) bool {
		for _, e := range p.pipes {
			if !e.Write && output[e.ID] {
				return true
			}
		}
		return false
	}
	// Of another user's program (witr nginx | sudo tee nginx.txt) only the
	// shell and the time tell: a pipeline is started from left to right.
	beside := func(pid int) bool {
		return slices.ContainsFunc(heads, func(head int) bool {
			if procs[pid].parent != procs[head].parent {
				return false
			}
			from, at := started(head), started(pid)
			return !from.IsZero() && !at.Before(from) && at.Sub(from) < pipelineSpread
		})
	}
	// What follows such a program (witr nginx | sudo tee nginx.txt | grep nginx)
	// reads a pipe that nobody is seen to write to, and that what started witr
	// doesn't read too, as a script's own input.
	written := map[string]bool{}
	for _, p := range procs {
		for _, e := range p.pipes {
			written[e.ID] = written[e.ID] || e.Write
		}
	}
	readsHidden := func(p pipeUser) bool {
		return slices.ContainsFunc(p.pipes, func(e procpkg.PipeEnd) bool {
			return !e.Write && !written[e.ID] && !captured[e.ID]
		})
	}
	hidden := false // the pipeline has a program whose pipes can't be read
	for more := true; more; {
		more = false
		for pid, p := range procs {
			if mates[pid] || above[pid] {
				continue
			}
			if !mates[p.parent] && !reads(p) && (!p.closed && (!hidden || !readsHidden(p)) || !beside(pid)) {
				continue
			}
			mates[pid], more = true, true
			hidden = hidden || p.closed
			for _, e := range p.pipes {
				output[e.ID] = output[e.ID] || e.Write
			}
		}
	}
	return mates
}
