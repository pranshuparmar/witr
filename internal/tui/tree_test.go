package tui

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/pranshuparmar/witr/pkg/model"
)

func TestInitReturnsStartupCommands(t *testing.T) {
	if InitialModel("test").Init() == nil {
		t.Error("Init should return the initial command batch")
	}
}

// The background query is sent only when the palette depends on the answer:
// not without color (NO_COLOR, --no-color) or with the basic colors.
func TestInitAsksForBackgroundOnlyWhenItMatters(t *testing.T) {
	saved := basicColors
	t.Cleanup(func() { basicColors = saved })

	basicColors = true
	if msg := InitialModel("test").Init()(); !isTick(msg) {
		t.Errorf("with basic colors Init should only start the tick, got %T", msg)
	}

	basicColors = false
	batch, ok := InitialModel("test").Init()().(tea.BatchMsg)
	if !ok || len(batch) != 2 {
		t.Fatalf("with full colors Init should batch the tick and the background query, got %#v", batch)
	}
}

func isTick(msg tea.Msg) bool {
	_, ok := msg.(tickMsg)
	return ok
}

func TestUpdateContainerDetailMessage(t *testing.T) {
	m := InitialModel("test")
	m = openedWith(t, m, &model.ContainerMatch{Name: "web", ID: "abc123"})
	if m.selectedContainer == nil || m.selectedContainer.Name != "web" {
		t.Errorf("a *ContainerMatch message should populate selectedContainer, got %v", m.selectedContainer)
	}
}

// Opening a container enriches a copy of it, which the reply carries: the
// command runs off the UI goroutine, and the list's own container is drawn,
// sorted and searched on it meanwhile.
func TestContainerDetailEnrichesACopy(t *testing.T) {
	saved := enrichContainer
	t.Cleanup(func() { enrichContainer = saved })
	enrichContainer = func(c *model.ContainerMatch) { c.Command = "enriched" }

	m := listWith(t, model.Process{PID: 1, Command: "init"})
	m.activeTab = tabContainers
	// No runtime goes by "none", so the detail is the container itself.
	m, _ = step(t, m, containerListMsg{containers: []*model.ContainerMatch{{ID: "abc123", Name: "web", Runtime: "none", Command: "listed"}}})
	m, cmd := step(t, m, tea.KeyPressMsg{Code: tea.KeyEnter})
	if m.state != stateDetail || cmd == nil {
		t.Fatalf("Enter on a container: state %v, cmd %v; want the detail view loading", m.state, cmd)
	}
	m, _ = step(t, m, cmd())
	if m.selectedContainer == nil || m.selectedContainer.Command != "enriched" {
		t.Errorf("detail shows %+v, want the enriched container", m.selectedContainer)
	}
	if got := m.containers[0].Command; got != "listed" {
		t.Errorf("the listed container's command became %q while the detail loaded", got)
	}
}

func TestTreeMessagePopulatesViewport(t *testing.T) {
	m := InitialModel("test")
	m.processes = []model.Process{{PID: 42, Command: "x"}}
	m.filterProcesses() // the selected row now carries PID 42

	res := model.Result{
		Process:  model.Process{PID: 42, Command: "x", Cmdline: "x --flag"},
		Ancestry: []model.Process{{PID: 1, Command: "systemd"}, {PID: 42, Command: "x"}},
		Children: []model.Process{{PID: 100, Command: "child"}},
	}
	m, _ = step(t, m, treeMsg{Result: res})

	// handleTree -> updateTreeViewport -> renderTreeContent: ancestry then child.
	if want := []int{1, 42, 100}; !equalInts(m.treePIDs, want) {
		t.Fatalf("treePIDs = %v, want %v", m.treePIDs, want)
	}

	// Navigating the tree in the side pane re-renders it (rerenderTree).
	m.listFocus = focusSide
	before := m.treeCursor
	m, _ = step(t, m, tea.KeyPressMsg{Code: tea.KeyUp})
	if m.treeCursor == before {
		t.Errorf("up in the side pane should move the tree cursor from %d", before)
	}
}

func TestEmptyListDropsTheTree(t *testing.T) {
	empty := map[string][]tea.Msg{
		"the process exits":     {[]model.Process{}},
		"a search matches none": {keyRunes("/"), keyRunes("z"), tea.KeyPressMsg{Code: tea.KeyEscape}},
	}
	for name, msgs := range empty {
		m := listWith(t, model.Process{PID: 42, Command: "x"})
		m, _ = step(t, m, treeMsg{Result: model.Result{
			Process:  model.Process{PID: 42, Command: "x"},
			Ancestry: []model.Process{{PID: 1, Command: "init"}, {PID: 42, PPID: 1, Command: "x"}},
		}})
		if len(m.treePIDs) == 0 {
			t.Fatalf("%s: precondition: the tree should list PIDs", name)
		}
		for _, msg := range msgs {
			m, _ = step(t, m, msg)
		}
		if len(m.filtered) != 0 {
			t.Fatalf("%s: precondition: the list should be empty, got %d rows", name, len(m.filtered))
		}
		if m.treePIDs != nil || m.treeRows != nil || m.treeResult != nil {
			t.Errorf("%s: the empty list kept the tree: PIDs %v", name, m.treePIDs)
		}
		if strings.Contains(m.View().Content, "init") {
			t.Errorf("%s: the tree pane still shows the old tree", name)
		}
		m, _ = step(t, m, tea.KeyPressMsg{Code: tea.KeyTab})
		m, cmd := step(t, m, tea.KeyPressMsg{Code: tea.KeyEnter})
		if m.state != stateList || cmd != nil {
			t.Errorf("%s: Enter in the side pane opened a process from the old tree", name)
		}
	}
}

func TestTreeShowsExitedParent(t *testing.T) {
	m, _ := step(t, InitialModel("test"), tea.WindowSizeMsg{Width: 160, Height: 40})
	m.processes = []model.Process{{PID: 42, Command: "x"}}
	m.filterProcesses()
	m.table.SetCursor(0)

	res := model.Result{
		Process:  model.Process{PID: 42, Command: "x", ParentExited: true},
		Ancestry: []model.Process{{PID: 1, Command: "systemd"}, {PID: 42, PPID: 1, Command: "x", ParentExited: true}},
	}
	m, _ = step(t, m, treeMsg{Result: res})

	if !strings.Contains(m.treeViewport.View(), "? (original parent exited)") {
		t.Errorf("tree should mark the exited parent:\n%s", m.treeViewport.View())
	}
	// The marker is not a process, so the tree cursor still walks real PIDs.
	if want := []int{1, 42}; !equalInts(m.treePIDs, want) {
		t.Errorf("treePIDs = %v, want %v", m.treePIDs, want)
	}
	// Mouse clicks map screen rows to processes, skipping the marker row.
	if want := []int{0, -1, 1}; !equalInts(m.treeRows, want) {
		t.Errorf("treeRows = %v, want %v", m.treeRows, want)
	}
}

func TestDebounceMessageFetchesSelection(t *testing.T) {
	m := InitialModel("test")
	m.processes = []model.Process{{PID: 42, Command: "x"}}
	m.filterProcesses()
	m.selectionID = 7 // the debounce must carry the live selection id to fire

	_, cmd := step(t, m, debounceMsg{id: 7})
	if cmd == nil {
		t.Error("a debounce matching the current selection should fetch the tree")
	}
}

// T1: FreeBSD's kernel (PID 0) has an empty tree. Once it's selected, no row
// of the tree pane maps to a process, so a click or double click there does
// nothing; it used to index the previous tree's rows into the cleared PIDs.
func TestTreeClickAfterAnEmptyTree(t *testing.T) {
	m := listWith(t, model.Process{PID: 42, Command: "x"}, model.Process{PID: 0, Command: "kernel"})
	m, _ = step(t, m, treeMsg{Result: model.Result{
		Process:  model.Process{PID: 42, Command: "x"},
		Ancestry: []model.Process{{PID: 1, Command: "init"}, {PID: 7, Command: "sh"}, {PID: 42, Command: "x"}},
	}})
	m, _ = step(t, m, tea.KeyPressMsg{Code: tea.KeyDown}) // the kernel
	m, _ = step(t, m, treeMsg{Result: model.Result{Process: model.Process{PID: 0, Command: "kernel"}}})
	if len(m.treeRows) != 0 || len(m.treePIDs) != 0 {
		t.Errorf("the kernel's tree maps rows %v to PIDs %v, want none", m.treeRows, m.treePIDs)
	}
	for y := 9; y <= 13; y++ {
		func() {
			defer func() {
				if r := recover(); r != nil {
					t.Errorf("a click on tree row %d panicked: %v", y, r)
				}
			}()
			m2, _ := step(t, m, click(m.width-5, y))
			m2, cmd := step(t, m2, click(m.width-5, y))
			if m2.state != stateList || cmd != nil {
				t.Errorf("a double click on tree row %d opened something: state %v", y, m2.state)
			}
		}()
	}
}

// T4: each line of the tree is one row of the pane, as clicks map them. A
// name too long for the pane is shortened and keeps its PID in view, rather
// than wrapping onto the next row and pushing every row below it down.
func TestTreeLinesAreCutNotWrapped(t *testing.T) {
	m, _ := step(t, InitialModel("test"), tea.WindowSizeMsg{Width: 100, Height: 30})
	m.processes = []model.Process{{PID: 42, Command: "x"}}
	m.filterProcesses()
	m.table.SetCursor(0)
	m, _ = step(t, m, treeMsg{Result: model.Result{
		Process: model.Process{PID: 42, Command: "x", Cmdline: "/usr/bin/x " + strings.Repeat("--a-long-option ", 6)},
		Ancestry: []model.Process{
			{PID: 1, Command: "launchd"},
			{PID: 500, Command: "com.apple.WebKit.Networking"},
			{PID: 42, Command: "x"},
		},
		Children: []model.Process{{PID: 77, Command: "kid"}},
	}})

	width := m.treeViewport.Width()
	lines := strings.Split(m.treeViewport.GetContent(), "\n")
	for _, l := range lines[:1+len(m.treeRows)] {
		if ansi.StringWidth(l) > width {
			t.Errorf("tree line %q is %d columns, wider than the %d-column pane", ansi.Strip(l), ansi.StringWidth(l), width)
		}
	}
	if v := ansi.Strip(m.render()); !strings.Contains(v, "(pid 500)") || !strings.Contains(v, "com.apple") {
		t.Errorf("the shortened line lost the name or its PID:\n%s", v)
	}

	minX := 2 + int(float64(m.width-6)*listPaneRatio)
	y := screenRow(m, minX, m.width, func(f []string) bool { return strings.Contains(strings.Join(f, " "), "(pid 77)") })
	if y < 0 {
		t.Fatalf("the child isn't on screen:\n%s", ansi.Strip(m.render()))
	}
	m, _ = step(t, m, click(m.width-6, y))
	if m.treeCursor < 0 || m.treeCursor >= len(m.treePIDs) || m.treePIDs[m.treeCursor] != 77 {
		t.Errorf("a click on the row of pid 77 put the tree cursor on %d of %v", m.treeCursor, m.treePIDs)
	}
}

// A click maps to a tree line only where the pane draws one. With a tree
// taller than the pane, scrolled down, the pane's header and its rule mapped
// to lines scrolled out of view above it, and the rows below the pane (the
// footer) to lines below it; a double click there opened a process that
// isn't on screen.
func TestTreeClickOnlyOnDrawnLines(t *testing.T) {
	m, _ := step(t, InitialModel("test"), tea.WindowSizeMsg{Width: 120, Height: 24})
	m.processes = []model.Process{{PID: 42, Command: "x"}}
	m.filterProcesses()
	var kids []model.Process
	for i := range 12 {
		kids = append(kids, model.Process{PID: 100 + i, PPID: 42, Command: "kid"})
	}
	m, _ = step(t, m, treeMsg{Result: model.Result{
		Process:  model.Process{PID: 42, Command: "x", Cmdline: "/usr/bin/x --serve"},
		Ancestry: []model.Process{{PID: 1, Command: "init"}, {PID: 42, PPID: 1, Command: "x"}},
		Children: kids,
	}})
	if len(m.treeRows) <= m.treeViewport.Height() {
		t.Fatalf("setup: the tree's %d lines fit the %d-line pane", len(m.treeRows), m.treeViewport.Height())
	}
	x := m.width - 6
	for _, scroll := range []int{0, 3} {
		m.treeViewport.SetYOffset(scroll)
		before := m.treeCursor
		for _, y := range []int{7, 8, 9 + m.treeViewport.Height(), m.height - 2} {
			got, _ := step(t, m, click(x, y))
			got, cmd := step(t, got, click(x, y))
			if got.treeCursor != before || got.state != stateList || cmd != nil {
				t.Errorf("scrolled %d: a double click on screen row %d, off the tree's lines, moved the tree cursor to %d (state %v)", scroll, y, got.treeCursor, got.state)
			}
		}
	}
}

// treeModel is a process list of the tree's own processes, at height rows,
// with the tree of the last ancestor opened in the side pane.
func treeModel(t *testing.T, height int, res model.Result) MainModel {
	t.Helper()
	m, _ := step(t, InitialModel("test"), tea.WindowSizeMsg{Width: 160, Height: height})
	m.processes = []model.Process{res.Process}
	m.filterProcesses()
	m, _ = step(t, m, treeMsg{Result: res})
	m.listFocus = focusSide
	return m
}

// The pane's arrow at the top says there's more below: the arrow keys reach
// it. At the last process they scroll on through the command, and back up
// before the highlight moves again.
func TestTreeArrowsScrollOnThroughTheCommand(t *testing.T) {
	m := treeModel(t, 30, model.Result{
		Process:  model.Process{PID: 42, Command: "x", Cmdline: "x " + strings.Repeat("--flag=value ", 200)},
		Ancestry: []model.Process{{PID: 1, Command: "systemd"}, {PID: 7, Command: "sh"}, {PID: 42, Command: "x"}},
	})
	if m.treeCursor != 2 || m.treeViewport.YOffset() != 0 || m.treeViewport.AtBottom() {
		t.Fatalf("opened at cursor %d, line %d, at the bottom %v; want the target, the top, more below", m.treeCursor, m.treeViewport.YOffset(), m.treeViewport.AtBottom())
	}
	m = pressArrow(t, m, tea.KeyDown, 5)
	if m.treeCursor != 2 || m.treeViewport.YOffset() != 5 {
		t.Errorf("5 downs at the last process: cursor %d, line %d; want 2, 5", m.treeCursor, m.treeViewport.YOffset())
	}
	m = pressArrow(t, m, tea.KeyDown, 500)
	if !m.treeViewport.AtBottom() {
		t.Errorf("the downs didn't reach the command's end")
	}
	for m.treeViewport.YOffset() > m.treeEnd() {
		before := m.treeViewport.YOffset()
		if m = pressArrow(t, m, tea.KeyUp, 1); m.treeCursor != 2 || m.treeViewport.YOffset() != before-1 {
			t.Fatalf("up while scrolled into the command: cursor %d, line %d; want 2, %d", m.treeCursor, m.treeViewport.YOffset(), before-1)
		}
	}
	if m = pressArrow(t, m, tea.KeyUp, 1); m.treeCursor != 1 {
		t.Errorf("up once the tree is back in view: cursor %d, want 1", m.treeCursor)
	}
}

// A tree taller than the pane keeps its highlighted process in view: when it
// opens, and as the arrows move it.
func TestTreeHighlightStaysInView(t *testing.T) {
	var ancestry []model.Process
	for i := range 40 {
		ancestry = append(ancestry, model.Process{PID: 100 + i, Command: "p"})
	}
	m := treeModel(t, 30, model.Result{Process: ancestry[39], Ancestry: ancestry})
	visible := func(how string) {
		t.Helper()
		line, top, h := m.treeLine(m.treeCursor), m.treeViewport.YOffset(), m.treeViewport.Height()
		if line < top || line >= top+h {
			t.Fatalf("%s: process %d is on line %d, the pane shows %d to %d", how, m.treeCursor, line, top, top+h-1)
		}
	}
	visible("opened")
	for range 39 {
		m = pressArrow(t, m, tea.KeyUp, 1)
		visible("up")
	}
	if m.treeCursor != 0 || m.treeViewport.YOffset() != 0 {
		t.Errorf("at the first process: cursor %d, line %d; want 0 with the label in view", m.treeCursor, m.treeViewport.YOffset())
	}
	for range 39 {
		m = pressArrow(t, m, tea.KeyDown, 1)
		visible("down")
	}

	// Another process's tree opens at its top, not where this one was.
	m = pressArrow(t, m, tea.KeyDown, 5)
	other := slices.Clone(ancestry[:3])
	other[2].Cmdline = strings.Repeat("--flag=value ", 200)
	m.processes = []model.Process{other[2]}
	m.filterProcesses()
	if m, _ = step(t, m, treeMsg{Result: model.Result{Process: other[2], Ancestry: other}}); m.treeViewport.YOffset() != 0 {
		t.Errorf("a new tree opened at line %d, want 0", m.treeViewport.YOffset())
	}
}

// j and k move the tree selection between parents, target and children and
// scroll on through the command; while searching they still type into the
// filter box.
func TestTreeJKMovesSelection(t *testing.T) {
	m := treeModel(t, 30, model.Result{
		Process:  model.Process{PID: 42, Command: "x", Cmdline: "x " + strings.Repeat("--flag=value ", 200)},
		Ancestry: []model.Process{{PID: 1, Command: "systemd"}, {PID: 7, Command: "sh"}, {PID: 42, Command: "x"}},
		Children: []model.Process{{PID: 100, Command: "child"}},
	})
	if m.treeCursor != 2 || m.treePIDs[m.treeCursor] != 42 || m.treeViewport.AtBottom() {
		t.Fatalf("opened at cursor %d (pid %d), at the bottom %v; want 2 (pid 42) with room to scroll", m.treeCursor, m.treePIDs[m.treeCursor], m.treeViewport.AtBottom())
	}
	m, _ = step(t, m, keyRunes("k"))
	if m.treeCursor != 1 || m.treePIDs[m.treeCursor] != 7 || m.treeViewport.YOffset() != 0 {
		t.Errorf("after k: cursor %d (pid %d), line %d; want 1 (pid 7), 0", m.treeCursor, m.treePIDs[m.treeCursor], m.treeViewport.YOffset())
	}
	if opened, cmd := step(t, m, tea.KeyPressMsg{Code: tea.KeyEnter}); opened.state != stateDetail || cmd == nil {
		t.Errorf("enter on parent: state %v, cmd %v; want detail view loading", opened.state, cmd)
	}
	m, _ = step(t, m, keyRunes("j"))
	m, _ = step(t, m, keyRunes("j"))
	if m.treeCursor != 3 || m.treePIDs[m.treeCursor] != 100 || m.treeViewport.YOffset() != 0 {
		t.Errorf("after j, j: cursor %d (pid %d), line %d; want 3 (pid 100), 0", m.treeCursor, m.treePIDs[m.treeCursor], m.treeViewport.YOffset())
	}
	m, _ = step(t, m, keyRunes("j"))
	if m.treeCursor != 3 || m.treeViewport.YOffset() != 1 {
		t.Errorf("j at the last process: cursor %d, line %d; want 3, 1", m.treeCursor, m.treeViewport.YOffset())
	}
	m, _ = step(t, m, keyRunes("k"))
	if m.treeCursor != 3 || m.treeViewport.YOffset() != 0 {
		t.Errorf("k while scrolled into the command: cursor %d, line %d; want 3, 0", m.treeCursor, m.treeViewport.YOffset())
	}
	m, _ = step(t, m, keyRunes("k"))
	if m.treeCursor != 2 || m.treePIDs[m.treeCursor] != 42 {
		t.Errorf("k once the tree is back in view: cursor %d (pid %d), want 2 (pid 42)", m.treeCursor, m.treePIDs[m.treeCursor])
	}
	for _, key := range []tea.KeyPressMsg{{Code: 'k', Mod: tea.ModCtrl}, {Code: 'j', Mod: tea.ModAlt}, keyRunes("K")} {
		m, _ = step(t, m, key)
		if m.treeCursor != 2 {
			t.Errorf("%s moved tree cursor to %d, want 2", key, m.treeCursor)
		}
	}
	m, _ = step(t, m, keyRunes("/"))
	m, _ = step(t, m, keyRunes("j"))
	m, _ = step(t, m, keyRunes("k"))
	if m.input.Value() != "jk" {
		t.Errorf("searching with j/k: input %q, want %q", m.input.Value(), "jk")
	}
}

// The side pane says what manages the process, above the tree, whose rows
// still answer the clicks on them. A process that couldn't be analysed has no
// such line.
func TestTreePaneShowsTheSource(t *testing.T) {
	res := model.Result{
		Process:  model.Process{PID: 42, Command: "nginx"},
		Ancestry: []model.Process{{PID: 1, Command: "systemd"}, {PID: 42, Command: "nginx"}},
		Children: []model.Process{{PID: 77, Command: "nginx"}},
		Source:   model.Source{Type: model.SourceSystemd, Name: "nginx.service"},
	}
	long := model.Source{Type: model.SourceSystemd, Name: strings.Repeat("a-long-name-", 12) + ".service"}
	for _, source := range []model.Source{res.Source, long, {}} {
		res.Source = source
		m := treeModel(t, 30, res)
		above, _, _ := strings.Cut(ansi.Strip(m.treeViewport.GetContent()), "Ancestry Tree:")
		want := ""
		if source.Type != "" {
			want = "Source: " + source.Name + " (systemd)"
		}
		// A name too long for the pane wraps, and is there whole.
		// A blank line sets it apart from the tree.
		lines := strings.Split(above, "\n")
		if source.Type != "" && (len(lines) < 3 || strings.TrimSpace(lines[len(lines)-2]) != "") {
			t.Errorf("no blank line between the source and the tree: %q", above)
		}
		whole := func(s string) string { return strings.Join(strings.Fields(s), "") }
		if whole(above) != whole(want) {
			t.Errorf("above the tree the pane says %q, want %q", above, want)
		}
		minX := 2 + int(float64(m.width-6)*listPaneRatio)
		for i, pid := range m.treePIDs {
			y := screenRow(m, minX, m.width, func(f []string) bool { return strings.Contains(strings.Join(f, " "), fmt.Sprintf("(pid %d)", pid)) })
			if got, _ := step(t, m, click(m.width-6, y)); y < 0 || got.treeCursor != i {
				t.Errorf("source %q: a click on pid %d (screen row %d) selected %d, want %d", source.Name, pid, y, got.treeCursor, i)
			}
		}
	}
}

// A tree read for an earlier selection doesn't replace a later one's, though
// both are of the same PID: the process can have become another program.
func TestOlderTreeIsDropped(t *testing.T) {
	p := model.Process{PID: 5, PPID: 1, Command: "sh"}
	m := listWith(t, p)
	first := m.selectionID
	tree := func(id int, name string) treeMsg {
		named := p
		named.Command = name
		return treeMsg{id: id, Result: model.Result{Process: named, Ancestry: []model.Process{{PID: 1, Command: "init"}, named}}}
	}
	m.tree.since = time.Now().Add(-maxRefreshInterval) // the read hangs
	m, _ = step(t, m, []model.Process{p})
	if m.selectionID == first {
		t.Fatal("a refresh should read the tree again")
	}
	m, _ = step(t, m, tree(m.selectionID, "web"))
	m, _ = step(t, m, tree(first, "sh"))
	if v := ansi.Strip(m.render()); !strings.Contains(v, "web (pid 5)") {
		t.Errorf("the older tree is shown:\n%s", v)
	}
	m, _ = step(t, m, tree(m.selectionID, "db"))
	if v := ansi.Strip(m.render()); !strings.Contains(v, "db (pid 5)") {
		t.Errorf("the newest tree isn't shown:\n%s", v)
	}
}

// A refresh reads the selected process's tree again only while the pane shows
// it, and only when it's old or the list says that it changed.
func TestTreeIsReadWhenNeeded(t *testing.T) {
	at := time.Now().Add(-time.Hour)
	list := []model.Process{
		{PID: 5, PPID: 3, Command: "web", Cmdline: "web -p 80", StartedAt: at, MemoryRSS: 9},
		{PID: 3, PPID: 1, Command: "sh", StartedAt: at},
		{PID: 1, Command: "init", StartedAt: at},
		{PID: 6, PPID: 5, Command: "worker", StartedAt: at},
		{PID: 7, PPID: 1, Command: "other", StartedAt: at},
	}
	set := func(i int, f func(*model.Process)) func(*MainModel, *[]model.Process) {
		return func(_ *MainModel, ps *[]model.Process) { f(&(*ps)[i]) }
	}
	for _, tc := range []struct {
		name   string
		change func(*MainModel, *[]model.Process)
		read   bool
	}{
		{"nothing changed", func(*MainModel, *[]model.Process) {}, false},
		{"it uses more memory", set(0, func(p *model.Process) { p.MemoryRSS, p.CPUPercent = 90, 50 }), false},
		{"the boot time moved", func(_ *MainModel, ps *[]model.Process) {
			for i := range *ps {
				(*ps)[i].StartedAt = at.Add(time.Second)
			}
		}, false},
		{"another process changed", set(4, func(p *model.Process) { p.Command = "new" }), false},
		{"its command line changed", set(0, func(p *model.Process) { p.Cmdline = "web -p 81" }), true},
		{"another process has its PID", set(0, func(p *model.Process) { p.StartedAt = at.Add(time.Minute) }), true},
		{"it has another parent", set(0, func(p *model.Process) { p.PPID = 1 }), true},
		{"its grandparent changed", set(1, func(p *model.Process) { p.PPID = 7 }), true},
		{"its parent became another program", set(1, func(p *model.Process) { p.Command = "bash" }), true},
		{"a child exited", func(_ *MainModel, ps *[]model.Process) { *ps = slices.Delete(*ps, 3, 4) }, true},
		{"a child came", func(_ *MainModel, ps *[]model.Process) {
			*ps = append(*ps, model.Process{PID: 8, PPID: 5, Command: "worker", StartedAt: at})
		}, true},
		{"the tree is old", func(m *MainModel, _ *[]model.Process) { m.tree.shown = time.Now().Add(-treeEvery) }, true},
		{"the tree is old, on another tab", func(m *MainModel, _ *[]model.Process) {
			m.tree.shown = time.Now().Add(-treeEvery)
			m.showTab(tabDown)
		}, false},
		{"the tree is old, behind a detail view", func(m *MainModel, _ *[]model.Process) {
			m.tree.shown = time.Now().Add(-treeEvery)
			m.openDetail(nil)
		}, false},
	} {
		m, _ := step(t, InitialModel("test"), tea.WindowSizeMsg{Width: 160, Height: 40})
		m, cmd := step(t, m, slices.Clone(list))
		if pid, _ := m.selectedPID(); pid != 5 || cmd == nil {
			t.Fatalf("%s: the first list selected %d, read a tree %v; want 5, true", tc.name, pid, cmd != nil)
		}
		if _, cmd = step(t, m, slices.Clone(list)); cmd != nil {
			t.Errorf("%s: a second read started while the first runs", tc.name)
		}
		m, _ = step(t, m, treeMsg{id: m.tree.id, read: m.tree.since, Result: model.Result{Process: list[0], Ancestry: []model.Process{list[2], list[1], list[0]}}})
		next := slices.Clone(list)
		tc.change(&m, &next)
		if _, cmd = step(t, m, next); (cmd != nil) != tc.read {
			t.Errorf("%s: read again %v, want %v", tc.name, cmd != nil, tc.read)
		}
	}
}

// Whatever kept the tree from being read, the pane doesn't stay on it: it's
// read when its tab shows, and again after a read that failed, never came
// back, or came back while another process was selected.
func TestTreeIsReadAgain(t *testing.T) {
	list := []model.Process{{PID: 5, Command: "web", MemoryRSS: 9}, {PID: 6, Command: "db"}}
	start := func() MainModel {
		m, _ := step(t, InitialModel("test"), tea.WindowSizeMsg{Width: 160, Height: 40})
		m, _ = step(t, m, slices.Clone(list))
		return m
	}
	tree := func(m MainModel, p model.Process, read time.Time) treeMsg {
		return treeMsg{id: m.tree.id, read: read, Result: model.Result{Process: p, Ancestry: []model.Process{p}}}
	}

	// Opened on another tab, the tree hasn't been read when its own shows.
	hidden := func() MainModel {
		m, _ := step(t, InitialModel("test"), tea.WindowSizeMsg{Width: 160, Height: 40})
		m.showTab(tabDown)
		m, cmd := step(t, m, slices.Clone(list))
		if cmd != nil || !m.treeStale() {
			t.Fatal("a tree is read behind another tab")
		}
		return m
	}
	for name, show := range map[string]func(MainModel) (MainModel, tea.Cmd){
		"its key":   func(m MainModel) (MainModel, tea.Cmd) { return step(t, m, press("1")) },
		"its click": func(m MainModel) (MainModel, tea.Cmd) { return step(t, m, click(10, 1)) },
		"the title": func(m MainModel) (MainModel, tea.Cmd) { return step(t, m, click(3, 1)) },
		"its key in a detail view": func(m MainModel) (MainModel, tea.Cmd) {
			m.openDetail(nil)
			return step(t, m, press("1"))
		},
	} {
		if m, cmd := show(hidden()); m.activeTab != tabProcesses || m.tree.pid != 5 || cmd == nil {
			t.Errorf("%s shows tab %d and reads the tree of %d, want %d and 5", name, m.activeTab, m.tree.pid, tabProcesses)
		}
	}

	m := start()
	m, _ = step(t, m, tree(m, list[0], time.Time{}))
	if _, cmd := step(t, m, slices.Clone(list)); cmd == nil {
		t.Error("not read again after a read that failed")
	}

	m = start()
	m.tree.since = time.Now().Add(-maxRefreshInterval)
	if _, cmd := step(t, m, slices.Clone(list)); cmd == nil {
		t.Error("not read again when the read before never came back")
	}

	// Down and up again, the first process's tree arriving in between.
	m = pressArrow(t, start(), tea.KeyDown, 1)
	m, _ = step(t, m, tree(m, list[0], m.tree.since))
	m = pressArrow(t, m, tea.KeyUp, 1)
	if _, cmd := step(t, m, debounceMsg{id: m.selectionID}); !m.treeStale() || cmd == nil {
		t.Errorf("loading %v, read again %v; want both", m.treeStale(), cmd != nil)
	}
}
