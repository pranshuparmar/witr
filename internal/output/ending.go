package output

import (
	"fmt"
	"io"
	"slices"
	"strings"
	"time"

	"github.com/pranshuparmar/witr/internal/ending"
	"github.com/pranshuparmar/witr/pkg/model"
)

// endingColors is the palette of the views of what isn't running, empty
// without color. bold is for what a line is about: a name, a state, how it
// ended.
type endingColors struct {
	blue, cyan, magenta, yellow, bold, reset ansiString
}

func endingPalette(color bool) endingColors {
	if !color {
		return endingColors{}
	}
	return endingColors{ColorBlue, ColorCyan, ColorMagenta, ColorYellow, ColorBold, ColorReset}
}

// lastOutputLines is how many lines of a program's last output the report
// shows; --verbose shows all witr kept.
const lastOutputLines = 3

// RenderEnding explains why the first of the report's endings isn't running,
// and names the others.
func RenderEnding(w io.Writer, t model.Target, r ending.Report, color, verbose bool) {
	if len(r.Endings) == 0 {
		return
	}
	p := NewPrinter(w)
	c := endingPalette(color)
	endingLine(p, c.blue, "Target", t.Value, c)
	p.Println()
	e := r.Endings[0]
	renderEnding(p, e, append(slices.Clone(e.Notes), r.Notes...), c, verbose)
	if others := r.Endings[1:]; len(others) > 0 {
		p.Printf("\n%sAlso Not Running%s :\n", c.blue, c.reset)
		shown := others
		if !verbose && len(others) > maxOthers {
			shown = others[:maxOthers]
		}
		printEndings(p, shown, c)
		if n := len(others) - len(shown); n > 0 {
			p.Printf("  and %d more (--verbose lists them)\n", n)
		}
		if t.Type == model.TargetName {
			p.Printf("  see %s\n", DownCommand(t.Value))
		}
	}
}

// printEndings names endings, one in a line.
func printEndings(p Printer, list []model.Ending, c endingColors) {
	for _, e := range list {
		p.Printf("  %s%s [%s]%s ", c.bold, e.Name, string(e.State), c.reset)
		printEndSteps(p, e.Chain, c)
		p.Println()
	}
}

// endingLine prints a line of a report, unless it has no value.
func endingLine(p Printer, col ansiString, label, value string, c endingColors) {
	if value != "" {
		p.Printf("%s%s%s%s: %s\n", col, ansiString(label), c.reset, ansiString(strings.Repeat(" ", max(12-len(label), 1))), value)
	}
}

// renderEnding explains in full why one thing isn't running.
func renderEnding(p Printer, e model.Ending, notes []string, c endingColors, verbose bool) {
	line := func(col ansiString, label, value string) { endingLine(p, col, label, value, c) }
	p.Printf("%sNot Running%s : %s%s [%s]%s\n", c.blue, c.reset, c.bold, e.Name, string(e.State), c.reset)
	line(c.blue, "Description", described(e))
	line(c.blue, "User", e.User)
	command := e.Cmdline
	if command == "" && e.Command != e.Name {
		command = e.Command
	}
	line(c.blue, "Command", CommandLine(command))
	line(c.blue, "Ran Under", e.Under)
	line(c.magenta, "Started", when(e.StartedAt))
	line(c.magenta, "Ended", endedText(e))
	line(c.magenta, "Restarts", restartsValue(e.Restarts, e.RestartPolicy))

	p.Printf("\n%sWhy It Isn't Running%s :\n  ", c.magenta, c.reset)
	printEndSteps(p, e.Chain, c)
	p.Println()

	if EndingSource(e)+e.File+startsText(e)+e.Logs+e.Report != "" {
		p.Println()
	}
	line(c.cyan, "Source", EndingSource(e))
	line(c.cyan, fileLabel(e.Type), e.File)
	line(c.cyan, "Starts", startsText(e))
	line(c.cyan, "Logs", e.Logs)
	line(c.cyan, "Crash Log", e.Report)

	if lines := e.LastOutput; len(lines) > 0 {
		skipped := e.OutputGap
		if !verbose {
			lines, skipped = ending.KeyLines(lines, lastOutputLines)
		}
		p.Printf("\n%sLast Output%s :", c.cyan, c.reset)
		if e.OutputMixed {
			p.Printf(" (some may be from earlier runs: they share the file)")
		}
		p.Println()
		for i, l := range lines {
			p.Printf("  %s\n", strings.ReplaceAll(l, "\t", "  "))
			if i == 0 && skipped {
				p.Println("  …")
			}
		}
	}

	if len(notes) > 0 {
		p.Println()
		line(c.yellow, "Notes", strings.Join(notes, ", "))
	}
}

// maxOthers is how many other endings a report names.
const maxOthers = 5

// described is what's known of the thing beside its name.
func described(e model.Ending) string {
	if e.Description == e.Name {
		return ""
	}
	return e.Description
}

// printEndSteps prints a chain of steps on one line, as "Why It Exists" does
// its processes.
func printEndSteps(p Printer, steps []model.EndStep, c endingColors) {
	for i, s := range steps {
		if i > 0 {
			p.Printf(" %s→%s ", c.magenta, c.reset)
		}
		bold := ansiString("") // how it ended
		if i == len(steps)-1 {
			bold = c.bold
		}
		if s.Program == "" {
			p.Printf("%s%s%s", bold, s.What, c.reset)
			continue
		}
		p.Printf("%s", s.Program)
		if s.PID > 0 {
			p.Printf(" (pid %d)", s.PID)
		}
		if s.What != "" {
			p.Printf(" %s%s%s", bold, s.What, c.reset)
		}
	}
}

// RenderEndingShort prints why something isn't running on one line.
func RenderEndingShort(w io.Writer, e model.Ending, color bool) {
	p := NewPrinter(w)
	c := endingPalette(color)
	p.Printf("%s%s [%s]%s ", c.bold, e.Name, string(e.State), c.reset)
	printEndSteps(p, e.Chain, c)
	p.Println()
}

// EndChainText is a chain of steps as plain text.
func EndChainText(steps []model.EndStep) string {
	var b strings.Builder
	printEndSteps(NewPrinter(&b), steps, endingColors{})
	return b.String()
}

// when is a time as the report shows it: how long ago, and exactly.
func when(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	rel, abs := FormatStartedAt(t)
	return rel + " (" + abs + ")"
}

// endedText is when the last run ended and how long it lasted.
func endedText(e model.Ending) string {
	s := when(e.EndedAt)
	if s != "" && !e.StartedAt.IsZero() && !e.EndedAt.Before(e.StartedAt) {
		s += ", after " + spanText(e.EndedAt.Sub(e.StartedAt))
	}
	return s
}

// spanText is a length of time, to the unit that says enough: "45 ms",
// "2.0 s", "3 min", "5 h 12 min", "4 days".
func spanText(d time.Duration) string {
	switch {
	case d < time.Millisecond:
		return "less than 1 ms"
	case d < time.Second:
		return fmt.Sprintf("%d ms", d.Milliseconds())
	case d < 10*time.Second:
		return fmt.Sprintf("%.1f s", d.Seconds())
	case d < 2*time.Minute:
		return fmt.Sprintf("%d s", int(d.Seconds()))
	case d < time.Hour:
		return fmt.Sprintf("%d min", int(d.Minutes()))
	case d < 48*time.Hour:
		h, m := int(d.Hours()), int(d.Minutes())%60
		if m == 0 {
			return fmt.Sprintf("%d h", h)
		}
		return fmt.Sprintf("%d h %d min", h, m)
	}
	return fmt.Sprintf("%d days", int(d.Hours())/24)
}

// EndingSource is what manages it, as a Source line says it.
func EndingSource(e model.Ending) string {
	if e.Type == model.SourceUnknown {
		return ""
	}
	kind := string(e.Type)
	if e.Manager != "" {
		kind = e.Manager
	}
	return e.Name + " (" + kind + ")"
}

func fileLabel(t model.SourceType) string {
	switch t {
	case model.SourceLaunchd:
		return "Plist File"
	case model.SourceWindowsService:
		return "Registry Key"
	case model.SourceBsdRc:
		return "Rc Script"
	case model.SourceContainer:
		return "Compose File"
	case model.SourceSystemd:
		return "Unit File"
	}
	return "File"
}

// startsText says what starts it, and whether that is turned off.
func startsText(e model.Ending) string {
	s := strings.Join(e.Starts, "; ")
	if e.Disabled {
		if s == "" {
			return "disabled"
		}
		return s + " (disabled)"
	}
	return s
}

// RenderDown lists what isn't running, the last to end first.
func RenderDown(w io.Writer, r model.DownReport, color, verbose bool) {
	p := NewPrinter(w)
	c := endingPalette(color)
	p.Printf("%sDown%s        : %s · %s\n", c.blue, c.reset, r.Hostname, r.CapturedAt.Local().Format("Mon 2006-01-02 15:04:05 -07:00"))
	for _, e := range r.Down {
		p.Println()
		p.Printf("%s%s [%s]%s", c.bold, e.Name, string(e.State), c.reset)
		if e.Type != model.SourceUnknown {
			kind := string(e.Type)
			if e.Manager != "" {
				kind = e.Manager
			}
			p.Printf(" %s", kind)
		}
		if !e.EndedAt.IsZero() {
			rel, _ := FormatStartedAt(e.EndedAt)
			p.Printf(" · %s", rel)
		}
		p.Print(ansiString("\n  "))
		printEndSteps(p, e.Chain, c)
		p.Println()
		if e.Type == model.SourceUnknown && e.Cmdline != "" && e.Cmdline != e.Name {
			p.Printf("  %scommand%s %s\n", c.blue, c.reset, CommandLine(e.Cmdline))
		}
		if e.Under != "" && !slices.ContainsFunc(e.Chain, func(s model.EndStep) bool { return strings.Contains(s.What, e.Under) }) {
			p.Printf("  %sran under%s %s\n", c.blue, c.reset, e.Under)
		}
		n := 1
		if verbose {
			n = len(e.LastOutput)
		}
		if words := keyOutput(e.LastOutput, n); len(words) > 0 {
			for _, l := range words {
				p.Printf("  %s│%s %s\n", c.magenta, c.reset, strings.ReplaceAll(l, "\t", "  "))
			}
		}
		for _, n := range e.Notes {
			p.Printf("  %snote%s %s\n", c.yellow, c.reset, n)
		}
	}
	p.Println()
	if len(r.Down) == 0 {
		RenderNothingDown(w, r, color)
		return
	}
	p.Printf("%sTotal%s       : %d down %s\n", c.blue, c.reset, len(r.Down), downSince(r))
	RenderDownNotes(w, r.Notes, color)
}

// RenderDownNamed explains everything of the names asked for that isn't running,
// the first of them in full, and says what runs under those names.
func RenderDownNamed(w io.Writer, r model.DownReport, color, verbose bool) {
	p := NewPrinter(w)
	c := endingPalette(color)
	p.Printf("%sDown%s        : %s · %s\n\n", c.blue, c.reset, r.Hostname, r.CapturedAt.Local().Format("Mon 2006-01-02 15:04:05 -07:00"))
	if len(r.Down) == 0 {
		RenderNothingDown(w, r, color)
		RenderNotKnown(w, r.Errors, color)
		return
	}
	full, rest := r.Down, []model.Ending(nil)
	if !verbose && len(full) > ending.MaxFull {
		full, rest = full[:ending.MaxFull], full[ending.MaxFull:]
	}
	for _, e := range full {
		if len(r.Down) > 1 {
			p.Printf("%s----- [%s] -----%s\n", c.cyan, e.Name, c.reset)
		}
		renderEnding(p, e, e.Notes, c, verbose)
		p.Println()
	}
	if len(rest) > 0 {
		p.Printf("%sAlso Not Running%s :\n", c.blue, c.reset)
		printEndings(p, rest, c)
		p.Println()
	}
	if len(r.Down) > 1 {
		p.Printf("%sTotal%s       : %d not running (%s)\n", c.blue, c.reset, len(r.Down), countStates(r.Down))
	}
	printRunning(p, r, c)
	RenderNotKnown(w, r.Errors, color)
	RenderDownNotes(w, r.Notes, color)
}

// countStates says how many of list are in each state: "2 failed, 1 stopped".
func countStates(list []model.Ending) string {
	var order []model.EndState
	count := map[model.EndState]int{}
	for _, e := range list {
		if count[e.State]++; count[e.State] == 1 {
			order = append(order, e.State)
		}
	}
	parts := make([]string, len(order))
	for i, s := range order {
		parts[i] = fmt.Sprintf("%d %s", count[s], s)
	}
	return strings.Join(parts, ", ")
}

// printRunning names what runs under the names asked for, and how to see it.
func printRunning(p Printer, r model.DownReport, c endingColors) {
	if len(r.Running) == 0 {
		return
	}
	var list []string
	for _, m := range r.Running[:min(len(r.Running), maxOthers)] {
		list = append(list, fmt.Sprintf("%s (pid %d)", m.Command, m.PID))
	}
	named := strings.Join(list, ", ")
	if n := len(r.Running) - maxOthers; n > 0 {
		named += fmt.Sprintf(" and %d more", n)
	}
	p.Printf("%sRunning%s     : %s, see %s\n", c.blue, c.reset, named, LookupCommand(r.RunningNames...))
}

// commands are witr's own: a process of that name is looked up with
// witr -- <name>.
var commands = []string{"all", "down", "skill", "mcp", "completion", "help"}

// LookupCommand is how names are looked up, so that none is taken for an option
// or for one of witr's commands: "witr nginx", "witr -- all".
func LookupCommand(names ...string) string {
	return withNames("witr", names, len(names) > 0 && slices.Contains(commands, names[0]))
}

// DownCommand is how what isn't running of names is looked up.
func DownCommand(names ...string) string { return withNames("witr down", names, false) }

func withNames(command string, names []string, dashes bool) string {
	words := []string{command}
	for _, n := range names {
		words = append(words, ShellQuote(n))
		dashes = dashes || strings.HasPrefix(n, "-")
	}
	if dashes {
		words = slices.Insert(words, 1, "--")
	}
	return strings.Join(words, " ")
}

// RenderNotKnown names what was asked for that nothing goes by.
func RenderNotKnown(w io.Writer, errs []model.SnapshotError, color bool) {
	red, reset := ansiString(""), ansiString("")
	if color {
		red, reset = ColorRed, ColorReset
	}
	renderSnapshotErrors(NewPrinter(w), "Not found", errs, red, reset)
}

// downSince is from when on a report tells what ended.
func downSince(r model.DownReport) string {
	if r.Since.Equal(r.BootedAt) {
		return "since the system started"
	}
	return "since " + r.Since.Local().Format("Mon 2006-01-02 15:04:05")
}

// RenderNothingDown says that nothing is down, or nothing of the names asked
// for, which of them run, and what that may be missing.
func RenderNothingDown(w io.Writer, r model.DownReport, color bool) {
	p := NewPrinter(w)
	nothing := "Nothing"
	if len(r.Notes) > 0 {
		nothing = "As far as witr could read, nothing"
	}
	switch {
	case len(r.Names) == 0:
		p.Printf("%s has failed, crashed or been killed %s and stayed down.\n", nothing, downSince(r))
	case r.Since.IsZero():
		p.Printf("%s called %s is down.\n", nothing, strings.Join(r.Names, " or "))
	default:
		p.Printf("%s called %s has ended %s and stayed down.\n", nothing, strings.Join(r.Names, " or "), downSince(r))
	}
	printRunning(p, r, endingPalette(color))
	RenderDownNotes(w, r.Notes, color)
}

// keyOutput is the line of the last output that says the most, or for n > 1
// the last n lines.
func keyOutput(lines []string, n int) []string {
	if n != 1 || len(lines) == 0 {
		return lines
	}
	key, _ := ending.KeyLines(lines, lastOutputLines)
	if i := ending.Complaint(key); i >= 0 {
		return key[i : i+1]
	}
	return key[len(key)-1:]
}

// RenderDownNotes prints what `witr down` may be missing.
func RenderDownNotes(w io.Writer, notes []string, color bool) {
	renderSnapshotNotes(NewPrinter(w), notes, color)
}

// renderLastExit prints how the run before this one ended, with the line of
// its output that says the most and what witr can't be sure of.
func renderLastExit(p Printer, e *model.Ending, color bool) {
	if e == nil {
		return
	}
	c := endingPalette(color)
	p.Printf("%sLast Exit%s   : ", c.magenta, c.reset)
	printEnd(p, *e, c)
	for _, n := range e.Notes {
		p.Printf("              %snote%s %s\n", c.yellow, c.reset, n)
	}
}

// printNotRunning names what goes by name, which was looked up, and failed,
// beside what runs, and the command that explains it.
func printNotRunning(p Printer, name string, failed []model.Ending, color bool) {
	if len(failed) == 0 {
		return
	}
	c := endingPalette(color)
	for _, e := range failed[:min(len(failed), maxOthers)] {
		p.Printf("%sNot Running%s : %s%s [%s]%s ", c.blue, c.reset, c.bold, e.Name, string(e.State), c.reset)
		printEnd(p, e, c)
	}
	if n := len(failed) - maxOthers; n > 0 {
		p.Printf("              and %d more\n", n)
	}
	p.Printf("              see %s\n", DownCommand(name))
}

// printEnd prints how something ended, on the rest of a report's line, and
// below it the line of its output that says the most.
func printEnd(p Printer, e model.Ending, c endingColors) {
	printEndSteps(p, e.Chain, c)
	if !e.EndedAt.IsZero() {
		rel, _ := FormatStartedAt(e.EndedAt)
		p.Printf(", %s", rel)
	}
	p.Println()
	for _, l := range keyOutput(e.LastOutput, 1) {
		p.Printf("              %s│%s %s\n", c.magenta, c.reset, strings.ReplaceAll(l, "\t", "  "))
	}
}
