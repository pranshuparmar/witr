package output

import (
	"fmt"
	"io"
	"strings"

	"github.com/pranshuparmar/witr/pkg/model"
)

// maxMatchedPIDs is how many PIDs a line names before it counts the rest.
const maxMatchedPIDs = 10

// AlsoMatched says which other matches of the target belong to the program
// shown: "4 nginx processes under it (pid 11, 12, 13, 14)", or "" for none.
// It says only that the process started them, not what they do: a browser's
// are renderers, sshd's are logins. A port's, which share the socket of the
// process shown, are "3 more orphaned nginx processes sharing its socket"
// when orphaned says that one's parent exited: theirs was the same.
func AlsoMatched(under []model.ProcessMatch, orphaned bool) string {
	if len(under) == 0 {
		return ""
	}
	name := under[0].Command + " "
	for _, m := range under {
		if m.Command != under[0].Command || m.Command == "" {
			name = ""
			break
		}
	}
	noun := "processes"
	if len(under) == 1 {
		noun = "process"
	}
	if under[0].SharesSocket {
		if orphaned {
			name = "orphaned " + name
		}
		return SanitizeTerminalLine(fmt.Sprintf("%d more %s%s sharing its socket (%s)", len(under), name, noun, pidList(under)))
	}
	return SanitizeTerminalLine(fmt.Sprintf("%d %s%s under it (%s)", len(under), name, noun, pidList(under)))
}

// UnderMatch is what follows a process in a list of several matches when
// other matches belong to it: ", and 2 under it (pid 11, 12)", ", and 2 more
// sharing its socket (pid 11, 12)", or "".
func UnderMatch(under []model.ProcessMatch) string {
	if len(under) == 0 {
		return ""
	}
	if under[0].SharesSocket {
		return fmt.Sprintf(", and %d more sharing its socket (%s)", len(under), pidList(under))
	}
	return fmt.Sprintf(", and %d under it (%s)", len(under), pidList(under))
}

func pidList(ms []model.ProcessMatch) string {
	var pids []string
	for _, m := range ms[:min(len(ms), maxMatchedPIDs)] {
		pids = append(pids, fmt.Sprint(m.PID))
	}
	s := "pid " + strings.Join(pids, ", ")
	if more := len(ms) - maxMatchedPIDs; more > 0 {
		s += fmt.Sprintf(", and %d more", more)
	}
	return s
}

// printAlsoMatched prints AlsoMatched's line, when there is one, below the
// Process line.
func printAlsoMatched(p Printer, r model.Result, colorEnabled bool) {
	orphaned := len(r.Ancestry) > 0 && r.Ancestry[len(r.Ancestry)-1].ParentExited
	line := AlsoMatched(r.AlsoMatched, orphaned)
	switch {
	case line == "":
	case colorEnabled:
		p.Printf("%sAlso matched%s: %s\n", ColorBlue, ColorReset, line)
	default:
		p.Printf("Also matched: %s\n", line)
	}
}

// RenderTree prints r's process in the tree of what started it and what it
// started, and below it the other processes holding its port, which the tree
// can't show: they're beside it, not under it.
func RenderTree(w io.Writer, r model.Result, colorEnabled bool) {
	PrintTree(w, r.Ancestry, r.Children, colorEnabled)
	if len(r.AlsoMatched) > 0 && r.AlsoMatched[0].SharesSocket {
		printAlsoMatched(NewPrinter(w), r, colorEnabled)
	}
}
