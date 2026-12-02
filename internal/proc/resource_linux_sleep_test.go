//go:build linux

package proc

import (
	"os"
	"testing"
)

func TestPreventsSleep(t *testing.T) {
	inhibitors := []inhibitor{
		{What: "sleep", Who: "systemd-inhibit", PID: 100},
		{What: "handle-lid-switch", Who: "lidd", PID: 300},
	}
	parents := map[int][2]any{
		101: {100, "systemd-inhibit"}, // the command systemd-inhibit runs
		102: {100, "bash"},            // a parent with another name
		301: {300, "systemd-inhibit"}, // its lock isn't about sleep
		400: {1, "systemd"},
	}
	parent := func(pid int) (int, string) {
		p, ok := parents[pid]
		if !ok {
			return 0, ""
		}
		return p[0].(int), p[1].(string)
	}
	for pid, want := range map[int]bool{100: true, 101: true, 102: false, 300: false, 301: false, 400: false, 999: false} {
		if got := preventsSleep(pid, inhibitors, parent); got != want {
			t.Errorf("preventsSleep(%d) = %v, want %v", pid, got, want)
		}
	}
}

func TestParentOf(t *testing.T) {
	ppid, comm := parentOf(os.Getpid())
	if ppid != os.Getppid() || comm == "" {
		t.Errorf("parentOf(self) = %d, %q; want %d and a name", ppid, comm, os.Getppid())
	}
	if ppid, _ := parentOf(-1); ppid != 0 {
		t.Errorf("parentOf(-1) = %d, want 0", ppid)
	}
}
