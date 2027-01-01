package pipeline

import (
	"errors"
	"fmt"
	"os/user"
	"reflect"
	"runtime"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/pranshuparmar/witr/internal/snapshot"
	"github.com/pranshuparmar/witr/internal/sysbin"
	"github.com/pranshuparmar/witr/pkg/model"
)

// fakeSystem replaces AnalyzeAll's live lookups with a fixed process list.
type fakeSystem struct {
	list       []model.Process
	unreadable map[int]bool // analysis fails, process still there
	exited     map[int]bool // analysis fails, process gone
	results    map[int]model.Result
	inside     map[string][]int // container ID → its PIDs
	prefetched *[][]int         // the PIDs each prefetch asked for
	started    map[int]time.Time
}

func (f fakeSystem) install(t *testing.T) {
	t.Helper()
	oldList, oldAnalyze, oldContainers, oldGone, oldPrefetch, oldLookup, oldStarted, oldOrphans, oldOwn := listAll, analyze, containerProcesses, gone, prefetch, lookupUser, startedAt, orphansKeepParentPID, ownPID
	t.Cleanup(func() {
		listAll, analyze, containerProcesses, gone, prefetch, lookupUser, startedAt, orphansKeepParentPID, ownPID = oldList, oldAnalyze, oldContainers, oldGone, oldPrefetch, oldLookup, oldStarted, oldOrphans, oldOwn
	})
	startedAt = func(pid int) time.Time { return f.started[pid] }
	ownPID = func() int { return witrPID }
	// As on Windows, where a reused parent PID can make a process look like
	// witr's; TestAnalyzeAllLeavesOutWitrsDescendantsByPPID covers the rest.
	orphansKeepParentPID = true
	// The system's users: those the processes run as, and one with none.
	lookupUser = func(name string) error {
		if slices.Contains([]string{"root", "www-data", "dev", "daemon"}, name) {
			return nil
		}
		return user.UnknownUserError(name)
	}
	prefetch = func(pids []int, verbose bool) { *f.prefetched = append(*f.prefetched, pids) }

	listAll = func() ([]model.Process, error) { return f.list, nil }
	analyze = func(cfg AnalyzeConfig) (model.Result, error) {
		switch {
		case f.unreadable[cfg.PID]:
			return model.Result{}, fmt.Errorf("process %d exists but can't be read (insufficient permissions)", cfg.PID)
		case f.exited[cfg.PID]:
			return model.Result{}, fmt.Errorf("process %d does not exist", cfg.PID)
		}
		r := f.results[cfg.PID]
		r.Target = cfg.Target
		return r, nil
	}
	containerProcesses = func(m *model.ContainerMatch, pids []int) []int {
		var in []int
		for _, pid := range f.inside[m.ID] {
			if slices.Contains(pids, pid) {
				in = append(in, pid)
			}
		}
		return in
	}
	gone = func(pid int) bool { return f.exited[pid] }
}

// witrPID is witr's own in a fakeSystem: this test's could be one of the others.
const witrPID = 900

func newFake() fakeSystem {
	f := fakeSystem{results: map[int]model.Result{}, unreadable: map[int]bool{}, exited: map[int]bool{}, inside: map[string][]int{}, prefetched: &[][]int{}, started: map[int]time.Time{}}
	add := func(pid, ppid int, cmd, user string, src model.SourceType, chain ...int) {
		p := model.Process{PID: pid, PPID: ppid, Command: cmd, User: user}
		f.list = append(f.list, p)
		var ancestry []model.Process
		for _, a := range chain {
			ancestry = append(ancestry, model.Process{PID: a})
		}
		f.results[pid] = model.Result{Process: p, Ancestry: append(ancestry, p), Source: model.Source{Type: src}}
	}
	add(1, 0, "systemd", "root", model.SourceSystemd)
	add(100, 1, "nginx", "root", model.SourceSystemd, 1)
	add(101, 100, "nginx", "www-data", model.SourceSystemd, 1, 100)
	add(200, 1, "sshd", "root", model.SourceSystemd, 1)
	add(300, 200, "bash", "dev", model.SourceShell, 1, 200)
	add(witrPID, 300, "witr", "dev", model.SourceShell, 1, 200, 300)
	add(999999, witrPID, "conhost", "dev", model.SourceShell, 1, 200, 300, witrPID)
	now := time.Now()
	f.started[witrPID] = now
	f.started[999999] = now.Add(time.Millisecond)
	return f
}

func pids(snap model.Snapshot) []int {
	var out []int
	for _, r := range snap.Results {
		out = append(out, r.Process.PID)
	}
	return out
}

// witr and what it started (on Windows, its console host) are left out.
func TestAnalyzeAllExplainsEveryProcessButItself(t *testing.T) {
	f := newFake()
	f.unreadable[200] = true
	f.exited[100] = true
	f.install(t)

	var started bool
	var streamed []int
	snap, targeted, err := AnalyzeAll(AllConfig{
		OnStart: func(s model.Snapshot) {
			started = s.Hostname != "" && !s.CapturedAt.IsZero() && len(streamed) == 0
		},
		OnResult: func(r model.Result) { streamed = append(streamed, r.Process.PID) },
	})
	if err != nil {
		t.Fatal(err)
	}
	if want := []int{1, 101, 300}; !reflect.DeepEqual(pids(snap), want) {
		t.Errorf("results = %v, want %v (no exited process, no witr)", pids(snap), want)
	}
	if !reflect.DeepEqual(streamed, pids(snap)) || !started {
		t.Errorf("OnStart should come first and OnResult stream each result in order: %v", streamed)
	}
	if snap.Total != 5 || len(targeted) != 4 {
		t.Errorf("total = %d, targeted = %v, want 5 and all but the one that exited", snap.Total, targeted)
	}
	want := []model.SnapshotError{{PID: 200, Command: "sshd", Error: "process 200 exists but can't be read (insufficient permissions)"}}
	if !reflect.DeepEqual(snap.Errors, want) {
		t.Errorf("errors = %+v, want %+v", snap.Errors, want)
	}
	if snap.Results[0].Target != (model.Target{Type: model.TargetPID, Value: "1"}) {
		t.Errorf("each result should be targeted by its PID, like --pid: %+v", snap.Results[0].Target)
	}
}

// Windows doesn't re-parent orphans: explorer.exe keeps the PID of its
// long-gone parent, which witr may now have. Explorer started before witr, so
// it and everything under it stay in the run; what witr started (its console
// host) and what that started are left out.
// Where an orphan is re-parented, a listed descendant of witr is witr's own,
// and no start time is read to tell.
func TestAnalyzeAllLeavesOutWitrsDescendantsByPPID(t *testing.T) {
	f := newFake()
	for _, p := range []model.Process{{PID: 5000, PPID: witrPID, Command: "ps"}, {PID: 5001, PPID: 5000, Command: "sh"}} {
		f.list = append(f.list, p)
		f.results[p.PID] = model.Result{Process: p}
	}
	f.install(t)
	orphansKeepParentPID = false
	read := 0
	startedAt = func(int) time.Time { read++; return time.Time{} }

	snap, _, err := AnalyzeAll(AllConfig{})
	if err != nil {
		t.Fatal(err)
	}
	if want := []int{1, 100, 101, 200, 300}; !reflect.DeepEqual(pids(snap), want) {
		t.Errorf("results = %v, want %v (witr's descendants out)", pids(snap), want)
	}
	if read != 0 {
		t.Errorf("%d start times read; none are needed", read)
	}
}

func TestAnalyzeAllKeepsAnOlderProcessOnWitrsPID(t *testing.T) {
	f := newFake()
	add := func(pid, ppid int, cmd string) {
		p := model.Process{PID: pid, PPID: ppid, Command: cmd, User: "dev"}
		f.list = append(f.list, p)
		f.results[pid] = model.Result{Process: p}
	}
	add(5000, witrPID, "explorer.exe")
	add(5001, 5000, "chrome.exe")
	add(999998, 999999, "conhost-child")
	now := time.Now()
	f.started[witrPID] = now
	f.started[5000] = now.Add(-48 * time.Hour)
	f.started[5001] = now.Add(time.Second) // started during the run, still explorer's
	f.started[999999] = now.Add(time.Millisecond)
	f.started[999998] = now.Add(2 * time.Millisecond)
	f.install(t)

	snap, _, err := AnalyzeAll(AllConfig{})
	if err != nil {
		t.Fatal(err)
	}
	if want := []int{1, 100, 101, 200, 300, 5000, 5001}; !reflect.DeepEqual(pids(snap), want) {
		t.Errorf("results = %v, want %v (explorer and its tree in, witr's own out)", pids(snap), want)
	}

	// witr can read what it started, so a start time that can't be read
	// isn't witr's: it stays in the run, unless the process has exited, as a
	// child of witr's that ended since the listing may have.
	delete(f.started, 5000)
	snap, _, _ = AnalyzeAll(AllConfig{})
	if want := []int{1, 100, 101, 200, 300, 5000, 5001}; !reflect.DeepEqual(pids(snap), want) {
		t.Errorf("unknown start: results = %v, want %v", pids(snap), want)
	}
	delete(f.started, 999999)
	f.exited[999999] = true
	snap, _, _ = AnalyzeAll(AllConfig{})
	if want := []int{1, 100, 101, 200, 300, 5000, 5001}; !reflect.DeepEqual(pids(snap), want) {
		t.Errorf("exited child of witr: results = %v, want %v (what it started still witr's)", pids(snap), want)
	}
}

// Windows session processes (csrss.exe, wininit.exe, winlogon.exe) name an
// smss.exe instance that exited at boot as their parent, and without
// elevation their start times can't be read. When witr's PID reuses that
// instance's, they and everything under them (services.exe and every service)
// stay in the run.
func TestAnalyzeAllKeepsSessionProcessesOnAReusedLauncherPID(t *testing.T) {
	f := newFake()
	add := func(pid, ppid int, cmd string) {
		p := model.Process{PID: pid, PPID: ppid, Command: cmd, User: `NT AUTHORITY\SYSTEM`}
		f.list = append(f.list, p)
		f.results[pid] = model.Result{Process: p}
	}
	add(600, witrPID, "csrss.exe")
	add(604, witrPID, "wininit.exe")
	add(700, 604, "services.exe")
	add(800, 700, "svchost.exe")
	f.install(t)

	snap, _, err := AnalyzeAll(AllConfig{})
	if err != nil {
		t.Fatal(err)
	}
	if want := []int{1, 100, 101, 200, 300, 600, 604, 700, 800}; !reflect.DeepEqual(pids(snap), want) {
		t.Errorf("results = %v, want %v (the session processes and their trees in)", pids(snap), want)
	}
}

// A process whose exited parent's PID now belongs to one of witr's own (its
// conhost.exe reusing userinit.exe's) started before it, so it isn't witr's:
// explorer.exe and everything under it stay in the run, even what explorer
// started after witr did.
func TestAnalyzeAllKeepsAProcessOnTheReusedPIDOfWitrsChild(t *testing.T) {
	f := newFake()
	add := func(pid, ppid int, cmd string) {
		p := model.Process{PID: pid, PPID: ppid, Command: cmd, User: "dev"}
		f.list = append(f.list, p)
		f.results[pid] = model.Result{Process: p}
	}
	add(5000, 999999, "explorer.exe")
	add(5001, 5000, "chrome.exe")
	add(5002, 5001, "chrome.exe")
	now := f.started[witrPID]
	f.started[5000] = now.Add(-48 * time.Hour)
	f.started[5001] = now.Add(-47 * time.Hour)
	f.started[5002] = now.Add(time.Second)
	f.install(t)

	snap, _, err := AnalyzeAll(AllConfig{})
	if err != nil {
		t.Fatal(err)
	}
	if want := []int{1, 100, 101, 200, 300, 5000, 5001, 5002}; !reflect.DeepEqual(pids(snap), want) {
		t.Errorf("results = %v, want %v (explorer and its tree in, witr's conhost out)", pids(snap), want)
	}
}

func TestAnalyzeAllFilters(t *testing.T) {
	f := newFake()
	f.inside["c1"] = []int{100, 101}
	f.install(t)

	cases := []struct {
		name         string
		cfg          AllConfig
		want         []int
		wantTargeted int
	}{
		{"only these", AllConfig{Only: map[int]bool{100: true, 300: true}}, []int{100, 300}, 2},
		{"container", AllConfig{Containers: inContainer(&model.ContainerMatch{ID: "c1", Name: "web"})}, []int{100, 101}, 2},
		{"targets combine", AllConfig{Only: map[int]bool{300: true}, Containers: inContainer(&model.ContainerMatch{ID: "c1"})}, []int{100, 101, 300}, 3},
		{"user", AllConfig{Filter: snapshot.Filter{Users: []string{"root"}}}, []int{1, 100, 200}, 5},
		{"source", AllConfig{Filter: snapshot.Filter{Sources: []model.SourceType{model.SourceShell}}}, []int{300}, 5},
		{"parent", AllConfig{Filter: snapshot.Filter{Parents: []int{100}}}, []int{101}, 5},
		{"target and other filters", AllConfig{Only: map[int]bool{100: true, 101: true}, Filter: snapshot.Filter{Users: []string{"dev"}}}, nil, 2},
	}
	for _, tc := range cases {
		snap, targeted, err := AnalyzeAll(tc.cfg)
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(pids(snap), tc.want) || len(targeted) != tc.wantTargeted {
			t.Errorf("%s: got %v (targeted %v), want %v (targeted %d)", tc.name, pids(snap), targeted, tc.want, tc.wantTargeted)
		}
	}
}

func TestAnalyzeAllContainerWithNothingVisible(t *testing.T) {
	newFake().install(t)
	defer func(os string) { hostOS = os }(hostOS)
	hostOS = "linux"
	snap, targeted, _ := AnalyzeAll(AllConfig{Containers: inContainer(&model.ContainerMatch{ID: "gone", Name: "db"})})
	db := model.Target{Type: model.TargetContainer, Value: "db"}
	want := model.SnapshotError{Target: &db, Error: "container db has no process visible from here; witr --container db shows the container"}
	if len(targeted) != 0 || len(snap.Results) != 0 || len(snap.Errors) != 1 || !reflect.DeepEqual(snap.Errors[0], want) {
		t.Errorf("a container with no visible process should be an error entry pointing to witr --container: %+v", snap.Errors)
	}

	// Found through the port it publishes: the error names the port.
	port := model.Target{Type: model.TargetPort, Value: "6379"}
	snap, _, _ = AnalyzeAll(AllConfig{Containers: []ContainerTarget{{Match: &model.ContainerMatch{ID: "gone", Name: "redis"}, Target: port}}})
	want = model.SnapshotError{Target: &port, Error: "port 6379 is published by container redis, whose processes aren't visible from here; witr --port 6379 shows the container"}
	if len(snap.Errors) != 1 || !reflect.DeepEqual(snap.Errors[0], want) {
		t.Errorf("errors = %+v, want %+v", snap.Errors, want)
	}

	// A runtime that reports no name: the container goes by its short ID.
	id := strings.Repeat("ab", 32)
	snap, _, _ = AnalyzeAll(AllConfig{Containers: inContainer(&model.ContainerMatch{ID: id})})
	if len(snap.Errors) != 1 || snap.Errors[0].Error != "container abababababab has no process visible from here; witr --container abababababab shows the container" {
		t.Errorf("unnamed container: %+v", snap.Errors)
	}
}

// A target filter's processes that end before they are read count as not found,
// and a container says so when that goes for all of its own.
func TestAnalyzeAllTargetsThatEnded(t *testing.T) {
	db := model.Target{Type: model.TargetContainer, Value: "db"}
	for _, tt := range []struct {
		name     string
		exited   []int
		env      bool
		cfg      AllConfig
		targeted map[int]bool
		errs     []model.SnapshotError
	}{
		{"one of two", []int{100}, false, AllConfig{Only: map[int]bool{100: true, 300: true}}, map[int]bool{300: true}, nil},
		{"both", []int{100, 300}, false, AllConfig{Only: map[int]bool{100: true, 300: true}}, map[int]bool{}, nil},
		{"before the list was read", nil, false, AllConfig{Only: map[int]bool{5555: true}}, map[int]bool{}, nil},
		{"left out by another filter", nil, false, AllConfig{Only: map[int]bool{100: true}, Filter: snapshot.Filter{Users: []string{"dev"}}}, map[int]bool{100: true}, nil},
		{"a container's", []int{100, 101}, false, AllConfig{Containers: []ContainerTarget{{Match: &model.ContainerMatch{ID: "c1"}, Target: db}}}, map[int]bool{},
			[]model.SnapshotError{{Target: &db, Error: "the 2 processes that matched have ended since"}}},
		{"one of a container's", []int{101}, false, AllConfig{Containers: []ContainerTarget{{Match: &model.ContainerMatch{ID: "c1"}, Target: db}}}, map[int]bool{100: true}, nil},
		{"before its environment was read", nil, true, AllConfig{Env: true, Only: map[int]bool{300: true}}, map[int]bool{}, nil},
	} {
		f := newFake()
		f.inside["c1"] = []int{100, 101}
		for _, pid := range tt.exited {
			f.exited[pid] = true
		}
		f.install(t)
		if tt.env {
			r := f.results[300]
			r.Process.EnvUnreadable = true
			f.results[300] = r
			gone = func(pid int) bool { return pid == 300 }
		}
		snap, targeted, err := AnalyzeAll(tt.cfg)
		if err != nil || !reflect.DeepEqual(targeted, tt.targeted) || !reflect.DeepEqual(snap.Errors, tt.errs) {
			t.Errorf("%s: targeted %v, errors %+v, %v; want %v, %+v", tt.name, targeted, snap.Errors, err, tt.targeted, tt.errs)
		}
	}
}

// macOS and Windows tie no process to a container: the error says why.
func TestHiddenContainerSaysWhy(t *testing.T) {
	defer func(os string) { hostOS = os }(hostOS)
	db := ContainerTarget{Match: &model.ContainerMatch{ID: "x", Name: "db"}, Target: model.Target{Type: model.TargetContainer, Value: "db"}}
	redis := ContainerTarget{Match: &model.ContainerMatch{ID: "y", Name: "redis"}, Target: model.Target{Type: model.TargetPort, Value: "6379"}}
	for _, tc := range []struct {
		os, container, port string
	}{
		{"darwin",
			"container db runs in a virtual machine, as containers do on macOS, so its processes aren't visible from here; witr --container db shows the container",
			"port 6379 is published by container redis, which runs in a virtual machine, as containers do on macOS; witr --port 6379 shows the container"},
		{"windows",
			"container db has no process witr can tie to it on Windows (Linux containers run in a virtual machine there); witr --container db shows the container",
			"port 6379 is published by container redis, which has no process witr can tie to it on Windows (Linux containers run in a virtual machine there); witr --port 6379 shows the container"},
		{"freebsd",
			"container db has no process visible from here; witr --container db shows the container",
			"port 6379 is published by container redis, whose processes aren't visible from here; witr --port 6379 shows the container"},
	} {
		hostOS = tc.os
		if got := hiddenContainer(db).Error; got != tc.container {
			t.Errorf("%s container:\n got %q\nwant %q", tc.os, got, tc.container)
		}
		if got := hiddenContainer(redis).Error; got != tc.port {
			t.Errorf("%s port:\n got %q\nwant %q", tc.os, got, tc.port)
		}
	}
}

func inContainer(m *model.ContainerMatch) []ContainerTarget {
	return []ContainerTarget{{Match: m, Target: model.Target{Type: model.TargetContainer, Value: m.Name}}}
}

func TestAnalyzeAllEnvUnreadable(t *testing.T) {
	f := newFake()
	r := f.results[200]
	r.Process.EnvUnreadable = true
	f.results[200] = r
	f.install(t)

	snap, _, _ := AnalyzeAll(AllConfig{Env: true})
	if slices.Contains(pids(snap), 200) || len(snap.Errors) != 1 || snap.Errors[0].PID != 200 {
		t.Errorf("--env should list an unreadable environment as an error, got %v / %+v", pids(snap), snap.Errors)
	}
	snap, _, _ = AnalyzeAll(AllConfig{})
	if !slices.Contains(pids(snap), 200) {
		t.Error("without --env the environment doesn't matter")
	}

	// One that exited while it was read is skipped, like any process that
	// exits before its turn.
	r = f.results[300]
	r.Process.EnvUnreadable = true
	f.results[300] = r
	f.install(t)
	gone = func(pid int) bool { return pid == 300 }
	snap, _, _ = AnalyzeAll(AllConfig{Env: true})
	if slices.Contains(pids(snap), 300) || len(snap.Errors) != 1 || snap.Errors[0].PID != 200 {
		t.Errorf("--env should skip an environment that went with its process, got %v / %+v", pids(snap), snap.Errors)
	}
}

// An environment the system keeps from witr says why.
func TestAnalyzeAllEnvHidden(t *testing.T) {
	f := newFake()
	r := f.results[200]
	r.Process.EnvHidden = "Windows protects this process's memory, even from administrators"
	f.results[200] = r
	f.install(t)

	snap, _, _ := AnalyzeAll(AllConfig{Env: true})
	want := "can't read its environment (Windows protects this process's memory, even from administrators)"
	if slices.Contains(pids(snap), 200) || len(snap.Errors) != 1 || snap.Errors[0].Error != want {
		t.Errorf("--env should list a hidden environment as an error with its reason, got %v / %+v", pids(snap), snap.Errors)
	}
}

func TestAnalyzeAllListFailure(t *testing.T) {
	newFake().install(t)
	listAll = func() ([]model.Process, error) { return nil, errors.New("permission denied") }
	if _, _, err := AnalyzeAll(AllConfig{}); err == nil {
		t.Error("a process list that can't be read should fail the run")
	}
}

func TestDescends(t *testing.T) {
	defer func(f func(int) int) { sessionOf = f }(sessionOf)
	// 60 is in 20's session, and 61, which it started, too.
	sessionOf = func(pid int) int { return map[int]int{20: 20, 60: 20, 61: 20, 70: 77}[pid] }
	parents := map[int]int{1: 0, 10: 1, 20: 10, 30: 20, 40: 1, 60: 1, 61: 60, 70: 1}
	cases := []struct {
		pid  int
		of   []int
		want bool
	}{
		{30, []int{10}, true},
		{30, []int{1}, true},
		{30, []int{30}, false},
		{40, []int{10}, false},
		{99, []int{1}, false},
		{60, []int{20}, true},
		{61, []int{10}, true},
		{61, []int{40}, false},
		{70, []int{10}, false}, // its session's leader has exited
	}
	for _, tc := range cases {
		if got := descends(parents, tc.pid, tc.of); got != tc.want {
			t.Errorf("descends(%d, %v) = %v, want %v", tc.pid, tc.of, got, tc.want)
		}
	}
	if descends(map[int]int{5: 6, 6: 5}, 5, []int{9}) {
		t.Error("a parent loop should end the walk")
	}
}

func TestAnalyzeAllDiscardStreamsWithoutKeeping(t *testing.T) {
	newFake().install(t)
	var total int
	var got []int
	snap, _, _ := AnalyzeAll(AllConfig{
		Discard:  true,
		OnStart:  func(s model.Snapshot) { total = s.Total },
		OnResult: func(r model.Result) { got = append(got, r.Process.PID) },
	})
	if total != 5 || snap.Total != 5 {
		t.Errorf("Total should be known when the run starts: %d, then %d", total, snap.Total)
	}
	if len(snap.Results) != 0 || len(got) != 5 {
		t.Errorf("results kept %d, streamed %v", len(snap.Results), got)
	}
}

func TestAnalyzeAllNotesUnreadableOwners(t *testing.T) {
	f := newFake()
	for _, pid := range []int{100, 200} {
		r := f.results[pid]
		r.Process.User = "unknown"
		f.results[pid] = r
	}
	f.install(t)
	oldElevated := elevated
	t.Cleanup(func() { elevated = oldElevated })
	elevated = func() bool { return false }
	snap, _, _ := AnalyzeAll(AllConfig{Filter: snapshot.Filter{Users: []string{"unknown", "root"}}})
	if want := []int{1}; !reflect.DeepEqual(pids(snap), want) {
		t.Errorf("results = %v, want %v (the placeholder never matches)", pids(snap), want)
	}
	// "unknown" names no user either, which a note of its own says.
	if want := []string{`--user "unknown": no such user on this system`, "the owners of 2 processes couldn't be read, so --user can't match them; " + elevateHint() + " to include them"}; !reflect.DeepEqual(snap.Notes, want) {
		t.Errorf("notes = %q, want %q", snap.Notes, want)
	}
	if got, want := unknownOwnersNote(1), "the owner of 1 process couldn't be read, so --user can't match it; "+elevateHint()+" to include it"; got != want {
		t.Errorf("singular: %q, want %q", got, want)
	}

	// With full access already, running witr with it wouldn't help.
	elevated = func() bool { return true }
	if got, want := unknownOwnersNote(1), "the owner of 1 process couldn't be read, so --user can't match it"; got != want {
		t.Errorf("elevated: %q, want %q", got, want)
	}
	if snap, _, _ := AnalyzeAll(AllConfig{}); len(snap.Notes) != 0 {
		t.Errorf("without --user there is nothing to note: %q", snap.Notes)
	}
}

// The processes a run will explain are read ahead together (on macOS, a few
// commands for all of them), after the target filters and the --parent
// pre-filter have narrowed them.
func TestAnalyzeAllPrefetchesWhatItExplains(t *testing.T) {
	f := newFake()
	f.install(t)
	for _, cfg := range []AllConfig{{}, {Only: map[int]bool{100: true, 300: true}}, {Filter: snapshot.Filter{Parents: []int{100}}}} {
		if _, _, err := AnalyzeAll(cfg); err != nil {
			t.Fatal(err)
		}
	}
	want := [][]int{{1, 100, 101, 200, 300}, {100, 300}, {101}}
	if !reflect.DeepEqual(*f.prefetched, want) {
		t.Errorf("prefetched %v, want %v", *f.prefetched, want)
	}
}

// A --user that no process belongs to and that names no user on this system
// (a typo, say), and a --parent that isn't running, can match nothing: a
// note says so, rather than leaving only "0 of N match". A user or parent
// that exists but matches nothing gets no note, nor does a uid.
func TestAnalyzeAllNotesFiltersThatCantMatch(t *testing.T) {
	f := newFake()
	f.exited[4242] = true
	f.install(t)
	snap, _, _ := AnalyzeAll(AllConfig{Filter: snapshot.Filter{
		Users:   []string{"nosuchuser", "daemon", "1234", "WWW-DATA", "Dev"},
		Parents: []int{4242, 200},
	}})
	want := []string{
		`--user "nosuchuser": no such user on this system`,
		"--parent 4242: no such process is running",
	}
	if !reflect.DeepEqual(snap.Notes, want) {
		t.Errorf("notes = %q, want %q", snap.Notes, want)
	}

	// A user the lookup doesn't know still counts when a process runs as
	// it: Windows names virtual accounts (Window Manager\DWM-1) that way.
	f = newFake()
	f.list = append(f.list, model.Process{PID: 500, PPID: 1, Command: "dwm.exe", User: `Window Manager\DWM-1`})
	f.results[500] = model.Result{Process: f.list[len(f.list)-1]}
	f.install(t)
	if snap, _, _ := AnalyzeAll(AllConfig{Filter: snapshot.Filter{Users: []string{"DWM-1"}}}); len(snap.Notes) != 0 {
		t.Errorf("a process's own owner: notes %q", snap.Notes)
	}

	// The process list carries no owners on most systems (Windows' none),
	// so an owner only the analysis read counts too.
	f = newFake()
	f.list = append(f.list, model.Process{PID: 501, PPID: 1, Command: "fontdrvhost.exe"})
	f.results[501] = model.Result{Process: model.Process{PID: 501, PPID: 1, Command: "fontdrvhost.exe", User: `Font Driver Host\UMFD-0`}}
	f.install(t)
	snap, _, _ = AnalyzeAll(AllConfig{Filter: snapshot.Filter{Users: []string{"UMFD-0"}}})
	if len(snap.Notes) != 0 || len(snap.Results) != 1 {
		t.Errorf("an owner the analysis read: notes %q, %d results", snap.Notes, len(snap.Results))
	}
}

// Only a lookup that says no account has the name makes the note; one whose
// name services didn't answer says so instead. Windows
// can't look up some accounts processes run as at all (DWM-1, UMFD-0), which
// doesn't make them missing, and it says a name is unknown with
// ERROR_NONE_MAPPED rather than user.UnknownUserError.
func TestAnalyzeAllNotesNoSuchUserOnlyWhenTheLookupSaysSo(t *testing.T) {
	newFake().install(t)
	lookupUser = func(name string) error {
		switch name {
		case "DWM-1":
			return syscall.Errno(1722) // RPC_S_SERVER_UNAVAILABLE
		case "UMFD-0":
			return errors.New("user: should be user account type, not 5")
		case "typo":
			return syscall.Errno(1332) // ERROR_NONE_MAPPED
		case "nis-user":
			return &sysbin.NameServicesError{Key: name, Err: errors.New("getent didn't answer within 5s")}
		}
		return user.UnknownUserError(name)
	}
	snap, _, _ := AnalyzeAll(AllConfig{Filter: snapshot.Filter{Users: []string{"DWM-1", "UMFD-0", "nosuchuser", "typo", "nis-user"}}})
	want := []string{`--user "nosuchuser": no such user on this system`}
	if runtime.GOOS == "windows" {
		want = append(want, `--user "typo": no such user on this system`)
	}
	want = append(want, `--user "nis-user": can't ask the system's name services (getent didn't answer within 5s), so processes shown by its uid don't match`)
	if !reflect.DeepEqual(snap.Notes, want) {
		t.Errorf("notes = %q, want %q", snap.Notes, want)
	}
}

// A port launchd holds for a job is explained as witr --port explains it, not
// as launchd, which is listed itself only when something else asked for it.
func TestAnalyzeAllJobPorts(t *testing.T) {
	f := newFake()
	f.install(t)
	run := func(cfg AllConfig) []model.Target {
		snap, _, err := AnalyzeAll(cfg)
		if err != nil {
			t.Fatal(err)
		}
		var got []model.Target
		for _, r := range snap.Results {
			got = append(got, r.Target)
		}
		return got
	}
	ssh, vnc := model.Target{Type: model.TargetPort, Value: "22"}, model.Target{Type: model.TargetPort, Value: "5900"}
	pid := func(n string) model.Target { return model.Target{Type: model.TargetPID, Value: n} }
	if got, want := run(AllConfig{Only: map[int]bool{100: true}, JobPorts: []int{22, 5900}}), []model.Target{ssh, vnc, pid("100")}; !slices.Equal(got, want) {
		t.Errorf("ports: %v, want %v", got, want)
	}
	if got, want := run(AllConfig{Only: map[int]bool{1: true}, JobPorts: []int{22}}), []model.Target{pid("1"), ssh}; !slices.Equal(got, want) {
		t.Errorf("--pid 1 --port 22: %v, want %v", got, want)
	}
}

// The processes a name fits closest come first, the rest by PID.
func TestAnalyzeAllRank(t *testing.T) {
	f := newFake()
	f.install(t)
	var streamed []int
	snap, _, err := AnalyzeAll(AllConfig{
		Only:     map[int]bool{1: true, 100: true, 101: true, 300: true},
		Rank:     map[int]int{1: 3, 100: 2, 101: 2, 300: 1},
		OnResult: func(r model.Result) { streamed = append(streamed, r.Process.PID) },
	})
	if err != nil {
		t.Fatal(err)
	}
	if want := []int{300, 100, 101, 1}; !reflect.DeepEqual(streamed, want) || !reflect.DeepEqual(pids(snap), want) {
		t.Errorf("streamed %v, listed %v, want %v", streamed, pids(snap), want)
	}
}
