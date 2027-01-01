package output

import (
	"fmt"
	"strings"

	"github.com/pranshuparmar/witr/pkg/model"
)

// Listed is one process of the list a lookup gives when it can't explain a
// single one: several programs match equally well, or some only mention the
// name.
type Listed struct {
	Chain []model.Process      // what started it, from the top down to itself
	Under []model.ProcessMatch // the matches that belong to it

	key    string // processes with another key are never on one line
	shared string // what is said below processes with this key
	own    string // what is said below it when it's the only match there
}

// Choice lists a process as one to pick from, by its command line.
func Choice(chain []model.Process, under []model.ProcessMatch) Listed {
	cmdline := chain[len(chain)-1].Cmdline
	line := CommandLine(cmdline)
	return Listed{Chain: chain, Under: under, key: cmdline, shared: line, own: line}
}

// maxMention is the longest argument a list shows whole.
const maxMention = 100

// Mention lists a process that has word in argument, a part of its command
// line. Without argument it has it in its name, which the list shows anyway.
func Mention(chain []model.Process, word, argument string) Listed {
	l := Listed{Chain: chain, key: argument, shared: argument}
	if argument != "" {
		l.own = Excerpt(chain[len(chain)-1].Cmdline, word)
	}
	if len([]rune(argument)) > maxMention {
		l.shared = Excerpt(argument, word)
	}
	return l
}

func (l Listed) pid() int { return l.Chain[len(l.Chain)-1].PID }

// entry is a chain in the list and what is said below it.
type entry struct {
	chain   []model.Process
	pids    []int        // of the processes at its end
	matched map[int]bool // the ones above them that matched too
	under   []model.ProcessMatch
	lines   []string
}

// entries puts processes on one line that nothing in the list would tell
// apart: the same program, started by the same process, with the same line
// below. A match that started another one is in that one's chain.
func entries(list []Listed) []entry {
	byPID := make(map[int]Listed, len(list))
	for _, l := range list {
		byPID[l.pid()] = l
	}
	linked := map[int]bool{}
	for _, l := range list {
		for _, p := range l.Chain[:len(l.Chain)-1] {
			if m, ok := byPID[p.PID]; ok && len(m.Under) == 0 && len(m.Chain) < len(l.Chain) {
				linked[p.PID] = true
			}
		}
	}
	var order []string
	alike := map[string][]Listed{}
	for _, l := range list {
		if linked[l.pid()] {
			continue
		}
		last := l.Chain[len(l.Chain)-1]
		var k strings.Builder
		for _, p := range l.Chain[:len(l.Chain)-1] {
			fmt.Fprintf(&k, "%d ", p.PID)
		}
		fmt.Fprintf(&k, "%v %d %q %q", last.ParentExited, last.PPID, ChainName(last), l.key)
		if len(l.Under) > 0 {
			fmt.Fprintf(&k, " %d", last.PID)
		}
		if alike[k.String()] == nil {
			order = append(order, k.String())
		}
		alike[k.String()] = append(alike[k.String()], l)
	}
	var out []entry
	said := map[int]bool{} // the linked matches with a line in an entry above
	for _, k := range order {
		group := alike[k]
		e := entry{chain: group[0].Chain, under: group[0].Under, matched: map[int]bool{}}
		var about []Listed
		for _, p := range e.chain[:len(e.chain)-1] {
			if !linked[p.PID] {
				continue
			}
			e.matched[p.PID] = true
			if !said[p.PID] {
				said[p.PID] = true
				about = append(about, byPID[p.PID])
			}
		}
		for _, l := range group {
			e.pids = append(e.pids, l.pid())
		}
		e.lines = linesBelow(append(about, group...), len(e.matched)+len(group))
		out = append(out, e)
	}
	return out
}

// linesBelow is what is said below a chain about the matches in it, matched
// in all. A line that isn't about all of them names those it's about.
func linesBelow(about []Listed, matched int) []string {
	var keys []string
	by := map[string][]Listed{}
	for _, l := range about {
		if by[l.key] == nil {
			keys = append(keys, l.key)
		}
		by[l.key] = append(by[l.key], l)
	}
	var out []string
	for _, k := range keys {
		ls := by[k]
		line := ls[0].shared
		if len(ls) == 1 {
			line = ls[0].own
		}
		if line == "" {
			continue
		}
		if len(ls) < matched {
			pids := make([]int, len(ls))
			for i, l := range ls {
				pids[i] = l.pid()
			}
			line = "pid " + joinPIDs(pids) + ": " + line
		}
		out = append(out, line)
	}
	return out
}

func joinPIDs(pids []int) string {
	return strings.Trim(strings.ReplaceAll(fmt.Sprint(pids), " ", ", "), "[]")
}

func printEntries(p Printer, list []Listed, numbered, colorEnabled bool) {
	for i, e := range entries(list) {
		if numbered {
			p.Printf("[%d] ", i+1)
		} else {
			p.Printf("  ")
		}
		printChain(p, e.chain, e.matched, e.pids, colorEnabled)
		p.Printf("%s\n", UnderMatch(e.under))
		for _, line := range e.lines {
			p.Printf("    %s\n", line)
		}
	}
}

// PrintChoices lists the processes that match a target equally well, and names
// those it fits less closely and what of that name failed. name is the one
// looked up, "" for another kind of target; pick is the command that explains one of them, every the one that explains them
// all, or "".
func PrintChoices(p Printer, name string, list []Listed, near []model.NearMatch, failed []model.Ending, pick, every string, colorEnabled bool) {
	p.Printf("Multiple matching processes found:\n\n")
	printEntries(p, list, true, colorEnabled)
	if line := NearMatches(near); line != "" {
		p.Printf("\nNear matches: %s\n", line)
	}
	if len(failed) > 0 {
		p.Println()
		printNotRunning(p, name, failed, colorEnabled)
	}
	p.Printf("\nRe-run with:\n  %s\n", pick)
	if every != "" {
		p.Printf("\nOr explain every match:\n  %s\n", every)
	}
}

// PrintMentions lists the processes that only mention a name nothing running
// has: on their command lines or, with inName, inside a word of their names.
// It ends with how to explain them; every is the command for all of them.
func PrintMentions(p Printer, list []Listed, inName, env bool, every string, colorEnabled bool) {
	one := len(list) == 1
	switch {
	case one && inName:
		p.Printf("1 process has it only as part of a word in its name:\n")
	case one:
		p.Printf("1 process mentions it on its command line:\n")
	case inName:
		p.Printf("%d processes have it only as part of a word in their names:\n", len(list))
	default:
		p.Printf("%d processes mention it on their command lines:\n", len(list))
	}
	printEntries(p, list, false, colorEnabled)
	pid, view := "<pid>", ""
	if one {
		pid = fmt.Sprint(list[0].pid())
	}
	if env {
		view = " --env"
	}
	p.Printf("\nIf that's what you mean, run:\n  witr --pid %s%s\n", pid, view)
	if !one {
		p.Printf("\nOr explain every one:\n  %s\n", every)
	}
}
