package output

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/pranshuparmar/witr/internal/snapshot"
	"github.com/pranshuparmar/witr/pkg/model"
)

func allSnapshot() model.Snapshot {
	initP := model.Process{PID: 1, Command: "systemd", Cmdline: "/sbin/init", User: "root"}
	nginx := model.Process{PID: 800, PPID: 1, Command: "nginx", Cmdline: "nginx: master", User: "root"}
	worker := model.Process{PID: 801, PPID: 800, Command: "nginx", Cmdline: "nginx: worker", User: "www-data"}
	miner := model.Process{PID: 4411, PPID: 1, Command: "miner", Cmdline: "/tmp/.x/miner", ParentExited: true}
	unit := model.Source{Type: model.SourceSystemd, Name: "nginx.service"}
	return model.Snapshot{
		CapturedAt: time.Date(2026, 11, 29, 10, 15, 2, 0, time.UTC),
		Hostname:   "web-1",
		Version:    "v0.3.5",
		Total:      40,
		Results: []model.Result{
			{Target: model.Target{Type: model.TargetPID, Value: "1"}, Process: initP, Ancestry: []model.Process{initP},
				Source: model.Source{Type: model.SourceSystemd, Name: "init.scope"}, Warnings: []string{"Process is running as root"}},
			{Target: model.Target{Type: model.TargetPID, Value: "800"}, Process: nginx, Ancestry: []model.Process{initP, nginx}, Source: unit},
			{Target: model.Target{Type: model.TargetPID, Value: "801"}, Process: worker, Ancestry: []model.Process{initP, nginx, worker}, Source: unit},
			{Target: model.Target{Type: model.TargetPID, Value: "4411"}, Process: miner, Ancestry: []model.Process{initP, miner},
				Source: model.Source{Type: model.SourceUnknown}, Warnings: []string{"Process is running from /tmp", "Original parent exited"}},
		},
		Errors: []model.SnapshotError{{PID: 812, Command: "sshd", Error: "process 812 exists but can't be read (insufficient permissions)"}},
	}
}

func renderAll(snap model.Snapshot, view AllView) string {
	var b strings.Builder
	RenderAll(&b, snap, AllOptions{View: view})
	return b.String()
}

func header(snap model.Snapshot) string {
	return "Snapshot    : web-1 · " + snap.CapturedAt.Local().Format("Mon 2006-01-02 15:04:05 -07:00") + "\n\n"
}

func TestRenderAllSummary(t *testing.T) {
	snap := allSnapshot()
	got := renderAll(snap, AllSummary)
	want := header(snap) +
		"systemd · 3 processes\n" +
		"  nginx.service  2  nginx\n" +
		"  init.scope     1  systemd  ⚠ 1\n" +
		"unknown · 1 process\n" +
		"  -              1  miner (pid 4411)  ⚠ 1\n" +
		"\n" +
		"Processes   : 4\n" +
		"Warnings    : 2 processes with warnings (witr all --warnings)\n" +
		"Not read    : 1\n" +
		"  sshd (pid 812): process 812 exists but can't be read (insufficient permissions)\n"
	if got != want {
		t.Errorf("summary:\ngot:\n%s\nwant:\n%s", got, want)
	}
}

// A source name holding a tab or ESC prints escaped; its columns are
// measured on that, so the counts stay aligned.
func TestRenderAllSummaryEscapedLabelAligned(t *testing.T) {
	snap := allSnapshot()
	snap.Results[1].Source.Name = "a\tb\x1bc"
	snap.Results[2].Source.Name = "a\tb\x1bc"
	got := renderAll(snap, AllSummary)
	if !strings.Contains(got, "  a\\tb\\x1bc   2  nginx\n") || !strings.Contains(got, "  init.scope  1  systemd") {
		t.Errorf("summary with an escaped label isn't aligned:\n%s", got)
	}
}

func TestRenderAllSummaryTree(t *testing.T) {
	snap := allSnapshot()
	snap.Errors = nil
	got := renderAll(snap, AllSummaryTree)
	want := header(snap) +
		"systemd (pid 1)  systemd: init.scope  ⚠ 1\n" +
		"├─ nginx (pid 800)  systemd: nginx.service\n" +
		"│  └─ nginx (pid 801)\n" +
		"└─ ? (original parent exited)\n" +
		"   └─ miner (pid 4411)  unknown  ⚠ 2\n" +
		"\n" +
		"Processes   : 4\n" +
		"Warnings    : 2 processes with warnings (witr all --warnings)\n"
	if got != want {
		t.Errorf("summary tree:\ngot:\n%s\nwant:\n%s", got, want)
	}
}

// A process launchd adopted, whose source is named after its type, is
// labelled "launchd" once, not "launchd: launchd".
func TestRenderAllSummaryTreeSourceNamedAfterType(t *testing.T) {
	ld := model.Process{PID: 1, Command: "launchd", User: "root"}
	app := model.Process{PID: 900, PPID: 1, Command: "helper", ParentExited: true}
	agent := model.Process{PID: 910, PPID: 1, Command: "Dock"}
	snap := model.Snapshot{Hostname: "web-1", Results: []model.Result{
		{Process: ld, Ancestry: []model.Process{ld}, Source: model.Source{Type: model.SourceLaunchd, Name: "com.apple.xpc.launchd"}},
		{Process: app, Ancestry: []model.Process{ld, app}, Source: model.Source{Type: model.SourceLaunchd, Name: "launchd"}},
		{Process: agent, Ancestry: []model.Process{ld, agent}, Source: model.Source{Type: model.SourceLaunchd, Name: "com.apple.Dock.agent"}},
	}}
	got := renderAll(snap, AllSummaryTree)
	if strings.Contains(got, "launchd: launchd") {
		t.Errorf("source named after its type shown twice:\n%s", got)
	}
	for _, want := range []string{"helper (pid 900)  launchd\n", "Dock (pid 910)  launchd: com.apple.Dock.agent\n"} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in:\n%s", want, got)
		}
	}
}

func TestRenderAllSummaryTreeOrphanRoot(t *testing.T) {
	// A process whose parent exited and that nothing adopted heads its own
	// tree, under one marker naming the parent that is gone.
	orphan := model.Process{PID: 600, PPID: 450, Command: "daemon", ParentExited: true}
	child := model.Process{PID: 610, PPID: 600, Command: "worker"}
	src := model.Source{Type: model.SourceUnknown}
	snap := model.Snapshot{Hostname: "web-1", Results: []model.Result{
		{Process: orphan, Ancestry: []model.Process{orphan}, Source: src},
		{Process: child, Ancestry: []model.Process{orphan, child}, Source: src},
	}}
	got := renderAll(snap, AllSummaryTree)
	want := header(snap) +
		"? (parent pid 450 exited)\n" +
		"└─ daemon (pid 600)  unknown\n" +
		"   └─ worker (pid 610)\n" +
		"\nProcesses   : 2\n"
	if got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

func TestRenderAllSummaryTreeGroupsSiblingOrphans(t *testing.T) {
	src := model.Source{Type: model.SourceUnknown}
	var results []model.Result
	for _, pid := range []int{600, 650, 700} {
		ppid := 450
		if pid == 650 {
			ppid = 460
		}
		p := model.Process{PID: pid, PPID: ppid, Command: "app", ParentExited: true}
		results = append(results, model.Result{Process: p, Ancestry: []model.Process{p}, Source: src})
	}
	child := model.Process{PID: 710, PPID: 700, Command: "worker"}
	results = append(results, model.Result{Process: child, Ancestry: []model.Process{results[2].Process, child}, Source: src})
	snap := model.Snapshot{Hostname: "web-1", Results: results}
	got := renderAll(snap, AllSummaryTree)
	want := header(snap) +
		"? (parent pid 450 exited)\n" +
		"├─ app (pid 600)  unknown\n" +
		"└─ app (pid 700)  unknown\n" +
		"   └─ worker (pid 710)\n" +
		"? (parent pid 460 exited)\n" +
		"└─ app (pid 650)  unknown\n" +
		"\nProcesses   : 4\n"
	if got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

func TestSummaryShortensContainerIDs(t *testing.T) {
	id := strings.Repeat("ab", 32)
	p := model.Process{PID: 9, Command: "conmon"}
	snap := model.Snapshot{Hostname: "h", Results: []model.Result{{Process: p, Ancestry: []model.Process{p},
		Source: model.Source{Type: model.SourceSystemd, Name: "libpod-conmon-" + id + ".scope"}}}}
	if got := renderAll(snap, AllSummary); !strings.Contains(got, "  libpod-conmon-abababababab.scope  ") || strings.Contains(got, id) {
		t.Errorf("long ID not shortened to 12 characters:\n%s", got)
	}
	if out, _ := AllToJSON(snap, AllSummary); !strings.Contains(out, id) {
		t.Error("JSON keeps the full name")
	}
}

func TestRenderAllPerProcess(t *testing.T) {
	snap := allSnapshot()
	snap.Filters = &model.SnapshotFilters{Names: []string{"nginx"}}
	snap.Results = snap.Results[1:3]

	got := renderAll(snap, AllShort)
	want := "systemd (pid 1) → nginx (pid 800)\nsystemd (pid 1) → nginx (pid 800) → nginx (pid 801)\n"
	if got != want {
		t.Errorf("--short should be one line per process and nothing else:\ngot:\n%s\nwant:\n%s", got, want)
	}

	got = renderAll(snap, AllStandard)
	for _, part := range []string{
		header(snap) + "----- [pid: 800] -----\nTarget      : nginx\n",
		"\n\n----- [pid: 801] -----\nTarget      : nginx\n",
		"\nProcesses   : 2 of 40 match\nNot read    : 1\n",
	} {
		if !strings.Contains(got, part) {
			t.Errorf("standard view missing %q:\n%s", part, got)
		}
	}
	if strings.Contains(got, "Warnings    : 0") || strings.Contains(got, "with warnings (witr all") {
		t.Error("the warnings count belongs to the summary views only")
	}

	// A port launchd holds for a job is that port's entry.
	job := snap
	job.Results = []model.Result{{Target: model.Target{Type: model.TargetPort, Value: "22"}, Process: model.Process{PID: 1, Command: "launchd"}}}
	if got := renderAll(job, AllStandard); !strings.Contains(got, "----- [port: 22] -----\n") {
		t.Errorf("a job's port isn't its entry's label:\n%s", got)
	}

	for view, part := range map[AllView]string{
		AllTree:     "----- [pid: 801] -----\nsystemd (pid 1)\n",
		AllWarnings: "----- [pid: 800] -----\nProcess     : nginx (pid 800)\n",
		AllEnv:      "----- [pid: 800] -----\nProcess     : nginx (pid 800)\nCommand     : nginx: master\nEnvironment :",
	} {
		if got := renderAll(snap, view); !strings.Contains(got, part) {
			t.Errorf("view %d missing %q:\n%s", view, part, got)
		}
	}
}

func TestRenderAllNothingMatched(t *testing.T) {
	snap := allSnapshot()
	snap.Results, snap.Errors = nil, []model.SnapshotError{{Target: &model.Target{Type: model.TargetName, Value: "nope"}, Error: "no running process or service named \"nope\""}}
	snap.Filters = &model.SnapshotFilters{Names: []string{"nope"}}
	got := renderAll(snap, AllStandard)
	want := header(snap) + "Processes   : 0 of 40 match\nNot read    : 1\n  name nope: no running process or service named \"nope\"\n"
	if got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

func TestRenderAllColorKeepsLayout(t *testing.T) {
	snap := allSnapshot()
	for _, view := range []AllView{AllStandard, AllSummary, AllSummaryTree} {
		var b strings.Builder
		RenderAll(&b, snap, AllOptions{View: view, Color: true})
		if plain := stripANSI(b.String()); plain != renderAll(snap, view) {
			t.Errorf("view %d: color changed more than the colors:\n%s", view, plain)
		}
	}
}

func TestSummaryTruncatesLongLists(t *testing.T) {
	snap := allSnapshot()
	var results []model.Result
	for i, cmd := range []string{"a", "b", "c", "d", "e", "f"} {
		p := model.Process{PID: 100 + i, Command: cmd}
		results = append(results, model.Result{Process: p, Ancestry: []model.Process{p},
			Source: model.Source{Type: model.SourceShell, Name: strings.Repeat("x", 50)}})
	}
	snap.Results, snap.Errors = results, nil
	got := renderAll(snap, AllSummary)
	if !strings.Contains(got, "  "+strings.Repeat("x", 39)+"…  6  a, b, c, d, +2 more\n") {
		t.Errorf("long names and lists should be cut:\n%s", got)
	}
}

func TestAllToJSON(t *testing.T) {
	snap := allSnapshot()
	cases := map[AllView]string{
		AllStandard:    "Processes",
		AllShort:       "Processes",
		AllTree:        "Processes",
		AllWarnings:    "Processes",
		AllEnv:         "Processes",
		AllSummary:     "Sources",
		AllSummaryTree: "Tree",
	}
	for view, key := range cases {
		out, err := AllToJSON(snap, view)
		if err != nil {
			t.Fatalf("view %d: %v", view, err)
		}
		var doc map[string]json.RawMessage
		if err := json.Unmarshal([]byte(out), &doc); err != nil {
			t.Fatalf("view %d: %v", view, err)
		}
		for _, k := range []string{"CapturedAt", "Hostname", "Version", "Total", "Errors", key} {
			if _, ok := doc[k]; !ok {
				t.Errorf("view %d: missing %s in %s", view, k, out)
			}
		}
		if _, ok := doc["BootedAt"]; ok {
			t.Errorf("view %d: an unknown boot time should be left out", view)
		}
	}

	empty := model.Snapshot{Hostname: "h"}
	out, _ := AllToJSON(empty, AllStandard)
	if !strings.Contains(out, `"Processes": []`) || !strings.Contains(out, `"Errors": []`) {
		t.Errorf("empty lists should print as [], not null:\n%s", out)
	}

	out, _ = AllToJSON(snap, AllShort)
	var short struct{ Processes [][]shortProcess }
	if err := json.Unmarshal([]byte(out), &short); err != nil || len(short.Processes) != 4 || len(short.Processes[2]) != 3 {
		t.Errorf("--short --json should list each process's chain: %v\n%s", err, out)
	}
	if !short.Processes[3][1].ParentExited || short.Processes[3][1].PPID != 1 {
		t.Errorf("an exited parent should be marked as in --short --json: %+v", short.Processes[3])
	}
}

func stripANSI(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] == '\033' {
			for i < len(s) && s[i] != 'm' {
				i++
			}
			continue
		}
		b.WriteByte(s[i])
	}
	return b.String()
}

// The streamed document must be byte for byte what marshalling the whole
// document at once gives.
func TestAllJSONWriterMatchesWholeDocument(t *testing.T) {
	type header struct {
		CapturedAt time.Time
		Hostname   string
		Version    string
		BootedAt   time.Time `json:",omitzero"`
		Total      int
		Filters    *model.SnapshotFilters `json:",omitempty"`
	}
	whole := func(snap model.Snapshot, view AllView) string {
		h := header{snap.CapturedAt, snap.Hostname, snap.Version, snap.BootedAt, snap.Total, snap.Filters}
		errs := nonNil(snap.Errors)
		var out string
		var err error
		switch view {
		case AllSummary:
			out, err = MarshalJSON(struct {
				header
				Sources []snapshot.Group
				Errors  []model.SnapshotError
				Notes   []string `json:",omitempty"`
			}{h, nonNil(snapshot.Summarize(snap.Results)), errs, snap.Notes})
		case AllSummaryTree:
			out, err = MarshalJSON(struct {
				header
				Tree   []*snapshot.Node
				Errors []model.SnapshotError
				Notes  []string `json:",omitempty"`
			}{h, nonNil(snapshot.Tree(snap.Results)), errs, snap.Notes})
		default:
			ps := []any{}
			for _, r := range snap.Results {
				ps = append(ps, processJSON(r, view))
			}
			out, err = MarshalJSON(struct {
				header
				Processes []any
				Errors    []model.SnapshotError
				Notes     []string `json:",omitempty"`
			}{h, ps, errs, snap.Notes})
		}
		if err != nil {
			t.Fatal(err)
		}
		return out
	}
	full := allSnapshot()
	full.BootedAt = full.CapturedAt.Add(-time.Hour)
	full.Filters = &model.SnapshotFilters{Names: []string{"nginx"}, Listening: true}
	full.Notes = []string{"a note", "another"}
	empty := model.Snapshot{Hostname: "h"}
	for _, snap := range []model.Snapshot{full, allSnapshot(), empty} {
		for _, view := range []AllView{AllStandard, AllShort, AllTree, AllWarnings, AllEnv, AllSummary, AllSummaryTree} {
			got, err := AllToJSON(snap, view)
			if err != nil {
				t.Fatal(err)
			}
			if want := whole(snap, view); got != want {
				t.Errorf("view %d differs:\n%s", view, firstDiff(got, want))
			}
		}
	}
}

func firstDiff(a, b string) string {
	al, bl := strings.Split(a, "\n"), strings.Split(b, "\n")
	for i := range min(len(al), len(bl)) {
		if al[i] != bl[i] {
			return fmt.Sprintf("line %d:\n got  %q\n want %q", i+1, al[i], bl[i])
		}
	}
	return fmt.Sprintf("lengths %d vs %d", len(al), len(bl))
}
