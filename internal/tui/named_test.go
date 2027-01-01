package tui

import (
	"slices"
	"strings"
	"testing"

	"charm.land/bubbles/v2/table"
	tea "charm.land/bubbletea/v2"

	"github.com/pranshuparmar/witr/internal/target"
	"github.com/pranshuparmar/witr/pkg/model"
)

// `witr -i <name>` opens on the process `witr <name>` explains, wherever the
// sort puts it.
func TestNamedProcess(t *testing.T) {
	list := []model.Process{ // by memory, as the list opens
		{PID: 12, PPID: 10, Command: "nginx", Cmdline: "nginx: worker process"},
		{PID: 30, PPID: 1, Command: "mynginx-exporter"},
		{PID: 10, PPID: 1, Command: "nginx", Cmdline: "nginx: master process"},
		{PID: 41, PPID: 40, Command: "node", Cmdline: "node /app/devserver"},
		{PID: 40, PPID: 1, Command: "sh", Cmdline: "sh -c devserver"},
		{PID: 1, PPID: 0, Command: "systemd"},
		{PID: 50, PPID: 1, Command: "npm exec vite", Cmdline: "npm exec vite"},
		{PID: 51, PPID: 50, Command: "sh", Cmdline: "sh -c vite"},
		{PID: 52, PPID: 51, Command: "node", Cmdline: "node /app/node_modules/.bin/vite"},
	}
	for name, want := range map[string]int{"vite": 52, "npm": 50, "nginx": 10, "NGINX": 10, "devserver": 41, "exporter": 30, "mynginx": 30, "nothing-has-this-name": 0} {
		pid, ok := namedProcess(list, list, name)
		if pid != want || ok != (want != 0) {
			t.Errorf("namedProcess(%q) = %d, %v, want %d", name, pid, ok, want)
		}
	}
}

// `witr -i <service>` opens on what the service runs, whatever that is called.
func TestNamedService(t *testing.T) {
	defer func(f func(func(string) bool) []target.Service) { services = f }(services)
	services = func(alike func(string) bool) (out []target.Service) {
		for _, s := range []target.Service{{Name: "web.shop", PIDs: []int{60}}, {Name: "web.gone", PIDs: []int{61}}} {
			if alike(s.Name) {
				out = append(out, s)
			}
		}
		return out
	}
	list := []model.Process{{PID: 1, Command: "init"}, {PID: 60, PPID: 1, Command: "gunicorn", Cmdline: "gunicorn app"}, {PID: 70, PPID: 1, Command: "queued"}}
	for name, want := range map[string]int{"web.shop": 60, "shop": 60, "queued": 70, "web.gone": 0, "70": 0} {
		if pid, _ := namedProcess(list, list, name); pid != want {
			t.Errorf("namedProcess(%q) = %d, want %d", name, pid, want)
		}
	}
}

// The shell witr runs from isn't what "bash" means, and what's further up is
// found by its own name only, as `witr <name>` has it.
func TestNamedProcessLeavesOutCallers(t *testing.T) {
	defer func(f func() (map[int]bool, map[int]bool)) { callers = f }(callers)
	callers = func() (skip, nameOnly map[int]bool) { return map[int]bool{100: true}, map[int]bool{90: true} }
	list := []model.Process{
		{PID: 90, PPID: 1, Command: "tmux", Cmdline: "tmux new witr shop"},
		{PID: 100, PPID: 90, Command: "bash", Cmdline: "bash"},
		{PID: 200, PPID: 1, Command: "bash", Cmdline: "bash"},
	}
	for name, want := range map[string]int{"bash": 200, "tmux": 90, "shop": 0} {
		if pid, _ := namedProcess(list, list, name); pid != want {
			t.Errorf("namedProcess(%q) = %d, want %d", name, pid, want)
		}
	}
}

// `witr -i <container>` opens on the container's program, as `witr
// <container>` explains it, though only its conmon has the name: the program
// is listed too, until the search is edited or the program exits.
func TestNamedContainerIsListed(t *testing.T) {
	conmon := model.Process{PID: 20, PPID: 1, Command: "conmon", Cmdline: "/usr/bin/conmon -c 8a9b -u 8a9b -n webshop", MemoryRSS: 1 << 30}
	program := model.Process{PID: 21, PPID: 20, Command: "sleep", Cmdline: "sleep 45"}
	mentions := model.Process{PID: 30, PPID: 1, Command: "vim", Cmdline: "vim webshop.txt"}
	other := model.Process{PID: 40, PPID: 1, Command: "bash", Cmdline: "bash"}
	pids := func(m MainModel) (out []int) {
		for _, p := range m.filtered {
			out = append(out, p.PID)
		}
		slices.Sort(out)
		return out
	}
	list := func(m MainModel, procs ...model.Process) MainModel {
		nm, _ := m.handleProcessList(processListMsg{processes: procs})
		return nm.(MainModel)
	}
	for _, exact := range []bool{false, true} {
		m, _ := step(t, InitialModel("test"), tea.WindowSizeMsg{Width: 160, Height: 40})
		m = m.withTargets([]model.Target{{Type: model.TargetName, Value: "webshop"}}, exact)
		want := []int{20, 21, 30}
		if exact {
			want = []int{20, 21}
		}
		for range 2 { // the first list and a refresh
			m = list(m, mentions, conmon, program, other)
			if got := pids(m); !slices.Equal(got, want) {
				t.Fatalf("exact %v: listed %v, want %v", exact, got, want)
			}
			if row := m.table.SelectedRow(); len(row) == 0 || strings.TrimSpace(row[0]) != "21" {
				t.Errorf("exact %v: selected %v, want the container's program", exact, row)
			}
		}
		m.input.Focus()
		edited, _ := m.editSearch(tea.PasteMsg{Content: "."})
		if got := pids(edited); !slices.Equal(got, []int{30}) {
			t.Errorf("exact %v: listed %v after an edit, want only what holds the new search", exact, got)
		}
		m = list(m, mentions, conmon, other)
		if m = list(m, mentions, conmon, program, other); slices.Contains(pids(m), 21) {
			t.Errorf("exact %v: a new process with the exited program's PID is listed", exact)
		}
	}
}

// On macOS a program goes by its file's and its app's name too, but a folder
// on its path is no name of it.
func TestNamedProcessByProgram(t *testing.T) {
	defer func(v bool) { programHasNames = v }(programHasNames)
	list := []model.Process{
		{PID: 20, PPID: 1, Command: "vim", Exe: "/usr/bin/vim", Cmdline: "vim editor.md"},
		{PID: 21, PPID: 1, Command: "Main", Exe: "/Applications/Editor.app/Contents/MacOS/Main", Cmdline: "Main"},
		{PID: 22, PPID: 1, Command: "copilot", Exe: "/app/node_modules/copilot", Cmdline: "/app/node_modules/copilot"},
		{PID: 23, PPID: 1, Command: "node", Exe: "/usr/bin/node", Cmdline: "node x.js"},
	}
	for has, want := range map[bool]int{true: 21, false: 20} {
		programHasNames = has
		if pid, ok := namedProcess(list, list, "editor"); !ok || pid != want {
			t.Errorf("a program's names count = %v: %d, %v, want %d", has, pid, ok, want)
		}
		if pid, _ := namedProcess(list, list, "node"); pid != 23 {
			t.Errorf("node = %d, want the process of that name", pid)
		}
		if pid, _ := namedProcess(list[:3], list, "node"); pid != 22 {
			t.Errorf("node, which only one mentions = %d, want that one", pid)
		}
	}
}

// With --exact an app's name finds its main program, when no program is called
// that itself, and comes before a command line that has the name.
func TestExactMatchApp(t *testing.T) {
	defer func(v bool) { programHasNames = v }(programHasNames)
	list := []model.Process{
		{PID: 20, PPID: 1, Command: "vim", Exe: "/usr/bin/vim", Cmdline: "vim editor"},
		{PID: 21, PPID: 1, Command: "Main", Exe: "/Applications/Editor.app/Contents/MacOS/Main", Cmdline: "Main"},
		{PID: 22, PPID: 21, Command: "tool", Exe: "/Applications/Editor.app/Contents/Resources/tool", Cmdline: "tool"},
		{PID: 23, PPID: 1, Command: "editor", Exe: "/usr/local/bin/editor", Cmdline: "editor x"},
	}
	for _, tc := range []struct {
		has  bool
		list []model.Process
		want []int
	}{
		{true, list, []int{23}},
		{true, list[:3], []int{21}},
		{true, list[:1], []int{20}},
		{false, list[:3], []int{20}},
	} {
		programHasNames = tc.has
		var got []int
		matches := exactMatch(tc.list, "Editor")
		for _, p := range tc.list {
			if matches(p) {
				got = append(got, p.PID)
			}
		}
		if !slices.Equal(got, tc.want) {
			t.Errorf("a program's names count = %v, among %d: %v, want %v", tc.has, len(tc.list), got, tc.want)
		}
	}
}

// A refresh keeps the selected row selected wherever it moved to. Of rows
// that are alike (a file open twice in one process) it keeps the same one,
// so the cursor doesn't jump to the first.
func TestSetRowsKeepingSelection(t *testing.T) {
	rows := func(names ...string) []table.Row {
		var out []table.Row
		for _, n := range names {
			out = append(out, table.Row{n})
		}
		return out
	}
	for _, tt := range []struct {
		name          string
		before, after []table.Row
		cursor, want  int
	}{
		{"nothing changed", rows("a", "b", "c"), rows("a", "b", "c"), 1, 1},
		{"a row above is new", rows("a", "b"), rows("z", "a", "b"), 1, 2},
		{"the selected row is gone", rows("a", "b", "c"), rows("a", "c"), 1, 1},
		{"the third of rows that are alike", rows("a", "b", "b", "b", "c"), rows("a", "b", "b", "b", "c"), 3, 3},
		{"alike rows that moved", rows("b", "b", "c"), rows("a", "b", "b", "c"), 1, 2},
		{"fewer alike rows than before", rows("a", "b", "b", "b"), rows("a", "b", "b", "c"), 3, 2},
	} {
		m := table.New(table.WithColumns([]table.Column{{Title: "Name", Width: 10}}), table.WithRows(tt.before), table.WithHeight(10))
		m.SetCursor(tt.cursor)
		setRowsKeepingSelection(&m, tt.after, rowKey)
		if m.Cursor() != tt.want {
			t.Errorf("%s: cursor %d, want %d", tt.name, m.Cursor(), tt.want)
		}
	}
}

// A new scan of the Locks tab keeps the selected lock selected among those of
// the same process and file, and the same one of two that are alike.
func TestLockScanKeepsTheSelectedLock(t *testing.T) {
	scan := func(rows ...string) lockListMsg {
		var msg lockListMsg
		for _, r := range rows {
			f := strings.Fields(r)
			msg.locks = append(msg.locks, &model.LockedFile{PID: 7, Process: "db", Path: f[0], Type: f[1], Mode: f[2]})
		}
		return msg
	}
	before := []string{"/a FLOCK W", "/a POSIX R", "/a POSIX W", "/b POSIX W", "/b POSIX W"}
	for i, lock := range before {
		m, _ := step(t, InitialModel("test"), tea.WindowSizeMsg{Width: 160, Height: 40})
		m.activeTab = tabLocks
		m, _ = step(t, m, scan(before...))
		m = pressArrow(t, m, tea.KeyDown, i)
		m, _ = step(t, m, scan(append([]string{"/a FLOCK R"}, before...)...))
		row := m.lockTable.SelectedRow()
		if got := strings.Join([]string{row[4], row[2], row[3]}, " "); m.lockTable.Cursor() != i+1 || got != lock {
			t.Errorf("row %d (%s): row %d (%s) is selected after a scan with a new first row", i, lock, m.lockTable.Cursor(), got)
		}
	}
}
