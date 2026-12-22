//go:build freebsd

package target

import (
	"strings"
	"testing"
)

// ownPSListed returns the PID of the ps psNameRows ran, if its rows list it.
// The kernel's process table, which name lookups read first, runs no ps;
// psNameRows is the fallback. witr's ps is told apart from other programs'
// by its command line (argv[0] is ps's full path), and by having exited.
func ownPSListed(t *testing.T, _ int) int {
	t.Helper()
	rows, err := psNameRows()
	if err != nil {
		t.Skip(err)
	}
	for _, r := range rows {
		if strings.HasSuffix(r.args, "ps -axww -o pid -o comm -o args") && gone(r.pid) {
			return r.pid
		}
	}
	return 0
}

// --exact finds a long name by the 19 characters ps, top and pgrep show, as
// well as by the whole name; a shorter name only by itself.
func TestNameRowNamedExactly(t *testing.T) {
	long := nameRow{comm: "sleep-for-a-very-long-while", raw: "sleep-for-a-very-lo"}
	for name, want := range map[string]bool{
		"sleep-for-a-very-long-while": true,
		"sleep-for-a-very-lo":         true,
		"sleep-for-a-very-l":          false,
		"sleep":                       false,
	} {
		if got := long.namedExactly(name); got != want {
			t.Errorf("namedExactly(%q) = %v, want %v", name, got, want)
		}
	}
	short := nameRow{comm: "sshd", raw: "sshd"}
	if !short.namedExactly("sshd") || short.namedExactly("ssh") {
		t.Error("a short name matches only itself")
	}
}
