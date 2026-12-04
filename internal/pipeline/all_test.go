package pipeline

import (
	"errors"
	"fmt"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/pranshuparmar/witr/internal/snapshot"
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
}

func (f fakeSystem) install(t *testing.T) {
	t.Helper()
	oldList, oldAnalyze, oldContainers, oldGone, oldPrefetch, oldLookup := listAll, analyze, containerProcesses, gone, prefetch, lookupUser
	t.Cleanup(func() {
		listAll, analyze, containerProcesses, gone, prefetch, lookupUser = oldList, oldAnalyze, oldContainers, oldGone, oldPrefetch, oldLookup
	})
	// The system's users: those the processes run as, and one with none.
	lookupUser = func(name string) bool { return slices.Contains([]string{"root", "www-data", "dev", "daemon"}, name) }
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

func newFake() fakeSystem {
	f := fakeSystem{results: map[int]model.Result{}, unreadable: map[int]bool{}, exited: map[int]bool{}, inside: map[string][]int{}, prefetched: &[][]int{}}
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
	add(os.Getpid(), 300, "witr", "dev", model.SourceShell, 1, 200, 300)
	add(999999, os.Getpid(), "conhost", "dev", model.SourceShell, 1, 200, 300, os.Getpid())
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
	if snap.Total != 5 || targeted != 5 {
		t.Errorf("total = %d, targeted = %d, want 5 and 5", snap.Total, targeted)
	}
	want := []model.SnapshotError{{PID: 200, Command: "sshd", Error: "process 200 exists but can't be read (insufficient permissions)"}}
	if !reflect.DeepEqual(snap.Errors, want) {
		t.Errorf("errors = %+v, want %+v", snap.Errors, want)
	}
	if snap.Results[0].Target != (model.Target{Type: model.TargetPID, Value: "1"}) {
		t.Errorf("each result should be targeted by its PID, like --pid: %+v", snap.Results[0].Target)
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
		if !reflect.DeepEqual(pids(snap), tc.want) || targeted != tc.wantTargeted {
			t.Errorf("%s: got %v (targeted %d), want %v (targeted %d)", tc.name, pids(snap), targeted, tc.want, tc.wantTargeted)
		}
	}
}

func TestAnalyzeAllContainerWithNothingVisible(t *testing.T) {
	newFake().install(t)
	snap, targeted, _ := AnalyzeAll(AllConfig{Containers: inContainer(&model.ContainerMatch{ID: "gone", Name: "db"})})
	db := model.Target{Type: model.TargetContainer, Value: "db"}
	want := model.SnapshotError{Target: &db, Error: "container db has no process visible from here; witr --container db shows the container"}
	if targeted != 0 || len(snap.Results) != 0 || len(snap.Errors) != 1 || !reflect.DeepEqual(snap.Errors[0], want) {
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
	parents := map[int]int{1: 0, 10: 1, 20: 10, 30: 20, 40: 1}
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
}
