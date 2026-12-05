package tui

import (
	"strconv"
	"strings"

	"charm.land/bubbles/v2/table"
)

// rowAtLine returns the index of the row t draws on line y of its View, or -1
// for a header line, a blank line below the rows or a line past the table.
// The row is found by where it's drawn, not by its text: rows can look alike
// (one process's locks, a listener's IPv4 and IPv6 sockets), a narrow window
// cuts them short, and a number in one column can look like another's PID.
// A copy of t whose rows show only their own index is drawn with the same
// rows in view, and the index is read off its line y.
func rowAtLine(t table.Model, y int) int {
	n := len(t.Rows())
	if y < 0 || n == 0 {
		return -1
	}
	index := make([]table.Row, n)
	for i := range index {
		index[i] = table.Row{strconv.Itoa(i)}
	}
	t.SetRows(index)
	lines := strings.Split(t.View(), "\n")
	if y >= len(lines) {
		return -1
	}
	f := strings.Fields(stripAnsi(lines[y]))
	if len(f) == 0 {
		return -1
	}
	i, err := strconv.Atoi(f[0])
	if err != nil || i < 0 || i >= n {
		return -1
	}
	return i
}

// moveCursorTo selects row i of t a row at a time, as the arrow keys do, so
// the rows in view stay where they're drawn. SetCursor, or a move of several
// rows at once, can scroll a scrolled table: the clicked row then moves, and
// the second click of a double click lands on another row. Every step renders
// the rows around the cursor, so the steps are taken over blank rows, which
// scroll the same way, and the real rows are rendered once at the end.
func moveCursorTo(t *table.Model, i int) {
	if i == t.Cursor() {
		return
	}
	rows := t.Rows()
	blank := make([]table.Row, len(rows))
	for k := range blank {
		blank[k] = table.Row{""}
	}
	t.SetRows(blank)
	for n := i - t.Cursor(); n > 0; n-- {
		t.MoveDown(1)
	}
	for n := t.Cursor() - i; n > 0; n-- {
		t.MoveUp(1)
	}
	t.SetRows(rows)
}

// getColumnAtX returns the index of the column drawn at x, or -1. A hidden
// column (width 0) isn't drawn.
func (m *MainModel) getColumnAtX(x int, cols []table.Column) int {
	currentX := 0
	for i, col := range cols {
		if col.Width <= 0 {
			continue
		}
		colWidth := col.Width + cellPadding
		if x >= currentX && x < currentX+colWidth {
			return i
		}
		currentX += colWidth
	}
	return -1
}

func (m *MainModel) handleProcessHeaderClick(x int) {
	cols := m.table.Columns()
	colIdx := m.getColumnAtX(x, cols)

	if colIdx >= 0 {
		newCol := ""
		switch colIdx {
		case 0:
			newCol = "pid"
		case 1:
			newCol = "user"
		case 2:
			newCol = "name"
		case 3:
			newCol = "cpu"
		case 4:
			newCol = "mem"
		case 5:
			newCol = "time"
		}

		if newCol != "" {
			if m.sortCol == newCol {
				m.sortDesc = !m.sortDesc
			} else {
				m.sortCol = newCol
				m.sortDesc = true
			}
			m.resortProcesses()
		}
	}
}

func (m *MainModel) handlePortHeaderClick(x int) {
	cols := m.portTable.Columns()
	colIdx := m.getColumnAtX(x, cols)

	if colIdx >= 0 {
		newCol := ""
		switch colIdx {
		case 0:
			newCol = "port"
		case 1:
			newCol = "proto"
		case 2:
			newCol = "addr"
		case 3:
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
		}
	}
}

func (m *MainModel) handleContainerHeaderClick(x int) {
	cols := m.containerTable.Columns()
	colIdx := m.getColumnAtX(x, cols)

	if colIdx >= 0 {
		newCol := ""
		switch colIdx {
		case 0:
			newCol = "id"
		case 1:
			newCol = "name"
		case 2:
			newCol = "runtime"
		case 3:
			newCol = "image"
		case 4:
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
		}
	}
}

func (m *MainModel) handleLockHeaderClick(x int) {
	cols := m.lockTable.Columns()
	colIdx := m.getColumnAtX(x, cols)

	if colIdx >= 0 {
		newCol := ""
		switch colIdx {
		case 0:
			newCol = "pid"
		case 1:
			newCol = "process"
		case 2:
			newCol = "type"
		case 3:
			newCol = "mode"
		case 4:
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
		}
	}
}
