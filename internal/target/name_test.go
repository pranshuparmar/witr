//go:build linux || darwin || freebsd

package target

import (
	"os"
	"slices"
	"strconv"
	"testing"
)

// Among real processes the one of that name comes first, before one whose
// name has it as a word, whichever started first.
func TestFindNameClosestFirst(t *testing.T) {
	dir := t.TempDir()
	name := "witrfind" + strconv.Itoa(os.Getpid())
	word := startNamed(t, dir, name+"-agent")
	exact := startNamed(t, dir, name)
	pids := resolveUntil(name, false, func(p []int) bool {
		return slices.Contains(p, exact.Process.Pid) && slices.Contains(p, word.Process.Pid)
	})
	if i, j := slices.Index(pids, exact.Process.Pid), slices.Index(pids, word.Process.Pid); i != 0 || j < 1 {
		t.Errorf("ResolveName = %v, want %d before %d", pids, exact.Process.Pid, word.Process.Pid)
	}
	found, err := FindName(name)
	if err != nil || len(found) < 2 || found[0] != (Found{exact.Process.Pid, IsName}) || found[1] != (Found{word.Process.Pid, NameWord}) {
		t.Errorf("FindName = %v, %v", found, err)
	}
}
