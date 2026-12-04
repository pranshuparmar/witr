package tui

import (
	"fmt"
	"strings"
	"testing"
	"time"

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
