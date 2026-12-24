package proc

import (
	"reflect"
	"testing"

	"github.com/pranshuparmar/witr/pkg/model"
)

func TestAddListeners(t *testing.T) {
	sockets := make(map[string][]int)
	addListeners(sockets, "-iTCP", "p11\nf3\nd0x1a\nn127.0.0.1:8080\nf4\nd0x1b\nn*:8081\np12\nf3\nd0x1a\nn127.0.0.1:8080\np13\nf3\nd0x1c\nn127.0.0.1:8080\n")
	addListeners(sockets, "-iUDP", "p11\nf5\nd0x2a\nn10.0.0.1:53->10.0.0.2:53\nf6\nn*:5353\np12\nf6\nd0x1a\nn*:5353\n")
	want := map[string][]int{"-iTCP 0x1a": {11, 12}, "-iTCP 0x1b": {11}, "-iTCP 0x1c": {13}, "-iUDP 0x1a": {12}}
	if !reflect.DeepEqual(sockets, want) {
		t.Errorf("sockets = %v, want %v", sockets, want)
	}
}

// Many of launchd's own programs have the same name (distnoted runs once per
// user and session), and lsof takes too long to ask about each of them.
func TestMarkLeftWorkersSkipsLaunchdsOwn(t *testing.T) {
	defer func(l func() ([]model.Process, error), h func(model.Process, []int) ([]int, []int), f func(p, parent model.Process, siblings []int) bool) {
		allProcesses, listenerHolders, forkedApart = l, h, f
	}(allProcesses, listenerHolders, forkedApart)
	allProcesses = func() ([]model.Process, error) {
		return []model.Process{{PID: 11, PPID: 1, Command: "distnoted"}, {PID: 12, PPID: 1, Command: "distnoted"}}, nil
	}
	asked := 0
	listenerHolders = func(model.Process, []int) (holders, unknown []int) {
		asked++
		return []int{12}, nil
	}
	for _, forked := range []bool{false, true} {
		asked = 0
		forkedApart = func(_, _ model.Process, _ []int) bool { return forked }
		chain := []model.Process{{PID: 1, Command: "launchd", Cmdline: "/sbin/launchd", Session: 1}, {PID: 11, PPID: 1, Command: "distnoted", Session: 1}}
		markLeftWorkers(chain)
		if (asked > 0) != forked || chain[1].ParentExited != forked {
			t.Errorf("forked by another program %v: asked for sockets %d times, ParentExited %v", forked, asked, chain[1].ParentExited)
		}
	}
}
