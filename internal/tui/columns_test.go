package tui

import (
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"charm.land/bubbles/v2/table"
	tea "charm.land/bubbletea/v2"
	"github.com/pranshuparmar/witr/pkg/model"
)

func colWidths(cols []table.Column) []int {
	var w []int
	for _, c := range cols {
		w = append(w, c.Width)
	}
	return w
}

func TestFitWidths(t *testing.T) {
	steps := []widen{
		{col: 1, width: 10},
		{col: 2, width: 9, whole: true},
		{col: 1, width: 20},
		{col: 3, width: 12},
	}
	need := widths{5, 30, 9, 12}
	for _, tt := range []struct {
		width int
		need  widths
		want  []int
		why   string
	}{
		{10, need, []int{8, 0, 0, 0}, "nothing else fits"},
		{19, need, []int{8, 0, 0, 0}, "a hidden column shows whole or not at all"},
		{22, need, []int{8, 10, 0, 0}, "the first step fits"},
		{27, need, []int{8, 15, 0, 0}, "a visible column takes what there is"},
		{33, need, []int{8, 10, 9, 0}, "the second step fits, and leaves nothing"},
		{43, need, []int{8, 20, 9, 0}, "all but the last"},
		{56, need, []int{8, 33, 9, 0}, "the last one doesn't fit whole, so its room goes to the name"},
		{70, need, []int{8, 20, 9, 25}, "the rest goes to the flexible column"},
		{70, widths{5, 6, 9, 12}, []int{8, 6, 9, 39}, "no column gets more than it needs"},
	} {
		cols := []table.Column{{Title: "PID", Width: 8}, {Title: "Name"}, {Title: "Mem"}, {Title: "Command"}}
		fitWidths(cols, tt.width, tt.need, steps, 3, 1)
		if got := colWidths(cols); !slices.Equal(got, tt.want) {
			t.Errorf("%d columns: %v, want %v (%s)", tt.width, got, tt.want, tt.why)
		}
		if got := tableWidth(cols); got > max(tt.width, 10) {
			t.Errorf("%d columns: the table takes %d", tt.width, got)
		}
	}

	// A sorted column's arrow has room, whatever is in the column.
	cols := []table.Column{{Title: "PID", Width: 8}, {Title: "Type ↑"}}
	fitWidths(cols, 80, widths{}, []widen{{col: 1, width: 20}}, 0)
	if cols[1].Width != 6 {
		t.Errorf("an empty column is %d wide, want 6", cols[1].Width)
	}
}

// From 80 columns up, every table gives a name 20 columns, or all it needs,
// and a wider window never takes a column's place to give it to nothing.
func TestNamesGetTheirRoom(t *testing.T) {
	t.Parallel()
	for w := 80; w <= 240; w++ {
		m := layoutModel(t, w, 40) // its names are 29 long
		for name, width := range map[string]int{
			"processes":  m.table.Columns()[colName].Width,
			"owners":     m.portDetailTable.Columns()[2].Width,
			"containers": m.containerTable.Columns()[1].Width,
			"locks":      m.lockTable.Columns()[1].Width,
			"down":       m.downTable.Columns()[1].Width,
		} {
			if width < 20 {
				t.Errorf("width %d: the %s' names get %d columns", w, name, width)
			}
			if w >= 180 && width < 28 {
				t.Errorf("width %d: the %s' names get %d columns", w, name, width)
			}
		}
	}
}

// Short names leave their room to the other columns.
func TestShortNamesTakeLittle(t *testing.T) {
	m, _ := step(t, InitialModel("v1.2.3"), tea.WindowSizeMsg{Width: 100, Height: 30})
	m, _ = step(t, m, []model.Process{{PID: 1, Command: "systemd", User: "root"}, {PID: 2, Command: "cron", User: "root"}})
	if got, want := colWidths(m.table.Columns()), []int{8, 6, 7, 9, 16, 0}; got[colUser] == 0 || got[colCPU] == 0 || got[colMem] < memWidth {
		t.Errorf("columns %v, want about %v", got, want)
	}
}

// Where the memory column has no room for the share of the machine's memory,
// it has the size alone, whole.
func TestNarrowMemoryColumn(t *testing.T) {
	for _, w := range []int{80, 130, 160} {
		m := layoutModel(t, w, 40)
		row := m.table.Rows()[0]
		if mem := strings.TrimSpace(row[colMem]); mem != "40.0 MB" && mem != "40.0 MB (0.0%)" {
			t.Errorf("width %d: memory %q", w, mem)
		}
		if got, room := len(row[colMem]), m.table.Columns()[colMem].Width; got > room {
			t.Errorf("width %d: %q takes %d of %d", w, row[colMem], got, room)
		}
		if !strings.Contains(stripAnsi(m.render()), "40.0 MB ") {
			t.Errorf("width %d: the size isn't on the screen", w)
		}
	}
}

// A longer name that arrives widens the column, keeps the selection, and the
// column stays as wide when it goes.
func TestColumnsGrowWithTheList(t *testing.T) {
	m, _ := step(t, InitialModel("v1.2.3"), tea.WindowSizeMsg{Width: 200, Height: 30})
	short := []model.Process{{PID: 1, Command: "a", MemoryRSS: 3}, {PID: 2, Command: "b", MemoryRSS: 2}, {PID: 3, Command: "c", MemoryRSS: 1}}
	m, _ = step(t, m, slices.Clone(short))
	m, _ = step(t, m, tea.KeyPressMsg{Code: tea.KeyDown})
	before := m.table.Columns()[colName].Width
	long := append(slices.Clone(short), model.Process{PID: 4, Command: "com.example.a-long-name", MemoryRSS: 9})
	m, _ = step(t, m, long)
	wide := m.table.Columns()[colName].Width
	if wide < 23 || wide <= before {
		t.Errorf("the name column went from %d to %d", before, wide)
	}
	if pid, _ := m.selectedPID(); pid != 2 {
		t.Errorf("PID %d is selected, want 2", pid)
	}
	m, _ = step(t, m, slices.Clone(short))
	if got := m.table.Columns()[colName].Width; got != wide {
		t.Errorf("the name column went back from %d to %d", wide, got)
	}
	if pid, _ := m.selectedPID(); pid != 2 {
		t.Errorf("PID %d is selected, want 2", pid)
	}
}

// A longer name that arrives moves nothing on screen: neither the list nor,
// where a column gets wider and cuts its cells elsewhere, the selected lock.
func TestLongerNamesMoveNothing(t *testing.T) {
	t.Parallel()
	m, _ := step(t, InitialModel("v1.2.3"), tea.WindowSizeMsg{Width: 160, Height: 30})
	var list []model.Process
	for i := range 100 {
		list = append(list, model.Process{PID: 100 + i, Command: "worker", MemoryRSS: uint64(1000 - i)})
	}
	m, _ = step(t, m, slices.Clone(list))
	for i := range 58 {
		key := tea.KeyDown
		if i >= 50 {
			key = tea.KeyUp
		}
		m, _ = step(t, m, tea.KeyPressMsg{Code: key})
		m, _ = step(t, m, arrowFlushMsg{})
	}
	pid, _ := m.selectedPID()
	line := func(m MainModel, pid int) int {
		row := regexp.MustCompile(`^│ +` + strconv.Itoa(pid) + ` .*worker`)
		return slices.IndexFunc(strings.Split(stripAnsi(m.render()), "\n"), row.MatchString)
	}
	at := line(m, pid)
	if at < 0 {
		t.Fatalf("PID %d isn't on screen", pid)
	}
	for _, name := range []string{"a-much-longer-name-than-worker", strings.Repeat("longer-than-any-column-", 3)} {
		m, _ = step(t, m, append(slices.Clone(list), model.Process{PID: 1, Command: name, MemoryRSS: 1}))
		if now, _ := m.selectedPID(); now != pid || line(m, pid) != at {
			t.Errorf("with %q PID %d is selected on line %d, want %d on line %d", name, now, line(m, now), pid, at)
		}
	}

	m, _ = step(t, InitialModel("v1.2.3"), tea.WindowSizeMsg{Width: 100, Height: 30})
	m.activeTab = tabLocks
	path := "/srv/a-long-folder-name/that-goes-on/and-on/and-on/until-it-is-too-long-for-the/column/"
	locks := []*model.LockedFile{
		{PID: 110, Process: "beta", Type: "POSIX", Mode: "WRITE", Path: path + "beta.lock"},
		{PID: 120, Process: "gamma", Type: "POSIX", Mode: "WRITE", Path: path + "gamma.lock"},
	}
	m, _ = step(t, m, lockListMsg{locks: slices.Clone(locks)})
	m.lockTable.SetCursor(1)
	m, _ = step(t, m, lockListMsg{locks: append([]*model.LockedFile{{PID: 105, Process: "alpha-with-a-long-name", Type: "POSIX", Mode: "WRITE", Path: path + "alpha.lock"}}, locks...)})
	if got := m.filteredLocks[m.lockTable.Cursor()].PID; got != 120 {
		t.Errorf("the lock of PID %d is selected, want 120", got)
	}

	// A wider window shows more of a path at once.
	before := m.lockTable.Rows()[0][4]
	m, _ = step(t, m, tea.WindowSizeMsg{Width: 200, Height: 30})
	if got := m.lockTable.Rows()[0][4]; len(got) <= len(before) {
		t.Errorf("the path is %q in a wider window, was %q", got, before)
	}
	if got := m.filteredLocks[m.lockTable.Cursor()].PID; got != 120 {
		t.Errorf("after resizing the lock of PID %d is selected, want 120", got)
	}
}
