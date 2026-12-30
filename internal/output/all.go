package output

import (
	"fmt"
	"io"
	"maps"
	"net/netip"
	"regexp"
	"slices"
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
	// Access is what may show the processes of a snapshot's HiddenPorts:
	// "sudo", or a capability witr lacks.
	Access string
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
		renderSnapshotTree(w, snapshot.Tree(snap.Results, listsPorts(snap)), opts.Color)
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

// listsPorts reports whether snap is of what listens: the summaries then show
// on which ports.
func listsPorts(snap model.Snapshot) bool {
	return snap.Filters != nil && snap.Filters.Listening
}

// RenderAllFooter counts the processes shown and lists what couldn't be
// explained. The ports of processes witr can't see come first, or the count
// would read as if nothing else listened.
func RenderAllFooter(w io.Writer, snap model.Snapshot, shown int, opts AllOptions) {
	p := NewPrinter(w)
	blue, red, reset := ansiString(""), ansiString(""), ansiString("")
	if opts.Color {
		blue, red, reset = ColorBlue, ColorRed, ColorReset
	}
	if shown > 0 {
		p.Println()
	}
	if len(snap.HiddenPorts) > 0 {
		renderHiddenPorts(p, snap.HiddenPorts, opts)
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

// RenderAllErrors lists the ports, processes and filters a snapshot couldn't
// explain, and its notes; --short prints them apart from its one line per
// process.
func RenderAllErrors(w io.Writer, snap model.Snapshot, opts AllOptions) {
	red, reset := ansiString(""), ansiString("")
	if opts.Color {
		red, reset = ColorRed, ColorReset
	}
	p := NewPrinter(w)
	if len(snap.HiddenPorts) > 0 {
		renderHiddenPorts(p, snap.HiddenPorts, opts)
	}
	renderSnapshotErrors(p, snap.Errors, red, reset)
	renderSnapshotNotes(p, snap.Notes, opts.Color)
}

// ownNetwork is what a port in a network of its own says instead of who owns
// it: the system names owners by this machine's users, which a container's
// aren't.
const ownNetwork = "own network"

// renderHiddenPorts lists the ports whose processes witr can't see, by the
// user who owns them.
func renderHiddenPorts(p Printer, ports []model.ListeningPort, opts AllOptions) {
	yellow, reset := ansiString(""), ansiString("")
	if opts.Color {
		yellow, reset = ColorYellow, ColorReset
	}
	what, whose := plural(len(ports), "listening port", "listening ports"), "their processes"
	if len(ports) == 1 {
		whose = "its process"
	}
	// May, not will: a socket held from outside this system (another WSL
	// distro, a VM, the kernel) has no process here even for root.
	p.Printf("%sNot visible%s : %s; running witr with %s may show %s\n", yellow, reset, what, opts.Access, whose)
	byOwner, width := map[string][]model.ListeningPort{}, 0
	for _, port := range ports {
		owner := SanitizeTerminalLine(port.User)
		if _, err := strconv.Atoi(owner); err == nil {
			owner = "uid " + owner
		}
		switch {
		case port.OwnNetwork:
			owner, port.OwnNetwork = ownNetwork, false // said once, for all of them
		case owner == "":
			owner = "unknown user"
		}
		byOwner[owner] = append(byOwner[owner], port)
		width = max(width, len([]rune(owner)))
	}
	line := func(owner string) {
		p.Printf("%s\n", fmt.Sprintf("  %-*s  %s", width, owner, portList(byOwner[owner], 0)))
	}
	for _, owner := range slices.Sorted(maps.Keys(byOwner)) {
		if owner != ownNetwork {
			line(owner)
		}
	}
	if byOwner[ownNetwork] != nil {
		line(ownNetwork)
	}
}

// portsShown caps the ports shown for one process or source, as the report
// caps its sockets.
const portsShown = 10

// portList is ports in one line, such as ":80, :443, localhost:9000, :53/udp".
// Those in a network of their own, which this machine's addresses don't lead
// to, come after these words. limit is the most to list, or 0.
func portList(ports []model.ListeningPort, limit int) string {
	items, own := []string{}, false
	for _, p := range ports {
		text := portText(p)
		if p.OwnNetwork && !own {
			own = true
			text = ownNetwork + " " + text
		}
		items = append(items, text)
	}
	if limit > 0 && len(items) > limit {
		items = append(items[:limit], fmt.Sprintf("+%d more", len(items)-limit))
	}
	return strings.Join(items, ", ")
}

// portText is a port with what it's open on: nothing in front of it means
// every address.
func portText(p model.ListeningPort) string {
	port := ":" + strconv.Itoa(p.Port)
	if strings.EqualFold(p.Protocol, "udp") {
		port += "/udp"
	}
	var hosts []string
	for _, address := range p.Addresses {
		host := address
		if a, err := netip.ParseAddr(address); err == nil {
			switch a = a.Unmap(); {
			case a.IsUnspecified():
				return port
			case a.IsLoopback():
				host = "localhost"
			case a.Is6():
				host = "[" + address + "]"
			}
		} else if address == "" || address == "*" {
			return port
		}
		if !slices.Contains(hosts, host) {
			hosts = append(hosts, host)
		}
	}
	if len(hosts) == 1 {
		return hosts[0] + port
	}
	return fmt.Sprintf("%s on %d addresses", port, len(p.Addresses))
}

func renderSnapshotNotes(p Printer, notes []string, color bool) {
	yellow, reset := ansiString(""), ansiString("")
	if color {
		yellow, reset = ColorYellow, ColorReset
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
	count := fmt.Sprintf("%d of %d match", shown, snap.Total)
	if len(snap.HiddenPorts) > 0 {
		count += ", as far as witr can see"
	}
	return count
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
	groups := snapshot.Summarize(snap.Results, listsPorts(snap))
	commands, ports := map[int]string{}, map[int]string{}
	for _, r := range snap.Results {
		commands[r.Process.PID] = ChainName(r.Process)
		if listsPorts(snap) {
			ports[r.Process.PID] = portList(snapshot.Ports(r.Process), portsShown)
		}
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

	cyan, red, bold, reset := ansiString(""), ansiString(""), ansiString(""), ansiString("")
	if color {
		cyan, red, bold, reset = ColorCyan, ColorRed, ColorBold, ColorReset
	}
	typeCount := map[model.SourceType]int{}
	for _, g := range groups {
		typeCount[g.Type] += g.Count
	}
	var current model.SourceType
	for i, g := range groups {
		if i == 0 || g.Type != current {
			current = g.Type
			p.Printf("%s%s%s · %s\n", cyan, string(g.Type), reset, plural(typeCount[g.Type], "process", "processes"))
		}
		line := fmt.Sprintf("  %-*s  %*d  ", labelWidth, truncateRunes(label(g.Name), labelWidth), countWidth, g.Count)
		p.Printf("%s%s", line, summaryCommands(g, commands, ports))
		if len(g.Ports) > 0 && g.Type != model.SourceUnknown {
			p.Printf("  %s", portList(g.Ports, portsShown))
		}
		if n := len(g.WarningPIDs); n > 0 {
			p.Printf("  %s⚠%s %s%d%s", red, reset, bold, n, reset)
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
// listed one by one, with their PIDs and ports, since they are the ones to
// look into.
func summaryCommands(g snapshot.Group, commands, ports map[int]string) string {
	var items []string
	if g.Type == model.SourceUnknown {
		for _, pid := range g.PIDs {
			if ports[pid] != "" {
				items = append(items, fmt.Sprintf("%s (pid %d on %s)", commands[pid], pid, ports[pid]))
			} else {
				items = append(items, fmt.Sprintf("%s (pid %d)", commands[pid], pid))
			}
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
		c = treeColors{ColorMagenta, ColorRed, ColorBold, ColorReset}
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
			if len(group) == 1 && n.Traced() {
				renderTreeLine(p, []*snapshot.Node{n}, "", nil, false, c)
				renderTreeChildren(p, n, "", c)
				continue
			}
			p.Printf("%s? (parent pid %d exited)%s\n", c.bold, n.PPID, c.reset)
			renderSiblings(p, group, "", nil, true, c)
		case n.ParentExited && !n.Traced():
			p.Printf("%s? (original parent exited)%s\n", c.bold, c.reset)
			renderSiblings(p, []*snapshot.Node{n}, "", nil, true, c)
		default:
			renderTreeLine(p, []*snapshot.Node{n}, "", nil, false, c)
			renderTreeChildren(p, n, "", c)
		}
	}
}

type treeColors struct {
	branch, warn, bold, reset ansiString
}

func renderTreeChildren(p Printer, n *snapshot.Node, prefix string, c treeColors) {
	renderSiblings(p, n.Children, prefix, n, false, c)
}

// renderSiblings prints the processes parent started, those alike on one line.
// Where what started one is gone, and nothing else tells what did, a marker
// stands for it. marked is set for processes already below such a marker.
func renderSiblings(p Printer, siblings []*snapshot.Node, prefix string, parent *snapshot.Node, marked bool, c treeColors) {
	groups := alikeSiblings(siblings)
	for i, group := range groups {
		n := group[0]
		connector, next := "├─ ", prefix+"│  "
		if i == len(groups)-1 {
			connector, next = "└─ ", prefix+"   "
		}
		if n.ParentExited && !marked && !n.Traced() {
			p.Printf("%s%s%s%s%s? (original parent exited)%s\n", c.branch, prefix, connector, c.reset, c.bold, c.reset)
			renderSiblings(p, group, next, nil, true, c)
			continue
		}
		renderTreeLine(p, group, prefix+connector, parent, marked, c)
		renderTreeChildren(p, n, next, c)
	}
}

// alikeSiblings puts processes the tree would say the same of together, such
// as a server's workers: the same program from the same source, with the same
// ports, without warnings and without children of their own.
func alikeSiblings(siblings []*snapshot.Node) [][]*snapshot.Node {
	var groups [][]*snapshot.Node
	index := map[string]int{}
	for _, n := range siblings {
		if n.Context || n.ParentExited || len(n.Children)+len(n.Warnings) > 0 {
			groups = append(groups, []*snapshot.Node{n})
			continue
		}
		key := fmt.Sprintf("%q %q %q", n.Command, nodeLabel(n), portList(n.Ports, 0))
		if i, ok := index[key]; ok {
			groups[i] = append(groups[i], n)
			continue
		}
		index[key] = len(groups)
		groups = append(groups, []*snapshot.Node{n})
	}
	return groups
}

// renderTreeLine prints one process, or several alike: what it listens on and
// its source, unless they are its parent's too, and how many warnings it has.
// Its name is bold, unlike those of ancestors shown only for context. An
// exited parent is a remark here, unless a marker above says it already.
func renderTreeLine(p Printer, alike []*snapshot.Node, lead string, parent *snapshot.Node, marked bool, c treeColors) {
	n := alike[0]
	name := n.Command
	if name == "" {
		name = "(unknown)"
	}
	bold, reset := c.bold, c.reset
	if n.Context {
		bold, reset = "", ""
	}
	pids := make([]int, len(alike))
	for i, a := range alike {
		pids[i] = a.PID
	}
	p.Printf("%s%s%s%s%s%s (pid %s)", c.branch, lead, c.reset, bold, name, reset, joinPIDs(pids))
	if n.ParentExited && !marked {
		parent = nil                  // it isn't what started n
		if lead == "" && n.PPID > 1 { // below another process, it's the adopter's
			p.Printf("  (parent pid %d exited)", n.PPID)
		} else {
			p.Printf("  (parent exited)")
		}
	}
	label := nodeLabel(n)
	sameSource := parent != nil && label == nodeLabel(parent)
	// A worker listens where its server does. A service that systemd handed
	// its socket to has a source of its own, and shows its port again.
	if len(n.Ports) > 0 && !(sameSource && portList(n.Ports, 0) == portList(parent.Ports, 0)) {
		p.Printf("  %s", portList(n.Ports, portsShown))
	}
	if label != "" && !sameSource {
		p.Printf("  %s", label)
	}
	if len(n.Warnings) > 0 {
		p.Printf("  %s⚠%s %s%d%s", c.warn, c.reset, c.bold, len(n.Warnings), c.reset)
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
// (--summary) or Tree (--summary --tree), then HiddenPorts, Errors and Notes.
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
		field("Sources", nonNil(snapshot.Summarize(snap.Results, listsPorts(snap))))
	case j.view == AllSummaryTree:
		field("Tree", nonNil(snapshot.Tree(snap.Results, listsPorts(snap))))
	case j.n == 0:
		j.write("]")
	default:
		j.write("\n  ]")
	}
	if len(snap.HiddenPorts) > 0 {
		field("HiddenPorts", snap.HiddenPorts)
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
