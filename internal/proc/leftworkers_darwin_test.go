package proc

import (
	"reflect"
	"testing"

	"github.com/pranshuparmar/witr/pkg/model"
)

func TestGroupListeners(t *testing.T) {
	socks := parseLsofSockets("p11\nf3\nd0x1a\nPTCP\nn127.0.0.1:8080\nTST=LISTEN\nf4\nd0x1b\nPTCP\nn*:8081\nTST=LISTEN\n" +
		"f5\nd0x2a\nPUDP\nn10.0.0.1:53->10.0.0.2:53\nf6\nPUDP\nn*:5353\nf7\nd0x3a\nPTCP\nn127.0.0.1:8080->127.0.0.1:9\nTST=ESTABLISHED\n" +
		"p12\nf3\nd0x1a\nPTCP\nn127.0.0.1:8080\nTST=LISTEN\nf5\nd0x1a\nPTCP\nn127.0.0.1:8080\nTST=LISTEN\nf6\nd0x2b\nPUDP\nn*:5353\n" +
		"p13\nf3\nd0x1c\nPTCP\nn127.0.0.1:8080\nTST=LISTEN\n")
	want := map[string][]int{"0x1a": {11, 12}, "0x1b": {11}, "0x1c": {13}, "0x2b": {12}}
	if got := groupListeners(socks); !reflect.DeepEqual(got, want) {
		t.Errorf("sockets = %v, want %v", got, want)
	}
}

// Many of launchd's own programs have the same name (distnoted runs once per
// user and session), and none of them is another's worker.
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
