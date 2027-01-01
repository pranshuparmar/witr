package snapshot

import (
	"reflect"
	"testing"
	"time"

	"github.com/pranshuparmar/witr/pkg/model"
)

// result builds the analysis of the last process in chain.
func result(src model.Source, warnings []string, chain ...model.Process) model.Result {
	return model.Result{Process: chain[len(chain)-1], Ancestry: chain, Source: src, Warnings: warnings}
}

func proc(pid int, cmd string) model.Process {
	return model.Process{PID: pid, Command: cmd}
}

var (
	initP    = proc(1, "systemd")
	nginx    = proc(800, "nginx")
	worker   = proc(801, "nginx")
	sshd     = proc(900, "sshd")
	bash     = proc(950, "bash")
	systemd  = func(unit string) model.Source { return model.Source{Type: model.SourceSystemd, Name: unit} }
	shell    = model.Source{Type: model.SourceShell, Name: "bash"}
	unknown  = model.Source{Type: model.SourceUnknown}
	rootWarn = []string{"Process is running as root"}
)

func TestFilterMatch(t *testing.T) {
	now := time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)
	p := model.Process{
		PID: 950, User: `DESKTOP\pranshu`, StartedAt: now.Add(-30 * time.Minute),
		Sockets: []model.Socket{{Port: 8080, State: "LISTEN"}},
	}
	r := result(shell, rootWarn, initP, sshd, p)

	cases := []struct {
		name string
		f    Filter
		want bool
	}{
		{"no filters", Filter{}, true},
		{"user with domain", Filter{Users: []string{`desktop\PRANSHU`}}, true},
		{"user without domain", Filter{Users: []string{"pranshu"}}, true},
		{"other user", Filter{Users: []string{"root"}}, false},
		{"the unreadable-owner placeholder never matches", Filter{Users: []string{"unknown"}}, false},
		{"one of several users", Filter{Users: []string{"root", "pranshu"}}, true},
		{"source", Filter{Sources: []model.SourceType{model.SourceShell}}, true},
		{"other source", Filter{Sources: []model.SourceType{model.SourceSystemd}}, false},
		{"started since", Filter{Since: now.Add(-time.Hour)}, true},
		{"started before", Filter{Since: now.Add(-time.Minute)}, false},
		{"listening", Filter{Listening: true}, true},
		{"started by an ancestor", Filter{Parents: []int{900}}, true},
		{"started through others", Filter{Parents: []int{1}}, true},
		{"not by itself", Filter{Parents: []int{950}}, false},
		{"has warnings", Filter{Warnings: true}, true},
		{"all filters must match", Filter{Users: []string{"pranshu"}, Sources: []model.SourceType{model.SourceSystemd}}, false},
	}
	for _, tc := range cases {
		if got := tc.f.Match(r); got != tc.want {
			t.Errorf("%s: Match = %v, want %v", tc.name, got, tc.want)
		}
	}

	if (Filter{Users: []string{"unknown"}}).Match(result(shell, nil, model.Process{PID: 5, User: "unknown"})) {
		t.Error("an owner that couldn't be read must not match --user unknown")
	}
	if (Filter{Since: now}).Match(result(shell, nil, model.Process{PID: 5})) {
		t.Error("a process with no known start time can't have started since")
	}
	if (Filter{Warnings: true}).Match(result(shell, nil, bash)) {
		t.Error("a process without warnings should not match --warnings")
	}
}

func TestListening(t *testing.T) {
	cases := []struct {
		s    model.Socket
		want bool
	}{
		{model.Socket{Port: 80, State: "LISTEN"}, true},
		{model.Socket{Port: 53, Protocol: "UDP", State: "OPEN"}, true},
		{model.Socket{Port: 5000, State: "OPEN", RemotePort: 53}, false},
		{model.Socket{Port: 40000, State: "ESTABLISHED", RemotePort: 443}, false},
		{model.Socket{State: "LISTEN"}, false},
	}
	for _, tc := range cases {
		if got := Listening(model.Process{Sockets: []model.Socket{tc.s}}); got != tc.want {
			t.Errorf("%+v: Listening = %v, want %v", tc.s, got, tc.want)
		}
	}
}

func TestSummarize(t *testing.T) {
	redis := proc(700, "redis-server")
	redis.Container = "docker: 3f2a"
	redisRes := result(model.Source{Type: model.SourceContainer, Name: "docker"}, nil, initP, redis)
	redisRes.Container = &model.ContainerMatch{Runtime: "docker", Name: "redis"}
	other := result(model.Source{Type: model.SourceContainer, Name: "docker"}, nil, initP, proc(710, "app"))
	other.Process.Container = "docker: 9e1b"

	results := []model.Result{
		result(unknown, rootWarn, initP, proc(4411, "miner")),
		result(systemd("nginx.service"), nil, initP, worker),
		result(systemd("nginx.service"), rootWarn, initP, nginx),
		result(systemd("ssh.service"), nil, initP, sshd),
		redisRes,
		other,
		result(shell, nil, initP, sshd, bash),
	}
	got := Summarize(results, false)
	want := []Group{
		{Type: model.SourceSystemd, Name: "nginx.service", Count: 2, PIDs: []int{800, 801}, WarningPIDs: []int{800}, Commands: []string{"nginx"}},
		{Type: model.SourceSystemd, Name: "ssh.service", Count: 1, PIDs: []int{900}, WarningPIDs: []int{}, Commands: []string{"sshd"}},
		{Type: model.SourceContainer, Name: "9e1b (docker)", Count: 1, PIDs: []int{710}, WarningPIDs: []int{}, Commands: []string{"app"}},
		{Type: model.SourceContainer, Name: "redis (docker)", Count: 1, PIDs: []int{700}, WarningPIDs: []int{}, Commands: []string{"redis-server"}},
		{Type: model.SourceShell, Name: "bash", Count: 1, PIDs: []int{950}, WarningPIDs: []int{}, Commands: []string{"bash"}},
		{Type: model.SourceUnknown, Name: "", Count: 1, PIDs: []int{4411}, WarningPIDs: []int{4411}, Commands: []string{"miner"}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Summarize:\ngot  %+v\nwant %+v", got, want)
	}
	if Summarize(nil, false) != nil {
		t.Error("no results should give no groups")
	}
}

func TestTreeMergesAncestries(t *testing.T) {
	results := []model.Result{
		result(systemd("init.scope"), nil, initP),
		result(systemd("nginx.service"), rootWarn, initP, nginx),
		result(systemd("nginx.service"), nil, initP, nginx, worker),
		result(systemd("ssh.service"), nil, initP, sshd),
		result(shell, nil, initP, sshd, bash),
	}
	roots := Tree(results, false)
	if len(roots) != 1 || roots[0].PID != 1 || roots[0].Context {
		t.Fatalf("want one root, PID 1, matched; got %+v", roots)
	}
	kids := roots[0].Children
	if len(kids) != 2 || kids[0].PID != 800 || kids[1].PID != 900 {
		t.Fatalf("PID 1's children should be 800 and 900 in PID order, got %+v", kids)
	}
	if n := kids[0]; len(n.Children) != 1 || n.Children[0].PID != 801 || n.Source.Name != "nginx.service" || len(n.Warnings) != 1 {
		t.Errorf("nginx node wrong: %+v", n)
	}
	if n := kids[1].Children; len(n) != 1 || n[0].PID != 950 || n[0].Source.Type != model.SourceShell {
		t.Errorf("bash should hang under sshd with its own source: %+v", n)
	}
}

// A program's sockets on one port are one entry; what it only connects to and
// closed sockets are none.
func TestPorts(t *testing.T) {
	sock := func(port int, protocol, address, state string) model.Socket {
		return model.Socket{Port: port, Protocol: protocol, Address: address, State: state}
	}
	own := sock(80, "TCP", "0.0.0.0", "LISTEN")
	own.OwnNetwork = true
	client := sock(40000, "UDP", "10.0.0.1", "OPEN")
	client.RemotePort = 53
	a := model.Process{PID: 10, Sockets: []model.Socket{
		own, sock(443, "TCP6", "::", "LISTEN"), sock(443, "TCP", "0.0.0.0", "LISTEN"), sock(443, "TCP", "10.0.0.1", "ESTABLISHED"), client,
	}}
	b := model.Process{PID: 11, Sockets: []model.Socket{sock(443, "TCP", "0.0.0.0", "LISTEN"), sock(53, "UDP", "0.0.0.0", "OPEN"), sock(53, "TCP", "127.0.0.1", "LISTEN")}}
	want := []model.ListeningPort{
		{Port: 53, Protocol: "TCP", Addresses: []string{"127.0.0.1"}},
		{Port: 53, Protocol: "UDP", Addresses: []string{"0.0.0.0"}},
		{Port: 443, Protocol: "TCP", Addresses: []string{"0.0.0.0", "::"}},
		{Port: 80, Protocol: "TCP", Addresses: []string{"0.0.0.0"}, OwnNetwork: true},
	}
	if got := Ports(a, b); !reflect.DeepEqual(got, want) {
		t.Errorf("got  %+v\nwant %+v", got, want)
	}

	results := []model.Result{result(shell, nil, initP, a), result(shell, nil, initP, b)}
	if got := Summarize(results, true); len(got) != 1 || !reflect.DeepEqual(got[0].Ports, want) {
		t.Errorf("the source's ports: %+v", got)
	}
	if got := Tree(results, true)[0].Children; !reflect.DeepEqual(got[0].Ports, Ports(a)) || !reflect.DeepEqual(got[1].Ports, Ports(b)) {
		t.Errorf("each process's ports: %+v, %+v", got[0].Ports, got[1].Ports)
	}
	if Summarize(results, false)[0].Ports != nil || Tree(results, false)[0].Children[0].Ports != nil {
		t.Error("ports only when asked for")
	}
}

func TestTreeKeepsAncestorsForContext(t *testing.T) {
	// Only bash matched: init and sshd are there to connect it.
	roots := Tree([]model.Result{result(shell, nil, initP, sshd, bash)}, false)
	if len(roots) != 1 || !roots[0].Context || roots[0].Source != nil {
		t.Fatalf("init should be a context node, got %+v", roots)
	}
	s := roots[0].Children[0]
	if !s.Context || s.Children[0].Context || s.Children[0].PID != 950 {
		t.Errorf("sshd should be context and bash a match: %+v", s)
	}
}

func TestTreePlacesProcessByItsOwnAnalysis(t *testing.T) {
	// The child's chain was cut at a reused parent PID, while another chain
	// still runs through it: the process's own analysis decides.
	orphan := proc(600, "daemon")
	orphan.ParentExited, orphan.PPID = true, 450
	other := result(shell, nil, initP, proc(450, "newcomer"), proc(460, "child"))
	roots := Tree([]model.Result{result(unknown, nil, orphan), other}, false)

	var daemon *Node
	for _, r := range roots {
		if r.PID == 600 {
			daemon = r
		}
	}
	if daemon == nil || !daemon.ParentExited || daemon.PPID != 450 {
		t.Fatalf("the orphan should be a root marked as its parent exited, got %+v", roots)
	}
}

func TestTreeNeverLoops(t *testing.T) {
	a, b := proc(10, "a"), proc(20, "b")
	// Two chains disagreeing about which of the two is the parent.
	roots := Tree([]model.Result{
		result(shell, nil, a, b),
		{Process: a, Ancestry: []model.Process{b, a}, Source: shell},
	}, false)
	count := 0
	var walk func([]*Node)
	walk = func(ns []*Node) {
		for _, n := range ns {
			count++
			walk(n.Children)
		}
	}
	walk(roots)
	if count != 2 {
		t.Errorf("each process should appear once, got %d nodes: %+v", count, roots)
	}
}

// A process traced through its session's leader hangs under it, past what
// adopted it.
func TestTreeSessionLeader(t *testing.T) {
	sh := model.Process{PID: 50, PPID: 1, Command: "bash"}
	app := model.Process{PID: 60, PPID: 1, Command: "node", ParentExited: true, SessionLeader: 50}
	top := model.Process{PID: 1, Command: "init"}
	roots := Tree([]model.Result{
		{Process: app, Ancestry: []model.Process{top, sh, app}, Source: model.Source{Type: model.SourceShell, Name: "bash"}},
	}, false)
	if len(roots) != 1 || len(roots[0].Children) != 1 || len(roots[0].Children[0].Children) != 1 {
		t.Fatalf("roots = %+v, want init, bash and node in one line", roots)
	}
	if n := roots[0].Children[0].Children[0]; n.PID != 60 || !n.ParentExited || n.PPID != 1 || n.SessionLeader != 50 {
		t.Errorf("node = %+v, want it orphaned, with PPID 1 and session leader 50", n)
	}
}

// launchd has a result for each job whose port it holds.
func TestTreeOfJobPorts(t *testing.T) {
	job := func(label string, port int) model.Result {
		launchd := model.Process{PID: 1, Command: "launchd", Sockets: []model.Socket{{Port: port, Protocol: "TCP", Address: "127.0.0.1", State: "LISTEN"}}}
		return result(model.Source{Type: model.SourceLaunchd, Name: label}, nil, launchd)
	}
	roots := Tree([]model.Result{job("com.openssh.sshd", 22), job("com.apple.ftp-proxy", 8021), job("com.apple.ftp-proxy", 8022)}, true)
	if len(roots) != 1 || roots[0].Source.Name != "com.openssh.sshd, com.apple.ftp-proxy" || len(roots[0].Ports) != 3 {
		t.Errorf("got %+v of %+v", roots[0], roots[0].Source)
	}
}
