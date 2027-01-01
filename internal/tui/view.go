package tui

import (
	"errors"
	"fmt"
	"os"
	"runtime"
	"strings"
	"sync/atomic"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/pranshuparmar/witr/internal/output"
	"github.com/pranshuparmar/witr/internal/proc"
	"github.com/pranshuparmar/witr/pkg/model"
)

func (m MainModel) View() tea.View {
	v := tea.NewView(m.content())
	v.AltScreen = true
	v.MouseMode = tea.MouseModeCellMotion
	return v
}

// drawnScreen is the last screen View rendered, and which one it was.
type drawnScreen struct {
	screen  uint64
	content string
}

var screens atomic.Uint64

// newScreen names a screen no model has shown yet.
func newScreen() uint64 { return screens.Add(1) }

// content is the screen render draws, drawn again only when the model has
// changed since the last one: bubbletea asks for the view after every
// message, and drawing a large screen takes milliseconds.
func (m MainModel) content() string {
	if m.drawn != nil && m.screen != 0 && m.drawn.screen == m.screen {
		return m.drawn.content
	}
	s := m.render()
	if m.drawn != nil {
		m.drawn.screen, m.drawn.content = m.screen, s
	}
	return s
}

// render draws the screen for the current state.
func (m MainModel) render() string {
	if m.quitting {
		return ""
	}

	// lipgloss sizes a block border included.
	outerStyle := baseStyle.
		Width(m.width).
		Height(m.height).
		Padding(0, 1)

	if m.helpOpen {
		return m.viewHelp(outerStyle)
	}
	switch m.state {
	case stateList:
		return m.viewList(outerStyle)
	case stateDetail:
		if m.selectedDetail == nil && !m.onePane() {
			return m.viewDetailLoading(outerStyle)
		}
		if m.onePane() {
			return m.viewContainerDetail(outerStyle)
		}
		return m.viewProcessDetail(outerStyle)
	}
	return "Unknown state"
}

// renderStatus is the status message, red unless it says what was done.
func (m MainModel) renderStatus() string {
	if m.statusMsg == m.doneMsg {
		return doneStyle.Render(m.statusMsg)
	}
	return errorStyle.Render(m.statusMsg)
}

func (m MainModel) viewList(outerStyle lipgloss.Style) string {
	status := "Mode: Navigation (Press / to search, ? for the keys)"
	if m.statusMsg != "" {
		status = m.renderStatus()
	}
	inputView := m.input.View()

	switch m.activeTab {
	case tabPorts:
		if m.portInput.Focused() {
			status = "Mode: Searching (↑↓ to navigate, Esc/Enter to stop)"
		}
		inputView = m.portInput.View()
	case tabContainers:
		if m.containerInput.Focused() {
			status = "Mode: Searching (↑↓ to navigate, Esc/Enter to stop)"
		}
		inputView = m.containerInput.View()
	case tabLocks:
		if m.lockInput.Focused() {
			status = "Mode: Searching (↑↓ to navigate, Esc/Enter to stop)"
		}
		inputView = m.lockInput.View()
	case tabDown:
		if m.downInput.Focused() {
			status = "Mode: Searching (↑↓ to navigate, Esc/Enter to stop)"
		}
		inputView = m.downInput.View()
	default:
		if m.input.Focused() {
			status = "Mode: Searching (↑↓ to navigate, Esc/Enter to stop)"
		}
	}

	sideFocused := m.listFocus == focusSide
	sideHeaderColor := colorHeaderDim
	if sideFocused {
		sideHeaderColor = colorAccent
	}

	treeContainerStyle := focusRule(paneDividerStyle, sideFocused).
		Height(m.table.Height())

	treeHeader := "Details"
	if pid, ok := m.selectedPID(); ok {
		treeHeader = fmt.Sprintf("PID %d", pid)
	}

	// Until the selected process's tree arrives, the pane says so rather
	// than showing the previous process's tree under the new PID.
	treeBody := m.treeViewport.View()
	switch {
	case m.treeStale():
		treeBody = lipgloss.NewStyle().
			Width(m.treeViewport.Width()).
			Height(m.treeViewport.Height()).
			Foreground(colorMuted).
			Render("Loading...")
	case !m.treeViewport.AtTop() && !m.treeViewport.AtBottom():
		treeHeader += " ↕"
	case !m.treeViewport.AtTop():
		treeHeader += " ↑"
	case !m.treeViewport.AtBottom():
		treeHeader += " ↓"
	}

	sideHeaderStyle := focusRule(tableHeaderStyle, sideFocused).Foreground(sideHeaderColor)

	availableWidth := m.width - 6
	processListPaneWidth := int(float64(availableWidth) * listPaneRatio)
	if processListPaneWidth < 10 {
		processListPaneWidth = 10
	}

	mainContent := lipgloss.JoinHorizontal(lipgloss.Top,
		pane(m.table.View(), processListPaneWidth),
		treeContainerStyle.Render(
			lipgloss.JoinVertical(lipgloss.Left,
				paneHeader(sideHeaderStyle, treeHeader, m.treeViewport.Width()),
				paddedStyle.Render(treeBody),
			),
		),
	)

	if m.activeTab == tabContainers {
		mainContent = pane(m.containerTable.View(), m.width-4)
	}

	if m.activeTab == tabLocks {
		mainContent = pane(m.lockTable.View(), m.width-4)
	}

	if m.activeTab == tabDown {
		mainContent = pane(m.downTable.View(), m.width-4)
	}

	if m.activeTab == tabPorts {
		detailContainerStyle := focusRule(detailDividerStyle, sideFocused).
			Height(m.portTable.Height())

		detailHeader := "Attached Processes"
		availableWidth := m.width - 6
		portPaneWidth := int(float64(availableWidth) * portPaneRatio)
		headerWidth := availableWidth - portPaneWidth - 3

		mainContent = lipgloss.JoinHorizontal(lipgloss.Top,
			pane(m.portTable.View(), portPaneWidth),
			detailContainerStyle.Render(
				lipgloss.JoinVertical(lipgloss.Left,
					paneHeader(sideHeaderStyle, detailHeader, headerWidth),
					m.portDetailTable.View(),
				),
			),
		)
	}

	actionsHint := ""
	if actionsSupported {
		actionsHint = "a: Actions | "
	}
	helpText := fmt.Sprintf("%s | Enter: Detail | %sp/n/u/c/m/t: Sort | Esc/q: Quit | Tab: Focus", m.listCount(tabProcesses, len(m.filtered)), actionsHint)
	switch m.activeTab {
	case tabPorts:
		filterStatus := "LISTEN"
		if m.showsAllSockets() {
			filterStatus = "ALL"
		}
		hint := ""
		if ownersHidden() {
			hint = fmt.Sprintf(" (%s may show more owners)", moreAccess())
		}
		helpText = fmt.Sprintf("%s [%s]%s | p/t/n/s: Sort | a: Toggle All | Esc/q: Quit | Tab: Focus | Up/Down: Scroll", m.listCount(tabPorts, len(m.portTable.Rows())), filterStatus, hint)
	case tabContainers:
		helpText = fmt.Sprintf("%s%s | Enter: Detail | i/n/r/g/s: Sort | /: Search | Esc/q: Quit | Up/Down: Scroll", m.listCount(tabContainers, len(m.containerTable.Rows())), missingHint(m.containersMissing))
	case tabLocks:
		hint := ""
		if (os.Geteuid() != 0 || rootLacksPtrace()) && m.lockNote == "" {
			hint = fmt.Sprintf(" (use %s for full paths)", moreAccess())
		}
		mode := "LOCKED"
		if m.showAllFiles {
			mode = "OPEN"
		}
		shown := len(m.lockTable.Rows())
		total := len(m.filteredLocks)
		countText := m.listCount(tabLocks, total)
		if shown < total {
			countText = fmt.Sprintf("%d of %d", shown, total)
		}
		helpText = fmt.Sprintf("%s [%s]%s | Enter: Detail | a: Toggle Open Files | p/n/t/m/f: Sort | /: Search | Esc/q: Quit | Up/Down: Scroll", countText, mode, hint)
	}
	if m.activeTab == tabDown {
		helpText = fmt.Sprintf("%s | Enter: Why | t/n/s/r: Sort | /: Search | Esc/q: Quit | Up/Down: Scroll", m.listCount(tabDown, len(m.filteredDown)))
	}
	footerContent := helpText
	if m.version != "" {
		gap := m.width - 6 - lipgloss.Width(helpText) - lipgloss.Width(m.version)
		if gap > 0 {
			footerContent = helpText + strings.Repeat(" ", gap) + m.version
		}
	}
	aboveFooter := spacerStyle.Render("")
	if m.activeTab == tabLocks && m.lockNote != "" {
		aboveFooter = m.renderNote(m.lockNote)
	}
	if m.activeTab == tabPorts && m.portNote != "" {
		aboveFooter = m.renderNote(m.portNote)
	}
	if note := m.downNote(); m.activeTab == tabDown && note != "" {
		aboveFooter = m.renderNote(note)
	}
	if m.actionActive() && m.actionTarget != nil {
		footerContent = m.actionFooter()
		aboveFooter = actionTargetStyle.Width(m.width - 4).Render(actionTargetLine(*m.actionTarget, m.width-6))
	}

	processesTab := inactiveTabStyle.Render("1. Processes")
	portsTab := inactiveTabStyle.Render("2. Ports")
	containersTab := inactiveTabStyle.Render("3. Containers")
	locksTab := inactiveTabStyle.Render("4. Locks")
	downTab := inactiveTabStyle.Render(downKey + ". Down")
	switch m.activeTab {
	case tabDown:
		downTab = activeTabStyle.Render(downKey + ". Down")
	case tabProcesses:
		processesTab = activeTabStyle.Render("1. Processes")
	case tabPorts:
		portsTab = activeTabStyle.Render("2. Ports")
	case tabContainers:
		containersTab = activeTabStyle.Render("3. Containers")
	case tabLocks:
		locksTab = activeTabStyle.Render("4. Locks")
	}

	headerSegs := []string{
		titleStyle.Render("witr"),
		processesTab,
		portsTab,
		containersTab,
	}
	if locksTabEnabled {
		headerSegs = append(headerSegs, locksTab)
	}
	header := lipgloss.JoinHorizontal(lipgloss.Top, append(headerSegs, downTab)...)

	return m.frame(outerStyle,
		[]string{
			header,
			spacerStyle.Render(""),
			statusBarStyle.Render(status),
			statusBarStyle.Render(inputView),
		},
		mainContent,
		[]string{
			aboveFooter,
			footerStyle.Width(m.width - 4).Render(footerContent),
		},
	)
}

// frame draws a screen in the window's border: the top lines, the body and
// the bottom lines. Nothing may wrap or run past the window's last line, or
// the terminal scrolls and the title and tabs leave the screen, so every line
// is cut at the window's inner width and the body is cut to the rows the top
// and bottom leave.
func (m MainModel) frame(outerStyle lipgloss.Style, top []string, body string, bottom []string) string {
	if m.width <= 0 || m.height <= 0 {
		return outerStyle.Render(lipgloss.JoinVertical(lipgloss.Left, append(append(top, body), bottom...)...))
	}
	width, height := m.width-4, m.height-2 // inside the border and padding
	head := fitLines(lipgloss.JoinVertical(lipgloss.Left, top...), width, -1)
	foot := fitLines(lipgloss.JoinVertical(lipgloss.Left, bottom...), width, -1)
	parts := []string{head}
	if room := height - lipgloss.Height(head) - lipgloss.Height(foot); room > 0 {
		parts = append(parts, fitLines(body, width, room))
	}
	parts = append(parts, foot)
	return outerStyle.Render(fitLines(lipgloss.JoinVertical(lipgloss.Left, parts...), width, height))
}

// pane lays out a table's view width columns wide. A table's header isn't cut
// to the table's width, so in a window too narrow for the table's narrowest
// columns it's wider than the pane; its lines are cut, not wrapped, so each
// line of the table stays on one row of the screen, where a click's row is
// looked up.
func pane(view string, width int) string {
	return lipgloss.NewStyle().Width(width).Render(fitLines(view, width, -1))
}

// fitLines cuts s to at most height lines (none cut when height < 0), each at
// most width columns wide.
func fitLines(s string, width, height int) string {
	lines := strings.Split(s, "\n")
	if height >= 0 && len(lines) > height {
		lines = lines[:height]
	}
	for i, l := range lines {
		if ansi.StringWidth(l) > width {
			lines[i] = ansi.Truncate(l, max(0, width), "")
		}
	}
	return strings.Join(lines, "\n")
}

// actionTargetLabel names a process in action prompts, e.g. "nginx (PID 42)".
func actionTargetLabel(p model.Process) string {
	return fmt.Sprintf("%s (PID %d)", output.SanitizeTerminalLine(p.Command), p.PID)
}

// actionFooter renders the open action menu, confirmation prompt or renice
// input for the current action target.
func (m MainModel) actionFooter() string {
	if m.actionTarget == nil {
		return ""
	}
	// The footer is one line, and its end has the keys, or after columns of
	// input: the name gives way.
	prompt := func(format string, after int) string {
		label := actionTargetLabel(*m.actionTarget)
		if over := ansi.StringWidth(fmt.Sprintf(format, label)) - (m.width - 6 - after); over > 0 {
			pid := fmt.Sprintf("PID %d", m.actionTarget.PID)
			if name := output.SanitizeTerminalLine(m.actionTarget.Command); ansi.StringWidth(name)-over >= minNameWidth {
				label = truncateMiddle(name, ansi.StringWidth(name)-over) + " (" + pid + ")"
			} else {
				label = pid
			}
		}
		return fmt.Sprintf(format, label)
	}
	switch m.pendingAction {
	case actionKill:
		return confirmStyle.Render(prompt("Kill %s? [y]es / [n]o", 0))
	case actionTerm:
		return confirmStyle.Render(prompt("Terminate %s"+terminateNote+"? [y]es / [n]o", 0))
	case actionHangup:
		return confirmStyle.Render(prompt("Send hangup (SIGHUP) to %s? [y]es / [n]o", 0))
	case actionInterrupt:
		return confirmStyle.Render(prompt("Send interrupt (SIGINT, as Ctrl+C) to %s? [y]es / [n]o", 0))
	case actionPause:
		return confirmStyle.Render(prompt("Pause %s? [y]es / [n]o", 0))
	case actionResume:
		return confirmStyle.Render(prompt("Resume %s? [y]es / [n]o", 0))
	case actionRenice:
		return confirmStyle.Render(prompt("Nice value for %s (−20…19): ", ansi.StringWidth(m.reniceInput.View()))) + m.reniceInput.View()
	}
	signals := ""
	if signalsSupported {
		signals = "[h]up [i]nt "
	}
	keys := "[k]ill [t]erm " + signals + "[p]ause [r]esume [n]ice | Esc/q: cancel"
	menu := prompt("%s → "+keys, 0)
	if ansi.StringWidth(menu) > m.width-6 {
		menu = keys // the line above it, or the view it's in, names the process
	}
	return actionMenuStyle.Render(menu)
}

// minNameWidth is how little of a process's name still says something in an
// action's prompt.
const minNameWidth = 8

// actionTargetLine identifies the action target in the list view, where the
// highlighted row alone isn't proof of which process was picked: the list
// re-sorts as it refreshes.
func actionTargetLine(p model.Process, width int) string {
	started, _ := output.FormatStartedAt(p.StartedAt)
	line := fmt.Sprintf("Target: %s · user %s · started %s",
		actionTargetLabel(p), output.SanitizeTerminalLine(p.User), started)
	if cmd := output.SanitizeTerminalLine(p.Cmdline); cmd != "" {
		if room := width - lipgloss.Width(line) - 3; room >= 10 {
			line += " · " + truncateMiddle(cmd, room)
		}
	}
	return truncateMiddle(line, width)
}

func (m MainModel) viewDetailLoading(outerStyle lipgloss.Style) string {
	helpText := "Esc/q: Back | ?: Keys"
	footerContent := helpText
	if m.version != "" {
		gap := m.width - 6 - lipgloss.Width(helpText) - lipgloss.Width(m.version)
		if gap > 0 {
			footerContent = helpText + strings.Repeat(" ", gap) + m.version
		}
	}

	return m.frame(outerStyle,
		[]string{titleStyle.Render("witr"), spacerStyle.Render("")},
		lipgloss.NewStyle().Width(m.width-4).Height(max(0, m.height-7)).Render("Loading details..."),
		[]string{spacerStyle.Render(""), footerStyle.Width(m.width - 4).Render(footerContent)},
	)
}

// viewContainerDetail draws the detail of a container, or of what isn't
// running, in one pane.
func (m MainModel) viewContainerDetail(outerStyle lipgloss.Style) string {
	detailHeader := focusRule(tableHeaderStyle, true)
	title := "Container Detail"
	if m.selectedEnding != nil {
		title = "Why It Isn't Running"
	}
	if !m.viewport.AtTop() && !m.viewport.AtBottom() {
		title += " ↕"
	} else if !m.viewport.AtTop() {
		title += " ↑"
	} else if !m.viewport.AtBottom() {
		title += " ↓"
	}

	headerComponents := []string{titleStyle.Render("witr")}
	if m.selectedEnding != nil {
		headerComponents = append(headerComponents, pidStyle.Render(truncateMiddle(output.SanitizeTerminalLine(m.selectedEnding.Name), max(10, m.width-14))))
	} else if id := output.ShortContainerID(m.selectedContainer.ID); id != "" {
		headerComponents = append(headerComponents, pidStyle.Render("ID "+id))
	}

	helpText := "Esc/q: Back | Up/Down: Scroll | ?: Keys"
	footerContent := helpText
	if m.version != "" {
		gap := m.width - 6 - lipgloss.Width(helpText) - lipgloss.Width(m.version)
		if gap > 0 {
			footerContent = helpText + strings.Repeat(" ", gap) + m.version
		}
	}

	// Match the structure used for process detail: a single Width-
	// and Height-pinned pane that contains the title row plus the
	// scrollable viewport. The pane absorbs any content/scroll
	// variation so the surrounding layout stays put.
	paneWidth := m.width - 4
	if paneWidth < 1 {
		paneWidth = 1
	}
	contentPane := lipgloss.NewStyle().
		Width(paneWidth).
		Height(m.viewport.Height() + 2).
		Render(lipgloss.JoinVertical(lipgloss.Left,
			paneHeader(detailHeader, title, m.viewport.Width()),
			paddedStyle.Render(m.viewport.View()),
		))

	return m.frame(outerStyle,
		[]string{lipgloss.JoinHorizontal(lipgloss.Center, headerComponents...), spacerStyle.Render("")},
		contentPane,
		[]string{spacerStyle.Render(""), footerStyle.Width(m.width - 4).Render(footerContent)},
	)
}

func (m MainModel) viewProcessDetail(outerStyle lipgloss.Style) string {
	availableWidth := m.width - 6
	if availableWidth < 0 {
		availableWidth = 0
	}
	detailWidth := int(float64(availableWidth) * detailPaneRatio)
	envWidth := availableWidth - detailWidth

	detailFocused := m.detailFocus == focusDetail
	envContainerStyle := focusRule(envPanelStyle, !detailFocused).
		Width(envWidth + envPanelStyle.GetHorizontalBorderSize()).
		Height(m.viewport.Height() + 2)

	detailHeader := focusRule(tableHeaderStyle, detailFocused)
	envHeader := focusRule(tableHeaderStyle, !detailFocused)
	if detailFocused {
		envHeader = envHeader.Foreground(colorHeaderDim)
	} else {
		detailHeader = detailHeader.Foreground(colorHeaderDim)
	}

	detailTitle := "Process Detail"
	if !m.viewport.AtTop() && !m.viewport.AtBottom() {
		detailTitle += " ↕"
	} else if !m.viewport.AtTop() {
		detailTitle += " ↑"
	} else if !m.viewport.AtBottom() {
		detailTitle += " ↓"
	}

	envTitle := "Environment Variables"
	if !m.envViewport.AtTop() && !m.envViewport.AtBottom() {
		envTitle += " ↕"
	} else if !m.envViewport.AtTop() {
		envTitle += " ↑"
	} else if !m.envViewport.AtBottom() {
		envTitle += " ↓"
	}

	splitContent := lipgloss.JoinHorizontal(lipgloss.Top,
		lipgloss.NewStyle().Width(detailWidth).Render(
			lipgloss.JoinVertical(lipgloss.Left,
				paneHeader(detailHeader, detailTitle, m.viewport.Width()),
				paddedStyle.Render(m.viewport.View()),
			),
		),
		envContainerStyle.Render(
			lipgloss.JoinVertical(lipgloss.Left,
				paneHeader(envHeader, envTitle, m.envViewport.Width()),
				paddedStyle.Render(m.envViewport.View()),
			),
		),
	)

	headerComponents := []string{
		titleStyle.Render("witr"),
	}
	if m.selectedDetail != nil {
		headerComponents = append(headerComponents, pidStyle.Render(fmt.Sprintf("PID %d", m.selectedDetail.Process.PID)))
	}

	var helpText string
	switch {
	case m.actionActive():
		helpText = m.actionFooter()
	case m.statusMsg != "":
		helpText = m.renderStatus()
	default:
		if actionsSupported {
			helpText = "a: Actions | Esc/q: Back | Tab: Focus | Up/Down: Scroll | ?: Keys"
		} else {
			helpText = "Esc/q: Back | Tab: Focus | Up/Down: Scroll | ?: Keys"
		}
	}
	footerContent := helpText
	if m.version != "" && !m.actionActive() && m.statusMsg == "" {
		gap := m.width - 6 - lipgloss.Width(helpText) - lipgloss.Width(m.version)
		if gap > 0 {
			footerContent = helpText + strings.Repeat(" ", gap) + m.version
		}
	}

	return m.frame(outerStyle,
		[]string{lipgloss.JoinHorizontal(lipgloss.Center, headerComponents...), spacerStyle.Render("")},
		splitContent,
		[]string{spacerStyle.Render(""), footerStyle.Width(m.width - 4).Render(footerContent)},
	)
}

// paneHeader renders a pane's title in style, width columns wide, the title
// cut to fit on one line: a title that wrapped would push the pane down.
func paneHeader(style lipgloss.Style, title string, width int) string {
	room := max(0, width-style.GetHorizontalFrameSize())
	return style.Width(width).Render(ansi.Truncate(title, room, "…"))
}

// ownersHidden reports whether other users' sockets hide their owners from
// witr: Windows reports every socket's owner, and so does macOS's socket
// table, unless the kernel hides it from witr; FreeBSD shows every owner
// unless see_other_uids or see_other_gids is 0, or see_jail_proc is 0 while a
// jail runs; elsewhere only root sees them all, and on Linux only with
// CAP_SYS_PTRACE. A variable for tests.
var ownersHidden = func() bool {
	switch {
	case runtime.GOOS == "windows":
		return false
	case os.Geteuid() == 0:
		return rootLacksPtrace()
	case runtime.GOOS == "darwin":
		return proc.SocketTableHidden()
	case runtime.GOOS == "freebsd":
		return proc.OthersHiddenSetting() != ""
	}
	return true
}

// rootLacksPtrace reports whether witr runs as root without CAP_SYS_PTRACE,
// as root in a container does by default. A variable for tests.
var rootLacksPtrace = proc.RootLacksPtrace

// moreAccess names what lets witr see other users' processes: sudo, or for
// root without CAP_SYS_PTRACE, which sudo can't help, that capability.
func moreAccess() string {
	if rootLacksPtrace() {
		return "CAP_SYS_PTRACE"
	}
	return "sudo"
}

// missingHint says in the Containers footer which runtimes' containers aren't
// listed, and what may show those of a runtime that refused witr.
func missingHint(missing error) string {
	var denied *proc.RuntimeDeniedError
	switch {
	case missing == nil:
		return ""
	case errors.As(missing, &denied) && !elevated():
		more := "sudo"
		if runtime.GOOS == "windows" {
			more = "an administrator terminal"
		}
		return fmt.Sprintf(" (%s; %s may show more)", missing, more)
	}
	return fmt.Sprintf(" (%s)", missing)
}

// elevated is proc.Elevated; a variable for tests.
var elevated = proc.Elevated

// listCount is the footer's count of tab t's list: n entries, or that the
// list is still loading, which an empty list would otherwise read as none
// (the first container listing can take seconds).
func (m MainModel) listCount(t tab, n int) string {
	loading := m.scans[t].shown == 0
	switch t {
	case tabProcesses:
		loading = m.processes == nil
	case tabLocks:
		loading = m.locks == nil // dropped on leaving the tab and on a mode change
	}
	if loading {
		return "Loading..."
	}
	return fmt.Sprintf("Total: %d", n)
}

// maxNoteLines is how many lines the note above the footer may take.
const maxNoteLines = 3

// noteLines is how many lines a note above the footer takes at the window's
// width.
func (m MainModel) noteLines(above string) int {
	if m.width <= 4 {
		return 1
	}
	return min(len(m.wrapNote(above)), maxNoteLines)
}

// wrapNote is a note above the footer in lines of the window's width.
func (m MainModel) wrapNote(note string) []string {
	return strings.Split(ansi.Wrap(output.SanitizeTerminalLine(note), max(1, m.width-4-noteStyle.GetHorizontalFrameSize()), ""), "\n")
}

// renderNote is a note above the footer, its end cut, with a sign of that,
// when it takes more than maxNoteLines.
func (m MainModel) renderNote(note string) string {
	lines := m.wrapNote(note)
	if len(lines) > maxNoteLines {
		lines = lines[:maxNoteLines]
		last := ansi.Truncate(lines[maxNoteLines-1], max(0, m.width-4-noteStyle.GetHorizontalFrameSize()-1), "")
		lines[maxNoteLines-1] = strings.TrimRight(last, " ") + "…"
	}
	return noteStyle.Width(m.width - 4).Render(strings.Join(lines, "\n"))
}
