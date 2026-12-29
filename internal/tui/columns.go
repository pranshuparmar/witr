package tui

import (
	"strconv"
	"strings"

	"charm.land/bubbles/v2/table"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/pranshuparmar/witr/internal/output"
	"github.com/pranshuparmar/witr/pkg/model"
)

// cellPadding is the room a table cell takes beyond its column's width: the
// header and cell styles pad it by one column on each side.
const cellPadding = 2

// maxNameWidth is the widest a column of names gets, enough for macOS's
// "Google Chrome Helper (Renderer)"; a longer one loses its middle.
const maxNameWidth = 32

// ownersTable numbers the Ports tab's side table, after the tabs' own.
const ownersTable = int(tabDown) + 1

// tableWidth is the width a table with these columns takes; hidden columns
// (width 0) take none.
func tableWidth(cols []table.Column) int {
	w := 0
	for _, c := range cols {
		if c.Width > 0 {
			w += c.Width + cellPadding
		}
	}
	return w
}

// widths are the widths a table's columns would need to show everything in
// them. They only grow, so the columns don't move back and forth as rows come
// and go.
type widths [7]int

// need raises the columns' widths to what cells take, and reports whether one
// grew.
func (w *widths) need(cells ...string) bool {
	grew := false
	for i, c := range cells {
		if n := ansi.StringWidth(c); n > w[i] {
			w[i], grew = n, true
		}
	}
	return grew
}

// widen is a step of fitWidths: column col gets width columns. Where there
// isn't room for all of them it gets what there is, unless whole is set.
type widen struct {
	col, width int
	whole      bool
}

// fitWidths gives cols their widths in a table width wide. Each starts as
// wide as it is, 0 for one that's hidden until a step shows it. The steps are
// taken in order: one that shows a hidden column is skipped where the column
// doesn't fit whole, and none makes a column wider than need, what's in it.
// The room left over goes to the first of flex that shows.
func fitWidths(cols []table.Column, width int, need widths, steps []widen, flex ...int) {
	room := width - tableWidth(cols)
	for _, s := range steps {
		// Room for the title too, with the arrow of a sorted column.
		c := &cols[s.col]
		title := lipgloss.Width(strings.TrimRight(strings.TrimSpace(c.Title), " ↑↓")) + 2
		more := min(s.width, max(need[s.col], title)) - c.Width
		if hidden := c.Width == 0; hidden || s.whole {
			if hidden && more+cellPadding > room || more > room {
				continue
			}
			if hidden {
				room -= cellPadding
			}
		}
		if more = min(more, room); more > 0 {
			c.Width += more
			room -= more
		}
	}
	for _, i := range flex {
		if cols[i].Width > 0 {
			cols[i].Width += max(0, room)
			return
		}
	}
}

// startWidths gives cols the widths fitWidths starts with. It reports false,
// and leaves them alone, before the window's size is known.
func startWidths(cols []table.Column, table int, start ...int) bool {
	if table <= 0 {
		return false
	}
	for i, w := range start {
		cols[i].Width = w
	}
	return true
}

// centerTitles centers the titles of the columns of numbers over them.
func centerTitles(cols []table.Column, numbers ...int) {
	for _, i := range numbers {
		cols[i].Title = centerHeader(strings.TrimSpace(cols[i].Title), cols[i].Width)
	}
}

// The columns of the processes' table.
const (
	colPID = iota
	colUser
	colName
	colCPU
	colMem
	colStarted
	colCommand
)

// memWidth is what a size takes ("1023.9 MB"), and memShareWidth what it
// takes with its share of the machine's memory.
const memWidth, memShareWidth = 9, 16

// needProcesses takes in what the process list has to show, and reports
// whether its columns need more room than before.
func (m *MainModel) needProcesses() bool {
	grew := false
	for _, p := range m.processes {
		if m.need[tabProcesses].need("", output.SanitizeTerminalLine(p.User), output.SanitizeTerminalLine(p.Command)) {
			grew = true
		}
	}
	return grew
}

// fitProcesses lays out the process list's columns. The names come first:
// another column shows only once they have 20 columns, or all they need.
func (m *MainModel) fitProcesses() {
	m.showCmdCol = true
	cols := m.getColumns()
	if !startWidths(cols, m.table.Width(), 8, 0, 10, 0, 0, 0, 0) {
		m.showCmdCol = false
		return
	}
	need := m.need[tabProcesses]
	need[colCPU], need[colMem], need[colStarted], need[colCommand] = 9, memShareWidth, 15, 15
	fitWidths(cols, m.table.Width(), need, []widen{
		{col: colMem, width: memWidth},
		{col: colName, width: 20},
		{col: colCPU, width: 9},
		{col: colUser, width: 8},
		{col: colStarted, width: 15},
		{col: colMem, width: memShareWidth, whole: true},
		{col: colCommand, width: 15},
		{col: colName, width: maxNameWidth},
		{col: colUser, width: 16},
	}, colCommand, colName)
	if cols[colCommand].Width == 0 {
		m.showCmdCol = false
		cols = cols[:colCommand]
	}
	centerTitles(cols, colPID, colCPU, colMem)
	m.table.SetColumns(cols)
}

// needPorts takes in what the port list and its owners' table have to show.
func (m *MainModel) needPorts(procs map[int]model.Process) {
	all := m.showsAllSockets()
	for _, p := range m.ports {
		if !all && !p.Listening() {
			continue
		}
		m.need[tabPorts].need(strconv.Itoa(p.Port), p.Protocol, p.Address, p.State)
		if o, ok := procs[p.PID]; ok {
			m.need[ownersTable].need("", output.SanitizeTerminalLine(o.User), output.SanitizeTerminalLine(o.Command))
		}
	}
}

// fitPorts lays out the columns of the port list and of its owners' table.
func (m *MainModel) fitPorts() {
	cols := m.getPortColumns()
	if !startWidths(cols, m.portTable.Width(), 6, 0, 10, 0) {
		m.portTable.SetColumns(cols)
		return
	}
	fitWidths(cols, m.portTable.Width(), m.need[tabPorts], []widen{
		{col: 1, width: 8},  // Protocol
		{col: 3, width: 12}, // State
		{col: 2, width: 15}, // Address: any IPv4 one
		{col: 1, width: 10},
	}, 2)
	centerTitles(cols, 0)
	m.portTable.SetColumns(cols)

	owners := portDetailColumns()
	startWidths(owners, m.portDetailTable.Width(), 8, 0, 10, 0)
	need := m.need[ownersTable]
	need[3] = 12
	fitWidths(owners, m.portDetailTable.Width(), need, []widen{
		{col: 2, width: 20}, // Name
		{col: 1, width: 8},  // User
		{col: 3, width: 12}, // Command
		{col: 2, width: maxNameWidth},
		{col: 1, width: 16},
	}, 3, 2)
	m.portDetailTable.SetColumns(owners)
}

// containerCells are a container's cells, whole.
func containerCells(c *model.ContainerMatch) table.Row {
	return table.Row{
		output.SanitizeTerminalLine(output.ShortContainerID(c.ID)),
		output.SanitizeTerminalLine(c.Name),
		output.SanitizeTerminalLine(c.Runtime),
		output.SanitizeTerminalLine(c.Image),
		output.SanitizeTerminalLine(c.Status),
		output.SanitizeTerminalLine(c.Ports),
		output.SanitizeTerminalLine(c.Command),
	}
}

// needContainers takes in what the container list has to show.
func (m *MainModel) needContainers() {
	for _, c := range m.containers {
		m.need[tabContainers].need(containerCells(c)...)
	}
}

// fitContainers lays out the container list's columns.
func (m *MainModel) fitContainers() {
	cols := m.getContainerColumns()
	if !startWidths(cols, m.containerTable.Width(), 12, 14, 0, 0, 0, 0, 0) {
		m.containerTable.SetColumns(cols)
		return
	}
	fitWidths(cols, m.containerTable.Width(), m.need[tabContainers], []widen{
		{col: 4, width: 12}, // Status
		{col: 1, width: 24}, // Name
		{col: 3, width: 16}, // Image
		{col: 2, width: 10}, // Runtime
		{col: 4, width: 22},
		{col: 5, width: 14}, // Ports
		{col: 3, width: 28},
		{col: 6, width: 10}, // Command
		{col: 1, width: maxNameWidth},
		{col: 5, width: 24},
		{col: 3, width: 48},
		{col: 5, width: 48},
		{col: 0, width: 14}, // ID
	}, 6, 3, 1)
	m.containerTable.SetColumns(cols)
}

// needDown takes in what the list of what isn't running has to show.
func (m *MainModel) needDown() {
	for _, e := range m.down {
		m.need[tabDown].need("", output.SanitizeTerminalLine(e.Name), string(e.State), output.SanitizeTerminalLine(endingSource(e)),
			output.SanitizeTerminalLine(output.EndChainText(e.Chain)))
	}
}

// fitDown lays out the columns of what isn't running.
func (m *MainModel) fitDown() {
	cols := m.getDownColumns()
	if !startWidths(cols, m.downTable.Width(), 12, 10, 0, 0, 0) {
		m.downTable.SetColumns(cols)
		return
	}
	fitWidths(cols, m.downTable.Width(), m.need[tabDown], []widen{
		{col: 2, width: 11}, // State
		{col: 4, width: 20}, // Why
		{col: 1, width: 20}, // Name
		{col: 4, width: 32},
		{col: 3, width: 16}, // Source
		{col: 4, width: 50},
		{col: 1, width: maxNameWidth},
	}, 4, 1)
	m.downTable.SetColumns(cols)
}

// lockCells are a lock's cells, whole.
func lockCells(l *model.LockedFile) table.Row {
	return table.Row{
		strconv.Itoa(l.PID),
		output.SanitizeTerminalLine(l.Process),
		output.SanitizeTerminalLine(l.Type),
		output.SanitizeTerminalLine(l.Mode),
		output.SanitizeTerminalLine(l.Path),
	}
}

// needLocks takes in what the lock list has to show.
func (m *MainModel) needLocks() {
	for _, list := range [][]*model.LockedFile{m.locks, m.fileLocks} {
		for _, l := range list {
			m.need[tabLocks].need(lockCells(l)...)
		}
	}
}

// fitLocks lays out the lock list's columns.
func (m *MainModel) fitLocks() {
	cols := m.getLockColumns()
	if !startWidths(cols, m.lockTable.Width(), 8, 10, 6, 6, 10) {
		m.lockTable.SetColumns(cols)
		return
	}
	fitWidths(cols, m.lockTable.Width(), m.need[tabLocks], []widen{
		{col: 1, width: 20}, // Process
		{col: 2, width: 10}, // Type
		{col: 3, width: 10}, // Mode
		{col: 4, width: 40}, // Path
		{col: 1, width: maxNameWidth},
	}, 4)
	m.lockTable.SetColumns(cols)
}
