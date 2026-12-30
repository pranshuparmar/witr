//go:build !windows

package proc

import (
	"slices"
	"testing"

	"github.com/pranshuparmar/witr/internal/batch"
	"github.com/pranshuparmar/witr/pkg/model"
)

func TestMarkLeftWorkers(t *testing.T) {
	defer func(l func() ([]model.Process, error), h func(model.Process, []int) ([]int, []int), f func(p, parent model.Process, siblings []int) bool) {
		allProcesses, listenerHolders, forkedApart = l, h, f
	}(allProcesses, listenerHolders, forkedApart)
	// Of these PID 1s, only launchd is known not to have forked the workers.
	forkedApart = func(_, parent model.Process, _ []int) bool { return parent.Cmdline == "/sbin/launchd" }

	// Two nginx workers, 11 and 12, below PID 1. holders are the processes
	// with the workers' listener open.
	for _, tt := range []struct {
		name     string
		pid1     string
		session  int // the workers'
		orphaned bool
		holders  []int
		unknown  []int
		exited   bool
		left     int
	}{
		{"init, which adopted them", "/sbin/init", 9, true, []int{12}, nil, true, 1},
		{"init, which adopted two daemons", "/sbin/init", 9, true, nil, nil, true, 0},
		{"a shell in their session", "sh -c nginx & wait", 1, false, []int{12}, nil, true, 1},
		{"a script in their session", "/bin/bash /entrypoint.sh", 1, false, []int{12}, nil, true, 1},
		{"a login shell", "-sh", 1, false, []int{12}, nil, true, 1},
		{"tini", "/sbin/tini -- /start.sh", 1, false, []int{12}, nil, true, 1},
		{"supervisord", "/usr/bin/python3 /usr/bin/supervisord -n", 1, false, []int{12}, nil, true, 1},
		{"supervisord's fcgi-program", "/usr/bin/python3 /usr/bin/supervisord -n", 1, false, []int{1, 12}, nil, false, 0},
		{"PID 1's sockets can't be read", "/sbin/tini -- /start.sh", 1, false, []int{12}, []int{1}, false, 0},
		{"a script that ends in sleep", "sleep infinity", 1, false, []int{12}, nil, true, 1},
		{"a server of its own", "/usr/bin/python3 /srv/app.py", 1, false, []int{12}, nil, false, 0},
		{"launchd, in whose session a job runs", "/sbin/launchd", 1, false, []int{12}, nil, true, 1},
		{"launchd, two jobs' programs", "/sbin/launchd", 1, false, nil, nil, false, 0},
		{"two programs with a socket each", "sh /entrypoint.sh", 1, false, nil, nil, false, 0},
		{"a program started on its own", "sh /entrypoint.sh", 11, false, []int{12}, nil, false, 0},
		// 12 leads the session: it can be what started 11.
		{"what started it may be running", "/sbin/init", 12, true, []int{12}, nil, true, 0},
		// The chain goes up through the leader of their session, 9, and not
		// the PID 1 that adopted them.
		{"traced to their session's leader", "", 9, true, []int{12}, nil, true, 1},
	} {
		chain := []model.Process{
			{PID: 1, Command: "pid1", Cmdline: tt.pid1, Session: 1},
			{PID: 11, PPID: 1, Command: "nginx", Session: tt.session, ParentExited: tt.orphaned},
		}
		if tt.pid1 == "" {
			chain[0] = model.Process{PID: 9, Command: "bash", Cmdline: "-bash", Session: 9}
			chain[1].SessionLeader = 9
		}
		allProcesses = func() ([]model.Process, error) {
			return []model.Process{
				{PID: 1, Command: "pid1"}, {PID: 11, PPID: 1, Command: "nginx"}, {PID: 12, PPID: 1, Command: "nginx"},
				{PID: 13, PPID: 1, Command: "sleep"}, {PID: 14, PPID: 13, Command: "nginx"},
			}, nil
		}
		listenerHolders = func(p model.Process, pids []int) (holders, unknown []int) {
			if slices.Contains(pids, 13) || slices.Contains(pids, 14) || slices.Contains(pids, p.PID) {
				t.Errorf("%s: asked about %v", tt.name, pids)
			}
			for _, pid := range pids {
				if slices.Contains(tt.unknown, pid) {
					unknown = append(unknown, pid)
				} else if slices.Contains(tt.holders, pid) {
					holders = append(holders, pid)
				}
			}
			return holders, unknown
		}
		markLeftWorkers(chain)
		if p := chain[1]; p.ParentExited != tt.exited || p.LeftWorkers != tt.left {
			t.Errorf("%s: ParentExited %v, LeftWorkers %d, want %v, %d", tt.name, p.ParentExited, p.LeftWorkers, tt.exited, tt.left)
		}
	}
}

// Where witr can't read PID 1, the chain starts at the worker it adopted.
func TestMarkLeftWorkersBelowHiddenInit(t *testing.T) {
	defer func(l func() ([]model.Process, error), h func(model.Process, []int) ([]int, []int)) {
		allProcesses, listenerHolders = l, h
	}(allProcesses, listenerHolders)
	allProcesses = func() ([]model.Process, error) {
		return []model.Process{{PID: 11, PPID: 1, Command: "nginx"}, {PID: 12, PPID: 1, Command: "nginx"}}, nil
	}
	listenerHolders = func(model.Process, []int) (holders, unknown []int) { return []int{12}, []int{1} }
	for _, tt := range []struct {
		ppid     int
		orphaned bool
		left     int
	}{{1, true, 1}, {1, false, 0}, {9, true, 0}} {
		chain := []model.Process{{PID: 11, PPID: tt.ppid, Command: "nginx", Session: 9, ParentExited: tt.orphaned}}
		markLeftWorkers(chain)
		if p := chain[0]; p.ParentExited != tt.orphaned || p.LeftWorkers != tt.left {
			t.Errorf("parent %d, orphaned %v: ParentExited %v, LeftWorkers %d, want %d", tt.ppid, tt.orphaned, p.ParentExited, p.LeftWorkers, tt.left)
		}
	}
}

// In a run, the sockets of one killed server's workers are asked for once,
// however many of the processes explained are below it.
func TestLeftWorkersAskOnceInARun(t *testing.T) {
	defer func(l func() ([]model.Process, error), h func(model.Process, []int) ([]int, []int)) {
		allProcesses, listenerHolders = l, h
	}(allProcesses, listenerHolders)
	allProcesses = func() ([]model.Process, error) {
		return []model.Process{{PID: 11, PPID: 1, Command: "nginx"}, {PID: 12, PPID: 1, Command: "nginx"}, {PID: 13, PPID: 1, Command: "nginx"}}, nil
	}
	asked := 0
	listenerHolders = func(model.Process, []int) (holders, unknown []int) {
		asked++
		return []int{1, 12, 13}, nil
	}
	mark := func() {
		t.Helper()
		for _, below := range []int{21, 22, 23} {
			chain := []model.Process{{PID: 11, PPID: 1, Command: "nginx", Session: 9, ParentExited: true}, {PID: below, PPID: 11, Command: "helper", Session: 9}}
			if markLeftWorkers(chain); chain[0].LeftWorkers != 2 {
				t.Errorf("LeftWorkers above %d = %d, want 2", below, chain[0].LeftWorkers)
			}
		}
	}
	end := batch.Begin()
	mark()
	end()
	if asked != 1 {
		t.Errorf("a run asked %d times, want once", asked)
	}
	if mark(); asked != 4 {
		t.Errorf("lookups of their own asked %d times, want 3", asked-1)
	}
}
