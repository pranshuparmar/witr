package output

import (
	"fmt"
	"io"

	"github.com/pranshuparmar/witr/pkg/model"
)

func RenderShort(w io.Writer, r model.Result, colorEnabled bool) {
	p := NewPrinter(w)
	var pids []int
	if n := len(r.Ancestry); n > 0 {
		pids = []int{r.Ancestry[n-1].PID}
	}
	printChain(p, r.Ancestry, nil, pids, colorEnabled)
	p.Println()
}

// printChain prints what started a process on one line, down to the process
// itself, or to several alike with the given PIDs. The end stands out, and so
// do the processes above it that are in matched.
func printChain(p Printer, chain []model.Process, matched map[int]bool, pids []int, colorEnabled bool) {
	for i, proc := range chain {
		if i > 0 {
			if colorEnabled {
				p.Printf("%s → %s", ColorMagenta, ColorReset)
			} else {
				p.Print(" → ")
			}
		}
		if gap := ParentGap(chain, i); gap != "" {
			if colorEnabled {
				p.Printf("%s%s%s%s → %s", ColorDimYellow, gap, ColorReset, ColorMagenta, ColorReset)
			} else {
				p.Printf("%s → ", gap)
			}
		}

		pid, last := fmt.Sprint(proc.PID), i == len(chain)-1
		if last {
			pid = joinPIDs(pids)
		}
		if colorEnabled {
			nameColor := ansiString("")
			if last || matched[proc.PID] {
				nameColor = ColorGreen
			}
			p.Printf("%s%s%s (%spid %s%s)", nameColor, ChainName(proc), ColorReset, ColorDim, pid, ColorReset)
		} else {
			p.Printf("%s (pid %s)", ChainName(proc), pid)
		}
	}
}

// ParentGap returns the placeholder shown just above chain[i] when the process
// that started it has exited, or "" when the chain is intact there. At the top
// of a chain the exited parent's PID is still known, unless it's PID 1, which
// witr can't read there; that one, like a parent further down, adopted the
// process, and its original parent is unknown.
func ParentGap(chain []model.Process, i int) string {
	p := chain[i]
	if !p.ParentExited {
		return ""
	}
	if i == 0 && p.PPID > 1 {
		return fmt.Sprintf("? (parent pid %d exited)", p.PPID)
	}
	return "? (original parent exited)"
}

// ChainName returns a display name for an ancestry or child node, falling back
// to the command line and then a placeholder when the process name couldn't be
// read (e.g. a protected or already-exited Windows ancestor that exposes
// neither an image name nor a command line).
func ChainName(p model.Process) string {
	if p.Command != "" {
		return p.Command
	}
	if p.Cmdline != "" {
		return p.Cmdline
	}
	return "(unknown)"
}
