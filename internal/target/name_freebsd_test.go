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
