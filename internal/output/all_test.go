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
	for _, want := range []string{"helper (pid 900)  (parent exited)  launchd\n", "Dock (pid 910)  launchd: com.apple.Dock.agent\n"} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in:\n%s", want, got)
		}
	}
}

// listeningSnapshot is a server as `witr all --listening` finds it: a program
// started by hand that nothing explains, a service with workers, and a
// container behind its published port, whose shim's own parent has exited.
func listeningSnapshot() model.Snapshot {
	listen := func(port int, protocol string, addresses ...string) []model.Socket {
		var s []model.Socket
		for _, a := range addresses {
			s = append(s, model.Socket{Port: port, Protocol: protocol, Address: a, State: "LISTEN"})
		}
		return s
	}
	initP := model.Process{PID: 1, Command: "systemd"}
	nginx := model.Process{PID: 800, PPID: 1, Command: "nginx", Sockets: append(listen(443, "TCP", "0.0.0.0"), listen(80, "TCP", "0.0.0.0", "::")...)}
	shim := model.Process{PID: 900, PPID: 1, Command: "containerd-shim", ParentExited: true}
	mysql := model.Process{PID: 910, PPID: 900, Command: "mysqld", Sockets: listen(3306, "TCP6", "::")}
	mysql.Sockets[0].OwnNetwork = true
	proxy := model.Process{PID: 920, PPID: 1, Command: "docker-proxy", Sockets: listen(3306, "TCP", "0.0.0.0")}
	proxy6 := model.Process{PID: 921, PPID: 1, Command: "docker-proxy", Sockets: listen(3306, "TCP6", "::")}
	stray := model.Process{PID: 990, PPID: 1, Command: "python3", ParentExited: true, Sockets: listen(8000, "TCP", "127.0.0.1", "::1")}
	unit := model.Source{Type: model.SourceSystemd, Name: "nginx.service"}
	docker := model.Source{Type: model.SourceSystemd, Name: "docker.service"}
	snap := model.Snapshot{Hostname: "web-1", Total: 40, Filters: &model.SnapshotFilters{Listening: true}, Results: []model.Result{
		{Process: nginx, Ancestry: []model.Process{initP, nginx}, Source: unit},
		{Process: mysql, Ancestry: []model.Process{initP, shim, mysql}, Source: model.Source{Type: model.SourceContainer, Name: "docker"}, Container: &model.ContainerMatch{Name: "db", Runtime: "docker"}},
		{Process: proxy, Ancestry: []model.Process{initP, proxy}, Source: docker},
		{Process: proxy6, Ancestry: []model.Process{initP, proxy6}, Source: docker},
		{Process: stray, Ancestry: []model.Process{initP, stray}, Source: model.Source{Type: model.SourceUnknown}, Warnings: []string{"w"}},
	}}
	for pid := 801; pid <= 803; pid++ {
		worker := nginx
		worker.PID, worker.PPID = pid, 800
		snap.Results = append(snap.Results, model.Result{Process: worker, Ancestry: []model.Process{initP, nginx, worker}, Source: unit})
	}
	return snap
}

// With --listening, the tree says who listens where: each program's ports
// beside it, workers and other processes alike on one line, and an exited
// parent as a remark, unless nothing else tells what started the process.
func TestRenderAllListeningTree(t *testing.T) {
	snap := listeningSnapshot()
	want := header(snap) + `systemd (pid 1)
├─ nginx (pid 800)  :80, :443  systemd: nginx.service
│  └─ nginx (pid 801, 802, 803)
├─ containerd-shim (pid 900)  (parent exited)
│  └─ mysqld (pid 910)  own network :3306  container: db (docker)
├─ docker-proxy (pid 920, 921)  :3306  systemd: docker.service
└─ ? (original parent exited)
   └─ python3 (pid 990)  localhost:8000  unknown  ⚠ 1

Processes   : 8 of 40 match
Warnings    : 1 process with warnings (witr all --warnings)
`
	if got := renderAll(snap, AllSummaryTree); got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}

	// The whole machine's tree has no ports.
	snap.Filters = nil
	if got := renderAll(snap, AllSummaryTree); strings.Contains(got, ":80") || !strings.Contains(got, "nginx (pid 800)  systemd: nginx.service\n") {
		t.Errorf("ports without --listening:\n%s", got)
	}
}

func TestRenderAllListeningSummary(t *testing.T) {
	snap := listeningSnapshot()
	want := header(snap) + `systemd · 6 processes
  nginx.service   4  nginx  :80, :443
  docker.service  2  docker-proxy  :3306
container · 1 process
  db (docker)     1  mysqld  own network :3306
unknown · 1 process
  -               1  python3 (pid 990 on localhost:8000)  ⚠ 1

Processes   : 8 of 40 match
Warnings    : 1 process with warnings (witr all --warnings)
`
	if got := renderAll(snap, AllSummary); got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

// A service that systemd handed its socket to listens where systemd does, and
// still shows its port: only a worker's is left out.
func TestTreeSocketActivation(t *testing.T) {
	ssh := []model.Socket{{Port: 22, Protocol: "TCP", Address: "::", State: "LISTEN"}}
	initP := model.Process{PID: 1, Command: "systemd", Sockets: ssh}
	sshd := model.Process{PID: 700, Command: "sshd", Sockets: ssh}
	got := renderAll(model.Snapshot{Filters: &model.SnapshotFilters{Listening: true}, Results: []model.Result{
		{Process: initP, Ancestry: []model.Process{initP}, Source: model.Source{Type: model.SourceSystemd, Name: "systemd"}},
		{Process: sshd, Ancestry: []model.Process{initP, sshd}, Source: model.Source{Type: model.SourceSystemd, Name: "ssh.service"}},
	}}, AllSummaryTree)
	if !strings.Contains(got, "systemd (pid 1)  :22  systemd\n└─ sshd (pid 700)  :22  systemd: ssh.service\n") {
		t.Errorf("got:\n%s", got)
	}
}

// Where the exited parent is what's wrong, it keeps a line of its own: also for
// an ancestor shown for context, and for a killed server's workers.
func TestTreeParentExited(t *testing.T) {
	initP := model.Process{PID: 1, Command: "systemd"}
	relay := model.Process{PID: 50, PPID: 1, Command: "relay", ParentExited: true}
	app := model.Process{PID: 60, PPID: 50, Command: "app"}
	other := model.Process{PID: 70, PPID: 50, Command: "other"}
	unit := model.Source{Type: model.SourceSystemd, Name: "web.service"}
	unknown := model.Source{Type: model.SourceUnknown}
	result := func(src model.Source, chain ...model.Process) model.Result {
		return model.Result{Process: chain[len(chain)-1], Ancestry: chain, Source: src}
	}
	left := model.Process{PID: 80, PPID: 1, Command: "nginx", ParentExited: true, LeftWorkers: 1}
	led := model.Process{PID: 90, PPID: 500, Command: "node", ParentExited: true, SessionLeader: 60}
	lone := model.Process{PID: 95, PPID: 44, Command: "svc", ParentExited: true}
	twin := model.Process{PID: 96, PPID: 44, Command: "svc2", ParentExited: true}
	for _, tt := range []struct {
		name    string
		results []model.Result
		want    string
	}{
		{"explained below", []model.Result{result(unit, initP, relay, app)}, "└─ relay (pid 50)  (parent exited)\n   └─ app (pid 60)  systemd: web.service\n"},
		{"not explained below", []model.Result{result(unit, initP, relay, app), result(unknown, initP, relay, other)}, "└─ ? (original parent exited)\n   └─ relay (pid 50)\n      ├─ app"},
		{"left by a killed server", []model.Result{result(unit, initP, left)}, "└─ ? (original parent exited)\n   └─ nginx (pid 80)  systemd: web.service\n"},
		{"its session's leader", []model.Result{result(unit, initP, app, led)}, "   └─ node (pid 90)  (parent exited)  systemd: web.service\n"},
		{"nothing adopted it", []model.Result{result(unit, lone)}, "svc (pid 95)  (parent pid 44 exited)  systemd: web.service\n"},
		{"two of one parent", []model.Result{result(unit, lone), result(unit, twin)}, "? (parent pid 44 exited)\n├─ svc (pid 95)  systemd: web.service\n└─ svc2 (pid 96)  systemd: web.service\n"},
	} {
		if got := renderAll(model.Snapshot{Results: tt.results}, AllSummaryTree); !strings.Contains(got, tt.want) {
			t.Errorf("%s: want\n%s\nin\n%s", tt.name, tt.want, got)
		}
	}
}

// Processes share a line only when the tree would say the same of each.
func TestTreeAlikeSiblings(t *testing.T) {
	top := model.Process{PID: 1, Command: "init"}
	src := model.Source{Type: model.SourceSystemd, Name: "a.service"}
	add := func(pid int, command string, s model.Source, warnings ...string) model.Result {
		p := model.Process{PID: pid, Command: command}
		return model.Result{Process: p, Ancestry: []model.Process{top, p}, Source: s, Warnings: warnings}
	}
	parent := add(20, "w", src)
	child := model.Process{PID: 21, Command: "sh"}
	got := renderAll(model.Snapshot{Results: []model.Result{
		add(10, "w", src), add(11, "x", src), add(12, "w", src), add(13, "w", model.Source{Type: model.SourceSystemd, Name: "b.service"}),
		add(14, "w", src, "bad"), parent, {Process: child, Ancestry: []model.Process{top, parent.Process, child}, Source: src}, add(30, "w", src),
	}}, AllSummaryTree)
	want := `init (pid 1)
├─ w (pid 10, 12, 30)  systemd: a.service
├─ x (pid 11)  systemd: a.service
├─ w (pid 13)  systemd: b.service
├─ w (pid 14)  systemd: a.service  ⚠ 1
└─ w (pid 20)  systemd: a.service
   └─ sh (pid 21)
`
	if !strings.Contains(got, want) {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

// The ports of processes witr can't see come before the count, which would
// read as if nothing listened.
func TestRenderAllHiddenPorts(t *testing.T) {
	snap := model.Snapshot{Hostname: "web-1", Total: 94, Filters: &model.SnapshotFilters{Listening: true}, HiddenPorts: []model.ListeningPort{
		{Port: 22, Protocol: "TCP", Addresses: []string{"0.0.0.0", "::"}, User: "root"},
		{Port: 53, Protocol: "UDP", Addresses: []string{"10.0.0.1", "10.0.0.2", "fe80::1%eth0"}, User: "root"},
		{Port: 3000, Protocol: "TCP", Addresses: []string{"::1"}, User: "1000101"},
		{Port: 5355, Protocol: "TCP", Addresses: []string{"0.0.0.0"}},
		{Port: 5432, Protocol: "TCP", Addresses: []string{"127.0.0.1"}, User: "post\x1bgres"},
		{Port: 80, Protocol: "TCP", Addresses: []string{"0.0.0.0"}, OwnNetwork: true},
		{Port: 3306, Protocol: "TCP", Addresses: []string{"::"}, OwnNetwork: true},
	}}
	block := `Not visible : 7 listening ports; running witr with sudo may show their processes
  post\x1bgres  localhost:5432
  root          :22, :53/udp on 3 addresses
  uid 1000101   localhost:3000
  unknown user  :5355
  own network   :80, :3306
`
	render := func(view AllView, access string) string {
		var b strings.Builder
		RenderAll(&b, snap, AllOptions{View: view, Access: access})
		return b.String()
	}
	want := header(snap) + block + "\nProcesses   : 0 of 94 match, as far as witr can see\n"
	for _, view := range []AllView{AllStandard, AllSummary, AllSummaryTree} {
		if got := render(view, "sudo"); got != want {
			t.Errorf("view %d: got:\n%s\nwant:\n%s", view, got, want)
		}
	}
	var b strings.Builder
	RenderAllErrors(&b, snap, AllOptions{View: AllShort, Access: "sudo"})
	if b.String() != block {
		t.Errorf("--short: got:\n%s\nwant:\n%s", b.String(), block)
	}

	snap.HiddenPorts = snap.HiddenPorts[:1]
	if got := render(AllSummary, "CAP_SYS_PTRACE"); !strings.Contains(got, "Not visible : 1 listening port; running witr with CAP_SYS_PTRACE may show its process\n  root  :22\n") {
		t.Errorf("one port, as root in a container:\n%s", got)
	}
}

// What a worker adds shows also when it's past the ports a line has room for.
func TestTreeManyPorts(t *testing.T) {
	listen := func(ports ...int) (s []model.Socket) {
		for _, port := range ports {
			s = append(s, model.Socket{Port: port, Protocol: "TCP", Address: "::", State: "LISTEN"})
		}
		return s
	}
	shared := []int{101, 102, 103, 104, 105, 106, 107, 108, 109, 110}
	server := model.Process{PID: 10, Command: "server", Sockets: listen(append(shared, 111)...)}
	same := model.Process{PID: 11, Command: "same", Sockets: server.Sockets}
	other := model.Process{PID: 12, Command: "other", Sockets: listen(append(shared, 112)...)}
	src := model.Source{Type: model.SourceSystemd, Name: "a.service"}
	got := renderAll(model.Snapshot{Filters: &model.SnapshotFilters{Listening: true}, Results: []model.Result{
		{Process: server, Ancestry: []model.Process{server}, Source: src},
		{Process: same, Ancestry: []model.Process{server, same}, Source: src},
		{Process: other, Ancestry: []model.Process{server, other}, Source: src},
	}}, AllSummaryTree)
	const ports = "  :101, :102, :103, :104, :105, :106, :107, :108, :109, :110, +1 more"
	if want := "server (pid 10)" + ports + "  systemd: a.service\n├─ same (pid 11)\n└─ other (pid 12)" + ports + "\n"; !strings.Contains(got, want) {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

func TestPortList(t *testing.T) {
	port := func(n int, protocol string, addresses ...string) model.ListeningPort {
		return model.ListeningPort{Port: n, Protocol: protocol, Addresses: addresses}
	}
	own := port(80, "TCP", "0.0.0.0")
	own.OwnNetwork = true
	for _, tt := range []struct {
		ports []model.ListeningPort
		want  string
	}{
		{nil, ""},
		{[]model.ListeningPort{port(80, "TCP", "0.0.0.0", "::"), port(53, "UDP", "::")}, ":80, :53/udp"},
		{[]model.ListeningPort{port(53, "TCP", "127.0.0.53", "0.0.0.0")}, ":53"},
		{[]model.ListeningPort{port(631, "TCP", "127.0.0.1", "::1", "::ffff:127.0.0.1")}, "localhost:631"},
		{[]model.ListeningPort{port(53, "TCP", "127.0.0.1", "10.0.0.1")}, ":53 on 2 addresses"},
		{[]model.ListeningPort{port(22, "TCP", "10.0.0.1"), port(22, "TCP", "fe80::1%lo0"), port(9, "TCP", "*")}, "10.0.0.1:22, [fe80::1%lo0]:22, :9"},
		{[]model.ListeningPort{port(1, "TCP", ""), own, own}, ":1, own network :80, :80"},
	} {
		if got := portList(tt.ports, 0); got != tt.want {
			t.Errorf("portList(%v) = %q, want %q", tt.ports, got, tt.want)
		}
	}
	var many []model.ListeningPort
	for i := range 12 {
		many = append(many, port(100+i, "TCP", "::"))
	}
	if got := portList(many, portsShown); !strings.HasSuffix(got, ":109, +2 more") {
		t.Errorf("a long list should end after %d: %q", portsShown, got)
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
				Sources     []snapshot.Group
				HiddenPorts []model.ListeningPort `json:",omitempty"`
				Errors      []model.SnapshotError
				Notes       []string `json:",omitempty"`
			}{h, nonNil(snapshot.Summarize(snap.Results, listsPorts(snap))), snap.HiddenPorts, errs, snap.Notes})
		case AllSummaryTree:
			out, err = MarshalJSON(struct {
				header
				Tree        []*snapshot.Node
				HiddenPorts []model.ListeningPort `json:",omitempty"`
				Errors      []model.SnapshotError
				Notes       []string `json:",omitempty"`
			}{h, nonNil(snapshot.Tree(snap.Results, listsPorts(snap))), snap.HiddenPorts, errs, snap.Notes})
		default:
			ps := []any{}
			for _, r := range snap.Results {
				ps = append(ps, processJSON(r, view))
			}
			out, err = MarshalJSON(struct {
				header
				Processes   []any
				HiddenPorts []model.ListeningPort `json:",omitempty"`
				Errors      []model.SnapshotError
				Notes       []string `json:",omitempty"`
			}{h, ps, snap.HiddenPorts, errs, snap.Notes})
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
	full.HiddenPorts = []model.ListeningPort{{Port: 5432, Protocol: "TCP", Addresses: []string{"127.0.0.1"}, User: "postgres"}}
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
