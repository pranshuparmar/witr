package tui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/pranshuparmar/witr/pkg/model"
)

func TestInitReturnsStartupCommands(t *testing.T) {
	if InitialModel("test").Init() == nil {
		t.Error("Init should return the initial command batch")
	}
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
	m, _ = step(t, m, treeMsg(res))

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
		m, _ = step(t, m, treeMsg(model.Result{
			Process:  model.Process{PID: 42, Command: "x"},
			Ancestry: []model.Process{{PID: 1, Command: "init"}, {PID: 42, PPID: 1, Command: "x"}},
		}))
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
	m, _ = step(t, m, treeMsg(res))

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

	_, cmd := step(t, m, debounceMsg{id: 7, pid: 42})
	if cmd == nil {
		t.Error("a debounce matching the current selection should fetch the tree")
	}
}

// T1: FreeBSD's kernel (PID 0) has an empty tree. Once it's selected, no row
// of the tree pane maps to a process, so a click or double click there does
// nothing; it used to index the previous tree's rows into the cleared PIDs.
func TestTreeClickAfterAnEmptyTree(t *testing.T) {
	m := listWith(t, model.Process{PID: 42, Command: "x"}, model.Process{PID: 0, Command: "kernel"})
	m, _ = step(t, m, treeMsg(model.Result{
		Process:  model.Process{PID: 42, Command: "x"},
		Ancestry: []model.Process{{PID: 1, Command: "init"}, {PID: 7, Command: "sh"}, {PID: 42, Command: "x"}},
	}))
	m, _ = step(t, m, tea.KeyPressMsg{Code: tea.KeyDown}) // the kernel
	m, _ = step(t, m, treeMsg(model.Result{Process: model.Process{PID: 0, Command: "kernel"}}))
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
	m, _ = step(t, m, treeMsg(model.Result{
		Process: model.Process{PID: 42, Command: "x", Cmdline: "/usr/bin/x " + strings.Repeat("--a-long-option ", 6)},
		Ancestry: []model.Process{
			{PID: 1, Command: "launchd"},
			{PID: 500, Command: "com.apple.WebKit.Networking"},
			{PID: 42, Command: "x"},
		},
		Children: []model.Process{{PID: 77, Command: "kid"}},
	}))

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
	m, _ = step(t, m, treeMsg(model.Result{
		Process:  model.Process{PID: 42, Command: "x", Cmdline: "/usr/bin/x --serve"},
		Ancestry: []model.Process{{PID: 1, Command: "init"}, {PID: 42, PPID: 1, Command: "x"}},
		Children: kids,
	}))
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
