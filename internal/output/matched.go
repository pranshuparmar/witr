package output

import (
	"fmt"
	"io"
	"strings"

	"github.com/pranshuparmar/witr/pkg/model"
)

// maxMatchedPIDs is how many PIDs a report names before it counts the rest.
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
		return SanitizeTerminalLine(fmt.Sprintf("%d more %s%s sharing its socket (%s)", len(under), name, noun, pidList(under, maxMatchedPIDs)))
	}
	return SanitizeTerminalLine(fmt.Sprintf("%d %s%s under it (%s)", len(under), name, noun, pidList(under, maxMatchedPIDs)))
}

// UnderMatch is what follows a process in a list of several matches when
// other matches belong to it: ", and 2 under it (pid 11, 12)", ", and 2 more
// sharing its socket (pid 11, 12)", or "". A list to pick from has every PID.
func UnderMatch(under []model.ProcessMatch) string {
	if len(under) == 0 {
		return ""
	}
	if under[0].SharesSocket {
		return fmt.Sprintf(", and %d more sharing its socket (%s)", len(under), pidList(under, len(under)))
	}
	return fmt.Sprintf(", and %d under it (%s)", len(under), pidList(under, len(under)))
}

// pidList names the first limit PIDs of ms and counts the rest.
func pidList(ms []model.ProcessMatch, limit int) string {
	var pids []string
	for _, m := range ms[:min(len(ms), limit)] {
		pids = append(pids, fmt.Sprint(m.PID))
	}
	s := "pid " + strings.Join(pids, ", ")
	if more := len(ms) - limit; more > 0 {
		s += fmt.Sprintf(", and %d more", more)
	}
	return s
}

// maxNearMatches is how many of the matches that fit less closely a report
// names before it counts the rest.
const maxNearMatches = 5

// NearMatches names the programs a name fits less closely than the one shown:
// "ssh-agent (pid 812), sshd (pid 90)", or "" for none.
func NearMatches(near []model.NearMatch) string {
	var names []string
	for _, m := range near[:min(len(near), maxNearMatches)] {
		names = append(names, fmt.Sprintf("%s (pid %d)", m.Command, m.PID))
	}
	s := strings.Join(names, ", ")
	if more := len(near) - maxNearMatches; more > 0 {
		s += fmt.Sprintf(", and %d more", more)
	}
	return SanitizeTerminalLine(s)
}

// maxMatched is the longest argument printMatched shows whole. A class path
// can have thousands of files in it.
const maxMatched = 200

// printMatched says how the name looked up fits the process, when its own
// name doesn't have it, and names the programs it fits less closely.
func printMatched(p Printer, r model.Result, colorEnabled bool) {
	line := func(label, value string) {
		if colorEnabled {
			p.Printf("%s%s%s%s: %s\n", ColorBlue, label, ColorReset, strings.Repeat(" ", 12-len(label)), value)
		} else {
			p.Printf("%-12s: %s\n", label, value)
		}
	}
	switch r.MatchedBy {
	case "app":
		line("Matched", "by the name of the app it's part of")
	case "argument":
		switch arg := r.MatchedArgument; {
		case arg == "":
			line("Matched", "by its program's path")
		case len(arg) > maxMatched:
			line("Matched", "by "+Excerpt(arg, strings.TrimSpace(r.Target.Value))+" on its command line")
		default:
			line("Matched", "by "+SanitizeTerminalLine(arg)+" on its command line")
		}
	case "container":
		line("Matched", "by its container's name")
	}
	if near := NearMatches(r.NearMatches); near != "" {
		line("Near matches", near)
	}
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
