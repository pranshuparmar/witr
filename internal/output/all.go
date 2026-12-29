package output

import (
	"fmt"
	"io"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/pranshuparmar/witr/internal/snapshot"
	"github.com/pranshuparmar/witr/pkg/model"
)

// AllView is how `witr all` shows a snapshot. The per-process views are the
// main command's output for each process; the summary views show the
// snapshot as a whole.
type AllView int

const (
	AllStandard AllView = iota
	AllShort
	AllTree
	AllWarnings
	AllEnv
	AllSummary
	AllSummaryTree
)

// PerProcess reports whether v shows each process on its own.
func (v AllView) PerProcess() bool { return v != AllSummary && v != AllSummaryTree }

// AllOptions selects the view and its modifiers.
type AllOptions struct {
	View    AllView
	Verbose bool
	Color   bool
}

// RenderAll renders a whole snapshot as text. A caller that streams the
// per-process views prints the same text piece by piece with
// RenderAllHeader, RenderAllEntry and RenderAllFooter.
func RenderAll(w io.Writer, snap model.Snapshot, opts AllOptions) {
	if opts.View == AllShort {
		for i, r := range snap.Results {
			RenderAllEntry(w, r, i, opts)
		}
		return
	}
	RenderAllHeader(w, snap, opts.Color)
	switch opts.View {
	case AllSummary:
		renderSummary(w, snap, opts.Color)
	case AllSummaryTree:
		renderSnapshotTree(w, snapshot.Tree(snap.Results), opts.Color)
	default:
		for i, r := range snap.Results {
			RenderAllEntry(w, r, i, opts)
		}
	}
	RenderAllFooter(w, snap, len(snap.Results), opts)
}

// RenderAllHeader names the host and the moment of the snapshot.
func RenderAllHeader(w io.Writer, snap model.Snapshot, color bool) {
	p := NewPrinter(w)
	blue, reset := ansiString(""), ansiString("")
	if color {
		blue, reset = ColorBlue, ColorReset
	}
	when := snap.CapturedAt.Local().Format("Mon 2006-01-02 15:04:05 -07:00")
	p.Printf("%sSnapshot%s    : %s · %s\n\n", blue, reset, snap.Hostname, when)
}

// RenderAllEntry renders the i-th process of a per-process view: the main
// command's output for it, under the divider multiple targets use (except
// --short, one line per process).
func RenderAllEntry(w io.Writer, r model.Result, i int, opts AllOptions) {
	if opts.View == AllShort {
		RenderShort(w, r, opts.Color)
		return
	}
	label := "pid: " + strconv.Itoa(r.Process.PID)
	if r.Target.Type == model.TargetPort { // a port launchd holds for a job
		label = "port: " + r.Target.Value
	}
	PrintDivider(w, label, opts.Color, i > 0)
	switch opts.View {
	case AllTree:
		PrintTree(w, r.Ancestry, r.Children, opts.Color)
	case AllWarnings:
		RenderWarnings(w, r, opts.Color)
	case AllEnv:
		RenderEnvOnly(w, r, opts.Color)
	default:
		RenderStandard(w, r, opts.Color, opts.Verbose)
	}
}

// PrintDivider prints the line that separates the results of several targets.
func PrintDivider(w io.Writer, label string, color bool, needsNewline bool) {
	p := NewPrinter(w)
	if needsNewline {
		p.Println()
	}
	if color {
		p.Printf("%s----- [%s] -----%s\n", ColorCyan, label, ColorReset)
	} else {
		p.Printf("----- [%s] -----\n", label)
	}
}

// RenderAllFooter counts the processes shown and lists those that couldn't
// be explained.
func RenderAllFooter(w io.Writer, snap model.Snapshot, shown int, opts AllOptions) {
	p := NewPrinter(w)
	blue, red, reset := ansiString(""), ansiString(""), ansiString("")
	if opts.Color {
		blue, red, reset = ColorBlue, ColorRed, ColorReset
	}
	if shown > 0 {
		p.Println()
	}
	p.Printf("%sProcesses%s   : %s\n", blue, reset, processCount(snap, shown))
	if !opts.View.PerProcess() && (snap.Filters == nil || !snap.Filters.Warnings) {
		if n := withWarnings(snap.Results); n > 0 {
			p.Printf("%sWarnings%s    : %s with warnings (witr all --warnings)\n", red, reset, plural(n, "process", "processes"))
		}
	}
	renderSnapshotErrors(p, snap.Errors, red, reset)
	renderSnapshotNotes(p, snap.Notes, opts.Color)
}

// RenderAllErrors lists the processes and filters a snapshot couldn't
// explain, and its notes; --short prints them apart from its one line per
// process.
func RenderAllErrors(w io.Writer, snap model.Snapshot, color bool) {
	red, reset := ansiString(""), ansiString("")
	if color {
		red, reset = ColorRed, ColorReset
	}
	p := NewPrinter(w)
	renderSnapshotErrors(p, snap.Errors, red, reset)
	renderSnapshotNotes(p, snap.Notes, color)
}

func renderSnapshotNotes(p Printer, notes []string, color bool) {
	yellow, reset := ansiString(""), ansiString("")
	if color {
		yellow, reset = ColorDimYellow, ColorReset
	}
	for _, n := range notes {
		p.Printf("%sNote%s        : %s\n", yellow, reset, n)
	}
}

func renderSnapshotErrors(p Printer, errs []model.SnapshotError, red, reset ansiString) {
	if len(errs) == 0 {
		return
	}
	p.Printf("%sNot read%s    : %d\n", red, reset, len(errs))
	given := map[string]bool{} // "port 80" is two names that were meant as one
	for _, e := range errs {
		p.Printf("  %s: %s\n", errorSubject(e), e.Error)
		var hints []model.Suggestion
		for _, h := range e.Suggestions {
			if line := strings.Join(h.Args, "\x00"); !given[line] {
				given[line] = true
				hints = append(hints, h)
			}
		}
		if len(hints) > 0 {
			p.Printf("%s\n", ansiString(DidYouMean(hints, "    ")))
		}
	}
}

func errorSubject(e model.SnapshotError) string {
	switch {
	case e.Target != nil:
		return string(e.Target.Type) + " " + e.Target.Value
	case e.Command != "":
		return fmt.Sprintf("%s (pid %d)", e.Command, e.PID)
	}
	return fmt.Sprintf("pid %d", e.PID)
}

func processCount(snap model.Snapshot, shown int) string {
	if snap.Filters == nil {
		return strconv.Itoa(shown)
	}
	return fmt.Sprintf("%d of %d match", shown, snap.Total)
}

func withWarnings(results []model.Result) int {
	n := 0
	for _, r := range results {
		if len(r.Warnings) > 0 {
			n++
		}
	}
	return n
}

func plural(n int, one, many string) string {
	if n == 1 {
		return "1 " + one
	}
	return strconv.Itoa(n) + " " + many
}

// summaryShown caps the commands listed for one source.
const summaryShown = 4

// summaryLabelWidth caps the source-name column.
const summaryLabelWidth = 40

func renderSummary(w io.Writer, snap model.Snapshot, color bool) {
	p := NewPrinter(w)
	groups := snapshot.Summarize(snap.Results)
	commands := map[int]string{}
	for _, r := range snap.Results {
		commands[r.Process.PID] = ChainName(r.Process)
	}

	// Labels are measured as they print: escaped, so a tab or ESC in a
	// name takes the width of its escape and the columns stay aligned.
	label := func(name string) string { return SanitizeTerminalLine(summaryLabel(name)) }
	labelWidth, countWidth := 1, 1
	for _, g := range groups {
		labelWidth = max(labelWidth, len([]rune(label(g.Name))))
		countWidth = max(countWidth, len(strconv.Itoa(g.Count)))
	}
	labelWidth = min(labelWidth, summaryLabelWidth)

	cyan, dim, red, reset := ansiString(""), ansiString(""), ansiString(""), ansiString("")
	if color {
		cyan, dim, red, reset = ColorCyan, ColorDim, ColorRed, ColorReset
	}
	typeCount := map[model.SourceType]int{}
	for _, g := range groups {
		typeCount[g.Type] += g.Count
	}
	var current model.SourceType
	for i, g := range groups {
		if i == 0 || g.Type != current {
			current = g.Type
			p.Printf("%s%s%s %s· %s%s\n", cyan, string(g.Type), reset, dim, plural(typeCount[g.Type], "process", "processes"), reset)
		}
		line := fmt.Sprintf("  %-*s  %*d  ", labelWidth, truncateRunes(label(g.Name), labelWidth), countWidth, g.Count)
		p.Printf("%s%s", line, summaryCommands(g, commands))
		if n := len(g.WarningPIDs); n > 0 {
			p.Printf("  %s⚠ %d%s", red, n, reset)
		}
		p.Printf("\n")
	}
}

func summaryLabel(name string) string {
	if name == "" {
		return "-"
	}
	return shortIDs(name)
}

var longID = regexp.MustCompile(`[0-9a-f]{64}`)

// shortIDs shortens the 64-character container IDs in a source's name (such
// as Podman's libpod-conmon-<id>.scope) to 12, as runtimes show them.
func shortIDs(s string) string {
	return longID.ReplaceAllStringFunc(s, func(id string) string { return id[:12] })
}

// summaryCommands lists what a source runs. Processes nothing explains are
// listed one by one, with their PIDs, since they are the ones to look into.
func summaryCommands(g snapshot.Group, commands map[int]string) string {
	var items []string
	if g.Type == model.SourceUnknown {
		for _, pid := range g.PIDs {
			items = append(items, fmt.Sprintf("%s (pid %d)", commands[pid], pid))
		}
	} else {
		items = g.Commands
	}
	if len(items) > summaryShown {
		return strings.Join(items[:summaryShown], ", ") + fmt.Sprintf(", +%d more", len(items)-summaryShown)
	}
	return strings.Join(items, ", ")
}

func truncateRunes(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n-1]) + "…"
}

func renderSnapshotTree(w io.Writer, roots []*snapshot.Node, color bool) {
	p := NewPrinter(w)
	c := treeColors{}
	if color {
		c = treeColors{ColorMagenta, ColorDim, ColorCyan, ColorRed, ColorDimYellow, ColorReset}
	}
	// Processes whose shared parent has exited stand together under one
	// marker for it, where the first of them would be. PID 1 is no such
	// parent: it adopted them, and only is out of witr's sight.
	orphans := map[int][]*snapshot.Node{}
	for _, n := range roots {
		if n.ParentExited && n.PPID > 1 {
			orphans[n.PPID] = append(orphans[n.PPID], n)
		}
	}
	for _, n := range roots {
		switch {
		case n.ParentExited && n.PPID > 1:
			group := orphans[n.PPID]
			if group == nil {
				continue
			}
			delete(orphans, n.PPID)
			p.Printf("%s? (parent pid %d exited)%s\n", c.gap, n.PPID, c.reset)
			for i, m := range group {
				connector, next := "├─ ", "│  "
				if i == len(group)-1 {
					connector, next = "└─ ", "   "
				}
				renderTreeLine(p, m, connector, "", c)
				renderTreeChildren(p, m, next, c)
			}
		case n.ParentExited:
			p.Printf("%s? (original parent exited)%s\n", c.gap, c.reset)
			renderTreeLine(p, n, "└─ ", "", c)
			renderTreeChildren(p, n, "   ", c)
		default:
			renderTreeLine(p, n, "", "", c)
			renderTreeChildren(p, n, "", c)
		}
	}
}

type treeColors struct {
	branch, dim, label, warn, gap, reset ansiString
}

// renderTreeNode prints n as a child at prefix, with the marker of an
// exited parent above it where the process that started it is gone.
func renderTreeNode(p Printer, n *snapshot.Node, prefix string, last bool, parentLabel string, c treeColors) {
	connector, next := "├─ ", prefix+"│  "
	if last {
		connector, next = "└─ ", prefix+"   "
	}
	if n.ParentExited {
		p.Printf("%s%s%s%s%s? (original parent exited)%s\n", c.branch, prefix, connector, c.reset, c.gap, c.reset)
		prefix, connector, next = next, "└─ ", next+"   "
		parentLabel = ""
	}
	renderTreeLine(p, n, prefix+connector, parentLabel, c)
	renderTreeChildren(p, n, next, c)
}

func renderTreeChildren(p Printer, n *snapshot.Node, prefix string, c treeColors) {
	label := nodeLabel(n)
	for i, child := range n.Children {
		renderTreeNode(p, child, prefix, i == len(n.Children)-1, label, c)
	}
}

// renderTreeLine prints one process: its source where that differs from its
// parent's, and how many warnings it has. Ancestors shown only for context
// are dimmed.
func renderTreeLine(p Printer, n *snapshot.Node, lead string, parentLabel string, c treeColors) {
	name := n.Command
	if name == "" {
		name = "(unknown)"
	}
	p.Printf("%s%s%s", c.branch, lead, c.reset)
	if n.Context {
		p.Printf("%s%s (pid %d)%s\n", c.dim, name, n.PID, c.reset)
		return
	}
	p.Printf("%s %s(pid %d)%s", name, c.dim, n.PID, c.reset)
	if label := nodeLabel(n); label != "" && label != parentLabel {
		p.Printf("  %s%s%s", c.label, label, c.reset)
	}
	if len(n.Warnings) > 0 {
		p.Printf("  %s⚠ %d%s", c.warn, len(n.Warnings), c.reset)
	}
	p.Printf("\n")
}

// nodeLabel names a process's source as the summary does, such as
// "systemd: nginx.service".
func nodeLabel(n *snapshot.Node) string {
	if n.Source == nil {
		return ""
	}
	// A source named after its type, such as launchd adopting a process
	// whose job has no label, is named once: "launchd", not "launchd: launchd".
	if n.Source.Name == "" || n.Source.Name == string(n.Source.Type) {
		return string(n.Source.Type)
	}
	return string(n.Source.Type) + ": " + shortIDs(n.Source.Name)
}

// allHeader is the part of every `witr all --json` document that describes
// the snapshot itself.
type allHeader struct {
	CapturedAt time.Time
	Hostname   string
	Version    string
	BootedAt   time.Time `json:",omitzero"`
	Total      int
	Filters    *model.SnapshotFilters `json:",omitempty"`
}

// AllToJSON renders a snapshot as one JSON document: the snapshot's header,
// then Processes (the main command's JSON for each process), Sources
// (--summary) or Tree (--summary --tree), then Errors and Notes.
func AllToJSON(snap model.Snapshot, view AllView) (string, error) {
	var b strings.Builder
	j := NewAllJSONWriter(&b, snap, view)
	if view.PerProcess() {
		for _, r := range snap.Results {
			j.Add(r)
		}
	}
	if err := j.Close(snap); err != nil {
		return "", err
	}
	return strings.TrimSuffix(b.String(), "\n"), nil
}

// AllJSONWriter writes the JSON document of AllToJSON as a run goes: the
// header when it starts, each process as it is explained, and Errors and
// Notes at the end, so a long run never holds the whole document. The bytes
// are the same as AllToJSON's.
type AllJSONWriter struct {
	w    io.Writer
	view AllView
	n    int
	err  error
}

// NewAllJSONWriter writes the header of snap's document; snap needs only its
// header fields (CapturedAt through Filters).
func NewAllJSONWriter(w io.Writer, snap model.Snapshot, view AllView) *AllJSONWriter {
	j := &AllJSONWriter{w: w, view: view}
	header, err := MarshalJSON(allHeader{
		CapturedAt: snap.CapturedAt,
		Hostname:   snap.Hostname,
		Version:    snap.Version,
		BootedAt:   snap.BootedAt,
		Total:      snap.Total,
		Filters:    snap.Filters,
	})
	if err != nil {
		j.err = err
		return j
	}
	j.write(strings.TrimSuffix(header, "\n}"))
	if view.PerProcess() {
		j.write(",\n  \"Processes\": [")
	}
	return j
}

// Add writes one process of a per-process view.
func (j *AllJSONWriter) Add(r model.Result) {
	v, err := MarshalJSON(processJSON(r, j.view))
	if err != nil {
		j.err = err
		return
	}
	if j.n > 0 {
		j.write(",")
	}
	j.write("\n" + indentJSON(v, "    "))
	j.n++
}

// Close writes the rest of the document: the summary or tree of snap.Results
// for those views, then snap's Errors and Notes.
func (j *AllJSONWriter) Close(snap model.Snapshot) error {
	field := func(name string, v any) {
		s, err := MarshalJSON(v)
		if err != nil {
			j.err = err
			return
		}
		j.write(",\n  \"" + name + "\": " + strings.TrimPrefix(indentJSON(s, "  "), "  "))
	}
	switch {
	case j.view == AllSummary:
		field("Sources", nonNil(snapshot.Summarize(snap.Results)))
	case j.view == AllSummaryTree:
		field("Tree", nonNil(snapshot.Tree(snap.Results)))
	case j.n == 0:
		j.write("]")
	default:
		j.write("\n  ]")
	}
	field("Errors", nonNil(snap.Errors))
	if len(snap.Notes) > 0 {
		field("Notes", snap.Notes)
	}
	j.write("\n}\n")
	return j.err
}

func (j *AllJSONWriter) write(s string) {
	if j.err == nil {
		_, j.err = io.WriteString(j.w, s)
	}
}

// indentJSON indents every line of an indented JSON value by prefix.
func indentJSON(s, prefix string) string {
	return prefix + strings.ReplaceAll(s, "\n", "\n"+prefix)
}

// processJSON is what the main command's --json prints for r in view.
func processJSON(r model.Result, view AllView) any {
	switch view {
	case AllShort:
		return shortValue(r)
	case AllTree:
		return treeValue(r)
	case AllWarnings:
		return warningsValue(r)
	case AllEnv:
		return envValue(r)
	}
	return r
}

func nonNil[T any](s []T) []T {
	if s == nil {
		return []T{}
	}
	return s
}
