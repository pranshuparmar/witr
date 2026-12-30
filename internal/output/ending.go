package output

import (
	"fmt"
	"io"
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
func RenderEnding(w io.Writer, target string, r ending.Report, color, verbose bool) {
	if len(r.Endings) == 0 {
		return
	}
	p := NewPrinter(w)
	c := endingPalette(color)
	e := r.Endings[0]
	line := func(col ansiString, label, value string) {
		if value != "" {
			p.Printf("%s%s%s%s: %s\n", col, ansiString(label), c.reset, ansiString(strings.Repeat(" ", max(12-len(label), 1))), value)
		}
	}
	line(c.blue, "Target", target)
	p.Println()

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

	p.Println()
	line(c.cyan, "Source", EndingSource(e))
	line(c.cyan, fileLabel(e.Type), e.File)
	line(c.cyan, "Starts", startsText(e))
	line(c.cyan, "Logs", e.Logs)
	line(c.cyan, "Crash Log", e.Report)

	if lines := e.LastOutput; len(lines) > 0 {
		skipped := false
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

	notes := append(append([]string{}, e.Notes...), r.Notes...)
	if len(notes) > 0 {
		p.Println()
		line(c.yellow, "Notes", strings.Join(notes, ", "))
	}
	if others := r.Endings[1:]; len(others) > 0 {
		p.Printf("\n%sAlso Not Running%s :\n", c.blue, c.reset)
		shown := others
		if !verbose && len(others) > maxOthers {
			shown = others[:maxOthers]
		}
		for _, o := range shown {
			p.Printf("  %s%s [%s]%s ", c.bold, o.Name, string(o.State), c.reset)
			printEndSteps(p, o.Chain, c)
			p.Println()
		}
		if n := len(others) - len(shown); n > 0 {
			p.Printf("  and %d more (--verbose lists them)\n", n)
		}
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

// EndingsJSON is a failed lookup's JSON entry, with why what it names isn't
// running. hints are the command lines t may have been meant as.
func EndingsJSON(t model.Target, msg string, near []model.NearMatch, r ending.Report, hints ...model.Suggestion) (string, error) {
	return MarshalJSON(struct {
		Target      model.Target
		Error       string
		NotRunning  []model.Ending     `json:",omitempty"`
		NearMatches []model.NearMatch  `json:",omitempty"`
		Suggestions []model.Suggestion `json:",omitempty"`
		Notes       []string           `json:",omitempty"`
	}{t, msg, r.Endings, near, hints, r.Notes})
}

// DownToJSON is `witr down --json`.
func DownToJSON(r model.DownReport) (string, error) {
	r.Down = nonNil(r.Down)
	return MarshalJSON(r)
}

// RenderDown lists what isn't running, the last to end first.
func RenderDown(w io.Writer, r model.DownReport, color, verbose bool) {
	p := NewPrinter(w)
	c := endingPalette(color)
	p.Printf("%sDown%s        : %s · %s\n", c.blue, c.reset, r.Hostname, r.CapturedAt.Local().Format("Mon 2006-01-02 15:04:05 -07:00"))
	since := "since the system started"
	if !r.Since.Equal(r.BootedAt) {
		since = "since " + r.Since.Local().Format("Mon 2006-01-02 15:04:05")
	}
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
		if e.Under != "" {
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
	if len(r.Down) == 0 && len(r.Notes) > 0 {
		p.Printf("As far as witr could read, nothing has failed, crashed or been killed %s and stayed down.\n", since)
	} else if len(r.Down) == 0 {
		p.Printf("Nothing has failed, crashed or been killed %s and stayed down.\n", since)
	} else {
		p.Printf("%sTotal%s       : %d down %s\n", c.blue, c.reset, len(r.Down), since)
	}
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
// its output that says the most.
func renderLastExit(p Printer, e *model.Ending, color bool) {
	if e == nil {
		return
	}
	c := endingPalette(color)
	p.Printf("%sLast Exit%s   : ", c.magenta, c.reset)
	printEnd(p, *e, c)
}

// printNotRunning names what is called what was looked up and failed, where
// the process shown isn't called that.
func printNotRunning(p Printer, failed []model.Ending, color bool) {
	c := endingPalette(color)
	for _, e := range failed[:min(len(failed), maxOthers)] {
		p.Printf("%sNot Running%s : %s%s [%s]%s ", c.blue, c.reset, c.bold, e.Name, string(e.State), c.reset)
		printEnd(p, e, c)
	}
	if n := len(failed) - maxOthers; n > 0 {
		p.Printf("              and %d more\n", n)
	}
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
