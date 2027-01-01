package tui

import (
	"fmt"
	"strconv"
	"strings"
	"testing"
	"time"

	"charm.land/bubbles/v2/table"
	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/pranshuparmar/witr/pkg/model"
)

func click(x, y int) tea.MouseClickMsg {
	return tea.MouseClickMsg{Button: tea.MouseLeft, X: x, Y: y}
}

func TestMouseTitleClickGoesHome(t *testing.T) {
	m := InitialModel("test")
	m.activeTab = tabPorts
	m.state = stateDetail

	m, _ = step(t, m, click(3, 1)) // "witr" title sits at x 1..6, y 1
	if m.activeTab != tabProcesses || m.state != stateList {
		t.Errorf("title click should go home: tab=%v state=%v", m.activeTab, m.state)
	}
}

// The title goes home as the "1" key and the tab do: the process list takes
// the focus, not the tree, though the owners pane had it on the Ports tab.
func TestMouseTitleClickFocusesTheList(t *testing.T) {
	m := listWith(t, model.Process{PID: 42, Command: "x"})
	m, _ = step(t, m, keyRunes("2"))
	m, _ = step(t, m, tea.KeyPressMsg{Code: tea.KeyTab}) // the owners pane
	m, _ = step(t, m, click(3, 1))
	if m.activeTab != tabProcesses || m.listFocus != focusMain {
		t.Errorf("after the title click: tab %v, focus %v, want the process list focused", m.activeTab, m.listFocus)
	}
}

func TestMouseTitleClickLeavesSearch(t *testing.T) {
	m := InitialModel("test")
	m, _ = step(t, m, keyRunes("2"))
	m, _ = step(t, m, keyRunes("/"))
	if !m.portInput.Focused() {
		t.Fatal("setup: / on the Ports tab should focus its search")
	}

	m, _ = step(t, m, click(3, 1))
	if m.searchFocused() {
		t.Error("the title click should leave the search box")
	}
	m, _ = step(t, m, keyRunes("3"))
	if m.activeTab != tabContainers {
		t.Errorf("after the title click, 3 should open Containers; got %v", m.activeTab)
	}
}

func TestMouseTabClick(t *testing.T) {
	m := InitialModel("test")       // starts on Processes
	m, _ = step(t, m, click(24, 1)) // "2. Ports" header range
	if m.activeTab != tabPorts {
		t.Errorf("clicking the Ports tab should switch to it, got %v", m.activeTab)
	}
}

func TestMouseSearchRowFocusesInput(t *testing.T) {
	m := InitialModel("test")
	m, _ = step(t, m, click(10, 5)) // the search input row is y == 5
	if !m.input.Focused() {
		t.Error("clicking the search row should focus the filter input")
	}
}

func TestMouseProcessHeaderClickSorts(t *testing.T) {
	m := InitialModel("test")
	m, _ = step(t, m, tea.WindowSizeMsg{Width: 120, Height: 40})
	m.processes = []model.Process{{PID: 1}, {PID: 2}}
	m.filterProcesses()

	// Content header row is y == 7; x == 2 maps to content column 0 (PID).
	m, _ = step(t, m, click(2, 7))
	if m.sortCol != "pid" {
		t.Errorf("clicking the PID header should sort by pid, got %q", m.sortCol)
	}
}

func TestMouseProcessWheelScrolls(t *testing.T) {
	m := InitialModel("test")
	m.processes = []model.Process{{PID: 1}, {PID: 2}, {PID: 3}}
	m.filterProcesses()

	wheel := tea.MouseWheelMsg{Button: tea.MouseWheelDown, X: 5, Y: 10}
	m, _ = step(t, m, wheel)
	if m.table.Cursor() != 1 {
		t.Errorf("wheel-down in the list should advance the cursor to 1, got %d", m.table.Cursor())
	}
}

// screenRow returns the first screen row whose text between columns x0 and x1
// has fields that satisfy match, or -1.
func screenRow(m MainModel, x0, x1 int, match func(fields []string) bool) int {
	for y, l := range strings.Split(ansi.Strip(m.render()), "\n") {
		if match(strings.Fields(ansi.Cut(l, x0, x1))) {
			return y
		}
	}
	return -1
}

// screenRows returns every such row.
func screenRows(m MainModel, x0, x1 int, match func(fields []string) bool) []int {
	var ys []int
	for y, l := range strings.Split(ansi.Strip(m.render()), "\n") {
		if match(strings.Fields(ansi.Cut(l, x0, x1))) {
			ys = append(ys, y)
		}
	}
	return ys
}

// first matches a line whose first field is s.
func first(s string) func([]string) bool {
	return func(f []string) bool { return len(f) > 0 && f[0] == s }
}

// T5: a click selects the row drawn where it lands, in every tab and at every
// width. In a window too narrow for a table's narrowest columns, the header
// wider than its pane wrapped, so the rows on screen sat a line or two below
// where clicks looked them up; and rows cut short at the pane's edge, or that
// looked alike, weren't told apart.
func TestClickSelectsTheRowClickedAtEveryWidth(t *testing.T) {
	t.Parallel()
	for w := 30; w <= 140; w++ {
		m, _ := step(t, InitialModel("test"), tea.WindowSizeMsg{Width: w, Height: 30})
		pane := int(float64(w-6) * listPaneRatio)
		for i := 1; i <= 8; i++ {
			m.processes = append(m.processes, model.Process{PID: 1000 + i, Command: "proc", User: "u", MemoryRSS: 123456789, MemoryPercent: 12.5})
		}
		m.filterProcesses()
		m.table.SetCursor(0)
		for i := 1; i <= 5; i++ {
			m.ports = append(m.ports, model.OpenPort{Port: i, Protocol: "tcp", Address: "0.0.0.0", State: "LISTEN"})
			m.containers = append(m.containers, &model.ContainerMatch{ID: fmt.Sprintf("c%011d", i), Name: fmt.Sprintf("name%d", i), Runtime: "docker", Image: "img", Status: "Up 2 hours (healthy)"})
		}
		m.updatePortTable()
		m.updateContainerTable()

		if y := screenRow(m, 2, 2+pane, first("1005")); y < 0 {
			t.Errorf("width %d: the row of PID 1005 isn't on screen", w)
		} else {
			got, _ := step(t, m, click(4, y))
			if pid, _ := got.selectedPID(); pid != 1005 {
				t.Errorf("width %d: a click on the row of PID 1005 selected PID %d", w, pid)
			}
		}

		m.activeTab = tabPorts
		if y := screenRow(m, 2, 2+int(float64(w-6)*portPaneRatio), first("3")); y < 0 {
			t.Errorf("width %d: the row of port 3 isn't on screen", w)
		} else if got, _ := step(t, m, click(4, y)); got.selectedPortNumber() != 3 {
			t.Errorf("width %d: a click on the row of port 3 selected port %d", w, got.selectedPortNumber())
		}

		m.activeTab = tabContainers
		if y := screenRow(m, 2, w-2, first("c00000000003")); y < 0 {
			t.Errorf("width %d: the row of container 3 isn't on screen", w)
		} else if got, _ := step(t, m, click(4, y)); got.containerTable.Cursor() != 2 {
			t.Errorf("width %d: a click on the third container selected row %d", w, got.containerTable.Cursor())
		}

		// One process's locks look alike once their paths are cut off.
		m.activeTab = tabLocks
		for i := 1; i <= 5; i++ {
			m.locks = append(m.locks, &model.LockedFile{PID: 100, Process: "p", Type: "FLOCK", Mode: "W", Path: fmt.Sprintf("/tmp/f%d", i)})
		}
		m.updateLockTable()
		ys := screenRows(m, 2, w-2, first("100"))
		if len(ys) != 5 {
			t.Errorf("width %d: %d lock rows on screen, want 5", w, len(ys))
			continue
		}
		for _, row := range []int{2, 4} {
			if got, _ := step(t, m, click(4, ys[row])); got.lockTable.Cursor() != row {
				t.Errorf("width %d: a click on lock row %d selected row %d", w, row, got.lockTable.Cursor())
			}
		}
	}
}

// T6: FreeBSD lists its kernel as PID 0. A click on its row selects it, not
// the process whose PID matches another number in the row ("Dec 03" here);
// and a double click opens nothing, as Enter doesn't.
func TestClickSelectsThePIDZeroRow(t *testing.T) {
	started := time.Date(2026, 12, 3, 9, 0, 0, 0, time.Local)
	m := listWith(t,
		model.Process{PID: 1, Command: "init", User: "root", StartedAt: started},
		model.Process{PID: 3, Command: "crypto", User: "root", StartedAt: started},
		model.Process{PID: 0, Command: "kernel", User: "root", StartedAt: started, MemoryRSS: 1 << 20},
	)
	y := screenRow(m, 2, 2+int(float64(m.width-6)*listPaneRatio), func(f []string) bool { return len(f) > 2 && f[2] == "kernel" })
	if y < 0 {
		t.Fatal("the kernel's row isn't on screen")
	}
	m, _ = step(t, m, click(20, y))
	if pid, ok := m.selectedPID(); !ok || pid != 0 {
		t.Errorf("a click on the PID 0 row selected PID %d", pid)
	}
	if m, cmd := step(t, m, click(20, y)); m.state != stateList || m.detailReq != 0 {
		t.Errorf("a double click on PID 0 opened a detail view: state %v, cmd %v", m.state, cmd)
	}
}

// A double-click off every row (the blank below the last one) opens nothing,
// on any tab: not the row that happens to be selected.
func TestDoubleClickOffRowsOpensNothing(t *testing.T) {
	m := listWith(t, model.Process{PID: 1, Command: "init"})
	m.containers = []*model.ContainerMatch{{Runtime: "docker", ID: "c00000000001", Name: "web", State: "running"}}
	m.updateContainerTable()
	m.locks = []*model.LockedFile{{PID: 100, Process: "p", Type: "FLOCK", Mode: "W", Path: "/tmp/f1"}}
	m.updateLockTable()
	for _, tb := range []tab{tabContainers, tabLocks} {
		m.activeTab = tb
		got, _ := step(t, m, click(4, 30))
		got, cmd := step(t, got, click(4, 30))
		if got.state != stateList || cmd != nil {
			t.Errorf("tab %v: a double-click below the rows opened the selected row (state %v)", tb, got.state)
		}
	}
}

// Two clicks on one row are a double click only when the second comes within
// doubleClickThreshold of the first.
func TestDoubleClickNeedsBothClicksInTime(t *testing.T) {
	orig := clickNow
	defer func() { clickNow = orig }()
	for _, tc := range []struct {
		gap  time.Duration
		open bool
	}{{doubleClickThreshold - time.Millisecond, true}, {doubleClickThreshold, false}} {
		at := time.Now()
		clickNow = func() time.Time { return at }
		m := listWith(t, model.Process{PID: 1, Command: "init"}, model.Process{PID: 42, Command: "web"})
		y := screenRow(m, 2, 2+int(float64(m.width-6)*listPaneRatio), func(f []string) bool { return len(f) > 1 && f[1] == "web" })
		if y < 0 {
			t.Fatal("the row of PID 42 isn't on screen")
		}
		m, _ = step(t, m, click(20, y))
		at = at.Add(tc.gap)
		m, _ = step(t, m, click(20, y))
		if opened := m.state == stateDetail; opened != tc.open {
			t.Errorf("clicks %v apart: opened the detail view = %v, want %v", tc.gap, opened, tc.open)
		}
	}
}

// fieldAt returns the first field drawn on screen row y between columns x0
// and x1, or "".
func fieldAt(m MainModel, y, x0, x1 int) string {
	return fieldOf(strings.Split(ansi.Strip(m.render()), "\n"), y, x0, x1)
}

// fieldOf is fieldAt for the lines of a screen already drawn.
func fieldOf(lines []string, y, x0, x1 int) string {
	if y >= len(lines) {
		return ""
	}
	if f := strings.Fields(ansi.Cut(lines[y], x0, x1)); len(f) > 0 {
		return f[0]
	}
	return ""
}

// A click in a table scrolled down doesn't scroll it: the row clicked stays
// where it's drawn, so the second click of a double click lands on it too.
// Moving the cursor there in one go (SetCursor, or several rows at once)
// scrolled the Ports, Containers and Locks tables, and a double click opened
// or focused the row drawn there afterwards.
func TestClickInAScrolledTableKeepsItsRows(t *testing.T) {
	t.Parallel()
	base, _ := step(t, InitialModel("test"), tea.WindowSizeMsg{Width: 140, Height: 30})
	for i := 1; i <= 80; i++ {
		base.processes = append(base.processes, model.Process{PID: 1000 + i, Command: "proc", User: "u"})
		base.ports = append(base.ports, model.OpenPort{Port: 2000 + i, Protocol: "tcp", Address: "0.0.0.0", State: "LISTEN"})
		base.containers = append(base.containers, &model.ContainerMatch{ID: fmt.Sprintf("c%011d", i), Name: "web", Runtime: "docker"})
		base.locks = append(base.locks, &model.LockedFile{PID: 3000 + i, Process: "p", Type: "FLOCK", Mode: "W", Path: "/tmp/f"})
	}
	base.sortCol, base.sortDesc = "pid", false
	base.sortContainerCol = "id"
	base.sortProcesses()
	base.filterProcesses()
	base.updatePortTable()
	base.updateContainerTable()
	base.updateLockTable()

	selected := map[tab]func(MainModel) string{
		tabProcesses:  func(m MainModel) string { return strings.TrimSpace(m.table.SelectedRow()[0]) },
		tabPorts:      func(m MainModel) string { return strings.TrimSpace(m.portTable.SelectedRow()[0]) },
		tabContainers: func(m MainModel) string { return m.containerTable.SelectedRow()[0] },
		tabLocks:      func(m MainModel) string { return strings.TrimSpace(m.lockTable.SelectedRow()[0]) },
	}
	for _, tb := range []tab{tabProcesses, tabPorts, tabContainers, tabLocks} {
		x1 := base.width - 2
		switch tb {
		case tabProcesses:
			x1 = 2 + int(float64(base.width-6)*listPaneRatio)
		case tabPorts:
			x1 = 2 + int(float64(base.width-6)*portPaneRatio)
		}
		for _, down := range []int{18, 40} {
			m := base
			m.activeTab = tb
			m = pressArrow(t, m, tea.KeyDown, down)
			screen := strings.Split(ansi.Strip(m.render()), "\n")
			for y := 9; y < 7+m.table.Height(); y++ {
				drawn := fieldOf(screen, y, 2, x1)
				got, _ := step(t, m, click(4, y))
				if sel := selected[tb](got); sel != drawn {
					t.Errorf("tab %v, %d rows down: a click on %s selected %s", tb, down, drawn, sel)
				}
				if now := fieldAt(got, y, 2, x1); now != drawn {
					t.Errorf("tab %v, %d rows down: a click on %s (row %d) scrolled the table: the row shows %s", tb, down, drawn, y, now)
				}
			}
		}
	}

	// A port many processes share (a prefork server's workers): a double
	// click opens the owner drawn where it lands.
	m := base
	m.ports = nil
	for i := 1; i <= 40; i++ {
		m.ports = append(m.ports, model.OpenPort{Port: 80, Protocol: "tcp", Address: "0.0.0.0", State: "LISTEN", PID: 1000 + i})
	}
	m.updatePortTable()
	m, _ = step(t, m, keyRunes("2"))
	m, _ = step(t, m, tea.KeyPressMsg{Code: tea.KeyTab}) // the owners
	m = pressArrow(t, m, tea.KeyDown, 25)
	x0 := 2 + int(float64(m.width-6)*portPaneRatio) + 3
	screen := strings.Split(ansi.Strip(m.render()), "\n")
	for y := 11; y < 7+m.portTable.Height(); y++ {
		drawn := fieldOf(screen, y, x0, m.width-2)
		got, _ := step(t, m, click(x0+2, y))
		got, _ = step(t, got, click(x0+2, y))
		if opened := strings.TrimSpace(got.portDetailTable.SelectedRow()[0]); got.state != stateDetail || opened != drawn {
			t.Errorf("a double click on owner %s (row %d) opened %s (state %v)", drawn, y, opened, got.state)
		}
	}
}

// The wheel over the owners pane scrolls it a row a turn, as over every other
// pane, wherever the pointer is: it used to jump the cursor to the row under
// the pointer and stay there, so owners below the pane couldn't be reached.
func TestWheelScrollsPortOwners(t *testing.T) {
	m := listWith(t)
	for i := 1; i <= 40; i++ {
		m.ports = append(m.ports, model.OpenPort{Port: 80, Protocol: "tcp", Address: "0.0.0.0", State: "LISTEN", PID: 1000 + i})
	}
	m.updatePortTable()
	m, _ = step(t, m, keyRunes("2"))
	x := 2 + int(float64(m.width-6)*portPaneRatio) + 5
	turn := func(button tea.MouseButton, y int) {
		m, _ = step(t, m, tea.MouseWheelMsg{Button: button, X: x, Y: y})
		m, _ = step(t, m, wheelFlushMsg{})
	}
	for _, y := range []int{9, 15, 15, 30} { // the header, a row twice, below the rows
		turn(tea.MouseWheelDown, y)
	}
	if got := m.portDetailTable.Cursor(); got != 4 {
		t.Fatalf("after 4 turns down: cursor %d, want 4", got)
	}
	turn(tea.MouseWheelUp, 15)
	if got := m.portDetailTable.Cursor(); got != 3 {
		t.Errorf("after a turn up: cursor %d, want 3", got)
	}
}

// In a window too short for the tables, frame cuts their last rows and draws
// the footer there: a click on the footer selects no row, and a double click
// opens none.
func TestClickOnTheFooterOfAShortWindow(t *testing.T) {
	m, _ := step(t, InitialModel("test"), tea.WindowSizeMsg{Width: 120, Height: 14})
	m.processes = []model.Process{{PID: 11, Command: "a"}, {PID: 22, Command: "b"}, {PID: 33, Command: "c"}, {PID: 44, Command: "d"}}
	m.filterProcesses()
	if y := screenRow(m, 2, 60, first("22")); y >= 0 {
		t.Fatalf("setup: the row of PID 22 is on screen (row %d); the window should cut it", y)
	}
	for y := m.height - 4; y < m.height; y++ {
		got, _ := step(t, m, click(10, y))
		got, cmd := step(t, got, click(10, y))
		if pid, _ := got.selectedPID(); pid != 11 || got.state != stateList || cmd != nil {
			t.Errorf("a double click on footer row %d selected PID %d (state %v)", y, pid, got.state)
		}
	}
}

// moveCursorTo leaves a table as the arrow keys would: the same row selected
// and the same rows in view, from any scroll position, in either direction.
func TestMoveCursorToMatchesTheArrowKeys(t *testing.T) {
	t.Parallel()
	cols := []table.Column{{Title: "N", Width: 6}, {Title: "Name", Width: 12}}
	rows := make([]table.Row, 300)
	for i := range rows {
		rows[i] = table.Row{strconv.Itoa(i), fmt.Sprintf("row %d", i)}
	}
	for _, h := range []int{5, 20} {
		at := table.New(table.WithColumns(cols), table.WithRows(rows), table.WithHeight(h), table.WithFocused(true))
		for _, start := range []int{0, 30, 150, 295} {
			for at.Cursor() < start {
				at.MoveDown(1)
			}
			for _, d := range []int{-25, -7, -1, 1, 7, 25} {
				target := start + d
				if target < 0 || target >= len(rows) {
					continue
				}
				keys, walked := at, at
				for keys.Cursor() < target {
					keys.MoveDown(1)
				}
				for keys.Cursor() > target {
					keys.MoveUp(1)
				}
				moveCursorTo(&walked, target)
				if walked.Cursor() != target || walked.View() != keys.View() {
					t.Errorf("height %d, from row %d to %d: moveCursorTo shows other rows than the arrow keys", h, start, target)
				}
				if len(walked.Rows()) != len(rows) || walked.Rows()[target][1] != rows[target][1] {
					t.Errorf("height %d, from row %d to %d: the table's rows changed", h, start, target)
				}
			}
		}
	}
}

// A double click on a port's hidden owner shows why nothing opened, as Enter
// does, even when the answer comes before the button is let go (as root, the
// container lookup answers at once): the release ends that click, it isn't a
// new one.
func TestOwnerDoubleClickErrorSurvivesTheRelease(t *testing.T) {
	orig, origHidden := resolvePublishingContainer, ownersHidden
	defer func() { resolvePublishingContainer, ownersHidden = orig, origHidden }()
	ownersHidden = func() bool { return false }
	resolvePublishingContainer = func(int, string) (*model.ContainerMatch, error) { return nil, nil }

	m, _ := step(t, InitialModel("test"), tea.WindowSizeMsg{Width: 160, Height: 40})
	m.activeTab = tabPorts
	m.ports = []model.OpenPort{{Port: 53, Protocol: "UDP", Address: "10.0.3.1", State: "OPEN", User: "root"}}
	m.updatePortTable()
	m.updatePortDetails()
	x, y := -1, -1
	for i, l := range strings.Split(ansi.Strip(m.render()), "\n") {
		if at := strings.Index(l, "owning process not visible"); at >= 0 {
			x, y = ansi.StringWidth(l[:at]), i
		}
	}
	if y < 0 {
		t.Fatal("the hidden owner's row isn't drawn")
	}

	m, _ = step(t, m, click(x, y))
	m, cmd := step(t, m, click(x, y))
	if m.state != stateDetail || cmd == nil {
		t.Fatalf("double click on the hidden owner: state %v, cmd %v; want the container lookup", m.state, cmd)
	}
	m, _ = step(t, m, cmd())
	m, _ = step(t, m, tea.MouseReleaseMsg{Button: tea.MouseLeft, X: x, Y: y})
	if !strings.Contains(m.statusMsg, "no process on this system holds it") {
		t.Errorf("after the button came up, status %q; want the lookup's error", m.statusMsg)
	}
	m, _ = step(t, m, click(x, y+3))
	if m.statusMsg != "" {
		t.Errorf("a new click left the error %q", m.statusMsg)
	}
}

// A wheel or touchpad can turn faster than the screen is drawn. The first turn
// scrolls at once; the turns inside its frame are only counted, leaving the
// screen as drawn, and the frame's end scrolls by all of them together.
func TestWheelTurnsInAFrameScrollTogether(t *testing.T) {
	var ps []model.Process
	for i := range 30 {
		ps = append(ps, model.Process{PID: 100 + i, Command: fmt.Sprintf("p%d", i)})
	}
	m := listWith(t, ps...)
	down := tea.MouseWheelMsg{Button: tea.MouseWheelDown, X: 5, Y: 10}
	up := tea.MouseWheelMsg{Button: tea.MouseWheelUp, X: 5, Y: 10}

	m, cmd := step(t, m, down)
	if m.table.Cursor() != 1 || cmd == nil {
		t.Fatalf("the first turn: cursor %d, cmd %v; want 1 and the frame's end", m.table.Cursor(), cmd != nil)
	}
	drawn := m.View().Content
	screen := m.screen
	for _, w := range []tea.MouseWheelMsg{down, down, down, up, down} {
		if m, cmd = step(t, m, w); cmd != nil {
			t.Errorf("a turn inside the frame started something")
		}
	}
	if m.table.Cursor() != 1 || m.screen != screen {
		t.Errorf("turns inside the frame: cursor %d, screen changed %v; want 1, unchanged", m.table.Cursor(), m.screen != screen)
	}
	if m.View().Content != drawn {
		t.Errorf("an unchanged screen was drawn differently")
	}

	m, cmd = step(t, m, wheelFlushMsg{})
	if m.table.Cursor() != 4 || cmd == nil {
		t.Errorf("the frame's end: cursor %d, cmd %v; want 4 and another frame", m.table.Cursor(), cmd != nil)
	}
	if got := m.View().Content; got == drawn || got != m.render() {
		t.Errorf("the screen after the frame isn't the model's")
	}

	// A frame without turns ends the scrolling and changes nothing; the next
	// turn scrolls at once.
	screen = m.screen
	if m, cmd = step(t, m, wheelFlushMsg{}); cmd != nil || m.screen != screen {
		t.Errorf("an empty frame: cmd %v, screen changed %v", cmd != nil, m.screen != screen)
	}
	if m, _ = step(t, m, up); m.table.Cursor() != 3 {
		t.Errorf("a turn after the frames: cursor %d, want 3", m.table.Cursor())
	}

	// A turn inside a frame still clears an error at once.
	m.statusMsg = "Error: x"
	screen = m.screen
	if m, _ = step(t, m, down); m.statusMsg != "" || m.screen == screen {
		t.Errorf("a turn inside a frame left the error %q, or the screen as it was", m.statusMsg)
	}
}

// Some terminals (MobaXterm) send the wheel as arrow keys, thousands a
// second. The first press moves at once; the presses inside its frame are
// only counted, leaving the screen as drawn, and the frame's end moves by all
// of them together, at most maxArrowRows.
func TestArrowPressesInAFrameMoveTogether(t *testing.T) {
	var ps []model.Process
	for i := range 30 {
		ps = append(ps, model.Process{PID: 100 + i, Command: fmt.Sprintf("p%d", i)})
	}
	m := listWith(t, ps...)
	down := tea.KeyPressMsg{Code: tea.KeyDown}
	up := tea.KeyPressMsg{Code: tea.KeyUp}

	m, cmd := step(t, m, down)
	if m.table.Cursor() != 1 || cmd == nil {
		t.Fatalf("the first press: cursor %d, cmd %v; want 1 and the frame's end", m.table.Cursor(), cmd != nil)
	}
	drawn := m.View().Content
	screen := m.screen
	for _, k := range []tea.KeyPressMsg{down, up, down} {
		if m, cmd = step(t, m, k); cmd != nil {
			t.Errorf("a press inside the frame started something")
		}
	}
	if m.table.Cursor() != 1 || m.screen != screen || m.View().Content != drawn {
		t.Errorf("presses inside the frame: cursor %d, screen changed %v; want 1, unchanged", m.table.Cursor(), m.screen != screen)
	}

	m, cmd = step(t, m, arrowFlushMsg{})
	if m.table.Cursor() != 2 || cmd == nil {
		t.Errorf("the frame's end: cursor %d, cmd %v; want 2, another frame and the tree's debounce", m.table.Cursor(), cmd != nil)
	}
	if got := m.View().Content; got == drawn || got != m.render() {
		t.Errorf("the screen after the frame isn't the model's")
	}

	screen = m.screen
	if m, cmd = step(t, m, arrowFlushMsg{}); cmd != nil || m.screen != screen {
		t.Errorf("an empty frame: cmd %v, screen changed %v", cmd != nil, m.screen != screen)
	}
	if m, _ = step(t, m, up); m.table.Cursor() != 1 {
		t.Errorf("a press after the frames: cursor %d, want 1", m.table.Cursor())
	}

	// A burst (a wheel turned in MobaXterm) moves no more than maxArrowRows
	// a frame.
	for range 40 {
		m, _ = step(t, m, down)
	}
	if m, _ = step(t, m, arrowFlushMsg{}); m.table.Cursor() != 1+maxArrowRows {
		t.Errorf("40 presses in one frame: cursor %d, want %d", m.table.Cursor(), 1+maxArrowRows)
	}

	// The detail view scrolls by the presses of a frame together too.
	m.state = stateDetail
	m.viewport.SetContent(strings.Repeat("line\n", 200))
	m = pressArrow(t, m, tea.KeyDown, 1)
	m, _ = step(t, m, down)
	m, _ = step(t, m, down)
	if m, _ = step(t, m, arrowFlushMsg{}); m.viewport.YOffset() != 3 {
		t.Errorf("the detail view scrolled to line %d, want 3", m.viewport.YOffset())
	}
}

// Moves still counted in their frame come before a key, which was pressed
// after them, but not before a click, which acts on the screen as drawn.
func TestCountedMovesKeepTheInputOrder(t *testing.T) {
	var ps []model.Process
	for i := range 100 {
		ps = append(ps, model.Process{PID: 100 + i, Command: fmt.Sprintf("p%d", i)})
	}
	down := tea.KeyPressMsg{Code: tea.KeyDown}
	wheel := tea.MouseWheelMsg{Button: tea.MouseWheelDown, X: 5, Y: 10}
	enter := tea.KeyPressMsg{Code: tea.KeyEnter}
	for name, burst := range map[string]tea.Msg{"arrows": down, "wheel": wheel} {
		m := listWith(t, ps...)
		for range 3 {
			m, _ = step(t, m, burst)
		}
		if m, _ = step(t, m, enter); m.state != stateDetail || m.table.Cursor() != 3 {
			t.Errorf("%s, then Enter: state %v, cursor %d; want the detail of row 3", name, m.state, m.table.Cursor())
		}
		m, _ = step(t, m, arrowFlushMsg{})
		m, _ = step(t, m, wheelFlushMsg{})
		if m.table.Cursor() != 3 || m.viewport.YOffset() != 0 {
			t.Errorf("%s, then Enter: the frame's end moved again (cursor %d, detail line %d)", name, m.table.Cursor(), m.viewport.YOffset())
		}

		// At the foot of the table, where every move scrolls it.
		m = pressArrow(t, listWith(t, ps...), tea.KeyDown, 50)
		for range 3 {
			m, _ = step(t, m, burst)
		}
		y := 12
		row := fieldAt(m, y, 2, 12)
		if row == "" {
			t.Fatalf("no row drawn at line %d", y)
		}
		m, _ = step(t, m, click(4, y))
		m, _ = step(t, m, arrowFlushMsg{})
		m, _ = step(t, m, wheelFlushMsg{})
		if got := strings.TrimSpace(m.table.SelectedRow()[0]); got != row {
			t.Errorf("%s, then a click on %s: %s is selected", name, row, got)
		}
	}
}

// A debounce the selection has moved past changes nothing on the screen, so
// it isn't drawn again; the latest one fetches the tree.
func TestStaleDebounceKeepsTheScreen(t *testing.T) {
	m := listWith(t, model.Process{PID: 1, Command: "a"}, model.Process{PID: 2, Command: "b"})
	m.selectionID = 2
	screen := m.screen
	m, cmd := step(t, m, debounceMsg{id: 1})
	if cmd != nil || m.screen != screen {
		t.Errorf("a stale debounce: cmd %v, screen changed %v", cmd != nil, m.screen != screen)
	}
	if _, cmd = step(t, m, debounceMsg{id: 2}); cmd == nil {
		t.Errorf("the latest debounce fetched nothing")
	}
}

// A move that an open frame had counted, and that the next input applies
// before counting its own, is drawn at once: bubbletea calls View after every
// Update, and a screen kept from before would show the old row.
func TestSettledMoveIsDrawn(t *testing.T) {
	var ps []model.Process
	for i := range 100 {
		ps = append(ps, model.Process{PID: 100 + i, Command: fmt.Sprintf("p%d", i)})
	}
	down := tea.KeyPressMsg{Code: tea.KeyDown}
	wheel := tea.MouseWheelMsg{Button: tea.MouseWheelDown, X: 5, Y: 10}
	run := func(m MainModel, msgs ...tea.Msg) MainModel {
		for _, msg := range msgs {
			m, _ = step(t, m, msg)
			_ = m.View()
		}
		return m
	}
	for name, msgs := range map[string][]tea.Msg{
		"an arrow settled by a wheel turn": {down, wheel, down, wheel},
		"wheel turns settled by an arrow":  {wheel, down, wheel, down},
	} {
		m := run(listWith(t, ps...), msgs...)
		if m.View().Content != m.render() {
			t.Errorf("%s: cursor %d, but the screen drawn is the one from before", name, m.table.Cursor())
		}
	}
}
