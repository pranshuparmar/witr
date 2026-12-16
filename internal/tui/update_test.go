package tui

import (
	"errors"
	"fmt"
	"image/color"
	"maps"
	"os"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/pranshuparmar/witr/pkg/model"
)

// keyRunes builds a key press for one character (e.g. "p", "/", "a") the way
// bubbletea delivers ordinary character presses.
func keyRunes(s string) tea.KeyPressMsg {
	r, _ := utf8.DecodeRuneInString(s)
	return tea.KeyPressMsg{Code: r, Text: s}
}

// step runs one Update and returns the concrete model, failing if the model
// type ever changes out from under us.
// pressArrow presses the arrow key code n times, each far enough apart to
// move on its own: the frame each press opens ends before the next one.
func pressArrow(t *testing.T, m MainModel, code rune, n int) MainModel {
	t.Helper()
	for range n {
		m, _ = step(t, m, tea.KeyPressMsg{Code: code})
		m, _ = step(t, m, arrowFlushMsg{})
	}
	return m
}

func step(t *testing.T, m MainModel, msg tea.Msg) (MainModel, tea.Cmd) {
	t.Helper()
	nm, cmd := m.Update(msg)
	mm, ok := nm.(MainModel)
	if !ok {
		t.Fatalf("Update returned %T, want MainModel", nm)
	}
	return mm, cmd
}

// listWith returns a laid-out list view showing ps, with the cursor on the first.
func listWith(t *testing.T, ps ...model.Process) MainModel {
	t.Helper()
	m, _ := step(t, InitialModel("test"), tea.WindowSizeMsg{Width: 160, Height: 40})
	m.processes = ps
	m.filterProcesses()
	m.table.SetCursor(0)
	return m
}

func TestUpdateQuitKeys(t *testing.T) {
	for _, key := range []tea.KeyPressMsg{{Code: 'c', Mod: tea.ModCtrl}, keyRunes("q"), {Code: tea.KeyEscape}} {
		m, cmd := step(t, InitialModel("test"), key)
		if !m.quitting {
			t.Errorf("%s should set quitting", key)
		}
		if cmd == nil {
			t.Errorf("%s should return a quit command", key)
		}
	}
}

func TestUpdateTabSwitch(t *testing.T) {
	tests := []struct {
		key  string
		want tab
	}{
		{"2", tabPorts},
		{"3", tabContainers},
		{"1", tabProcesses},
	}
	for _, tt := range tests {
		// Start on a different tab so the switch is observable.
		m := InitialModel("test")
		m.activeTab = tabLocks
		m, _ = step(t, m, keyRunes(tt.key))
		if m.activeTab != tt.want {
			t.Errorf("key %q: activeTab = %v, want %v", tt.key, m.activeTab, tt.want)
		}
	}
}

func TestUpdateEnterOpensProcessDetail(t *testing.T) {
	m := InitialModel("test")
	m.processes = []model.Process{{PID: 4242, Command: "x"}}
	m.filterProcesses() // gives the table a selectable row at cursor 0

	m, cmd := step(t, m, tea.KeyPressMsg{Code: tea.KeyEnter})
	if m.state != stateDetail {
		t.Fatalf("enter on a process row should open detail; state = %v", m.state)
	}
	if cmd == nil {
		t.Error("enter should kick off the detail fetch command")
	}
}

func TestUpdateFocusSwitch(t *testing.T) {
	// Tab moves focus from the main list to the side (tree) pane on Processes.
	m, _ := step(t, InitialModel("test"), tea.KeyPressMsg{Code: tea.KeyTab})
	if m.listFocus != focusSide {
		t.Errorf("tab should move focus to the side pane, got %v", m.listFocus)
	}
}

func TestUpdateShiftTabReturnsFocus(t *testing.T) {
	shiftTab := tea.KeyPressMsg{Code: tea.KeyTab, Mod: tea.ModShift}
	if shiftTab.String() != "shift+tab" {
		t.Fatalf("precondition: the key reads %q, want shift+tab", shiftTab.String())
	}
	for _, tb := range []tab{tabProcesses, tabPorts} {
		m := InitialModel("test")
		m.activeTab = tb
		m, _ = step(t, m, tea.KeyPressMsg{Code: tea.KeyTab})
		if m.listFocus != focusSide {
			t.Fatalf("tab %d: precondition: tab should focus the side pane, got %v", tb, m.listFocus)
		}
		m, _ = step(t, m, shiftTab)
		if m.listFocus != focusMain {
			t.Errorf("tab %d: shift+tab should return focus to the list, got %v", tb, m.listFocus)
		}
		if tb == tabPorts && (!m.portTable.Focused() || m.portDetailTable.Focused()) {
			t.Errorf("shift+tab on Ports should focus the port table again: portTable %v, portDetailTable %v", m.portTable.Focused(), m.portDetailTable.Focused())
		}
	}
}

func TestBackToPortsFocusesThePortTable(t *testing.T) {
	ways := map[string]tea.Msg{
		"key 2":     keyRunes("2"),
		"tab click": tea.MouseClickMsg{X: 25, Y: 1, Button: tea.MouseLeft},
	}
	for name, back := range ways {
		m := listWith(t, model.Process{PID: 1, Command: "init"})
		m, _ = step(t, m, keyRunes("2"))
		m, _ = step(t, m, tea.KeyPressMsg{Code: tea.KeyTab}) // the side table
		if m.listFocus != focusSide || m.portTable.Focused() {
			t.Fatalf("%s: precondition: tab should focus the side table", name)
		}
		m, _ = step(t, m, keyRunes("1"))
		m, _ = step(t, m, back)
		if m.activeTab != tabPorts || m.listFocus != focusMain {
			t.Fatalf("%s: tab %v, focus %v; want Ports with the main list focused", name, m.activeTab, m.listFocus)
		}
		if !m.portTable.Focused() || m.portDetailTable.Focused() {
			t.Errorf("%s: portTable focused %v, portDetailTable focused %v; want the port table", name, m.portTable.Focused(), m.portDetailTable.Focused())
		}
	}
}

func TestUpdateListNavMovesCursor(t *testing.T) {
	m := InitialModel("test")
	m.processes = []model.Process{{PID: 1}, {PID: 2}, {PID: 3}}
	m.filterProcesses()

	m, _ = step(t, m, tea.KeyPressMsg{Code: tea.KeyDown})
	if got := m.table.Cursor(); got != 1 {
		t.Errorf("down should move the cursor to 1, got %d", got)
	}
}

func TestUpdateTogglesShowAllPorts(t *testing.T) {
	m := InitialModel("test")
	m.activeTab = tabPorts
	if m.showAllPorts {
		t.Fatal("precondition: showAllPorts should start false")
	}
	m, _ = step(t, m, keyRunes("a"))
	if !m.showAllPorts {
		t.Error("'a' on the Ports tab should toggle showAllPorts on")
	}
}

func TestUpdateSlashFocusesFilter(t *testing.T) {
	m, _ := step(t, InitialModel("test"), keyRunes("/"))
	if !m.input.Focused() {
		t.Error("'/' should focus the process filter input")
	}

	// Typing into the focused filter narrows the list.
	m.processes = []model.Process{{PID: 1, Command: "nginx"}, {PID: 2, Command: "redis"}}
	m, _ = step(t, m, keyRunes("n"))
	if m.input.Value() != "n" {
		t.Fatalf("filter value = %q, want \"n\"", m.input.Value())
	}
	if len(m.filtered) != 1 || m.filtered[0].Command != "nginx" {
		t.Errorf("typing 'n' should narrow to [nginx], got %v", m.filtered)
	}
}

func TestLocksSearchAcceptsNumericText(t *testing.T) {
	m := InitialModel("test")
	m.activeTab = tabLocks
	m, _ = step(t, m, keyRunes("/"))
	for _, digit := range "1234" {
		m, _ = step(t, m, keyRunes(string(digit)))
	}
	if m.activeTab != tabLocks || m.lockInput.Value() != "1234" {
		t.Errorf("typing in Locks search: tab=%v, filter=%q, want Locks and 1234", m.activeTab, m.lockInput.Value())
	}
}

func TestHandleSortKey(t *testing.T) {
	t.Run("processes new column defaults to desc, re-press toggles", func(t *testing.T) {
		m := InitialModel("test") // starts sorted by mem
		m2, _, handled := m.handleSortKey(keyRunes("p"))
		if !handled || m2.sortCol != "pid" || !m2.sortDesc {
			t.Fatalf("'p' => handled=%v col=%q desc=%v, want true/pid/true", handled, m2.sortCol, m2.sortDesc)
		}
		m3, _, _ := m2.handleSortKey(keyRunes("p"))
		if m3.sortDesc {
			t.Errorf("re-pressing 'p' should flip to ascending")
		}
	})

	t.Run("ports column defaults to asc", func(t *testing.T) {
		m := InitialModel("test")
		m.activeTab = tabPorts
		m2, _, handled := m.handleSortKey(keyRunes("s"))
		if !handled || m2.sortPortCol != "state" || m2.sortPortDesc {
			t.Errorf("'s' on Ports => handled=%v col=%q desc=%v, want true/state/false", handled, m2.sortPortCol, m2.sortPortDesc)
		}
	})

	t.Run("containers and locks map keys to columns", func(t *testing.T) {
		mc := InitialModel("test")
		mc.activeTab = tabContainers
		if m2, _, h := mc.handleSortKey(keyRunes("r")); !h || m2.sortContainerCol != "runtime" {
			t.Errorf("'r' on Containers => handled=%v col=%q, want true/runtime", h, m2.sortContainerCol)
		}

		ml := InitialModel("test")
		ml.activeTab = tabLocks
		if m2, _, h := ml.handleSortKey(keyRunes("f")); !h || m2.sortLockCol != "path" {
			t.Errorf("'f' on Locks => handled=%v col=%q, want true/path", h, m2.sortLockCol)
		}
	})

	t.Run("irrelevant key is not handled", func(t *testing.T) {
		m := InitialModel("test")
		if _, _, handled := m.handleSortKey(keyRunes("z")); handled {
			t.Error("'z' is not a sort key and must report not-handled")
		}
	})
}

func TestUpdateResizeSetsDimsAndCmdColumn(t *testing.T) {
	// A wide window leaves room for the Command column.
	m, _ := step(t, InitialModel("test"), tea.WindowSizeMsg{Width: 200, Height: 50})
	if m.width != 200 || m.height != 50 {
		t.Errorf("dims = %dx%d, want 200x50", m.width, m.height)
	}
	if !m.showCmdCol {
		t.Error("a 200-wide window should show the Command column")
	}

	// A narrow window hides it.
	m, _ = step(t, InitialModel("test"), tea.WindowSizeMsg{Width: 40, Height: 20})
	if m.showCmdCol {
		t.Error("a 40-wide window should hide the Command column")
	}
}

func TestUpdateProcessListMessage(t *testing.T) {
	m := InitialModel("test")
	m, cmd := step(t, m, []model.Process{{PID: 10, Command: "a"}, {PID: 20, Command: "b"}})
	if len(m.processes) != 2 || len(m.filtered) != 2 {
		t.Fatalf("process list message should populate processes/filtered, got %d/%d", len(m.processes), len(m.filtered))
	}
	if cmd == nil {
		t.Error("a non-empty process list should schedule a tree fetch for the selection")
	}
}

func TestUpdateDataListMessages(t *testing.T) {
	m := InitialModel("test")

	m, _ = step(t, m, portListMsg{ports: []model.OpenPort{{Port: 80, Protocol: "tcp", State: "LISTEN"}}})
	if len(m.ports) != 1 {
		t.Errorf("port list message: ports = %d, want 1", len(m.ports))
	}

	m, _ = step(t, m, containerListMsg{containers: []*model.ContainerMatch{{Name: "web"}}})
	if len(m.containers) != 1 {
		t.Errorf("container list message: containers = %d, want 1", len(m.containers))
	}

	m.activeTab = tabLocks
	m, _ = step(t, m, lockListMsg{locks: []*model.LockedFile{{PID: 1, Path: "/a"}}, note: "Your processes only."})
	if len(m.locks) != 1 || m.lockNote != "Your processes only." {
		t.Errorf("lock list message: locks = %d, note %q; want 1 and the note", len(m.locks), m.lockNote)
	}
}

// A lock scan that finishes after the user left the Locks tab, or switched
// between locks and open files, is dropped rather than shown.
func TestUpdateIgnoresStaleLockScan(t *testing.T) {
	m := InitialModel("test")
	m, _ = step(t, m, lockListMsg{locks: []*model.LockedFile{{PID: 1, Path: "/a"}}})
	if m.locks != nil {
		t.Errorf("scan kept on the Processes tab: %d locks", len(m.locks))
	}
	m.activeTab = tabLocks
	m.showAllFiles = true
	m, _ = step(t, m, lockListMsg{all: false, locks: []*model.LockedFile{{PID: 1, Path: "/a"}}})
	if m.locks != nil {
		t.Errorf("locks-only scan kept in open-files mode: %d locks", len(m.locks))
	}
}

// Leaving the Locks tab frees its list (F18: thousands of open files stayed
// in memory for the rest of the session).
func TestLeavingLocksTabDropsList(t *testing.T) {
	m := InitialModel("test")
	m, _ = step(t, m, tea.WindowSizeMsg{Width: 120, Height: 40})
	m.activeTab = tabLocks
	m, _ = step(t, m, lockListMsg{locks: []*model.LockedFile{{PID: 1, Path: "/a"}}, note: "n"})
	if len(m.locks) != 1 {
		t.Fatalf("locks = %d, want 1", len(m.locks))
	}
	m, _ = step(t, m, keyRunes("1"))
	if m.locks != nil || m.filteredLocks != nil || m.lockNote != "" || len(m.lockTable.Rows()) != 0 {
		t.Errorf("after leaving the tab: locks %v, filtered %v, note %q, rows %d", m.locks, m.filteredLocks, m.lockNote, len(m.lockTable.Rows()))
	}
}

// Switching between locks and open files with `a` selects the first row of
// the new list, so Enter opens it. The cursor was set while the table was
// still empty, which left it at -1: no row selected, and Enter did nothing.
// Moving on the empty table before the list arrives did the same.
func TestLocksToggleSelectsFirstRow(t *testing.T) {
	for _, tc := range []struct {
		name  string
		moves []tea.Msg
	}{
		{"no move", nil},
		{"down before the list", []tea.Msg{tea.KeyPressMsg{Code: tea.KeyDown}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m, _ := step(t, InitialModel("test"), tea.WindowSizeMsg{Width: 120, Height: 40})
			m.activeTab = tabLocks
			m, _ = step(t, m, lockListMsg{locks: []*model.LockedFile{{PID: 1, Path: "/a"}}})
			m, _ = step(t, m, keyRunes("a"))
			for _, msg := range tc.moves {
				m, _ = step(t, m, msg)
			}
			m, _ = step(t, m, lockListMsg{scan: m.scans[tabLocks].started, all: true, locks: []*model.LockedFile{{PID: 2, Path: "/b"}, {PID: 3, Path: "/c"}}})
			if got := m.lockTable.Cursor(); got != 0 {
				t.Fatalf("cursor after the toggle = %d, want 0", got)
			}
			if m, _ = step(t, m, tea.KeyPressMsg{Code: tea.KeyEnter}); m.state != stateDetail {
				t.Errorf("Enter on the first open file: state = %v, want detail", m.state)
			}
		})
	}
}

// openedWith opens the detail view on a read that returns msg, and delivers
// its reply.
func openedWith(t *testing.T, m MainModel, msg tea.Msg) MainModel {
	t.Helper()
	cmd := m.openDetail(func() tea.Msg { return msg })
	m, _ = step(t, m, cmd())
	return m
}

func TestUpdateResultMessageSetsDetail(t *testing.T) {
	m := InitialModel("test")
	res := model.Result{Process: model.Process{PID: 1, Command: "x"}, Ancestry: []model.Process{{PID: 1, Command: "x"}}}
	m = openedWith(t, m, res)
	if m.selectedDetail == nil {
		t.Error("a Result message should populate selectedDetail")
	}
}

// A failed read for the detail view goes back to the list, saying why.
func TestUpdateErrorMessageRevertsToList(t *testing.T) {
	m := InitialModel("test")
	m = openedWith(t, m, error(fmt.Errorf("boom")))
	if m.state != stateList {
		t.Errorf("a failed detail read should revert to the list view, state = %v", m.state)
	}
	if m.statusMsg == "" {
		t.Error("an error should surface a status message")
	}
}

// A failed scan of a tab's list (the processes, the ports) leaves the detail
// view the user opened, and the next tick scans again rather than at once.
func TestListScanErrorKeepsDetail(t *testing.T) {
	m := InitialModel("test")
	res := model.Result{Process: model.Process{PID: 1, Command: "x"}, Ancestry: []model.Process{{PID: 1, Command: "x"}}}
	m = openedWith(t, m, res)
	for _, msg := range []tea.Msg{error(fmt.Errorf("ps failed")), portListMsg{scan: m.scans[tabPorts].started, err: fmt.Errorf("lsof failed")}} {
		next, cmd := step(t, m, msg)
		if next.state != stateDetail || next.selectedDetail == nil {
			t.Errorf("%T: a failed list scan left the detail view (state %v)", msg, next.state)
		}
		if next.statusMsg == "" {
			t.Errorf("%T: no status message", msg)
		}
		if cmd != nil {
			t.Errorf("%T: a failed scan is asked again at once", msg)
		}
	}
}

func TestHandleTickRefreshesWhenDue(t *testing.T) {
	m := InitialModel("test")
	old := time.Now().Add(-time.Hour) // long past the cadence -> a tick is due
	m.lastRefresh = old

	nm, cmd := m.handleTick(tickMsg(time.Now()))
	m = nm.(MainModel)
	if !m.lastRefresh.After(old) {
		t.Error("a due tick should advance lastRefresh")
	}
	if cmd == nil {
		t.Error("handleTick must always reschedule the next tick")
	}
}

func TestFailedRefreshDoesNotHoldOffTheNext(t *testing.T) {
	m := InitialModel("test")
	m.lastRefresh = time.Now().Add(-time.Hour)
	nm, _ := m.handleTick(tickMsg(time.Now()))
	m = nm.(MainModel)
	if m.refreshStartedAt.IsZero() {
		t.Fatal("a due tick should start a refresh")
	}

	m, _ = step(t, m, error(fmt.Errorf("ps failed")))
	if m.statusMsg == "" {
		t.Error("no status message for the failed refresh")
	}
	// The cadence has passed. Windows' clock can read the same twice in a
	// row, so the refresh is told by lastRefresh leaving this time.
	stale := time.Now().Add(-time.Hour)
	m.lastRefresh = stale
	if !m.refreshDue() {
		t.Fatal("after a failed refresh, the next due tick must refresh again")
	}
	nm, _ = m.handleTick(tickMsg(time.Now()))
	if !nm.(MainModel).lastRefresh.After(stale) {
		t.Error("the tick after a failed refresh didn't start one")
	}
}

func TestDetailKeyNavigation(t *testing.T) {
	base := func() MainModel {
		m := InitialModel("test")
		m.state = stateDetail
		m.selectedDetail = &model.Result{Process: model.Process{PID: 1}}
		return m
	}

	t.Run("esc returns to list", func(t *testing.T) {
		m, cmd := step(t, base(), tea.KeyPressMsg{Code: tea.KeyEscape})
		if m.state != stateList || m.selectedDetail != nil {
			t.Errorf("esc should return to list and clear detail; state=%v detail=%v", m.state, m.selectedDetail)
		}
		if cmd == nil {
			t.Error("leaving detail should refresh the list")
		}
	})

	t.Run("tab toggles detail/env focus", func(t *testing.T) {
		m := base()
		if m.detailFocus != focusDetail {
			t.Fatalf("precondition: detailFocus = %v, want focusDetail", m.detailFocus)
		}
		m, _ = step(t, m, tea.KeyPressMsg{Code: tea.KeyTab})
		if m.detailFocus != focusEnv {
			t.Errorf("tab should move focus to the env pane, got %v", m.detailFocus)
		}
	})

	t.Run("shift+tab toggles detail/env focus too", func(t *testing.T) {
		m, _ := step(t, base(), tea.KeyPressMsg{Code: tea.KeyTab, Mod: tea.ModShift})
		if m.detailFocus != focusEnv {
			t.Fatalf("shift+tab should move focus to the env pane, got %v", m.detailFocus)
		}
		m, _ = step(t, m, tea.KeyPressMsg{Code: tea.KeyTab, Mod: tea.ModShift})
		if m.detailFocus != focusDetail {
			t.Errorf("shift+tab should move focus back to the detail pane, got %v", m.detailFocus)
		}
	})
}

// actionModel returns a laid-out list view holding two processes.
func actionModel(t *testing.T) MainModel {
	t.Helper()
	m, _ := step(t, InitialModel("test"), tea.WindowSizeMsg{Width: 160, Height: 40})
	m.processes = []model.Process{{PID: 101, Command: "alpha"}, {PID: 202, Command: "bravo"}}
	m.filterProcesses()
	m.table.SetCursor(0)
	return m
}

func TestListActionKeyOpensMenuForHighlightedProcess(t *testing.T) {
	if !actionsSupported {
		t.Skip("process actions are not supported on this platform")
	}
	m := actionModel(t)
	m.table.SetCursor(1)
	m, _ = step(t, m, keyRunes("a"))
	if !m.actionMenuOpen || m.actionTarget == nil || m.actionTarget.PID != 202 {
		t.Fatalf("a should open the menu for PID 202; open=%v target=%+v", m.actionMenuOpen, m.actionTarget)
	}
}

func TestActionKeysTakePrecedence(t *testing.T) {
	open := func() MainModel {
		m := actionModel(t)
		m.openActionMenu(m.filtered[0])
		return m
	}

	t.Run("menu key picks the action, not a sort", func(t *testing.T) {
		m, _ := step(t, open(), keyRunes("t"))
		if m.pendingAction != actionTerm || m.sortCol != "mem" {
			t.Errorf("pendingAction=%v sortCol=%q, want actionTerm and unchanged sort", m.pendingAction, m.sortCol)
		}
	})

	t.Run("tab-switch digits are ignored", func(t *testing.T) {
		m, _ := step(t, open(), keyRunes("2"))
		if m.activeTab != tabProcesses || !m.actionMenuOpen {
			t.Errorf("activeTab=%v menuOpen=%v, want the menu to stay open on the Processes tab", m.activeTab, m.actionMenuOpen)
		}
	})

	t.Run("esc cancels instead of quitting", func(t *testing.T) {
		m, _ := step(t, open(), tea.KeyPressMsg{Code: tea.KeyEscape})
		if m.quitting || m.actionActive() || m.actionTarget != nil {
			t.Errorf("quitting=%v active=%v target=%v, want the menu closed and the app running", m.quitting, m.actionActive(), m.actionTarget)
		}
	})

	t.Run("n at the prompt declines instead of sorting", func(t *testing.T) {
		m, _ := step(t, open(), keyRunes("k"))
		m, _ = step(t, m, keyRunes("n"))
		if m.actionActive() || m.sortCol != "mem" {
			t.Errorf("active=%v sortCol=%q, want the prompt declined and the sort unchanged", m.actionActive(), m.sortCol)
		}
	})

	t.Run("renice input accepts tab-switch digits", func(t *testing.T) {
		m, _ := step(t, open(), keyRunes("n"))
		m, _ = step(t, m, keyRunes("1"))
		m, _ = step(t, m, keyRunes("2"))
		if got := m.reniceInput.Value(); got != "12" || m.activeTab != tabProcesses {
			t.Errorf("renice input = %q on tab %v, want \"12\" on the Processes tab", got, m.activeTab)
		}
	})

	// TUI-M12: a word and a number out of range get their own reasons.
	for in, want := range map[string]string{"abc": "not a number", "25": "out of range (−20…19)"} {
		t.Run("renice "+in, func(t *testing.T) {
			m, _ := step(t, open(), keyRunes("n"))
			m, _ = step(t, m, keyRunes(in))
			m, _ = step(t, m, tea.KeyPressMsg{Code: tea.KeyEnter})
			if !strings.Contains(m.statusMsg, want) {
				t.Errorf("renice %q: status %q, want it to say %q", in, m.statusMsg, want)
			}
		})
	}
}

func TestActionOpenPausesRefreshAndMouse(t *testing.T) {
	m := actionModel(t)
	m.openActionMenu(m.filtered[0])

	old := time.Now().Add(-time.Hour)
	m.lastRefresh = old
	nm, _ := m.handleTick(tickMsg(time.Now()))
	if !nm.(MainModel).lastRefresh.Equal(old) {
		t.Error("the list must not refresh while an action menu is open")
	}

	// A click on the "2. Ports" tab would normally switch tabs.
	m, _ = step(t, m, tea.MouseClickMsg{X: 25, Y: 1, Button: tea.MouseLeft})
	if m.activeTab != tabProcesses || !m.actionMenuOpen {
		t.Errorf("activeTab=%v menuOpen=%v, want mouse input ignored while the menu is open", m.activeTab, m.actionMenuOpen)
	}
}

// With -x, the name filter matches names as `witr -x <name>` does: on
// Windows, "notepad" names notepad.exe, as typing it at a prompt runs it.
// The filter compared the whole name, so it showed no notepad.exe.
func TestExactNameFilterMatchesAsTargetsDo(t *testing.T) {
	m := listWith(t,
		model.Process{PID: 1, Command: "notepad.exe"},
		model.Process{PID: 2, Command: "Notepad"},
		model.Process{PID: 3, Command: "notepad++.exe"},
		model.Process{PID: 4, Command: "notepad.exe.bak"},
	)
	m = m.withTargets([]model.Target{{Type: model.TargetName, Value: "notepad"}}, true)
	m.filterProcesses()
	want := []int{2}
	if runtime.GOOS == "windows" {
		want = []int{1, 2}
	}
	if got := pids(m.filtered); !slices.Equal(got, want) {
		t.Errorf("-x notepad lists %v, want %v", got, want)
	}
}

func TestWithTargetsMatchExactlyAndListSkipped(t *testing.T) {
	m, _ := step(t, InitialModel("test"), tea.WindowSizeMsg{Width: 160, Height: 40})
	m = m.withTargets([]model.Target{
		{Type: model.TargetPort, Value: "80"},
		{Type: model.TargetPort, Value: "443"},
		{Type: model.TargetName, Value: "nginx"},
	}, true)

	// A seeded port matches exactly: not 8080, nor an fe80:: address.
	m.ports = []model.OpenPort{
		{Port: 80, Protocol: "tcp", Address: "0.0.0.0", State: "LISTEN"},
		{Port: 8080, Protocol: "tcp", Address: "0.0.0.0", State: "LISTEN"},
		{Port: 22, Protocol: "tcp", Address: "fe80::1", State: "LISTEN"},
	}
	m.updatePortTable()
	if got := len(m.portTable.Rows()); got != 1 {
		t.Errorf("port rows = %d, want only port 80", got)
	}

	// With -x, a seeded name matches the process name exactly.
	m.processes = []model.Process{{PID: 1, Command: "nginx"}, {PID: 2, Command: "nginx-helper"}}
	m.filterProcesses()
	if len(m.filtered) != 1 || m.filtered[0].PID != 1 {
		t.Errorf("filtered = %+v, want only the exact name match", m.filtered)
	}

	if !strings.Contains(m.statusMsg, "port 443") {
		t.Errorf("status = %q, want the second port listed as not shown", m.statusMsg)
	}
}

func manyProcesses(n int) []model.Process {
	procs := make([]model.Process, n)
	for i := range procs {
		// Distinct memory keeps the default sort (memory, descending) in
		// PID order.
		procs[i] = model.Process{PID: i, Command: fmt.Sprintf("p%d", i), MemoryRSS: uint64(n-i) * 1024}
	}
	return procs
}

// `witr -i --pid N` shows N's row near the middle of the table, even when it
// is far down the list.
func TestInitialPIDIsScrolledIntoView(t *testing.T) {
	m, _ := step(t, InitialModel("test"), tea.WindowSizeMsg{Width: 160, Height: 40})
	m = m.withTargets([]model.Target{{Type: model.TargetPID, Value: "250"}}, false)
	nm, _ := m.handleProcessList(manyProcesses(400))
	m = nm.(MainModel)

	if row := m.table.SelectedRow(); len(row) == 0 || strings.TrimSpace(row[0]) != "250" {
		t.Fatalf("selected row = %v, want PID 250", row)
	}
	var lines []string
	for _, l := range strings.Split(ansi.Strip(m.table.View()), "\n")[1:] {
		if strings.TrimSpace(l) != "" {
			lines = append(lines, l)
		}
	}
	at := -1
	for i, l := range lines {
		if f := strings.Fields(l); len(f) > 0 && f[0] == "250" {
			at = i
		}
	}
	if at < len(lines)/4 || at > len(lines)*3/4 {
		t.Errorf("PID 250 shows at line %d of %d, want it near the middle", at, len(lines))
	}
}

// A refresh keeps PID 0 selected rather than jumping back to the top.
func TestRefreshKeepsPIDZeroSelected(t *testing.T) {
	m, _ := step(t, InitialModel("test"), tea.WindowSizeMsg{Width: 160, Height: 40})
	procs := manyProcesses(50)
	nm, _ := m.handleProcessList(procs)
	m = nm.(MainModel)
	for i, p := range m.filtered {
		if p.PID == 0 {
			m.table.SetCursor(i)
		}
	}
	nm, _ = m.handleProcessList(procs)
	m = nm.(MainModel)
	if row := m.table.SelectedRow(); len(row) == 0 || strings.TrimSpace(row[0]) != "0" {
		t.Errorf("after a refresh the selection is %v, want PID 0", row)
	}
}

func TestWithTargetsSeedsInitialState(t *testing.T) {
	t.Run("pid target selects that process on first list", func(t *testing.T) {
		m := InitialModel("test").withTargets([]model.Target{{Type: model.TargetPID, Value: "2"}}, false)
		if m.initialPID != 2 {
			t.Fatalf("initialPID = %d, want 2", m.initialPID)
		}
		m, cmd := step(t, m, []model.Process{{PID: 1, Command: "a"}, {PID: 2, Command: "b"}, {PID: 3, Command: "c"}})
		if got := m.table.Cursor(); got != 1 {
			t.Errorf("cursor = %d, want 1 (row of pid 2)", got)
		}
		if cmd == nil {
			t.Error("selecting the pid should fetch its tree")
		}
		if m.initialPID != 0 {
			t.Errorf("initialPID should be cleared after first list, got %d", m.initialPID)
		}
	})

	t.Run("name target pre-fills the process filter", func(t *testing.T) {
		m := InitialModel("test").withTargets([]model.Target{{Type: model.TargetName, Value: "nginx"}}, false)
		m, _ = step(t, m, []model.Process{{PID: 1, Command: "nginx"}, {PID: 2, Command: "redis"}})
		if len(m.filtered) != 1 || m.filtered[0].Command != "nginx" {
			t.Errorf("name target should narrow to [nginx], got %v", m.filtered)
		}
	})

	t.Run("port target opens the ports tab with the filter set", func(t *testing.T) {
		m := InitialModel("test").withTargets([]model.Target{{Type: model.TargetPort, Value: "5432"}}, false)
		if m.activeTab != tabPorts {
			t.Errorf("activeTab = %v, want tabPorts", m.activeTab)
		}
		if m.portInput.Value() != "5432" {
			t.Errorf("port filter = %q, want \"5432\"", m.portInput.Value())
		}
		m, _ = step(t, m, portListMsg{ports: []model.OpenPort{{Port: 5432, Protocol: "tcp", State: "LISTEN"}, {Port: 80, Protocol: "tcp", State: "LISTEN"}}})
		if rows := m.portTable.Rows(); len(rows) != 1 {
			t.Errorf("port list should be narrowed to 1 row, got %d", len(rows))
		}
	})

	t.Run("port target is read as a number, as the CLI reads it", func(t *testing.T) {
		for _, v := range []string{"080", "+80", " 80"} {
			m := InitialModel("test").withTargets([]model.Target{{Type: model.TargetPort, Value: v}}, false)
			if m.portInput.Value() != "80" {
				t.Errorf("%q: port filter = %q, want \"80\"", v, m.portInput.Value())
			}
			m, _ = step(t, m, portListMsg{ports: []model.OpenPort{{Port: 80, Protocol: "tcp", State: "LISTEN"}, {Port: 8080, Protocol: "tcp", State: "LISTEN"}}})
			if rows := m.portTable.Rows(); len(rows) != 1 {
				t.Errorf("%q: port list should show port 80 alone, got %d rows", v, len(rows))
			}
		}
	})

	t.Run("container target opens the containers tab with the filter set", func(t *testing.T) {
		m := InitialModel("test").withTargets([]model.Target{{Type: model.TargetContainer, Value: "web"}}, false)
		if m.activeTab != tabContainers || m.containerInput.Value() != "web" {
			t.Errorf("activeTab = %v, filter = %q", m.activeTab, m.containerInput.Value())
		}
	})

	t.Run("name target is trimmed, and a blank one sets no filter", func(t *testing.T) {
		m := InitialModel("test").withTargets([]model.Target{{Type: model.TargetName, Value: " nginx "}}, false)
		if m.input.Value() != "nginx" {
			t.Errorf("filter = %q, want \"nginx\"", m.input.Value())
		}
		m = InitialModel("test").withTargets([]model.Target{{Type: model.TargetName, Value: "  "}}, false)
		if m.input.Value() != "" || m.statusMsg != "" {
			t.Errorf("blank name: filter = %q, status = %q; want both empty", m.input.Value(), m.statusMsg)
		}
	})

	t.Run("no targets leaves defaults", func(t *testing.T) {
		m := InitialModel("test").withTargets(nil, false)
		if m.activeTab != tabProcesses || m.initialPID != 0 || m.input.Value() != "" {
			t.Errorf("unexpected seeded state: tab=%v pid=%d filter=%q", m.activeTab, m.initialPID, m.input.Value())
		}
	})
}

// Enter on a port's owner row opens it: a visible process by its PID (read
// from the right-justified cell), and an owner that isn't visible ("-") through
// the container publishing the port, as --port does.
func TestPortsTabOpensOwner(t *testing.T) {
	orig, origHidden := resolvePublishingContainer, ownersHidden
	defer func() { resolvePublishingContainer, ownersHidden = orig, origHidden }()
	ownersHidden = func() bool { return true }
	var asked []any
	resolvePublishingContainer = func(port int, proto string) (*model.ContainerMatch, error) {
		asked = append(asked, port, proto)
		return nil, nil
	}

	setup := func(owner int) MainModel {
		m, _ := step(t, InitialModel("test"), tea.WindowSizeMsg{Width: 160, Height: 40})
		m.activeTab = tabPorts
		m.processes = []model.Process{{PID: 4321, Command: "nginx", User: "root"}}
		m.ports = []model.OpenPort{{Port: 18090, Protocol: "TCP6", Address: "::", State: "LISTEN", PID: owner}}
		m.updatePortTable()
		m.updatePortDetails()
		m.listFocus = focusSide
		return m
	}

	m := setup(4321)
	if row := m.portDetailTable.SelectedRow(); len(row) == 0 || row[0] != "    4321" {
		t.Fatalf("owner row = %q, want the right-justified PID", row)
	}
	m, cmd := step(t, m, tea.KeyPressMsg{Code: tea.KeyEnter})
	if m.state != stateDetail || cmd == nil {
		t.Errorf("Enter on a visible owner: state %v, cmd %v; want the detail view loading", m.state, cmd)
	}

	m = setup(0)
	if row := m.portDetailTable.SelectedRow(); len(row) == 0 || strings.TrimSpace(row[0]) != "-" {
		t.Fatalf("owner row = %q, want the not-visible row", row)
	}
	m, cmd = step(t, m, tea.KeyPressMsg{Code: tea.KeyEnter})
	if m.state != stateDetail || cmd == nil {
		t.Fatalf("Enter on a hidden owner: state %v, cmd %v; want the container lookup", m.state, cmd)
	}
	reply, _ := cmd().(detailReply)
	if len(asked) != 2 || asked[0] != 18090 || asked[1] != "tcp" {
		t.Errorf("container lookup asked %v, want port 18090 over tcp", asked)
	}
	if err, ok := reply.msg.(error); !ok || !strings.Contains(err.Error(), "port 18090") {
		t.Errorf("no publishing container: msg %v, want an error naming the port", reply.msg)
	}
	m, _ = step(t, m, reply)
	if m.state != stateList || !strings.Contains(m.statusMsg, "isn't visible") {
		t.Errorf("after the lookup: state %v, status %q", m.state, m.statusMsg)
	}
}

// A command with non-English text fills the Command column before it's cut,
// and the cut never splits a character.
func TestPortsTabTruncatesCommandByWidth(t *testing.T) {
	m, _ := step(t, InitialModel("test"), tea.WindowSizeMsg{Width: 160, Height: 40})
	m.activeTab = tabPorts
	m.processes = []model.Process{{PID: 4321, Command: "server", User: "root", Cmdline: strings.Repeat("Ωμέγα-δοκιμή ", 20)}}
	m.ports = []model.OpenPort{{Port: 8080, Protocol: "TCP", Address: "0.0.0.0", State: "LISTEN", PID: 4321}}
	m.updatePortTable()
	m.updatePortDetails()

	row := m.portDetailTable.SelectedRow()
	if len(row) != 4 {
		t.Fatalf("owner row = %q, want 4 cells", row)
	}
	width := m.portDetailTable.Columns()[3].Width
	if cell := row[3]; !utf8.ValidString(cell) || !strings.HasSuffix(cell, "...") || ansi.StringWidth(cell) != width {
		t.Errorf("command cell %q is %d cells; want valid text ending in ... that fills the %d-cell column", cell, ansi.StringWidth(cell), width)
	}
}

// The row of a hidden owner names the user its socket belongs to, and says how
// to see the process when witr isn't running as root.
func TestPortsTabHiddenOwnerRow(t *testing.T) {
	orig, origPtrace := ownersHidden, rootLacksPtrace
	defer func() { ownersHidden, rootLacksPtrace = orig, origPtrace }()
	rootLacksPtrace = func() bool { return false }
	for _, hidden := range []bool{true, false} {
		ownersHidden = func() bool { return hidden }
		m, _ := step(t, InitialModel("test"), tea.WindowSizeMsg{Width: 160, Height: 40})
		m.activeTab = tabPorts
		m.ports = []model.OpenPort{{Port: 5432, Protocol: "TCP", Address: "127.0.0.1", State: "LISTEN", User: "postgres"}}
		m.updatePortTable()
		m.updatePortDetails()
		row := m.portDetailTable.SelectedRow()
		want := "owning process not visible"
		if hidden {
			want = "run witr with sudo to see it"
		}
		if len(row) != 4 || strings.TrimSpace(row[0]) != "-" || row[1] != "postgres" || row[3] != want {
			t.Errorf("hidden=%v: row %q, want user postgres and %q", hidden, row, want)
		}
	}
}

// Root without CAP_SYS_PTRACE, as in a container by default, can't see other
// users' sockets or open files either, and sudo can't help it: the hints name
// the capability instead.
func TestHintsNameTheCapabilityForRootWithoutPtrace(t *testing.T) {
	origHidden, origPtrace := ownersHidden, rootLacksPtrace
	defer func() { ownersHidden, rootLacksPtrace = origHidden, origPtrace }()
	ownersHidden = func() bool { return true }
	for _, lacks := range []bool{false, true} {
		rootLacksPtrace = func() bool { return lacks }
		access := "sudo"
		if lacks {
			access = "CAP_SYS_PTRACE"
		}
		m, _ := step(t, InitialModel("test"), tea.WindowSizeMsg{Width: 200, Height: 40})
		m.activeTab = tabPorts
		m.ports = []model.OpenPort{{Port: 5432, Protocol: "TCP", Address: "127.0.0.1", State: "LISTEN", User: "postgres"}}
		m.updatePortTable()
		m.updatePortDetails()
		if row := m.portDetailTable.SelectedRow(); len(row) != 4 || row[3] != "run witr with "+access+" to see it" {
			t.Errorf("lacks=%v: owner row %q, want it to name %s", lacks, row, access)
		}
		if view := ansi.Strip(m.render()); !strings.Contains(view, "(use "+access+" to see all owners)") {
			t.Errorf("lacks=%v: the Ports footer doesn't name %s:\n%s", lacks, access, view)
		}
		if lacks {
			m.activeTab = tabLocks
			if view := ansi.Strip(m.render()); !strings.Contains(view, "(use CAP_SYS_PTRACE for full paths)") {
				t.Errorf("the Locks footer doesn't name CAP_SYS_PTRACE for root without it:\n%s", view)
			}
		}
	}
}

// A search seeded from the command line, such as the path -f opens the Locks
// tab with, shows in full once the window is wide enough for it, and the
// search line still fits the window.
func TestSearchBoxesSpanTheWindow(t *testing.T) {
	path := "/Users/someone/Library/Application Support/witr/fixtures/locks/db.sqlite"
	m := InitialModel("test")
	inputs := func(m *MainModel) []*textInput {
		return []*textInput{&m.input, &m.portInput, &m.containerInput, &m.lockInput}
	}
	for _, in := range inputs(&m) {
		in.SetValue(path)
	}
	for _, size := range []struct{ w, h int }{{120, 40}, {200, 50}} {
		nm, _ := m.Update(tea.WindowSizeMsg{Width: size.w, Height: size.h})
		m = nm.(MainModel)
		for i, in := range inputs(&m) {
			if got := ansi.Strip(in.View()); !strings.Contains(got, path) {
				t.Errorf("%dx%d: input %d shows %q, want the whole path", size.w, size.h, i, got)
			}
		}
		for _, line := range strings.Split(m.render(), "\n") {
			if strings.Contains(line, "> /") && ansi.StringWidth(line) > size.w {
				t.Errorf("%dx%d: search line is %d columns wide", size.w, size.h, ansi.StringWidth(line))
			}
		}
	}

	// Too narrow for the path, the box shows its end, where the cursor is.
	nm, _ := m.Update(tea.WindowSizeMsg{Width: 40, Height: 20})
	m = nm.(MainModel)
	got := strings.TrimRight(ansi.Strip(m.lockInput.View()), " ")
	if !strings.HasSuffix(got, "db.sqlite") || ansi.StringWidth(got) > 40-6 {
		t.Errorf("40 columns: lock input shows %q", got)
	}
}

// Run ends with ErrInterrupted when a SIGINT comes from outside the terminal
// (kill -INT); Start treats that as a normal quit.
func TestRunErrorTreatsInterruptAsQuit(t *testing.T) {
	for _, err := range []error{nil, tea.ErrInterrupted, fmt.Errorf("run: %w", tea.ErrInterrupted)} {
		if got := runError(err); got != nil {
			t.Errorf("runError(%v) = %v, want nil", err, got)
		}
	}
	if got := runError(tea.ErrProgramKilled); got == nil || !strings.Contains(got.Error(), "error running tui") {
		t.Errorf("runError(ErrProgramKilled) = %v, want it reported", got)
	}
}

// A window resize rebuilds the process table; the selected process stays
// selected, as it does across refreshes.
func TestResizeKeepsSelection(t *testing.T) {
	var procs []model.Process
	for pid := 1; pid <= 30; pid++ {
		procs = append(procs, model.Process{PID: pid, Command: fmt.Sprintf("p%d", pid)})
	}
	m, _ := step(t, InitialModel("test"), tea.WindowSizeMsg{Width: 120, Height: 40})
	m, _ = step(t, m, procs)
	for range 7 {
		m, _ = step(t, m, tea.KeyPressMsg{Code: tea.KeyDown})
	}
	want := strings.TrimSpace(m.table.SelectedRow()[0])
	for _, size := range []tea.WindowSizeMsg{{Width: 90, Height: 24}, {Width: 160, Height: 50}} {
		m, _ = step(t, m, size)
		if row := m.table.SelectedRow(); len(row) == 0 || strings.TrimSpace(row[0]) != want {
			t.Errorf("after resizing to %dx%d the selection is %v, want PID %s", size.Width, size.Height, row, want)
		}
	}
}

// L19: a sort keeps the selected process selected wherever it moves to,
// whether it comes from a key or a header click, rather than keeping the row
// number and selecting whatever process lands there.
func TestSortKeepsSelection(t *testing.T) {
	m, _ := step(t, InitialModel("test"), tea.WindowSizeMsg{Width: 160, Height: 40})
	procs := manyProcesses(30)
	for i := range procs {
		procs[i].Command = fmt.Sprintf("n%02d", (i*7)%30)
		procs[i].User = fmt.Sprintf("u%02d", (i*11)%30)
		procs[i].CPUPercent = float64((i * 13) % 30)
		procs[i].StartedAt = time.Unix(int64((i*17)%30), 0)
	}
	m, _ = step(t, m, procs)
	m = pressArrow(t, m, tea.KeyDown, 4)
	want, _ := m.selectedPID()
	check := func(how string) {
		t.Helper()
		if got, ok := m.selectedPID(); !ok || got != want {
			t.Fatalf("after %s PID %d is selected, want %d", how, got, want)
		}
		if row := m.table.SelectedRow(); len(row) == 0 || strings.TrimSpace(row[0]) != fmt.Sprint(want) {
			t.Fatalf("after %s the highlighted row is %v, want PID %d", how, row, want)
		}
	}
	for _, k := range []string{"p", "p", "n", "c", "t", "u", "m"} {
		m, _ = step(t, m, keyRunes(k))
		check("sort key " + k)
	}
	// The Name header: the PID and User columns take 10 and 14 columns.
	m, _ = step(t, m, tea.MouseClickMsg{X: 2 + 30, Y: 7, Button: tea.MouseLeft})
	if m.sortCol != "name" {
		t.Fatalf("the header click sorted by %q, want name", m.sortCol)
	}
	check("a header click")
}

// The other tabs keep their selected row across a sort too.
func TestSortKeepsSelectionOnOtherTabs(t *testing.T) {
	m, _ := step(t, InitialModel("test"), tea.WindowSizeMsg{Width: 160, Height: 40})
	m, _ = step(t, m, portListMsg{ports: []model.OpenPort{
		{Port: 22, Protocol: "TCP", Address: "0.0.0.0", State: "LISTEN"},
		{Port: 80, Protocol: "TCP", Address: "127.0.0.1", State: "LISTEN"},
		{Port: 443, Protocol: "TCP", Address: "10.0.0.1", State: "LISTEN"},
	}})
	m, _ = step(t, m, containerListMsg{containers: []*model.ContainerMatch{{ID: "c", Name: "a"}, {ID: "a", Name: "b"}, {ID: "b", Name: "c"}}})
	m.activeTab = tabLocks
	m, _ = step(t, m, lockListMsg{locks: []*model.LockedFile{
		{PID: 3, Process: "a", Path: "/x"}, {PID: 1, Process: "b", Path: "/y"}, {PID: 2, Process: "c", Path: "/z"},
	}})
	for _, tc := range []struct {
		tab  tab
		keys []string
		tbl  func(MainModel) []string
	}{
		{tabPorts, []string{"n", "n", "p"}, func(m MainModel) []string { return m.portTable.SelectedRow() }},
		{tabContainers, []string{"i", "i", "n"}, func(m MainModel) []string { return m.containerTable.SelectedRow() }},
		{tabLocks, []string{"f", "f", "n"}, func(m MainModel) []string { return m.lockTable.SelectedRow() }},
	} {
		m.activeTab = tc.tab
		m = pressArrow(t, m, tea.KeyDown, 1)
		want := rowKey(tc.tbl(m))
		for _, k := range tc.keys {
			m, _ = step(t, m, keyRunes(k))
			if got := rowKey(tc.tbl(m)); got != want {
				t.Errorf("tab %d: after sort key %q the selection is %q, want %q", tc.tab, k, got, want)
			}
		}
	}
}

// W15: once the selection moves, the side pane says the tree is loading
// rather than showing the previous process's tree under the new PID, and
// Enter there can't open a process from that old tree.
func TestTreePaneWaitsForTheSelectedTree(t *testing.T) {
	m, _ := step(t, InitialModel("test"), tea.WindowSizeMsg{Width: 160, Height: 40})
	procs := []model.Process{
		{PID: 101, PPID: 1, Command: "first", MemoryRSS: 3},
		{PID: 102, PPID: 1, Command: "second", MemoryRSS: 2},
	}
	tree := func(p model.Process) treeMsg {
		return treeMsg(model.Result{Process: p, Ancestry: []model.Process{{PID: 1, Command: "init"}, p}})
	}
	m, _ = step(t, m, procs)
	m, _ = step(t, m, tree(procs[0]))
	if v := ansi.Strip(m.render()); !strings.Contains(v, "first (pid 101)") || strings.Contains(v, "Loading...") {
		t.Fatalf("the first row's tree isn't shown:\n%s", v)
	}

	m, _ = step(t, m, tea.KeyPressMsg{Code: tea.KeyDown})
	v := ansi.Strip(m.render())
	if !strings.Contains(v, "PID 102") || !strings.Contains(v, "Loading...") || strings.Contains(v, "first (pid 101)") {
		t.Errorf("after moving to 102 the pane should be loading, not show 101's tree:\n%s", v)
	}
	m, _ = step(t, m, tea.KeyPressMsg{Code: tea.KeyTab})
	if m2, cmd := step(t, m, tea.KeyPressMsg{Code: tea.KeyEnter}); m2.state != stateList || cmd != nil {
		t.Errorf("Enter in a loading pane opened something: state %v, cmd %v", m2.state, cmd)
	}

	m, _ = step(t, m, tree(procs[1]))
	if v := ansi.Strip(m.render()); !strings.Contains(v, "second (pid 102)") || strings.Contains(v, "Loading...") {
		t.Errorf("102's tree isn't shown once it arrives:\n%s", v)
	}
}

// W16: one listener's IPv4 and IPv6 rows share the port and protocol. A click
// selects the row clicked, and refreshes that list the sockets in either
// order keep both rows in place and the same one selected.
func TestPortRowsKeepTheirPlaces(t *testing.T) {
	m, _ := step(t, InitialModel("test"), tea.WindowSizeMsg{Width: 160, Height: 40})
	m.activeTab = tabPorts
	m.processes = []model.Process{{PID: 7, Command: "srv", User: "me"}}
	v4 := model.OpenPort{PID: 7, Port: 8080, Protocol: "TCP", Address: "0.0.0.0", State: "LISTEN"}
	v6 := model.OpenPort{PID: 7, Port: 8080, Protocol: "TCP", Address: "::", State: "LISTEN"}
	m, _ = step(t, m, portListMsg{ports: []model.OpenPort{v4, v6}})

	y := -1
	for i, l := range strings.Split(ansi.Strip(m.portTable.View()), "\n") {
		if f := strings.Fields(l); len(f) > 2 && f[2] == "::" {
			y = 7 + i
		}
	}
	if y < 0 {
		t.Fatalf("no :: row in\n%s", ansi.Strip(m.portTable.View()))
	}
	m, _ = step(t, m, tea.MouseClickMsg{X: 4, Y: y, Button: tea.MouseLeft})
	if row := m.portTable.SelectedRow(); len(row) < 3 || row[2] != "::" {
		t.Fatalf("clicking the :: row selected %v", row)
	}
	at := m.portTable.Cursor()
	for _, in := range [][]model.OpenPort{{v6, v4}, {v4, v6}, {v6, v4}} {
		m, _ = step(t, m, portListMsg{ports: in})
		if row := m.portTable.SelectedRow(); len(row) < 3 || row[2] != "::" || m.portTable.Cursor() != at {
			t.Errorf("after a refresh listing %s first, row %d (%v) is selected, want :: at row %d",
				in[0].Address, m.portTable.Cursor(), row, at)
		}
	}
}

// A refresh keeps the selected owner of a port selected.
func TestPortRefreshKeepsSelectedOwner(t *testing.T) {
	m, _ := step(t, InitialModel("test"), tea.WindowSizeMsg{Width: 160, Height: 40})
	m.activeTab = tabPorts
	m.processes = []model.Process{{PID: 7, Command: "a"}, {PID: 8, Command: "b"}}
	ports := []model.OpenPort{
		{PID: 7, Port: 80, Protocol: "TCP", Address: "0.0.0.0", State: "LISTEN"},
		{PID: 8, Port: 80, Protocol: "TCP", Address: "0.0.0.0", State: "LISTEN"},
	}
	m, _ = step(t, m, portListMsg{ports: ports})
	m, _ = step(t, m, tea.KeyPressMsg{Code: tea.KeyTab})
	m, _ = step(t, m, tea.KeyPressMsg{Code: tea.KeyDown})
	if row := m.portDetailTable.SelectedRow(); len(row) == 0 || strings.TrimSpace(row[0]) != "8" {
		t.Fatalf("selected owner %v, want 8", row)
	}
	m, _ = step(t, m, portListMsg{ports: ports})
	if row := m.portDetailTable.SelectedRow(); len(row) == 0 || strings.TrimSpace(row[0]) != "8" {
		t.Errorf("after a refresh the selected owner is %v, want 8", row)
	}
}

// W12: `witr -i <name>` opens on a process of that name, as `witr <name>`
// picks one, not on a process that only mentions the name in its command
// line and sorts first. The choice is made once: a refresh keeps whatever is
// selected then.
func TestInitialNameOpensOnANameMatch(t *testing.T) {
	procs := []model.Process{
		{PID: 10, Command: "sh", Cmdline: "sh -c 'witre2e-leaf 300'", MemoryRSS: 4000},
		{PID: 11, Command: "witre2e-leafy", Cmdline: "witre2e-leafy", MemoryRSS: 3000},
		{PID: 12, Command: "witre2e-leaf", Cmdline: "witre2e-leaf 300", MemoryRSS: 2000},
	}
	for _, tc := range []struct {
		name string
		want int
	}{
		{"witre2e-leaf", 12}, // named so exactly
		{"Witre2e-Leaf", 12}, // case doesn't matter
		{"leaf", 11},         // no exact name: the first name that contains it
		{"300", 10},          // no name matches: the first row, as before
	} {
		m, _ := step(t, InitialModel("test"), tea.WindowSizeMsg{Width: 160, Height: 40})
		m = m.withTargets([]model.Target{{Type: model.TargetName, Value: tc.name}}, false)
		m, _ = step(t, m, procs)
		if got, _ := m.selectedPID(); got != tc.want {
			t.Errorf("-i %s selected PID %d, want %d", tc.name, got, tc.want)
		}
	}

	m, _ := step(t, InitialModel("test"), tea.WindowSizeMsg{Width: 160, Height: 40})
	m = m.withTargets([]model.Target{{Type: model.TargetName, Value: "witre2e-leaf"}}, false)
	m, _ = step(t, m, procs)
	m, _ = step(t, m, tea.KeyPressMsg{Code: tea.KeyUp})
	m, _ = step(t, m, procs)
	if got, _ := m.selectedPID(); got != 11 {
		t.Errorf("a refresh moved the selection to %d, want 11", got)
	}
}

// shownPID is the PID of the process the detail view shows, or -1.
func shownPID(m MainModel) int {
	if m.selectedDetail == nil {
		return -1
	}
	return m.selectedDetail.Process.PID
}

// targetPID is the PID the open action menu targets, or -1.
func targetPID(m MainModel) int {
	if m.actionTarget == nil {
		return -1
	}
	return m.actionTarget.PID
}

// T2: the detail view shows the process the user opened, and an action from
// it targets that process. Replies to reads the user has moved on from are
// dropped: a slow read of a process opened before, its error, or a reload an
// earlier action started.
func TestDetailShowsTheProcessOpened(t *testing.T) {
	a := model.Process{PID: 101, Command: "aaa"}
	b := model.Process{PID: 202, Command: "bbb"}
	enter, esc, down := tea.KeyPressMsg{Code: tea.KeyEnter}, tea.KeyPressMsg{Code: tea.KeyEscape}, tea.KeyPressMsg{Code: tea.KeyDown}

	// A's read comes back after B's.
	m := listWith(t, a, b)
	m, _ = step(t, m, enter)
	readA := m.detailReq
	m, _ = step(t, m, esc)
	m, _ = step(t, m, down)
	m, _ = step(t, m, enter)
	m, _ = step(t, m, detailReply{req: m.detailReq, msg: model.Result{Process: b}})
	m, _ = step(t, m, detailReply{req: readA, msg: model.Result{Process: a}})
	m, _ = step(t, m, keyRunes("a"))
	if shownPID(m) != 202 || targetPID(m) != 202 {
		t.Errorf("opened 202, but the detail view shows %d and the action menu targets %d", shownPID(m), targetPID(m))
	}
	m.closeAction()

	// So does A's error: it doesn't leave B's view.
	m, _ = step(t, m, detailReply{req: readA, msg: errors.New("process 101 exited")})
	if m.state != stateDetail || shownPID(m) != 202 || m.statusMsg != "" {
		t.Errorf("A's late error: state %v, showing %d, status %q; want B's view unchanged", m.state, shownPID(m), m.statusMsg)
	}

	// A's read comes back while the list is shown: B opens loading, not
	// showing A (with A's actions) until B's read is in.
	m = listWith(t, a, b)
	m, _ = step(t, m, enter)
	readA = m.detailReq
	m, _ = step(t, m, esc)
	m, _ = step(t, m, detailReply{req: readA, msg: model.Result{Process: a}})
	m, _ = step(t, m, down)
	m, _ = step(t, m, enter)
	if v := ansi.Strip(m.render()); strings.Contains(v, "PID 101") || !strings.Contains(v, "Loading details") {
		t.Errorf("opening 202 shows A's detail:\n%s", v)
	}
	if m, _ = step(t, m, keyRunes("a")); m.actionActive() {
		t.Errorf("the action menu opened on %d before 202's detail came in", targetPID(m))
	}

	// Two actions reload the view; the first reload comes back last.
	m = openedWith(t, listWith(t, a), model.Result{Process: a})
	m.refreshDetailAfterAction(a.PID) // after pause
	pauseReload := m.detailReq
	m.refreshDetailAfterAction(a.PID) // after resume
	paused := a
	paused.Health = "stopped"
	m, _ = step(t, m, detailReply{req: m.detailReq, msg: model.Result{Process: a}})
	m, _ = step(t, m, detailReply{req: pauseReload, msg: model.Result{Process: paused}})
	if m.selectedDetail == nil || m.selectedDetail.Process.Health == "stopped" {
		t.Error("the reload after pause, back last, replaced the one after resume")
	}
}

// T3: witr doesn't act on its own process. It isn't listed, but it can be
// opened from a tree or the Locks tab; killing or pausing it would leave the
// terminal in raw mode, and on Windows a suspended witr can't resume itself.
// (The test never confirms an action: if the guard failed, it would act on
// the test binary.)
func TestNoActionsOnWitrItself(t *testing.T) {
	self := model.Process{PID: os.Getpid(), Command: "witr"}
	m := openedWith(t, listWith(t, model.Process{PID: os.Getppid(), Command: "shell"}), model.Result{Process: self})
	m, _ = step(t, m, keyRunes("a"))
	if m.actionActive() || m.statusMsg != selfRefusal {
		t.Errorf("a on witr's own detail view: action active %v, status %q", m.actionActive(), m.statusMsg)
	}
	if v := ansi.Strip(m.render()); !strings.Contains(v, selfRefusal) {
		t.Errorf("the refusal isn't shown:\n%s", v)
	}

	// Nor does an action that targets witr get as far as a prompt.
	m.actionTarget, m.actionMenuOpen = &self, true
	m, _ = step(t, m, keyRunes("k"))
	if m.actionActive() || m.statusMsg != selfRefusal {
		t.Errorf("k with witr as the target: pending %v, status %q", m.pendingAction, m.statusMsg)
	}

	// Nor on what witr runs under (its shell, sudo, the terminal), whose
	// pause would stop witr's input, nor its console host on Windows.
	for _, p := range []model.Process{{PID: os.Getppid(), Command: "shell"}, {PID: 1 << 30, PPID: os.Getpid(), Command: "conhost.exe"}} {
		if !isSelf(p) {
			t.Errorf("isSelf(%+v) = false", p)
		}
	}
	if isSelf(model.Process{PID: 1 << 30, PPID: os.Getpid(), Command: "sleep"}) {
		t.Error("isSelf of witr's child sleep = true")
	}
	// PID 1 keeps its menu and prompt (TUI-M15), though everything runs under it.
	if isSelf(model.Process{PID: 1, Command: "launchd"}) {
		t.Error("isSelf of PID 1 = true")
	}
}

// witr's ancestors end, as the report's ancestry does, at a process holding
// a parent PID that started after its child: Windows keeps a parent's PID
// after the parent exits, and another process can hold it since. The walk
// went on through it, so witr refused actions on that process and its own
// parents. A parent witr can't read is kept, and ends the walk.
func TestAncestorsStopAtAReusedParentPID(t *testing.T) {
	saved := readProcess
	t.Cleanup(func() { readProcess = saved })
	now := time.Now()
	procs := map[int]model.Process{
		200: {PID: 200, PPID: 300, Command: "shell", StartedAt: now.Add(-time.Hour)},
		300: {PID: 300, PPID: 400, Command: "unrelated", StartedAt: now.Add(-time.Minute)}, // holds the exited parent's PID
		400: {PID: 400, PPID: 1, Command: "its parent", StartedAt: now.Add(-2 * time.Hour)},
		500: {PID: 500, PPID: 600, Command: "sudo", StartedAt: now.Add(-time.Hour)},
		700: {PID: 700, PPID: 1, Command: "launcher"}, // no start time: not checked
	}
	readProcess = func(pid int) (model.Process, error) {
		if p, ok := procs[pid]; ok {
			return p, nil
		}
		return model.Process{}, errors.New("unreadable")
	}
	self := model.Process{PID: 100, Command: "witr", StartedAt: now.Add(-time.Second)}
	for _, tc := range []struct {
		ppid int
		want []int
	}{
		{200, []int{200}},      // 300 started after 200: not its parent
		{500, []int{500, 600}}, // 600 can't be read
		{700, []int{700}},      // PID 1 isn't one
	} {
		self.PPID = tc.ppid
		got := slices.Sorted(maps.Keys(ancestorsOf(self)))
		if !slices.Equal(got, tc.want) {
			t.Errorf("ancestors under %d = %v, want %v", tc.ppid, got, tc.want)
		}
	}
}

// W17: in a Windows Terminal tab, witr's console is hosted by OpenConsole.exe,
// a child of the terminal rather than of witr, and stopping it would end or
// freeze witr's own session. Without a console host (0), nothing else counts.
func TestNoActionsOnWitrConsoleHost(t *testing.T) {
	saved := witrConsoleHost
	t.Cleanup(func() { witrConsoleHost = saved })

	witrConsoleHost = func() int { return 1 << 29 }
	if !isSelf(model.Process{PID: 1 << 29, PPID: 1 << 28, Command: "OpenConsole.exe"}) {
		t.Error("isSelf of witr's console host = false")
	}
	m := openedWith(t, listWith(t, model.Process{PID: os.Getppid(), Command: "shell"}), model.Result{Process: model.Process{PID: 1 << 29, Command: "OpenConsole.exe"}})
	m, _ = step(t, m, keyRunes("a"))
	if m.actionActive() || m.statusMsg != selfRefusal {
		t.Errorf("a on the console host's detail view: action active %v, status %q", m.actionActive(), m.statusMsg)
	}

	witrConsoleHost = func() int { return 0 }
	if isSelf(model.Process{PID: 0, Command: "[kernel]"}) {
		t.Error("isSelf of PID 0 = true with no console host")
	}
}

// T7: the refresh tick starts no scan of the tab's list while one is running,
// though the process list it refreshes with comes back sooner; once the scan
// is back, the next tick scans again.
func TestTabScansDontOverlap(t *testing.T) {
	m := listWith(t, model.Process{PID: 1, Command: "init"})
	due := func() {
		m, _ = step(t, m, []model.Process{{PID: 1, Command: "init"}})
		m.lastRefresh = time.Now().Add(-time.Minute)
	}
	for _, tb := range []tab{tabPorts, tabContainers, tabLocks} {
		m.activeTab = tb
		due()
		m, _ = step(t, m, tickMsg(time.Now()))
		n := m.scans[tb].started
		if !m.scanRunning(tb) {
			t.Fatalf("tab %d: the tick started no scan", tb)
		}
		due()
		m, _ = step(t, m, tickMsg(time.Now()))
		if got := m.scans[tb].started; got != n {
			t.Errorf("tab %d: a tick started scan %d while scan %d was running", tb, got, n)
		}
		switch tb {
		case tabPorts:
			m, _ = step(t, m, portListMsg{scan: n})
		case tabContainers:
			m, _ = step(t, m, containerListMsg{scan: n})
		case tabLocks:
			m, _ = step(t, m, lockListMsg{scan: n})
		}
		due()
		m, _ = step(t, m, tickMsg(time.Now()))
		if got := m.scans[tb].started; got != n+1 {
			t.Errorf("tab %d: once scan %d was back, the tick started scan %d", tb, n, got)
		}
	}
}

// T7: a list that comes back after a newer one is shown is dropped.
func TestOlderTabListsAreDropped(t *testing.T) {
	m := listWith(t, model.Process{PID: 1, Command: "init"})
	for _, tb := range []tab{tabPorts, tabContainers, tabLocks} {
		m.activeTab = tb
		_ = m.startScan(tb)
		_ = m.startScan(tb) // the user came back to the tab
		newer := m.scans[tb].started
		for _, n := range []int{newer, newer - 1} {
			switch tb {
			case tabPorts:
				m, _ = step(t, m, portListMsg{scan: n, ports: []model.OpenPort{{Port: n, Protocol: "tcp", State: "LISTEN"}}})
			case tabContainers:
				m, _ = step(t, m, containerListMsg{scan: n, containers: []*model.ContainerMatch{{ID: fmt.Sprint(n), RestartCount: n}}})
			case tabLocks:
				m, _ = step(t, m, lockListMsg{scan: n, locks: []*model.LockedFile{{PID: n, Path: "/a"}}})
			}
		}
		var shown int
		switch tb {
		case tabPorts:
			shown = m.ports[0].Port
		case tabContainers:
			shown = m.containers[0].RestartCount
		case tabLocks:
			shown = m.locks[0].PID
		}
		if shown != newer {
			t.Errorf("tab %d: scan %d's list is shown over scan %d's", tb, shown, newer)
		}
		if m.scanRunning(tb) {
			t.Errorf("tab %d: a scan still counts as running after the latest came back", tb)
		}
	}
}

// A search selects the first matching row and scrolls back up to it, however
// far down the list the selection was.
func TestSearchSelectsFirstRowFromFarDown(t *testing.T) {
	m := listWith(t, manyProcesses(200)...)
	centerCursor(&m.table, 150)
	if !strings.Contains(m.table.View(), " p150 ") {
		t.Fatal("precondition: row 150 should be in view")
	}
	m, _ = step(t, m, keyRunes("/"))
	m, _ = step(t, m, keyRunes("p"))
	if got := m.table.Cursor(); got != 0 {
		t.Errorf("cursor = %d after a search, want 0", got)
	}
	if view := m.table.View(); !strings.Contains(view, " p0 ") || strings.Contains(view, " p150 ") {
		t.Errorf("after a search the table should show its first rows:\n%s", ansi.Strip(view))
	}

	// A search that matches nothing leaves an empty table, and the next one
	// selects its first row again.
	m, _ = step(t, m, keyRunes("z"))
	if n := len(m.table.Rows()); n != 0 || m.table.SelectedRow() != nil {
		t.Fatalf("rows = %d, selected %v, want none", n, m.table.SelectedRow())
	}
	m, _ = step(t, m, tea.KeyPressMsg{Code: tea.KeyBackspace})
	if row := m.table.SelectedRow(); len(row) < 3 || row[2] != "p0" {
		t.Errorf("selected %v after backspace, want p0", row)
	}
}

// After a search on the Ports tab, the owners pane lists the owners of the
// port now selected, the first match, not those of the port selected before.
func TestPortSearchShowsTheFirstMatchsOwners(t *testing.T) {
	m, _ := step(t, InitialModel("test"), tea.WindowSizeMsg{Width: 160, Height: 40})
	m.processes = []model.Process{{PID: 11, Command: "web"}, {PID: 22, Command: "db"}}
	m.ports = []model.OpenPort{
		{PID: 11, Port: 8080, Protocol: "tcp", Address: "0.0.0.0", State: "LISTEN"},
		{PID: 22, Port: 8081, Protocol: "tcp", Address: "0.0.0.0", State: "LISTEN"},
	}
	m.activeTab = tabPorts
	m.updatePortTable()
	m.portTable.SetCursor(1)
	m.updatePortDetails()
	owner := func(m MainModel) string {
		rows := m.portDetailTable.Rows()
		if len(rows) == 0 {
			return ""
		}
		return strings.TrimSpace(rows[0][0])
	}
	if got := owner(m); got != "22" {
		t.Fatalf("precondition: owner of 8081 = %q, want 22", got)
	}
	m, _ = step(t, m, keyRunes("/"))
	m, _ = step(t, m, keyRunes("8"))
	if got := strings.TrimSpace(m.portTable.SelectedRow()[0]); got != "8080" {
		t.Fatalf("selected port %s after a search, want 8080", got)
	}
	if got := owner(m); got != "11" {
		t.Errorf("owner = %q after a search, want 11, the owner of 8080", got)
	}
}

// The tables take new styles when the focus or the theme changes, so their
// headers always show which pane has the keyboard.
func TestTableStylesFollowFocusAndTheme(t *testing.T) {
	t.Cleanup(func() { setTheme(true) })
	m, _ := step(t, InitialModel("test"), tea.WindowSizeMsg{Width: 160, Height: 40})
	want := func(f focusState) tableStyles { return tableStyles{focus: f, theme: themeVersion} }
	if m.stylesFor != want(focusMain) {
		t.Errorf("styles for %+v at start, want %+v", m.stylesFor, want(focusMain))
	}
	m, _ = step(t, m, tea.KeyPressMsg{Code: tea.KeyTab})
	if m.stylesFor != want(focusSide) {
		t.Errorf("styles for %+v after tab, want %+v", m.stylesFor, want(focusSide))
	}
	before := themeVersion
	m, _ = step(t, m, tea.BackgroundColorMsg{Color: color.White})
	if themeVersion == before || m.stylesFor != want(focusSide) {
		t.Errorf("styles for %+v after a theme change, want %+v", m.stylesFor, want(focusSide))
	}
}

// The port list can arrive before the process list: its owner shows as ??? at
// first and is named as soon as the process list comes in, not at the next
// refresh.
func TestPortOwnerNamedWhenProcessListArrives(t *testing.T) {
	m, _ := step(t, InitialModel("test"), tea.WindowSizeMsg{Width: 160, Height: 40})
	m, _ = step(t, m, portListMsg{ports: []model.OpenPort{{Port: 8080, Protocol: "TCP", Address: "127.0.0.1", State: "LISTEN", PID: 4406}}})
	owner := func() []string {
		rows := m.portDetailTable.Rows()
		if len(rows) != 1 {
			t.Fatalf("want one owner row, got %v", rows)
		}
		return rows[0]
	}
	if got := owner(); got[1] != "???" {
		t.Fatalf("before the process list the owner should be ???, got %v", got)
	}
	m, _ = step(t, m, []model.Process{{PID: 4406, User: "alice", Command: "web", Cmdline: "web --port 8080"}})
	if got := owner(); got[1] != "alice" || got[2] != "web" {
		t.Errorf("after the process list the owner should be alice's web, got %v", got)
	}
}
