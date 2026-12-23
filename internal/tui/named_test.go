package tui

import (
	"testing"

	"charm.land/bubbles/v2/table"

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
	}
	for name, want := range map[string]int{"nginx": 10, "NGINX": 10, "devserver": 41, "exporter": 30, "nothing-has-this-name": 0} {
		pid, ok := namedProcess(list, list, name)
		if pid != want || ok != (want != 0) {
			t.Errorf("namedProcess(%q) = %d, %v, want %d", name, pid, ok, want)
		}
	}
}

// macOS's ps calls a program by its whole path, which `witr <name>` matches
// too, before any command line; elsewhere only the program's own name counts.
func TestNamedProcessByPath(t *testing.T) {
	defer func(v bool) { pathIsName = v }(pathIsName)
	list := []model.Process{
		{PID: 20, PPID: 1, Command: "vim", Exe: "/usr/bin/vim", Cmdline: "vim node.md"},
		{PID: 21, PPID: 1, Command: "npm", Exe: "/opt/homebrew/Cellar/node/25.2/bin/npm", Cmdline: "npm start"},
	}
	for path, want := range map[bool]int{true: 21, false: 20} {
		pathIsName = path
		if pid, ok := namedProcess(list, list, "node"); !ok || pid != want {
			t.Errorf("a path counting as a name = %v: %d, %v, want %d", path, pid, ok, want)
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
