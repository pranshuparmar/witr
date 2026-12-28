//go:build darwin

package proc

import (
	"testing"

	"github.com/pranshuparmar/witr/pkg/model"
)

// Tests make up their PIDs, which must not be this machine's launchd's.
func init() { launchdAdopted = func(int) bool { return false } }

// What a launchd job starts stays in launchd's session, so only launchd's
// list of jobs tells its own children from the orphans it adopted.
func TestAdoptedByLaunchd(t *testing.T) {
	defer func(f func(int) bool) { launchdAdopted = f }(launchdAdopted)
	launchdAdopted = func(pid int) bool { return pid == 700 }
	launchd := model.Process{PID: 1, Command: "launchd", Session: 1}
	for _, tc := range []struct {
		name   string
		child  model.Process
		parent model.Process
		want   bool
	}{
		{"an orphan in launchd's session", model.Process{PID: 700, PPID: 1, Session: 1}, launchd, true},
		{"an orphan that leads its session", model.Process{PID: 700, PPID: 1, Session: 700}, launchd, true},
		{"a job", model.Process{PID: 701, PPID: 1, Session: 1, Service: "com.example.job"}, launchd, false},
		{"another program's child", model.Process{PID: 700, PPID: 600, Session: 1}, model.Process{PID: 600, Session: 1}, false},
		{"launchd's state unknown", model.Process{PID: 702, PPID: 1, Session: 1}, launchd, false},
	} {
		if got := adopted(tc.child, tc.parent); got != tc.want {
			t.Errorf("%s: adopted = %v, want %v", tc.name, got, tc.want)
		}
	}
}
