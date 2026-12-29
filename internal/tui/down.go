package tui

import (
	"cmp"
	"slices"
	"sort"
	"strings"
	"time"

	"charm.land/bubbles/v2/table"
	tea "charm.land/bubbletea/v2"

	"github.com/pranshuparmar/witr/internal/ending"
	"github.com/pranshuparmar/witr/internal/output"
	"github.com/pranshuparmar/witr/pkg/model"
)

// downKey is the Down tab's number key: the last one, whether or not this
// system has a Locks tab.
var downKey = map[bool]string{true: "5", false: "4"}[locksTabEnabled]

// locksTabWidth is how much of the header the Locks tab takes.
var locksTabWidth = map[bool]int{true: 10, false: 0}[locksTabEnabled]

// findDown is ending.Down; a variable for tests.
var findDown = ending.Down

// downListMsg is the Down tab's list as scan n read it.
type downListMsg struct {
	scan   int
	report ending.Report
}

func refreshDown(n int) tea.Cmd {
	return func() tea.Msg {
		return downListMsg{scan: n, report: findDown(time.Time{})}
	}
}

func (m MainModel) handleDownList(msg downListMsg) (tea.Model, tea.Cmd) {
	if !m.scanDone(tabDown, msg.scan, true) {
		return m, nil // a newer list is shown
	}
	m.down = msg.report.Endings
	m.downNotes, m.downUnlisted = msg.report.Notes, msg.report.Unlisted
	m.downRead = time.Now()
	m.fitDownTable()
	m.updateDownTable()
	return m, nil
}

// getDownColumns returns the Down tab's columns with sort-arrow suffixes.
func (m *MainModel) getDownColumns() []table.Column {
	cols := []table.Column{
		{Title: "Ended", Width: 12},
		{Title: "Name", Width: 28},
		{Title: "State", Width: 11},
		{Title: "Source", Width: 16},
		{Title: "Why It Isn't Running", Width: 50},
	}
	arrow := " ↑"
	if m.sortDownDesc {
		arrow = " ↓"
	}
	if i := slices.Index(downColumns, m.sortDownCol); i >= 0 {
		cols[i].Title += arrow
	}
	return cols
}

// downColumns are the Down tab's columns as sortDownCol names them; the last
// one, the reason, doesn't sort.
var downColumns = []string{"ended", "name", "state", "source"}

// sortDownBy sorts the Down tab by a column, or turns its order around.
func (m *MainModel) sortDownBy(col string) {
	if m.sortDownCol == col {
		m.sortDownDesc = !m.sortDownDesc
	} else {
		m.sortDownCol, m.sortDownDesc = col, col == "ended"
	}
	m.updateDownTable()
}

// endingSource is what manages an ending's thing: "systemd", "docker".
func endingSource(e model.Ending) string {
	if e.Type == model.SourceUnknown {
		return ""
	}
	return cmp.Or(e.Manager, string(e.Type))
}

func (m *MainModel) sortDown() {
	slices.SortStableFunc(m.down, func(a, b model.Ending) int {
		n := 0
		switch m.sortDownCol {
		case "ended":
			n = a.EndedAt.Compare(b.EndedAt)
		case "state":
			n = cmp.Compare(a.State, b.State)
		case "source":
			n = cmp.Compare(endingSource(a), endingSource(b))
		}
		n = cmp.Or(n, cmp.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)), cmp.Compare(a.PID, b.PID))
		if m.sortDownDesc {
			return -n
		}
		return n
	})
}

func (m *MainModel) updateDownTable() {
	m.sortDown()
	words := searchWords(m.downInput.Value())
	cols := m.getDownColumns()
	for i, c := range m.downTable.Columns() {
		cols[i].Width = c.Width // as the window's size set it
	}
	m.downTable.SetColumns(cols)

	rows := make([]table.Row, 0, len(m.down))
	filtered := make([]model.Ending, 0, len(m.down))
	for _, e := range m.down {
		why := output.EndChainText(e.Chain)
		if !hasWords(words, e.Name, e.Description, string(e.State), endingSource(e), e.Cmdline, why) {
			continue
		}
		ended := ""
		if !e.EndedAt.IsZero() {
			ended, _ = output.FormatStartedAt(e.EndedAt)
		}
		rows = append(rows, table.Row{
			ended,
			truncateMiddle(output.SanitizeTerminalLine(e.Name), cols[1].Width),
			string(e.State),
			truncate(output.SanitizeTerminalLine(endingSource(e)), cols[3].Width),
			truncate(output.SanitizeTerminalLine(why), cols[4].Width),
		})
		filtered = append(filtered, e)
	}
	// "5 min ago" changes as the row stays: it's the same by its name and
	// when it ended.
	was, same := -1, func(a, b model.Ending) bool {
		return a.Name == b.Name && a.Type == b.Type && a.PID == b.PID && a.EndedAt.Equal(b.EndedAt)
	}
	if i := m.downTable.Cursor(); i >= 0 && i < len(m.filteredDown) && len(m.downTable.Rows()) > 0 {
		was = slices.IndexFunc(filtered, func(e model.Ending) bool { return same(e, m.filteredDown[i]) })
	}
	m.downTable.SetRows(rows)
	m.filteredDown = filtered
	switch {
	case was >= 0:
		moveCursorTo(&m.downTable, was)
	case m.downTable.Cursor() < 0:
		m.downTable.SetCursor(0)
	case m.downTable.Cursor() >= len(rows):
		m.downTable.SetCursor(max(0, len(rows)-1))
	}
}

// openDown opens the report of the selected row.
func (m MainModel) openDown() (tea.Model, tea.Cmd) {
	i := m.downTable.Cursor()
	if i < 0 || i >= len(m.filteredDown) {
		return m, nil
	}
	e := m.filteredDown[i]
	m.openDetail(nil)
	m.selectedEnding = &e
	m.updateDetailViewport()
	return m, nil
}

func (m MainModel) handleDownAreaMouse(msg tea.Mouse, contentX int, isClick bool, wheel int, isDoubleClick bool) (tea.Model, tea.Cmd) {
	switch {
	case isClick && msg.Y == 7:
		m.listFocus = focusMain
		if i := m.getColumnAtX(contentX, m.downTable.Columns()); i >= 0 && i < len(downColumns) {
			m.sortDownBy(downColumns[i])
		}
	case wheel > 0:
		moveByWheel(&m.downTable, msg.Button, wheel)
	case isClick && msg.Y > 7:
		m.listFocus = focusMain
		i := rowAtLine(m.downTable, msg.Y-7)
		if i < 0 {
			break
		}
		moveCursorTo(&m.downTable, i)
		if isDoubleClick {
			return m.openDown()
		}
	}
	return m, nil
}

// downNote is what the Down tab says above its footer. Where there isn't room
// for the jobs it names, it names fewer, so that what it says of them stays.
func (m MainModel) downNote() string {
	if m.scans[tabDown].shown > 0 && len(m.down) == 0 && len(m.downNotes) == 0 {
		return "Nothing has failed, crashed or been killed since the system started and stayed down."
	}
	note := strings.Join(m.downNotes, "; ")
	n := len(m.downUnlisted)
	if n == 0 || len(m.wrapNote(note)) <= maxNoteLines {
		return note
	}
	all := ending.NotListed(m.downUnlisted, n)
	naming := func(few int) string { return strings.Replace(note, all, ending.NotListed(m.downUnlisted, few), 1) }
	tooMany := sort.Search(n-1, func(i int) bool { return len(m.wrapNote(naming(i+1))) > maxNoteLines }) + 1
	return naming(tooMany - 1)
}
