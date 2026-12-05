//go:build fixtures

package main

import (
	"slices"
	"testing"
)

func testMachine(procs ...proc) *machine {
	m := &machine{w: world{Processes: procs}, byPID: map[int]proc{}, cwd: "/home/u"}
	for _, p := range procs {
		m.byPID[p.PID] = p
	}
	return m
}

// Names are matched first, command lines only when no process has the name,
// as witr and the playground do; --exact matches a whole argument or any
// path segment of one.
func TestResolveName(t *testing.T) {
	m := testMachine(
		proc{PID: 10, Command: "nginx", Cmdline: "nginx: master"},
		proc{PID: 11, Command: "tail", Cmdline: "tail -f /var/log/nginx/access.log"},
		proc{PID: 12, Command: "python3", Cmdline: "python3 /srv/app/main.py"},
	)
	for _, c := range []struct {
		name  string
		exact bool
		want  []int
	}{
		{"nginx", false, []int{10}},   // name before command line
		{"main.py", false, []int{12}}, // command line when no name
		{"main.py", true, []int{12}},  // last path segment
		{"app", true, []int{12}},      // any path segment
		{"ap", true, nil},             // not part of a segment
	} {
		got, _ := m.resolveName(c.name, c.exact)
		if !slices.Equal(got, c.want) {
			t.Errorf("resolveName(%q, %v) = %v, want %v", c.name, c.exact, got, c.want)
		}
	}
}

// A file is looked up as an absolute path, against the working directory.
func TestResolveFile(t *testing.T) {
	m := testMachine(proc{PID: 7, Command: "git", LockedFiles: []string{"/home/u/repo/.git/index.lock (WRITE)"}})
	if got, err := m.resolveFile("repo/./.git/../.git/index.lock"); err != nil || !slices.Equal(got, []int{7}) {
		t.Errorf("relative path = %v, %v; want [7]", got, err)
	}
	if _, err := m.resolveFile("/nowhere"); err == nil || err.Error() != "file /nowhere does not exist" {
		t.Errorf("missing file error = %v", err)
	}
}
