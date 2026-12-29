package tui

import (
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"
	"sync"
	"time"

	"charm.land/bubbles/v2/table"
	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"github.com/pranshuparmar/witr/internal/proc"
	"github.com/pranshuparmar/witr/pkg/model"
)

type treeMsg model.Result

type debounceMsg struct {
	id  int
	pid int
}

type tickMsg time.Time

// wheelFlushMsg ends a frame of wheel scrolling.
type wheelFlushMsg struct{}

// wheelTurns counts the wheel turns of a frame of scrolling: while one is
// open, turns are only added up, and its end scrolls by all of them at once.
type wheelTurns struct {
	open bool
	rows int       // rows turned, down positive
	at   tea.Mouse // where the last turn was
}

// wheelFrameEnd ends the open frame of wheel scrolling after inputFrame.
func wheelFrameEnd() tea.Cmd {
	return tea.Tick(inputFrame, func(time.Time) tea.Msg { return wheelFlushMsg{} })
}

// arrowFlushMsg ends a frame of arrow-key moves.
type arrowFlushMsg struct{}

// arrowPresses counts the up and down arrow presses of a frame: while one is
// open, presses are only added up, to at most maxArrowRows either way, and
// its end moves by all of them at once.
type arrowPresses struct {
	open  bool
	steps int // rows moved, down positive
}

// arrowFrameEnd ends the open frame of arrow-key moves after inputFrame.
func arrowFrameEnd() tea.Cmd {
	return tea.Tick(inputFrame, func(time.Time) tea.Msg { return arrowFlushMsg{} })
}

// arrowStep is -1 for an up arrow press without modifiers, 1 for a down one,
// and 0 for any other key.
func arrowStep(msg tea.KeyPressMsg) int {
	switch msg.String() {
	case "up":
		return -1
	case "down":
		return 1
	}
	return 0
}

// waitTick drives the periodic list refresh; 3s mirrors top's default cadence.
func waitTick() tea.Cmd {
	return tea.Tick(refreshInterval, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

func (m MainModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	next, cmd := m.update(msg)
	nm, ok := next.(MainModel)
	if !ok {
		return next, cmd
	}
	// The lock list can hold thousands of open files: drop it on leaving the
	// tab rather than keep it for the rest of the session. It's read again
	// on coming back.
	if nm.activeTab != tabLocks && nm.locks != nil {
		nm.dropLocks()
	}
	nm.syncTableStyles()
	if nm.sameScreen {
		nm.sameScreen = false
	} else {
		nm.screen = newScreen()
	}
	return nm, cmd
}

func (m MainModel) update(msg tea.Msg) (tea.Model, tea.Cmd) {
	steps, rows := m.arrows.steps, m.wheel.rows
	m, settled := m.settleFrames(msg)
	next, cmd := m.dispatch(msg)
	// Moves a frame had counted, applied before msg, change the screen even
	// where msg itself only counts another move.
	if nm, ok := next.(MainModel); ok && (m.arrows.steps != steps || m.wheel.rows != rows) {
		nm.sameScreen = false
		next = nm
	}
	return next, tea.Batch(settled, cmd)
}

func (m MainModel) dispatch(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tickMsg:
		return m.handleTick(msg)
	case tea.MouseMsg:
		return m.handleMouse(msg)
	case wheelFlushMsg:
		return m.handleWheelFlush()
	case arrowFlushMsg:
		return m.handleArrowFlush()
	case tea.KeyPressMsg:
		return m.handleKey(msg)
	case tea.PasteMsg:
		return m.handlePaste(msg)
	case tea.BackgroundColorMsg:
		return m.handleBackground(msg)
	case tea.WindowSizeMsg:
		return m.handleResize(msg)
	case []model.Process:
		return m.handleProcessList(msg)
	case debounceMsg:
		return m.handleDebounce(msg)
	case portListMsg:
		return m.handlePortList(msg)
	case containerListMsg:
		return m.handleContainerList(msg)
	case lockListMsg:
		return m.handleLockList(msg)
	case downListMsg:
		return m.handleDownList(msg)
	case treeMsg:
		return m.handleTree(msg)
	case detailReply:
		return m.handleDetailReply(msg)
	case exitCheck:
		return m.handleExitCheck(msg)
	case error: // the process list's scan
		return m.handleProcessListError(msg)
	}
	return m, nil
}

func (m MainModel) handleTick(msg tickMsg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	if m.state == stateList && !m.quitting && !m.actionActive() && !m.searchFocused() && m.refreshDue() {
		m.lastRefresh = time.Now()
		m.refreshStartedAt = m.lastRefresh
		cmd = m.refreshProcesses()
		// The process list is quick; the tab's own scan may not be, so it
		// isn't started again while one is running.
		if t := m.activeTab; t != tabProcesses && !m.scanRunning(t) && !(t == tabDown && time.Since(m.downRead) < downEvery) {
			cmd = tea.Batch(cmd, m.startScan(t))
		}
	}
	return m, tea.Batch(cmd, waitTick())
}

// refreshDue reports whether enough time has elapsed since the last background
// refresh, given the adaptive cadence. The timer still ticks at the base rate;
// this just decides whether a given tick does the (expensive) re-enumeration.
// refreshDue reports whether the next background refresh should run: the
// adaptive interval has elapsed and no refresh is already in flight, so a slow
// refresh can't overlap the next tick. A pathologically old in-flight marker is
// ignored so a lost result can't wedge refreshing permanently.
func (m MainModel) refreshDue() bool {
	if !m.refreshStartedAt.IsZero() && time.Since(m.refreshStartedAt) < maxRefreshInterval {
		return false
	}
	every := m.refreshEvery
	if every < refreshInterval {
		every = refreshInterval
	}
	return time.Since(m.lastRefresh) >= every
}

// adjustRefreshInterval applies one refresh-duration sample to the adaptive
// cadence. After backoffStreak consecutive refreshes over slowFraction of the
// interval it grows by refreshStep (capped at maxRefreshInterval); after
// backoffStreak under fastFraction it shrinks by refreshStep (floored at
// refreshInterval); the band between is stable. Returns the new interval and
// the updated slow/fast streak counters.
func adjustRefreshInterval(interval, took time.Duration, slow, fast int) (time.Duration, int, int) {
	switch {
	case took > time.Duration(float64(interval)*slowFraction):
		slow, fast = slow+1, 0
		if slow >= backoffStreak {
			interval += refreshStep
			if interval > maxRefreshInterval {
				interval = maxRefreshInterval
			}
			slow = 0
		}
	case took < time.Duration(float64(interval)*fastFraction):
		fast, slow = fast+1, 0
		if fast >= backoffStreak {
			interval -= refreshStep
			if interval < refreshInterval {
				interval = refreshInterval
			}
			fast = 0
		}
	default:
		slow, fast = 0, 0
	}
	return interval, slow, fast
}

func (m MainModel) handleMouse(event tea.MouseMsg) (tea.Model, tea.Cmd) {
	// An open action menu or prompt must be answered from the keyboard; a
	// stray click could otherwise move the selection or switch views under it.
	if m.actionActive() {
		return m, nil
	}
	if wheel, ok := event.(tea.MouseWheelMsg); ok {
		return m.handleWheel(wheel.Mouse())
	}
	// A new click clears a transient error. The release or drag that ends a
	// click doesn't: the error may be that click's own answer, which can come
	// before the button is let go.
	_, isClick := event.(tea.MouseClickMsg)
	if isClick {
		m.statusMsg = ""
	}
	msg := event.Mouse()

	isDoubleClick := false
	if isClick {
		clickDuration := clickNow().Sub(m.lastClickTime)
		if clickDuration < doubleClickThreshold {
			distX := m.lastClickX - msg.X
			distY := m.lastClickY - msg.Y
			if distX < 0 {
				distX = -distX
			}
			if distY < 0 {
				distY = -distY
			}
			if distX <= 2 && distY <= 1 {
				isDoubleClick = true
			}
		}
		m.lastClickTime = clickNow()
		m.lastClickX = msg.X
		m.lastClickY = msg.Y
	}

	// Handle "witr" Title Click (Home)
	if msg.Y == 1 && isClick && msg.X >= 1 && msg.X <= 6 {
		m.blurSearch()
		m.closeDetail()
		m.showTab(tabProcesses)
		return m, m.refreshProcesses()
	}

	// Handle Detail View Clicks
	if m.state == stateDetail {
		return m.handleDetailMouse(msg, isClick, 0)
	}

	// Handle Search Clicks: blur search if clicking outside the input row
	if isClick && msg.Y != 5 {
		m.blurSearch()
	}

	// Tabs. X ranges are inactiveTabStyle widths: "1. Processes"=14,
	// "2. Ports"=10, "3. Containers"=15, "4. Locks"=10,
	// "5. Down"=9 (inc. 1ch padding).
	if msg.Y == 1 && isClick {
		if msg.X >= 8 && msg.X < 22 { // "1. Processes"
			if m.activeTab != tabProcesses {
				cmd := m.showTab(tabProcesses)
				return m, cmd
			}
		} else if msg.X >= 22 && msg.X < 32 { // "2. Ports"
			if m.activeTab != tabPorts {
				cmd := m.showTab(tabPorts)
				return m, cmd
			}
		} else if msg.X >= 32 && msg.X < 47 { // "3. Containers"
			if m.activeTab != tabContainers {
				cmd := m.showTab(tabContainers)
				return m, cmd
			}
		} else if locksTabEnabled && msg.X >= 47 && msg.X < 57 { // "4. Locks"
			if m.activeTab != tabLocks {
				cmd := m.showTab(tabLocks)
				return m, cmd
			}
		} else if x := 47 + locksTabWidth; msg.X >= x && msg.X < x+9 { // "5. Down"
			if m.activeTab != tabDown {
				cmd := m.showTab(tabDown)
				return m, cmd
			}
		}
	}

	// Handle Search Input Clicks
	if msg.Y == 5 && isClick && m.state == stateList {
		switch m.activeTab {
		case tabProcesses:
			m.input.Focus()
		case tabPorts:
			m.portInput.Focus()
		case tabContainers:
			m.containerInput.Focus()
		case tabLocks:
			m.lockInput.Focus()
		case tabDown:
			m.downInput.Focus()
		}
		return m, nil
	}

	// Handle Content Area Clicks. A click on the window's last 4 rows, the
	// footer and the border, is on no table: in a window too short for the
	// tables, frame draws the footer over their last rows.
	onFooter := m.height > 0 && msg.Y >= m.height-4
	if msg.Y >= 7 && !(isClick && onFooter) {
		contentX := msg.X - 2
		if contentX < 0 {
			return m, nil
		}

		switch m.activeTab {
		case tabProcesses:
			return m.handleProcessAreaMouse(msg, contentX, isClick, 0, isDoubleClick)
		case tabPorts:
			return m.handlePortAreaMouse(msg, contentX, isClick, 0, isDoubleClick)
		case tabContainers:
			return m.handleContainerAreaMouse(msg, contentX, isClick, 0, isDoubleClick)
		case tabLocks:
			return m.handleLockAreaMouse(msg, contentX, isClick, 0, isDoubleClick)
		case tabDown:
			return m.handleDownAreaMouse(msg, contentX, isClick, 0, isDoubleClick)
		}
	}
	return m, nil
}

// handleWheel scrolls by a wheel turn, and clears a transient error. A turn
// that comes in while the last one's frame is open is only counted, and the
// frame's end scrolls by all of them at once (handleWheelFlush): drawing the
// screen for every turn of a fast wheel or touchpad would queue them up.
func (m MainModel) handleWheel(msg tea.Mouse) (tea.Model, tea.Cmd) {
	step := 0
	switch msg.Button {
	case tea.MouseWheelUp:
		step = -1
	case tea.MouseWheelDown:
		step = 1
	}
	cleared := m.statusMsg != ""
	m.statusMsg = ""
	if step == 0 {
		return m.scrollWheel(msg, 1)
	}
	if m.wheel.open {
		m.wheel.rows += step
		m.wheel.at = msg
		m.sameScreen = !cleared
		return m, nil
	}
	m.wheel = wheelTurns{open: true}
	next, cmd := m.scrollWheel(msg, 1)
	return next, tea.Batch(cmd, wheelFrameEnd())
}

// handleWheelFlush ends a frame of wheel scrolling: the turns counted in it
// are scrolled at once, starting another frame, or nothing changes.
func (m MainModel) handleWheelFlush() (tea.Model, tea.Cmd) {
	at, rows := m.countedTurns()
	m.wheel = wheelTurns{}
	if rows == 0 || m.actionActive() {
		m.sameScreen = true
		return m, nil
	}
	m.wheel.open = true
	next, cmd := m.scrollWheel(at, rows)
	return next, tea.Batch(cmd, wheelFrameEnd())
}

// countedTurns takes the wheel turns counted in the open frame, as a turn of
// rows rows.
func (m *MainModel) countedTurns() (tea.Mouse, int) {
	rows, at := m.wheel.rows, m.wheel.at
	m.wheel.rows = 0
	at.Button = tea.MouseWheelDown
	if rows < 0 {
		at.Button, rows = tea.MouseWheelUp, -rows
	}
	return at, rows
}

// handleArrow moves by an up or down arrow press. A press that comes in while
// the last one's frame is open is only counted, and the frame's end moves by
// all of them at once (handleArrowFlush).
func (m MainModel) handleArrow(step int, cleared bool) (tea.Model, tea.Cmd) {
	if m.arrows.open {
		m.arrows.steps = min(max(m.arrows.steps+step, -maxArrowRows), maxArrowRows)
		m.sameScreen = !cleared
		return m, nil
	}
	m.arrows = arrowPresses{open: true}
	m, cmd := m.pressArrows(step)
	return m, tea.Batch(cmd, arrowFrameEnd())
}

// handleArrowFlush ends a frame of arrow-key moves: the presses counted in it
// move at once, starting another frame, or nothing changes.
func (m MainModel) handleArrowFlush() (tea.Model, tea.Cmd) {
	steps := m.arrows.steps
	m.arrows = arrowPresses{}
	if steps == 0 || m.actionActive() {
		m.sameScreen = true
		return m, nil
	}
	m.arrows.open = true
	m, cmd := m.pressArrows(steps)
	return m, tea.Batch(cmd, arrowFrameEnd())
}

// pressArrows does what steps presses of the down arrow (up when negative)
// do in the list or the detail view.
func (m MainModel) pressArrows(steps int) (MainModel, tea.Cmd) {
	switch m.state {
	case stateList:
		if in := m.searchInput(); in.Focused() {
			in.Blur()
		}
		return m.moveSelection(steps)
	case stateDetail:
		vp := &m.viewport
		if m.envFocused() {
			vp = &m.envViewport
		}
		if steps < 0 {
			vp.ScrollUp(-steps)
		} else {
			vp.ScrollDown(steps)
		}
	}
	return m, nil
}

// settleFrames handles the arrow presses and wheel turns still counted in
// their frame before other input. A key or paste comes after them, so they
// move first: an Enter right after a burst of arrows opens the row they moved
// to. A click acts on the screen as drawn, which they haven't moved yet, so
// they're dropped.
func (m MainModel) settleFrames(msg tea.Msg) (MainModel, tea.Cmd) {
	if m.arrows.steps == 0 && m.wheel.rows == 0 {
		return m, nil
	}
	var arrow, wheel bool
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		arrow = arrowStep(msg) != 0
	case tea.MouseWheelMsg:
		wheel = true
	case tea.MouseMsg:
		m.arrows.steps, m.wheel.rows = 0, 0
		return m, nil
	case tea.PasteMsg:
	default:
		return m, nil
	}
	if m.actionActive() {
		return m, nil
	}
	var cmds []tea.Cmd
	if m.arrows.steps != 0 && !arrow {
		var cmd tea.Cmd
		steps := m.arrows.steps
		m.arrows.steps = 0
		m, cmd = m.pressArrows(steps)
		cmds = append(cmds, cmd)
	}
	if m.wheel.rows != 0 && !wheel {
		at, rows := m.countedTurns()
		next, cmd := m.scrollWheel(at, rows)
		if nm, ok := next.(MainModel); ok {
			m = nm
		}
		cmds = append(cmds, cmd)
	}
	return m, tea.Batch(cmds...)
}

// scrollWheel scrolls what's under the pointer rows times the way msg's
// wheel turned.
func (m MainModel) scrollWheel(msg tea.Mouse, rows int) (tea.Model, tea.Cmd) {
	if m.state == stateDetail {
		return m.handleDetailMouse(msg, false, rows)
	}
	contentX := msg.X - 2
	if msg.Y < 7 || contentX < 0 {
		return m, nil
	}
	switch m.activeTab {
	case tabProcesses:
		return m.handleProcessAreaMouse(msg, contentX, false, rows, false)
	case tabPorts:
		return m.handlePortAreaMouse(msg, contentX, false, rows, false)
	case tabContainers:
		return m.handleContainerAreaMouse(msg, contentX, false, rows, false)
	case tabLocks:
		return m.handleLockAreaMouse(msg, contentX, false, rows, false)
	case tabDown:
		return m.handleDownAreaMouse(msg, contentX, false, rows, false)
	}
	return m, nil
}

// scrollViewport turns the wheel of msg rows times over vp.
func scrollViewport(vp viewport.Model, msg tea.Mouse, rows int) (viewport.Model, tea.Cmd) {
	var cmds []tea.Cmd
	for range rows {
		var cmd tea.Cmd
		vp, cmd = vp.Update(tea.MouseWheelMsg(msg))
		cmds = append(cmds, cmd)
	}
	return vp, tea.Batch(cmds...)
}

// moveByWheel moves t's selection rows rows the way the wheel turned, as the
// arrow keys would, without jumping it to the pointer.
func moveByWheel(t *table.Model, button tea.MouseButton, rows int) {
	switch button {
	case tea.MouseWheelUp:
		t.MoveUp(rows)
	case tea.MouseWheelDown:
		t.MoveDown(rows)
	}
}

func (m MainModel) handleKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	cleared := m.statusMsg != ""
	m.statusMsg = "" // clear any transient error on interaction
	if msg.String() == "ctrl+c" {
		m.quitting = true
		return m, tea.Quit
	}
	// Action keys take precedence over tab, sort and quit keys in every view.
	if m.actionActive() {
		return m.handleActionKey(msg)
	}
	if step := arrowStep(msg); step != 0 {
		return m.handleArrow(step, cleared)
	}
	switch msg.String() {
	case "1":
		if !m.searchFocused() {
			return m.switchTab(tabProcesses)
		}
	case "2":
		if !m.searchFocused() {
			return m.switchTab(tabPorts)
		}
	case "3":
		if !m.searchFocused() {
			return m.switchTab(tabContainers)
		}
	case "4":
		if locksTabEnabled && !m.searchFocused() {
			return m.switchTab(tabLocks)
		}
	}
	if msg.String() == downKey && !m.searchFocused() {
		return m.switchTab(tabDown)
	}

	if m.state == stateList {
		return m.handleListKey(msg)
	} else if m.state == stateDetail {
		return m.handleDetailKey(msg)
	}
	return m, nil
}

// switchTab shows tab t, from a detail view too: it closes the view, as the
// title click does, rather than switching the tab behind it.
func (m MainModel) switchTab(t tab) (tea.Model, tea.Cmd) {
	if m.state != stateDetail {
		cmd := m.showTab(t)
		return m, cmd
	}
	m.closeDetail()
	cmd := m.showTab(t)
	if t == tabProcesses {
		cmd = m.refreshProcesses()
	}
	return m, cmd
}

func (m MainModel) handleResize(msg tea.WindowSizeMsg) (tea.Model, tea.Cmd) {
	m.width = msg.Width
	m.height = msg.Height

	// The search boxes span the window: the box's border and padding, the
	// status line's indent, the prompt and the cursor take 8 columns.
	for _, in := range []*textInput{&m.input, &m.portInput, &m.containerInput, &m.lockInput} {
		in.SetWidth(max(10, msg.Width-8))
	}

	availableWidth := msg.Width - 6
	if availableWidth < 0 {
		availableWidth = 0
	}

	processListHeight := msg.Height - 11
	if processListHeight < 5 {
		processListHeight = 5
	}

	processListPaneWidth := int(float64(availableWidth) * listPaneRatio)
	if processListPaneWidth < 10 {
		processListPaneWidth = 10
	}

	processTablePadding := 4
	processListWidth := processListPaneWidth - processTablePadding
	if processListWidth < 10 {
		processListWidth = 10
	}

	// A Command column joins the others when there's room for 15 columns
	// of it. Without that room, the columns give way so the table fits.
	m.showCmdCol = false
	columns := m.getColumns()
	if cmdWidth := processListWidth - tableWidth(columns) - cellPadding; cmdWidth >= 15 {
		m.showCmdCol = true
		columns = m.getColumns()
		columns[6].Width = cmdWidth
	} else {
		fitColumns(columns, processListWidth, -1,
			[]colMin{{2, 10}, {1, 8}, {5, 15}}, // Name, User, Started
			[]int{5, 1, 3})                     // Started, User, Avg CPU
	}
	// Emptying the rows resets the cursor, so put it back on the selected
	// process afterwards, as a refresh does.
	selectedPID, hasSelected := m.selectedPID()
	m.table.SetWidth(processListWidth)
	m.table.SetHeight(processListHeight)
	m.table.SetRows(nil)
	m.table.SetColumns(columns)
	m.filterProcesses()
	if hasSelected {
		m.selectPID(selectedPID)
	}

	treeWidth := availableWidth - processListPaneWidth - 4
	if treeWidth < 10 {
		treeWidth = 10
	}
	m.treeViewport.SetWidth(treeWidth)
	m.treeViewport.SetHeight(max(0, processListHeight-2))
	portListHeight := processListHeight

	portPaneWidth := int(float64(availableWidth) * portPaneRatio)
	if portPaneWidth < 0 {
		portPaneWidth = 0
	}

	tablePadding := 4
	portTableWidth := portPaneWidth - tablePadding
	if portTableWidth < 0 {
		portTableWidth = 0
	}

	// Address takes the room the other columns leave.
	portColumns := m.getPortColumns()
	portColumns[2].Width = 10
	fitColumns(portColumns, portTableWidth, 2,
		[]colMin{{3, 11}, {1, 8}, {2, 8}}, // State, Protocol, Address
		[]int{3})                          // State
	m.portTable.SetColumns(portColumns)
	m.portTable.SetWidth(portTableWidth)
	m.portTable.SetHeight(portListHeight)

	portDetailWidth := availableWidth - portPaneWidth - 5
	if portDetailWidth < 10 {
		portDetailWidth = 10
	}

	// Command takes the room the other columns leave.
	pdCols := portDetailColumns()
	pdCols[3].Width = 10
	fitColumns(pdCols, portDetailWidth, 3,
		[]colMin{{2, 8}, {1, 6}}, // Name, User
		[]int{1})                 // User
	m.portDetailTable.SetColumns(pdCols)
	m.portDetailTable.SetWidth(portDetailWidth)
	m.portDetailTable.SetHeight(portListHeight - 2)

	m.containerTable.SetWidth(availableWidth)
	m.containerTable.SetHeight(processListHeight)
	// Command takes the room the other columns leave. The columns must add
	// up to the table width: bubbles draws the header underline across the
	// columns, so a column past the edge wraps it.
	containerCols := m.getContainerColumns()
	containerCols[6].Width = 10
	fitColumns(containerCols, availableWidth, 6,
		[]colMin{{3, 16}, {1, 14}, {4, 12}, {5, 14}, {0, 12}, {2, 7}}, // Image, Name, Status, Ports, ID, Runtime
		[]int{5, 6, 2}) // Ports, Command, Runtime
	m.containerTable.SetColumns(containerCols)

	m.lockTable.SetWidth(availableWidth)
	m.lockRows = processListHeight
	m.fitLockTable()
	// Path takes the room the other columns leave.
	lockCols := m.getLockColumns()
	lockCols[4].Width = 10
	fitColumns(lockCols, availableWidth, 4, []colMin{{1, 10}}, nil) // Process
	m.lockTable.SetColumns(lockCols)

	m.downTable.SetWidth(availableWidth)
	m.fitDownTable()
	downCols := m.getDownColumns()
	downCols[4].Width = 40
	fitColumns(downCols, availableWidth, 4,
		[]colMin{{3, 9}, {1, 14}, {4, 20}}, // Source, Name, the reason
		[]int{3})                           // Source
	m.downTable.SetColumns(downCols)
	m.updateDownTable() // its reasons are cut to the width

	vpHeight := msg.Height - 9
	if vpHeight < 0 {
		vpHeight = 0
	}
	detailViewWidth := int(float64(availableWidth) * detailPaneRatio)
	envViewWidth := availableWidth - detailViewWidth - 4

	m.viewport.SetWidth(detailViewWidth - 4)
	m.viewport.SetHeight(vpHeight)

	m.envViewport.SetWidth(max(0, envViewWidth))
	m.envViewport.SetHeight(vpHeight)

	m.updatePortDetails()
	// The open views are wrapped or cut to their old width: lay them out
	// again (a container's detail at the full width).
	m.updateDetailViewport()
	m.updateEnvViewport()
	m.rerenderTree()
	return m, nil
}

func (m MainModel) handleProcessList(msg []model.Process) (tea.Model, tea.Cmd) {
	// Feed this background refresh's measured duration into the adaptive cadence.
	if !m.refreshStartedAt.IsZero() {
		took := time.Since(m.refreshStartedAt)
		m.refreshStartedAt = time.Time{}
		m.refreshEvery, m.slowStreak, m.fastStreak = adjustRefreshInterval(m.refreshEvery, took, m.slowStreak, m.fastStreak)
	}

	// Keep the selected process selected across refreshes. PID 0 is a valid
	// selection (FreeBSD's kernel), so track whether there is one separately.
	var currentPID int
	hasCurrent := false
	prevIdx := m.table.Cursor()
	if row := m.table.SelectedRow(); len(row) > 0 {
		_, err := fmt.Sscanf(row[0], "%d", &currentPID)
		hasCurrent = err == nil
	}
	initial := m.initialPID > 0
	if initial {
		currentPID, hasCurrent = m.initialPID, true
		m.initialPID = 0
	}

	m.processes = msg
	if !slices.ContainsFunc(msg, func(p model.Process) bool { return p.PID == m.namedPID }) {
		m.namedPID = 0 // exited: another process may get its PID
	}
	m.sortProcesses()
	m.filterProcesses()
	if initial {
		if why := m.notShown(currentPID); why != "" {
			m.notes.missing = why
			m.statusMsg = m.notes.status(m.activeTab)
			// A name given too picks the row then.
			initial, hasCurrent = false, false
		}
	}
	// The ports can arrive first; their owners are named from this list.
	if len(m.ports) > 0 {
		m.updatePortDetails()
	}

	// `witr -i <name>` opens on a process of that name, as `witr <name>`
	// picks one: the search also matches command lines, so a process that
	// only mentions the name there can be the first row.
	if name := m.initialName; name != "" {
		m.initialName = ""
		if pid, ok := namedProcess(m.filtered, m.processes, name); ok && !initial {
			currentPID, hasCurrent, initial = pid, true, true
			if !slices.ContainsFunc(m.filtered, func(p model.Process) bool { return p.PID == pid }) {
				m.namedPID = pid
				m.filterProcesses()
			}
		}
	}

	newIdx := 0
	found := false
	if hasCurrent {
		for i, p := range m.filtered {
			if p.PID == currentPID {
				newIdx = i
				found = true
				break
			}
		}
	}

	if len(m.filtered) > 0 {
		// A selected process that's gone leaves the cursor where it was, as
		// the other tabs do, not on the top row a quick second kill would
		// then aim at.
		if !found && hasCurrent && !initial {
			newIdx = min(max(prevIdx, 0), len(m.filtered)-1)
		}
		if initial && found {
			centerCursor(&m.table, newIdx)
		} else {
			m.table.SetCursor(newIdx)
		}

		m.selectionID++
		p := m.filtered[newIdx]
		return m, m.fetchTree(p)
	}
	return m, nil
}

// processExited is proc.Gone; a variable for tests.
var processExited = proc.Gone

// notShown says why the process list can't open on pid, as `witr -i --pid`
// asks: no process has it, the list leaves it out, or the search, seeded from
// a name given too, does. "" when it can.
func (m MainModel) notShown(pid int) string {
	isPID := func(p model.Process) bool { return p.PID == pid }
	switch {
	case slices.ContainsFunc(m.filtered, isPID):
		return ""
	case slices.ContainsFunc(m.processes, isPID):
		return fmt.Sprintf("process %d doesn't match the search", pid)
	case processExited(pid):
		return proc.NoSuchProcess(pid)
	}
	return fmt.Sprintf("process %d isn't in the list", pid)
}

func (m MainModel) handleDebounce(msg debounceMsg) (tea.Model, tea.Cmd) {
	// The selection moved again since: a later debounce fetches its tree.
	if msg.id != m.selectionID {
		m.sameScreen = true
		return m, nil
	}
	var targetProc model.Process
	found := false
	row := m.table.SelectedRow()
	if len(row) > 0 {
		var pID int
		fmt.Sscanf(row[0], "%d", &pID)
		if pID == msg.pid {
			idx := m.table.Cursor()
			if idx >= 0 && idx < len(m.filtered) {
				targetProc = m.filtered[idx]
				found = true
			}
		}
	}
	if !found {
		for _, p := range m.processes {
			if p.PID == msg.pid {
				targetProc = p
				found = true
				break
			}
		}
	}
	if found {
		return m, m.fetchTree(targetProc)
	}
	return m, nil
}

func (m MainModel) handlePortList(msg portListMsg) (tea.Model, tea.Cmd) {
	if !m.scanDone(tabPorts, msg.scan, msg.err == nil) {
		return m, nil // a newer list is shown
	}
	if msg.err != nil {
		return m.handleListError(msg.err)
	}
	m.ports = msg.ports
	m.updatePortTable()
	m.updatePortDetails()
	return m, nil
}

func (m MainModel) handleContainerList(msg containerListMsg) (tea.Model, tea.Cmd) {
	if !m.scanDone(tabContainers, msg.scan, true) {
		return m, nil // a newer list is shown
	}
	m.containers = msg.containers
	m.containersMissing = msg.missing
	m.updateContainerTable()
	return m, nil
}

func (m MainModel) handleLockList(msg lockListMsg) (tea.Model, tea.Cmd) {
	if !m.scanDone(tabLocks, msg.scan, true) || m.activeTab != tabLocks || msg.all != m.showAllFiles {
		return m, nil // a newer list is shown, or it finished after leaving the tab or changing mode
	}
	m.locks = msg.locks
	if m.locks == nil {
		m.locks = []*model.LockedFile{}
	}
	m.fileLocks = msg.holders
	m.lockNote = msg.note
	m.fitLockTable()
	m.updateLockTable()
	return m, nil
}

// fitLockTable gives the Locks table the rows the note above the footer
// leaves, so the frame never cuts a row of it. Resizing a table renders its
// rows, so it's done only when the height changes.
func (m *MainModel) fitLockTable() {
	if h := max(1, m.lockRows-(m.noteLines(m.lockNote)-1)); h != m.lockHeight {
		m.lockTable.SetHeight(h)
		m.lockHeight = h
	}
}

// fitDownTable does the same for the Down table.
func (m *MainModel) fitDownTable() {
	if h := max(1, m.lockRows-(m.noteLines(m.downNote())-1)); h != m.downHeight {
		m.downTable.SetHeight(h)
		m.downHeight = h
	}
}

// dropLocks forgets the lock list and its rows.
func (m *MainModel) dropLocks() {
	m.locks = nil
	m.fileLocks = nil
	m.filteredLocks = nil
	m.lockNote = ""
	m.fitLockTable()
	m.lockTable.SetRows(nil)
}

func (m MainModel) handleTree(msg treeMsg) (tea.Model, tea.Cmd) {
	selected := m.table.SelectedRow()
	if len(selected) > 0 {
		var currentPID int
		fmt.Sscanf(selected[0], "%d", &currentPID)
		if model.Result(msg).Process.PID == currentPID {
			m.updateTreeViewport(model.Result(msg))
		}
	}
	return m, nil
}

// handleDetailReply shows the reply to the detail view's latest request.
// Earlier replies, and any that come after the user left the view, are
// dropped: they'd replace the process the user opened, and a later action
// would hit the process they show.
func (m MainModel) handleDetailReply(msg detailReply) (tea.Model, tea.Cmd) {
	if m.state != stateDetail || msg.req != m.detailReq {
		return m, nil
	}
	switch r := msg.msg.(type) {
	case model.Result:
		return m.handleResult(r)
	case *model.ContainerMatch:
		return m.handleContainerDetail(r)
	case error:
		return m.handleError(r)
	}
	return m, nil
}

func (m MainModel) handleResult(msg model.Result) (tea.Model, tea.Cmd) {
	m.selectedDetail = &msg
	m.selectedContainer, m.selectedEnding = nil, nil
	m.updateDetailViewport()
	m.updateEnvViewport()
	return m, nil
}

func (m MainModel) handleContainerDetail(msg *model.ContainerMatch) (tea.Model, tea.Cmd) {
	m.selectedContainer = msg
	m.selectedDetail = nil
	m.updateDetailViewport()
	return m, nil
}

// handleListError shows a failed scan of a tab's list. The view stays as it
// is (a detail view the user opened among them), and the next tick scans
// again: asking at once would repeat a scan that keeps failing without pause.
func (m MainModel) handleListError(err error) (tea.Model, tea.Cmd) {
	m.statusMsg = fmt.Sprintf("Error: %v", err)
	return m, nil
}

// handleProcessListError ends the refresh that failed, so the next due tick
// starts another; left in flight, it would hold refreshes (and the active
// tab's scans) off for maxRefreshInterval.
func (m MainModel) handleProcessListError(err error) (tea.Model, tea.Cmd) {
	m.refreshStartedAt = time.Time{}
	return m.handleListError(err)
}

// handleError shows a failed read for the detail view, and goes back to the
// list it was opened from.
func (m MainModel) handleError(msg error) (tea.Model, tea.Cmd) {
	m.closeAction() // it was for the process whose view closes
	m.closeDetail()
	m.statusMsg = fmt.Sprintf("Error: %v", msg)
	var exited exitedError
	if errors.As(msg, &exited) {
		m.statusMsg = exited.Error()
	}
	return m, m.refreshProcesses()
}

func (m MainModel) handleDetailMouse(msg tea.Mouse, isClick bool, wheel int) (tea.Model, tea.Cmd) {
	// A container's detail, or an ending's, has a single full-width viewport —
	// no env pane, so the wheel goes straight to m.viewport.
	if m.onePane() {
		var cmd tea.Cmd
		detailMsg := msg
		detailMsg.Y -= 3
		detailMsg.X -= 1
		if wheel > 0 && detailMsg.X >= 0 {
			m.viewport, cmd = scrollViewport(m.viewport, detailMsg, wheel)
		}
		return m, cmd
	}

	if isClick {
		availableWidth := m.width - 6
		if availableWidth < 0 {
			availableWidth = 0
		}
		detailWidth := int(float64(availableWidth) * detailPaneRatio)
		contentX := msg.X - 2

		if contentX < detailWidth {
			m.detailFocus = focusDetail
		} else {
			m.detailFocus = focusEnv
		}
	}

	var cmd tea.Cmd
	detailMsg := msg
	detailMsg.Y -= 3

	if wheel == 0 {
		return m, nil
	}
	if m.detailFocus == focusDetail {
		detailMsg.X -= 1
		if detailMsg.X >= 0 {
			m.viewport, cmd = scrollViewport(m.viewport, detailMsg, wheel)
		}
	} else {
		availableWidth := m.width - 6
		if availableWidth < 0 {
			availableWidth = 0
		}
		detailWidth := int(float64(availableWidth) * detailPaneRatio)
		detailMsg.X -= (detailWidth + 2)
		if detailMsg.X >= 0 {
			m.envViewport, cmd = scrollViewport(m.envViewport, detailMsg, wheel)
		}
	}
	return m, cmd
}

func (m MainModel) handleProcessAreaMouse(msg tea.Mouse, contentX int, isClick bool, wheel int, isDoubleClick bool) (tea.Model, tea.Cmd) {
	availableWidth := m.width - 6
	processListPaneWidth := int(float64(availableWidth) * listPaneRatio)
	if processListPaneWidth < 10 {
		processListPaneWidth = 10
	}

	if contentX < processListPaneWidth {
		if isClick {
			m.listFocus = focusMain

			if msg.Y == 7 {
				m.handleProcessHeaderClick(contentX)
				return m, nil
			}
		}

		if wheel > 0 {
			prevCursor := m.table.Cursor()
			if m.table.Focused() {
				moveByWheel(&m.table, msg.Button, wheel)
			}
			if m.table.Cursor() != prevCursor {
				selected := m.table.SelectedRow()
				if len(selected) > 0 {
					pid := 0
					fmt.Sscanf(selected[0], "%d", &pid)
					m.selectionID++
					id := m.selectionID
					return m, tea.Tick(selectionDebounce, func(_ time.Time) tea.Msg {
						return debounceMsg{id: id, pid: pid}
					})
				}
			}
			return m, nil
		}

		// Select the row drawn where the click landed: the table starts at
		// screen row 7 with its header and underline. A click elsewhere in
		// the pane selects nothing.
		i := -1
		if isClick {
			i = rowAtLine(m.table, msg.Y-7)
		}
		if i < 0 {
			return m, nil
		}
		moveCursorTo(&m.table, i)
		pid, ok := m.selectedPID()
		if !ok {
			return m, nil
		}

		// Double Click Action: Open Detail. PID 0 (FreeBSD's kernel) has
		// no detail, as Enter has none for it.
		if isDoubleClick && pid > 0 {
			detailCmd := m.openDetail(m.fetchProcessDetail(pid))
			return m, detailCmd
		}

		m.selectionID++
		id := m.selectionID
		return m, tea.Tick(selectionDebounce, func(_ time.Time) tea.Msg {
			return debounceMsg{id: id, pid: pid}
		})

	} else {
		if isClick {
			m.listFocus = focusSide
			// Translate click to tree cursor position
			// Offset: border(1) + header(1) + spacer(1) + status(1) + input(1) + table-header-border(1) + table-header(1) + tree-header(1) + tree-header-border(1) = 9, then the pane's lines above the tree
			row := msg.Y - 9 - m.treeTop + m.treeViewport.YOffset()
			// Only a line the viewport draws, from screen row 9 down, is
			// on the tree: with the tree scrolled, the pane's header would
			// map to a line scrolled out of view above it.
			inView := msg.Y >= 9 && msg.Y < 9+m.treeViewport.Height()
			if inView && !m.treeStale() && row >= 0 && row < len(m.treeRows) {
				// A row maps to a process only while the tree has it: an
				// empty tree (FreeBSD's kernel) has no processes.
				if i := m.treeRows[row]; i >= 0 && i < len(m.treePIDs) {
					m.treeCursor = i
					m.rerenderTree()

					if pid := m.treePIDs[i]; isDoubleClick && pid > 0 {
						detailCmd := m.openDetail(m.fetchProcessDetail(pid))
						return m, detailCmd
					}
				}
			}
		}
		var cmd tea.Cmd
		// Forward wheel events to viewport for scrolling
		if wheel > 0 {
			treeMsg := msg
			treeMsg.X -= (6 + processListPaneWidth)
			treeMsg.Y -= 8
			if treeMsg.X >= 0 && treeMsg.Y >= 0 {
				m.treeViewport, cmd = scrollViewport(m.treeViewport, treeMsg, wheel)
			}
		}
		return m, cmd
	}
}

func (m MainModel) handlePortAreaMouse(msg tea.Mouse, contentX int, isClick bool, wheel int, isDoubleClick bool) (tea.Model, tea.Cmd) {
	availableWidth := m.width - 6
	portPaneWidth := int(float64(availableWidth) * portPaneRatio)

	if contentX < portPaneWidth {
		if isClick {
			m.listFocus = focusMain
			m.portDetailTable.Blur()
			m.portTable.Focus()

			if msg.Y == 7 {
				m.handlePortHeaderClick(contentX)
				return m, nil
			}
		}

		var cmd tea.Cmd
		prevSelected := m.portTable.Cursor()

		if wheel > 0 {
			moveByWheel(&m.portTable, msg.Button, wheel)
			if m.portTable.Cursor() != prevSelected {
				m.updatePortDetails()
			}
			return m, cmd
		}

		// Translate for Port Table
		portMsg := msg
		portMsg.X -= 2
		portMsg.Y -= 7

		// Select the clicked row. One listener's IPv4 and IPv6 rows share
		// the port and protocol, so the row is found by where it's drawn.
		hit := -1
		if isClick {
			hit = rowAtLine(m.portTable, portMsg.Y)
		}
		if hit >= 0 {
			moveCursorTo(&m.portTable, hit)
		}

		if m.portTable.Cursor() != prevSelected {
			m.updatePortDetails()
		}

		if isDoubleClick && hit >= 0 {
			opened, openCmd := m.openPort()
			return opened, openCmd
		}

		return m, cmd

	} else {
		if isClick {
			m.listFocus = focusSide
			m.portTable.Blur()
			m.portDetailTable.Focus()
		}

		var cmd tea.Cmd
		detailMsg := msg
		detailMsg.X -= (4 + portPaneWidth)
		detailMsg.Y -= 9

		if wheel > 0 {
			moveByWheel(&m.portDetailTable, msg.Button, wheel)
			return m, cmd
		}
		hit := rowAtLine(m.portDetailTable, detailMsg.Y)
		if isClick && hit >= 0 {
			moveCursorTo(&m.portDetailTable, hit)
		}

		// Double Click (Attached Processes): Open Detail, only on a row.
		if isDoubleClick && isClick && hit >= 0 {
			if opened, openCmd, ok := m.openPortOwner(); ok {
				return opened, openCmd
			}
		}
		return m, cmd
	}
}

func (m MainModel) handleContainerAreaMouse(msg tea.Mouse, contentX int, isClick bool, wheel int, isDoubleClick bool) (tea.Model, tea.Cmd) {
	if isClick {
		m.listFocus = focusMain
		if msg.Y == 7 {
			m.handleContainerHeaderClick(contentX)
			return m, nil
		}
	}

	if wheel > 0 {
		moveByWheel(&m.containerTable, msg.Button, wheel)
		return m, nil
	}

	if isClick && msg.Y > 7 {
		// Move the cursor to the clicked row; a double-click on it opens
		// it. One off every row (the blank below them) opens nothing.
		i := rowAtLine(m.containerTable, msg.Y-7)
		if i >= 0 {
			moveCursorTo(&m.containerTable, i)
		}
		if isDoubleClick && i >= 0 {
			idx := m.containerTable.Cursor()
			if idx >= 0 && idx < len(m.filteredContainers) {
				cmd := m.openDetail(m.fetchContainerDetail(m.filteredContainers[idx]))
				return m, cmd
			}
		}
	}
	return m, nil
}

func (m MainModel) handleLockAreaMouse(msg tea.Mouse, contentX int, isClick bool, wheel int, isDoubleClick bool) (tea.Model, tea.Cmd) {
	if isClick {
		m.listFocus = focusMain
		if msg.Y == 7 {
			m.handleLockHeaderClick(contentX)
			return m, nil
		}
	}

	if wheel > 0 {
		moveByWheel(&m.lockTable, msg.Button, wheel)
		return m, nil
	}

	if isClick && msg.Y > 7 {
		// Move the cursor to the clicked row; a double-click on it opens
		// its process. One off every row opens nothing.
		i := rowAtLine(m.lockTable, msg.Y-7)
		if i >= 0 {
			moveCursorTo(&m.lockTable, i)
		}
		if isDoubleClick && i >= 0 {
			idx := m.lockTable.Cursor()
			if idx >= 0 && idx < len(m.filteredLocks) {
				dblPID := m.filteredLocks[idx].PID
				if dblPID > 0 {
					cmd := m.openDetail(m.fetchProcessDetail(dblPID))
					return m, cmd
				}
			}
		}
	}
	return m, nil
}

func (m MainModel) handleListKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	if nm, cmd, handled := m.handleListFilterInput(msg); handled {
		return nm, cmd
	} else {
		m = nm
	}

	switch msg.String() {
	case "q", "Q", "esc":
		m.quitting = true
		return m, tea.Quit
	case "enter":
		if m.activeTab == tabLocks {
			cursor := m.lockTable.Cursor()
			if cursor >= 0 && cursor < len(m.filteredLocks) {
				pid := m.filteredLocks[cursor].PID
				if pid > 0 {
					cmd := m.openDetail(m.fetchProcessDetail(pid))
					return m, cmd
				}
			}
		}
		if m.activeTab == tabDown {
			return m.openDown()
		}
		if m.activeTab == tabContainers {
			cursor := m.containerTable.Cursor()
			if cursor >= 0 && cursor < len(m.filteredContainers) {
				cmd := m.openDetail(m.fetchContainerDetail(m.filteredContainers[cursor]))
				return m, cmd
			}
		}
		if m.activeTab == tabProcesses && m.listFocus == focusMain {
			selected := m.table.SelectedRow()
			if len(selected) > 0 {
				pid := 0
				fmt.Sscanf(selected[0], "%d", &pid)
				if pid > 0 {
					cmd := m.openDetail(m.fetchProcessDetail(pid))
					return m, cmd
				}
			}
		} else if m.activeTab == tabProcesses && m.listFocus == focusSide {
			// A tree still loading belongs to the previous selection.
			if !m.treeStale() && m.treeCursor >= 0 && m.treeCursor < len(m.treePIDs) {
				pid := m.treePIDs[m.treeCursor]
				if pid > 0 {
					cmd := m.openDetail(m.fetchProcessDetail(pid))
					return m, cmd
				}
			}
		} else if m.activeTab == tabPorts {
			switch m.listFocus {
			case focusMain:
				opened, openCmd := m.openPort()
				return opened, openCmd
			case focusSide:
				if opened, openCmd, ok := m.openPortOwner(); ok {
					return opened, openCmd
				}
			}
		}

	// Focus Switching
	case "tab", "shift+tab", "right", "left", "l", "L", "h", "H":
		if m.searchFocused() {
			break
		}
		// Tabs without a side panel — these keys are no-ops there.
		if m.activeTab == tabContainers || m.activeTab == tabLocks || m.activeTab == tabDown {
			return m, nil
		}
		if msg.String() == "tab" || msg.String() == "right" || msg.String() == "l" || msg.String() == "L" {
			if m.listFocus == focusMain {
				m.listFocus = focusSide
				if m.activeTab == tabPorts {
					m.portTable.Blur()
					m.portDetailTable.Focus()
				}
			} else {
				m.listFocus = focusMain
				if m.activeTab == tabPorts {
					m.portDetailTable.Blur()
					m.portTable.Focus()
				}
			}
		} else if msg.String() == "shift+tab" || msg.String() == "left" || msg.String() == "h" || msg.String() == "H" {
			if m.listFocus == focusSide {
				m.listFocus = focusMain
				if m.activeTab == tabPorts {
					m.portDetailTable.Blur()
					m.portTable.Focus()
				}
			} else {
				m.listFocus = focusSide
				if m.activeTab == tabPorts {
					m.portTable.Blur()
					m.portDetailTable.Focus()
				}
			}
		}
		return m, nil

	// Process actions / Toggle All Ports / Toggle Open Files
	case "a", "A":
		if m.activeTab == tabProcesses && m.listFocus == focusMain {
			if idx := m.table.Cursor(); actionsSupported && idx >= 0 && idx < len(m.filtered) {
				m.openActionMenu(m.filtered[idx])
			}
			return m, nil
		}
		if m.activeTab == tabPorts {
			m.showAllPorts = !m.showAllPorts
			m.updatePortTable()
			return m, nil
		}
		if m.activeTab == tabLocks {
			m.showAllFiles = !m.showAllFiles
			m.dropLocks() // also puts the cursor back on row 0
			cmd := m.startScan(tabLocks)
			return m, cmd
		}

	// Sorting Keys (union across all tabs; per-tab dispatch below picks the relevant ones)
	case "c", "C", "p", "P", "n", "N", "m", "M", "t", "T", "u", "U", "s", "S",
		"i", "I", "r", "R", "g", "G", "f", "F":
		if nm, cmd, handled := m.handleSortKey(msg); handled {
			return nm, cmd
		} else {
			m = nm
		}
	}

	return m.handleListNavKey(msg)
}

// moveSelection moves the focused list's selection steps rows down (up when
// negative), as that many arrow presses would.
func (m MainModel) moveSelection(steps int) (MainModel, tea.Cmd) {
	move := func(t *table.Model) {
		if !t.Focused() {
			return
		}
		if steps < 0 {
			t.MoveUp(-steps)
		} else {
			t.MoveDown(steps)
		}
	}
	if m.listFocus == focusMain {
		switch m.activeTab {
		case tabProcesses:
			prev := m.processCursor()
			move(&m.table)
			moved := m.selectionMoved(prev)
			return m, moved
		case tabContainers:
			move(&m.containerTable)
		case tabLocks:
			move(&m.lockTable)
		case tabDown:
			move(&m.downTable)
		default:
			prev := m.portTable.Cursor()
			move(&m.portTable)
			if m.portTable.Cursor() != prev {
				m.updatePortDetails()
			}
		}
		return m, nil
	}
	if m.activeTab != tabProcesses {
		move(&m.portDetailTable)
		return m, nil
	}
	m.stepTree(steps)
	return m, nil
}

// processCursor is the process list's selected row, or -1 when it's empty.
func (m MainModel) processCursor() int {
	if len(m.filtered) == 0 {
		return -1
	}
	return m.table.Cursor()
}

// selectionMoved starts the debounce that fetches the tree of the process
// list's selection, when it has moved from the row prev.
func (m *MainModel) selectionMoved(prev int) tea.Cmd {
	idx := m.table.Cursor()
	if idx == prev || idx < 0 || idx >= len(m.filtered) || len(m.table.SelectedRow()) == 0 {
		return nil
	}
	m.selectionID++
	id, pid := m.selectionID, m.filtered[idx].PID
	return tea.Tick(selectionDebounce, func(time.Time) tea.Msg {
		return debounceMsg{id: id, pid: pid}
	})
}

// actionActive reports whether the action menu, a confirmation prompt or the
// renice input is open.
func (m MainModel) actionActive() bool {
	return m.actionMenuOpen || m.pendingAction != actionNone
}

// searchFocused reports whether one of the search boxes has the keyboard.
func (m MainModel) searchFocused() bool {
	return m.input.Focused() || m.portInput.Focused() || m.containerInput.Focused() || m.lockInput.Focused() || m.downInput.Focused()
}

// blurSearch takes the keyboard away from every search box.
func (m *MainModel) blurSearch() {
	m.input.Blur()
	m.portInput.Blur()
	m.containerInput.Blur()
	m.lockInput.Blur()
	m.downInput.Blur()
}

// openActionMenu opens the action menu for a snapshot of p. witr's own
// process isn't listed, but it can be opened from a tree or the Locks tab;
// witr doesn't act on it.
func (m *MainModel) openActionMenu(p model.Process) {
	if isSelf(p) {
		m.statusMsg = selfRefusal
		return
	}
	m.actionTarget = &p
	m.actionMenuOpen = true
}

// selfRefusal is the status line when an action targets witr itself.
const selfRefusal = "witr can't act on itself or what it runs under"

// isSelf reports whether p is witr's own process, one it runs under (its
// shell, sudo, tmux, the terminal), or the console host it draws through on
// Windows. Killing or pausing any of them would leave the terminal in raw mode
// or stop witr's input with it, and on Windows a suspended witr can't resume
// itself.
func isSelf(p model.Process) bool {
	self := os.Getpid()
	host := witrConsoleHost()
	return p.PID == self || witrAncestors()[p.PID] || host > 0 && p.PID == host ||
		p.PPID == self && strings.EqualFold(p.Command, "conhost.exe")
}

// witrConsoleHost is the process hosting witr's console, read once: conhost.exe,
// or behind a Windows Terminal tab its OpenConsole.exe, which is the
// terminal's child, neither witr's nor one of its ancestors. 0 elsewhere.
var witrConsoleHost = sync.OnceValue(consoleHost)

// witrAncestors are the processes witr runs under, read once: its parent,
// that one's, and so on, up to but not including PID 1. init, launchd and
// systemd keep their menu and confirmation: the system guards them, and
// stopping them doesn't stop witr's terminal.
var witrAncestors = sync.OnceValue(func() map[int]bool {
	self, err := readProcess(os.Getpid())
	if err != nil {
		// Without its own start time, witr still knows its parent.
		self = model.Process{PID: os.Getpid(), PPID: os.Getppid()}
	}
	return ancestorsOf(self)
})

// readProcess reads a process for ancestorsOf. A variable for tests.
var readProcess = proc.ReadProcess

// ancestorsOf are the processes child runs under, up to but not including
// PID 1. The walk ends, as the report's ancestry does, at a process holding a
// parent PID that can't be the parent (proc.ReusedParent): Windows keeps a
// parent's PID after it exits, so another process can hold it since.
func ancestorsOf(child model.Process) map[int]bool {
	up := map[int]bool{}
	for pid := child.PPID; pid > 1 && !up[pid] && len(up) < 64; pid = child.PPID {
		p, err := readProcess(pid)
		if err == nil && proc.ReusedParent(child, p) {
			break
		}
		// A parent witr can't read is kept, unchecked, and ends the walk:
		// refusing an action on it costs less than stopping witr's input.
		up[pid] = true
		if err != nil {
			break
		}
		child = p
	}
	return up
}

// closeAction dismisses the action menu, prompt and renice input.
func (m *MainModel) closeAction() {
	m.actionMenuOpen = false
	m.pendingAction = actionNone
	m.actionTarget = nil
	m.reniceInput.SetValue("")
	m.reniceInput.Blur()
}

// targetChanged reports whether the live process for t.PID is no longer t —
// it exited, or the PID was reused. Identity is the PID plus its start time,
// so a signal or renice can't land on an unrelated process.
func targetChanged(t model.Process) bool {
	cur, err := proc.ReadProcess(t.PID)
	return err != nil || !cur.StartedAt.Equal(t.StartedAt)
}

func (m MainModel) handleActionKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	if m.actionTarget == nil {
		m.closeAction()
		return m, nil
	}
	if isSelf(*m.actionTarget) {
		m.closeAction()
		m.statusMsg = selfRefusal
		return m, nil
	}
	t := *m.actionTarget

	switch {
	case m.pendingAction == actionRenice:
		switch msg.String() {
		case "esc":
			m.closeAction()
		case "enter":
			val, verr := validateNiceValue(m.reniceInput.Value())
			switch {
			case verr != nil:
				m.statusMsg = "Invalid nice value: " + verr.Error()
			case targetChanged(t):
				m.statusMsg = fmt.Sprintf("PID %d changed since selected — refresh and retry", t.PID)
			default:
				if err := setNice(t.PID, val); err != nil {
					m.statusMsg = fmt.Sprintf("Renice failed: %v", err)
				} else {
					m.statusMsg = reniceDone(actionTargetLabel(t), val)
					m.closeAction()
					cmd := m.refreshDetailAfterAction(t.PID)
					return m, cmd
				}
			}
			m.closeAction()
		default:
			var inputCmd tea.Cmd
			m.reniceInput, inputCmd = m.reniceInput.Update(msg)
			return m, inputCmd
		}
		return m, nil

	case m.pendingAction != actionNone:
		switch confirmKey(msg.String()) {
		case confirmExecute:
			return m.executeAction(t)
		case confirmCancel:
			m.closeAction()
		}
		return m, nil

	default:
		if pending, closeMenu := actionMenuSelect(msg.String()); closeMenu {
			if pending == actionNone {
				m.closeAction()
				return m, nil
			}
			m.actionMenuOpen = false
			m.pendingAction = pending
			if pending == actionRenice {
				m.reniceInput.Focus()
				return m, nil
			}
		}
		return m, nil
	}
}

// actionSettle gives a paused or resumed process a moment to change state
// before its detail view is read again.
const actionSettle = 150 * time.Millisecond

// refreshDetailAfterAction reloads the open detail view of pid, so it shows
// the state an action left the process in. The reload is a new detail
// request: a reload an earlier action started is dropped if it comes later.
func (m *MainModel) refreshDetailAfterAction(pid int) tea.Cmd {
	if m.state != stateDetail || m.selectedDetail == nil || m.selectedDetail.Process.PID != pid {
		return nil
	}
	fetch, label := m.fetchProcessDetail(pid), actionTargetLabel(m.selectedDetail.Process)
	return m.requestDetail(func() tea.Msg {
		time.Sleep(actionSettle)
		msg := fetch()
		if _, failed := msg.(error); failed && proc.Gone(pid) {
			return exitedError{label}
		}
		return msg
	})
}

// exitedError says that the process an action was sent to has exited, as a
// hangup or an interrupt ends many programs.
type exitedError struct{ label string }

func (e exitedError) Error() string { return e.label + " has exited" }

// exitPoll is how often witr looks whether a process it sent a hangup or an
// interrupt has exited.
const exitPoll = 250 * time.Millisecond

// exitCheck is one such look. watch is the number of the signal it is for.
type exitCheck struct {
	watch  int
	target model.Process
	exited bool
}

// watchExit looks once more, after exitPoll, whether t has exited. Shutting
// down can take a program any time, so handleExitCheck goes on looking while
// t's detail view is open.
func (m MainModel) watchExit(t model.Process) tea.Cmd {
	watch := m.exitWatch
	return func() tea.Msg {
		time.Sleep(exitPoll)
		return exitCheck{watch: watch, target: t, exited: proc.Gone(t.PID)}
	}
}

// handleExitCheck leaves the detail view of a process that has exited, and
// says so. A look for an earlier signal, or for a view no longer open, ends
// there.
func (m MainModel) handleExitCheck(msg exitCheck) (tea.Model, tea.Cmd) {
	open := m.state == stateDetail && m.selectedDetail != nil && m.selectedDetail.Process.PID == msg.target.PID
	switch {
	case msg.watch != m.exitWatch || !open:
		m.sameScreen = true
		return m, nil
	case msg.exited:
		return m.handleError(exitedError{actionTargetLabel(msg.target)})
	}
	m.sameScreen = true
	return m, m.watchExit(msg.target)
}

// executeAction runs the confirmed action on t.
func (m MainModel) executeAction(t model.Process) (tea.Model, tea.Cmd) {
	action := m.pendingAction
	m.closeAction()
	if targetChanged(t) {
		m.statusMsg = fmt.Sprintf("PID %d changed since selected — refresh and retry", t.PID)
		return m, nil
	}

	var err error
	switch action {
	case actionKill:
		err = killProcess(t.PID)
	case actionTerm:
		err = termProcess(t.PID)
	case actionHangup:
		err = hangupProcess(t.PID)
	case actionInterrupt:
		err = interruptProcess(t.PID)
	case actionPause:
		err = pauseProcess(t.PID)
	case actionResume:
		err = resumeProcess(t.PID)
	}
	if err != nil {
		m.statusMsg = fmt.Sprintf("Error: %v", err)
		return m, nil
	}
	m.statusMsg = actionDone(action, actionTargetLabel(t))
	if action == actionKill || action == actionTerm {
		// The process is gone, so leave its detail view for the list.
		m.closeDetail()
		return m, m.refreshProcesses()
	}
	cmd := m.refreshDetailAfterAction(t.PID)
	if action == actionHangup || action == actionInterrupt {
		// Many programs exit on either signal: the list shows whether this
		// one did, and its detail view closes once it has.
		if cmd == nil {
			return m, m.refreshProcesses()
		}
		m.exitWatch++
		cmd = tea.Batch(cmd, m.watchExit(t))
	}
	return m, cmd
}

func (m MainModel) handleDetailKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc", "q", "Q", "backspace":
		m.closeDetail()
		if m.activeTab == tabContainers {
			cmd := m.startScan(tabContainers)
			return m, cmd
		}
		return m, m.refreshProcesses()
	case "a", "A":
		if actionsSupported && m.selectedDetail != nil {
			m.openActionMenu(m.selectedDetail.Process)
		}
		return m, nil
	case "left", "h", "H":
		m.detailFocus = focusDetail
		return m, nil
	case "right", "l", "L":
		if !m.onePane() {
			m.detailFocus = focusEnv
		}
		return m, nil
	case "tab", "shift+tab":
		if m.detailFocus == focusDetail && !m.onePane() {
			m.detailFocus = focusEnv
		} else {
			m.detailFocus = focusDetail
		}
		return m, nil
	default:
		var cmd tea.Cmd
		if m.envFocused() {
			m.envViewport, cmd = m.envViewport.Update(msg)
		} else {
			m.viewport, cmd = m.viewport.Update(msg)
		}
		return m, cmd
	}
}

func (m MainModel) handleListFilterInput(msg tea.KeyPressMsg) (MainModel, tea.Cmd, bool) {
	in := m.searchInput()
	if in.Focused() {
		if msg.String() == "enter" || msg.String() == "esc" {
			in.Blur()
			return m, nil, true
		}
		if msg.Code == tea.KeyUp || msg.Code == tea.KeyDown {
			in.Blur()
		} else {
			nm, cmd := m.editSearch(msg)
			return nm, cmd, true
		}
	}

	if msg.String() == "/" {
		in.Focus()
		return m, nil, true
	}
	return m, nil, false
}

// searchInput is the active tab's search box.
func (m *MainModel) searchInput() *textInput {
	switch m.activeTab {
	case tabLocks:
		return &m.lockInput
	case tabDown:
		return &m.downInput
	case tabContainers:
		return &m.containerInput
	case tabPorts:
		return &m.portInput
	}
	return &m.input
}

// editSearch applies a key press or a paste to the active tab's search box and
// filters the tab's list by the new text, selecting its first row. Emptying a
// table before filling it again selects the first row and scrolls to it
// without drawing the old rows once more, as moving the cursor would.
func (m MainModel) editSearch(msg tea.Msg) (MainModel, tea.Cmd) {
	// A key that only moves the box's cursor leaves the search as it is: an
	// exact port or name (witr -i --port 80) stays exact.
	before := m.searchInput().Value()
	var inputCmd tea.Cmd
	in := m.searchInput()
	*in, inputCmd = in.Update(msg)
	if in.Value() == before {
		return m, inputCmd
	}
	switch m.activeTab {
	case tabLocks:
		if m.exactFile { // the note may be about that file
			m.exactFile, m.fileLocks, m.lockNote = false, nil, ""
			m.fitLockTable()
			inputCmd = tea.Batch(inputCmd, m.startScan(tabLocks))
		}
		m.lockTable.SetRows(nil)
		m.updateLockTable()
	case tabContainers:
		m.containerTable.SetRows(nil)
		m.updateContainerTable()
	case tabDown:
		m.downTable.SetRows(nil)
		m.updateDownTable()
	case tabPorts:
		m.exactPort = false
		m.portTable.SetRows(nil)
		m.updatePortTable()
	default:
		m.exactName, m.namedPID = false, 0
		m.table.SetRows(nil)
		m.filterProcesses()

		var treeCmd tea.Cmd
		if len(m.filtered) > 0 {
			selected := m.table.SelectedRow()
			if len(selected) > 0 {
				pid := 0
				fmt.Sscanf(selected[0], "%d", &pid)
				m.selectionID++
				id := m.selectionID
				treeCmd = tea.Tick(selectionDebounce, func(_ time.Time) tea.Msg {
					return debounceMsg{id: id, pid: pid}
				})
			}
		}
		return m, tea.Batch(inputCmd, treeCmd)
	}
	return m, inputCmd
}

// handlePaste types pasted text into the search box or renice prompt that has
// the keyboard.
func (m MainModel) handlePaste(msg tea.PasteMsg) (tea.Model, tea.Cmd) {
	m.statusMsg = ""
	switch {
	case m.actionActive():
		if m.pendingAction == actionRenice {
			m.reniceInput, _ = m.reniceInput.Update(msg)
		}
	case m.state == stateList && m.searchInput().Focused():
		return m.editSearch(msg)
	}
	return m, nil
}

// handleBackground switches the palette to the terminal's background, light
// or dark, and redraws what was drawn with the other one.
func (m MainModel) handleBackground(msg tea.BackgroundColorMsg) (tea.Model, tea.Cmd) {
	setTheme(msg.IsDark())
	for _, in := range []*textInput{&m.input, &m.portInput, &m.containerInput, &m.lockInput} {
		in.PromptStyle = promptStyle
		in.PlaceholderStyle = placeholderStyle
	}
	m.reniceInput.PlaceholderStyle = placeholderStyle
	m.rerenderTree()
	m.updateEnvViewport()
	return m, nil
}

func (m MainModel) handleSortKey(msg tea.KeyPressMsg) (MainModel, tea.Cmd, bool) {
	switch m.activeTab {
	case tabProcesses:
		newCol := ""
		switch msg.String() {
		case "c", "C":
			newCol = "cpu"
		case "p", "P":
			newCol = "pid"
		case "n", "N":
			newCol = "name"
		case "m", "M":
			newCol = "mem"
		case "t", "T":
			newCol = "time"
		case "u", "U":
			newCol = "user"
		}

		if newCol != "" {
			if m.sortCol == newCol {
				m.sortDesc = !m.sortDesc
			} else {
				m.sortCol = newCol
				m.sortDesc = true
			}
			m.resortProcesses()
			return m, nil, true
		}
	case tabPorts:
		newCol := ""
		switch msg.String() {
		case "p", "P":
			newCol = "port"
		case "t", "T":
			newCol = "proto"
		case "n", "N":
			newCol = "addr"
		case "s", "S":
			newCol = "state"
		}

		if newCol != "" {
			if m.sortPortCol == newCol {
				m.sortPortDesc = !m.sortPortDesc
			} else {
				m.sortPortCol = newCol
				m.sortPortDesc = false
			}
			m.updatePortTable()
			return m, nil, true
		}

	case tabDown:
		col := map[string]string{"t": "ended", "n": "name", "s": "state", "r": "source"}[strings.ToLower(msg.String())]
		if col != "" {
			m.sortDownBy(col)
			return m, nil, true
		}

	case tabContainers:
		newCol := ""
		switch msg.String() {
		case "i", "I":
			newCol = "id"
		case "n", "N":
			newCol = "name"
		case "r", "R":
			newCol = "runtime"
		case "g", "G":
			newCol = "image"
		case "s", "S":
			newCol = "status"
		}
		if newCol != "" {
			if m.sortContainerCol == newCol {
				m.sortContainerDesc = !m.sortContainerDesc
			} else {
				m.sortContainerCol = newCol
				m.sortContainerDesc = false
			}
			m.updateContainerTable()
			return m, nil, true
		}

	case tabLocks:
		newCol := ""
		switch msg.String() {
		case "p", "P":
			newCol = "pid"
		case "n", "N":
			newCol = "process"
		case "t", "T":
			newCol = "type"
		case "m", "M":
			newCol = "mode"
		case "f", "F":
			newCol = "path"
		}
		if newCol != "" {
			if m.sortLockCol == newCol {
				m.sortLockDesc = !m.sortLockDesc
			} else {
				m.sortLockCol = newCol
				m.sortLockDesc = false
			}
			m.updateLockTable()
			return m, nil, true
		}
	}
	return m, nil, false
}

func (m MainModel) handleListNavKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	if m.listFocus == focusMain {
		if m.activeTab == tabProcesses {
			prev := m.processCursor()
			m.table, cmd = m.table.Update(msg)
			moved := m.selectionMoved(prev)
			return m, tea.Batch(cmd, moved)
		} else if m.activeTab == tabContainers {
			m.containerTable, cmd = m.containerTable.Update(msg)
			return m, cmd
		} else if m.activeTab == tabLocks {
			m.lockTable, cmd = m.lockTable.Update(msg)
			return m, cmd
		} else if m.activeTab == tabDown {
			m.downTable, cmd = m.downTable.Update(msg)
			return m, cmd
		} else {
			prevSelected := m.portTable.Cursor()
			m.portTable, cmd = m.portTable.Update(msg)
			if m.portTable.Cursor() != prevSelected {
				m.updatePortDetails()
			}
			return m, cmd
		}
	} else {
		if m.activeTab == tabProcesses {
			switch msg.String() {
			case "k":
				m.stepTree(-1)
			case "j":
				m.stepTree(1)
			default:
				m.treeViewport, cmd = m.treeViewport.Update(msg)
			}
		} else {
			m.portDetailTable, cmd = m.portDetailTable.Update(msg)
		}
		return m, cmd
	}
}
