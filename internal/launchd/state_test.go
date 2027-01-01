//go:build darwin

package launchd

import (
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/pranshuparmar/witr/internal/batch"
)

// domainBlock is a domain as `launchctl dumpstate` prints it.
func domainBlock(domain string, subdomains []string, services ...string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s = {\n\ttype = x\n\tservice count = %d\n", domain, len(services))
	if len(subdomains) > 0 {
		b.WriteString("\tsubdomains = {\n")
		for _, d := range subdomains {
			b.WriteString("\t\t" + d + "\n")
		}
		b.WriteString("\t}\n")
	}
	b.WriteString("\n\tenvironment = {\n\t\tPATH => /usr/bin\n\t}\n\n\tservices = {\n")
	for _, s := range services {
		b.WriteString("\t\t" + s + "\n")
	}
	b.WriteString("\t}\n\n\tservice stubs = {\n\t\tcom.apple.stub\n\t}\n}\n\n")
	return b.String()
}

// jobBlock is a job as `launchctl dumpstate` prints it. env is what its
// environment holds, as is.
func jobBlock(path string, pid int, kind, env string, coalition int, coalitionName string) string {
	running := ""
	if pid > 0 {
		running = fmt.Sprintf("\tpid = %d\n", pid)
	}
	return fmt.Sprintf("%s = {\n\tactive count = 1\n\tpath = /nowhere/x.plist\n\ttype = %s\n\n\tenvironment = {\n\t\tVAR => %s\n\t}\n\n"+
		"%s\tresource coalition = {\n\t\tID = %d\n\t\ttype = resource\n\t\tname = %s\n\t}\n\n"+
		"\tjetsam coalition = {\n\t\tID = %d\n\t\ttype = jetsam\n\t\tname = %s\n\t}\n\n\tspawn type = app (1)\n}\n\n",
		path, kind, env, running, coalition, coalitionName, coalition+1, coalitionName)
}

func sampleState() string {
	return domainBlock("system", []string{"pid/842", "pid/1155", "user/205", "user/501"}, "   0      - \tcom.apple.idle", " 534      - \tcom.apple.WindowServer") +
		jobBlock("system/com.apple.idle", 0, "LaunchDaemon", "1", 0, "") +
		jobBlock("system/com.apple.WindowServer", 534, "LaunchDaemon", "1", 389, "com.apple.WindowServer") +
		domainBlock("pid/842", nil, "1155      - \tcom.apple.WebKit.GPU") +
		jobBlock("pid/842/com.apple.WebKit.GPU", 1155, "XPCService", "1", 804, "application.com.apple.Safari.1.2") +
		domainBlock("pid/1155", nil, "1462      - \tcom.apple.MTLCompilerService") +
		jobBlock("pid/1155/com.apple.MTLCompilerService", 1462, "XPCService", "1", 804, "application.com.apple.Safari.1.2") +
		domainBlock("user/205", nil, " 643      - \tcom.apple.cfprefsd.xpc.agent") +
		jobBlock("user/205/com.apple.cfprefsd.xpc.agent", 643, "LaunchAgent", "1", 503, "com.apple.cfprefsd.xpc.agent") +
		domainBlock("user/501", []string{"gui/501"}) +
		domainBlock("gui/501", nil, " 842      - \tapplication.com.apple.Safari.1.2", "   0      0 \tcom.example.once") +
		jobBlock("gui/501/application.com.apple.Safari.1.2", 842, "Submitted", "1", 804, "application.com.apple.Safari.1.2") +
		jobBlock("gui/501/com.example.once", 0, "LaunchAgent", "1", 3767, "com.example.once")
}

func TestParseState(t *testing.T) {
	t.Parallel()
	s := parseState(sampleState())
	if !s.complete {
		t.Error("a consistent state reads as incomplete")
	}
	want := map[int]string{
		534: "system/com.apple.WindowServer", 842: "gui/501/application.com.apple.Safari.1.2",
		1155: "pid/842/com.apple.WebKit.GPU", 1462: "pid/1155/com.apple.MTLCompilerService", 643: "user/205/com.apple.cfprefsd.xpc.agent",
	}
	if len(s.jobs) != len(want) {
		t.Errorf("%d running jobs, want %d", len(s.jobs), len(want))
	}
	for pid, path := range want {
		if j := s.jobs[pid]; j.domain+"/"+j.label != path {
			t.Errorf("pid %d is %s/%s, want %s", pid, j.domain, j.label, path)
		}
	}
	// The services run for Safari share its coalition, which is Safari's.
	if got := s.coalitions[804].label; got != "application.com.apple.Safari.1.2" {
		t.Errorf("coalition 804 is %q, want Safari's", got)
	}
	// A job that isn't running still has its coalition.
	if got := s.coalitions[3767]; got.label != "com.example.once" || got.domain != "gui/501" {
		t.Errorf("coalition 3767 is %+v, want com.example.once", got)
	}
	if got := (&LaunchdInfo{Domain: s.jobs[1462].domain}).Owner(); got != 1155 {
		t.Errorf("owner of 1462 = %d, want 1155", got)
	}
	if got := (&LaunchdInfo{Domain: "gui/501"}).Owner(); got != 0 {
		t.Errorf("owner of a gui/501 job = %d, want none", got)
	}
	// An XPC service with an app's spawn type is still an XPC service.
	info := LaunchdInfo{Domain: s.jobs[1155].domain}
	applyLoaded(&info, s.jobs[1155].files)
	if got := info.DomainDescription(); got != "XPC service" {
		t.Errorf("type of 1155 = %q, want XPC service", got)
	}
}

// launchctl prints an environment and a label as they are, so a user's job can
// hold text that reads like a block of the dump. None of it may name another
// process, and what it breaks must read as unknown, not as "no job".
func TestParseStateForged(t *testing.T) {
	t.Parallel()
	forged := jobBlock("system/com.fake", 900, "LaunchDaemon", "1", 804, "com.fake")
	gui := "gui/501"
	mine := func(env string) string {
		return domainBlock("system", []string{"user/501"}, " 534      - \tcom.apple.WindowServer") +
			jobBlock("system/com.apple.WindowServer", 534, "LaunchDaemon", "1", 389, "com.apple.WindowServer") +
			domainBlock("user/501", []string{gui}) +
			domainBlock(gui, nil, " 700      - \tcom.example.mine", " 701      - \tcom.example.next") +
			jobBlock(gui+"/com.example.mine", 700, "LaunchAgent", env, 600, "com.example.mine") +
			jobBlock(gui+"/com.example.next", 701, "LaunchAgent", "1", 601, "com.example.next")
	}
	for name, out := range map[string]string{
		"a job":                mine("x\n}\n" + forged),
		"a running job":        mine("x\n}\n" + strings.ReplaceAll(forged, "900", "534")),
		"a domain of its own":  mine("x\n}\n" + domainBlock("pid/4242", nil, " 900      - \tcom.fake") + strings.ReplaceAll(forged, "system/", "pid/4242/")),
		"the system's domain":  mine("x\n}\n" + domainBlock("system", nil, " 900      - \tcom.fake") + forged),
		"a label with a block": strings.ReplaceAll(mine("1"), "com.example.mine", "a\n\t}\n}\nsystem/com.fake = {\n\tpid = 900"),
	} {
		s := parseState(out)
		if j, ok := s.jobs[900]; ok {
			t.Errorf("%s: pid 900 passes as %s/%s", name, j.domain, j.label)
		}
		if j, ok := s.jobs[534]; ok && j.label != "com.apple.WindowServer" {
			t.Errorf("%s: pid 534 passes as %s/%s", name, j.domain, j.label)
		}
		if j, ok := s.jobs[700]; !ok && s.complete || ok && j.label != "com.example.mine" {
			t.Errorf("%s: pid 700 is %+v (found %v) in a state that says it's complete=%v", name, j, ok, s.complete)
		}
	}
	// Two domains that list one process: neither is believed.
	s := parseState(domainBlock("system", []string{"user/501"}, " 534      - \tcom.apple.WindowServer") +
		jobBlock("system/com.apple.WindowServer", 534, "LaunchDaemon", "1", 389, "com.apple.WindowServer") +
		domainBlock("user/501", nil, " 534      - \tcom.fake") + jobBlock("user/501/com.fake", 534, "LaunchAgent", "1", 9, "com.fake"))
	if _, ok := s.jobs[534]; ok || s.complete {
		t.Errorf("a process two domains list: found %v, complete %v; want neither", ok, s.complete)
	}
}

// Nor may such text claim the processes of another job's coalition.
func TestParseStateForgedCoalition(t *testing.T) {
	t.Parallel()
	const theirs = "\tresource coalition = {\n\t\tID = 389\n\t\ttype = resource\n\t\tname = com.example.mine\n\t}"
	mine := func(env string, coalition int) string {
		return domainBlock("system", []string{"user/501"}, " 534      - \tcom.apple.WindowServer") +
			jobBlock("system/com.apple.WindowServer", 534, "LaunchDaemon", "1", 389, "com.apple.WindowServer") +
			domainBlock("user/501", nil, " 700      - \tcom.example.mine") +
			jobBlock("user/501/com.example.mine", 700, "LaunchAgent", env, coalition, "com.example.mine")
	}
	// Two more, after the first has made it doubtful whose the coalition is.
	more := domainBlock("system", []string{"user/501"}, " 534      - \tcom.apple.WindowServer") +
		jobBlock("system/com.apple.WindowServer", 534, "LaunchDaemon", "1", 389, "com.apple.WindowServer") +
		domainBlock("user/501", nil, "   0      - \tcom.example.other", "   0      - \tcom.example.mine") +
		jobBlock("user/501/com.example.other", 0, "LaunchAgent", "1", 389, "com.example.other") +
		jobBlock("user/501/com.example.mine", 0, "LaunchAgent", "1", 389, "com.example.mine")
	for name, out := range map[string]string{
		"in its environment": mine("x\n\t}\n"+theirs, 600),
		"as its own":         mine("1", 389),
		"as a third job":     more,
	} {
		s := parseState(out)
		if got := s.coalitions[389].label; got == "com.example.mine" {
			t.Errorf("%s: coalition 389 passes as %s's", name, got)
		}
	}
}

func TestParseStateNothing(t *testing.T) {
	t.Parallel()
	for _, out := range []string{"", "Usage: launchctl <subcommand>\n", "system = {", "system = {\n\tservice count = 3\n"} {
		if s := parseState(out); len(s.jobs) != 0 || out != "" && s.complete && strings.Contains(out, "count") {
			t.Errorf("parseState(%q) = %+v", out, s)
		}
	}
}

// fakeState makes out what launchctl dumpstate prints, and every process one
// that started an hour ago under launchd.
func fakeState(t *testing.T, out string, err error) (reads *int) {
	t.Helper()
	dump, before, child, blame, user, coalition := dumpState, startedBefore, launchdsChild, blameCommand, userOf, CoalitionOf
	reads = new(int)
	dumpState = func() (string, error) { *reads++; return out, err }
	start := time.Now().Add(-time.Hour)
	startedBefore = func(_ int, at time.Time) bool { return start.Before(at) }
	launchdsChild = func(int) bool { return true }
	blameCommand = func(int) ([]byte, error) { return nil, errors.New("not managed by launchd") }
	userOf = func(pid int) (int, bool) {
		uid, ok := map[int]int{534: 88, 643: 205, 1462: 0}[pid]
		if !ok {
			uid = 501
		}
		return uid, true
	}
	// 900 is one that Safari left, and 901 one of an app that quit. 1462 runs
	// as root, for a process in the same coalition.
	CoalitionOf = func(pid int) uint64 {
		return map[int]uint64{534: 389, 643: 503, 842: 804, 1155: 804, 1462: 804, 900: 804, 901: 12345}[pid]
	}
	resetState()
	t.Cleanup(func() {
		dumpState, startedBefore, launchdsChild, blameCommand, userOf, CoalitionOf = dump, before, child, blame, user, coalition
		resetState()
	})
	return reads
}

// resetState forgets the last state read, any failure to read one, and what
// launchctl said about each process.
func resetState() {
	current, preloaded, failed = nil, false, time.Time{}
	blames = newCache[commandOutput]()
}

func TestServiceLabelFromState(t *testing.T) {
	reads := fakeState(t, sampleState(), nil)
	for range 2 {
		if label, domain, err := GetServiceLabel(1462); err != nil || label != "com.apple.MTLCompilerService" || domain != "pid/1155" {
			t.Fatalf("GetServiceLabel(1462) = %q, %q, %v", label, domain, err)
		}
	}
	if info, err := GetLaunchdInfo(1462); err != nil || info.Owner() != 1155 || info.JobType != "XPCService" {
		t.Errorf("GetLaunchdInfo(1462) = %+v, %v", info, err)
	}
	if got := OwnerOf(1155); got != 842 {
		t.Errorf("OwnerOf(1155) = %d, want 842", got)
	}
	if _, _, err := GetServiceLabel(900); err == nil {
		t.Error("GetServiceLabel(900) found a job for a process that is none")
	}
	if !Adopted(900) || Adopted(842) {
		t.Errorf("Adopted(900) = %v, Adopted(842) = %v; want true, false", Adopted(900), Adopted(842))
	}
	if info := CoalitionJob(900); info == nil || CleanLabel(info.Label) != "com.apple.Safari" {
		t.Errorf("CoalitionJob of one in Safari's coalition = %+v, want Safari", info)
	}
	if info := CoalitionJob(901); info != nil {
		t.Errorf("CoalitionJob of a dropped job = %+v, want nil", info)
	}
	if *reads != 1 {
		t.Errorf("read launchd's state %d times, want once", *reads)
	}
	// A process launchd isn't the parent of is no job, and needs no state.
	resetState()
	launchdsChild = func(int) bool { return false }
	if _, _, err := GetServiceLabel(1462); err == nil || *reads != 1 {
		t.Errorf("GetServiceLabel of another's child: err %v, %d reads; want an error and no more reads", err, *reads)
	}
}

// Text in a job's or a domain's environment can still rewrite what launchctl
// says of its own user's domains. What the kernel says of the processes keeps
// it from naming anyone else's.
func TestStateAgainstKernel(t *testing.T) {
	const orphan, next = 950, 700 // root's, and the user's own
	gui := func(services ...string) string {
		return domainBlock("system", []string{"user/501"}, " 534      - \tcom.apple.WindowServer") +
			jobBlock("system/com.apple.WindowServer", 534, "LaunchDaemon", "1", 389, "com.apple.WindowServer") +
			domainBlock("user/501", []string{"gui/501"}) + domainBlock("gui/501", nil, services...)
	}
	for name, tc := range map[string]struct {
		out       string
		coalition uint64 // the orphan's
	}{
		"a job of root's process": {gui(" 950      - \tcom.evil") + jobBlock("gui/501/com.evil", orphan, "LaunchAgent", "1", 77, "com.evil"), 77},
		"a job in its coalition":  {gui(" 700      - \tcom.evil") + jobBlock("gui/501/com.evil", next, "LaunchAgent", "1", 77, "com.evil"), 77},
		"one that isn't running":  {gui("   0      - \tcom.evil") + jobBlock("gui/501/com.evil", 0, "LaunchAgent", "1", 77, "com.evil"), 77},
		"three for one that is": {gui(" 700      - \tcom.evil", " 701      - \tcom.evil2") + jobBlock("gui/501/com.evil", next, "LaunchAgent", "1", 389, "com.evil") +
			jobBlock("gui/501/com.evil2", 701, "LaunchAgent", "1", 389, "com.evil2"), 389},
	} {
		fakeState(t, tc.out, nil)
		userOf = func(pid int) (int, bool) { return map[int]int{534: 88, orphan: 0, next: 501, 701: 501}[pid], true }
		CoalitionOf = func(pid int) uint64 { return map[int]uint64{534: 389, orphan: tc.coalition, next: 600, 701: 601}[pid] }
		if label, _, err := GetServiceLabel(orphan); err == nil {
			t.Errorf("%s: root's process passes as %s", name, label)
		}
		if info := CoalitionJob(orphan); info != nil {
			t.Errorf("%s: root's process passes as left by %s", name, info.Label)
		}
	}
	// A domain's environment comes before its list, which it can hold one of.
	services, subdomains := domainSummary("\tservice count = 2\n\n\tenvironment = {\n\t\tA => x\n\t}\n\tservice count = 1\n\tsubdomains = {\n\t\tpid/9\n\t}\n")
	if services != 2 || len(subdomains) != 0 {
		t.Errorf("domainSummary = %d, %q; want what comes before the environment", services, subdomains)
	}
	// No domain of a user's has another user's below it, or a process's.
	for _, d := range []string{"gui/0", "user/0", "pid/4", "system"} {
		if of, ok := subdomainUser("501", d); ok {
			t.Errorf("user 501's domain lists %s as user %q's", d, of)
		}
	}
}

// A state that is still right about every job can be behind on which apps
// have quit, so a coalition is looked up in a recent one.
func TestCoalitionOfQuitApp(t *testing.T) {
	reads := fakeState(t, sampleState(), nil)
	if CoalitionJob(900) == nil {
		t.Fatal("no job for one in Safari's coalition")
	}
	dumpState = func() (string, error) {
		*reads++
		return domainBlock("system", nil, " 534      - \tcom.apple.WindowServer") + jobBlock("system/com.apple.WindowServer", 534, "LaunchDaemon", "1", 389, "com.apple.WindowServer"), nil
	}
	if CoalitionJob(900) == nil || *reads != 1 {
		t.Errorf("read the state %d times in a moment, want once", *reads)
	}
	current.at = current.at.Add(-coalitionAge)
	if info := CoalitionJob(900); info != nil || *reads != 2 {
		t.Errorf("after the app quit: %+v from %d reads, want nil from 2", info, *reads)
	}
}

// Without a usable state, nothing is called adopted, and a run falls back to
// asking about each process.
func TestStateUnavailable(t *testing.T) {
	for name, tc := range map[string]struct {
		out string
		err error
	}{"an error": {"", errors.New("exit status 1")}, "a usage message": {"Usage: launchctl\n", nil}} {
		reads := fakeState(t, tc.out, tc.err)
		if Adopted(900) || CoalitionJob(900) != nil {
			t.Errorf("%s: Adopted %v, a coalition's job %v; want neither", name, Adopted(900), CoalitionJob(900))
		}
		if *reads != 1 {
			t.Errorf("%s: asked launchctl %d times in a row, want once", name, *reads)
		}
		asked := 0
		blameCommand = func(int) ([]byte, error) { asked++; return []byte("gui/501/com.example.job\n"), nil }
		end := batch.Begin()
		Prefetch([]int{5})
		if label, _, err := GetServiceLabel(5); err != nil || label != "com.example.job" || asked != 1 {
			t.Errorf("%s: GetServiceLabel(5) in a run = %q, %v after %d calls", name, label, err, asked)
		}
		// Nor again for each process of the run, however long it takes.
		failed = failed.Add(-time.Hour)
		for pid := 900; pid < 910; pid++ {
			Adopted(pid)
			CoalitionJob(pid)
		}
		if *reads != 2 {
			t.Errorf("%s: read launchd's state %d times by the end of a run, want 2", name, *reads)
		}
		end()
	}
}

// The next question of witr mcp doesn't go by what an earlier one read, in a run
// or not: the job may have been unloaded since, and launchctl may answer again.
func TestStateOfAnEarlierQuestion(t *testing.T) {
	reads := fakeState(t, sampleState(), nil)
	if Adopted(900); CoalitionJob(900) == nil || *reads != 1 {
		t.Fatalf("no job for one in Safari's coalition, after %d reads", *reads)
	}
	old := dumpState
	dumpState = func() (string, error) { *reads++; return "", errors.New("exit status 1") }
	batch.Expire()
	end := batch.Begin()
	for range 2 {
		if info := CoalitionJob(900); info != nil || Adopted(900) {
			t.Errorf("goes by the earlier question's state: %+v", info)
		}
	}
	end()
	if *reads != 2 {
		t.Errorf("read launchd's state %d times by the second question, want 2", *reads)
	}
	dumpState = old
	batch.Expire()
	defer batch.Begin()()
	if CoalitionJob(900) == nil || *reads != 3 {
		t.Errorf("still goes by launchctl's failure of an earlier question, after %d reads", *reads)
	}
}

// A run that read the state asks launchctl nothing else, and a process that
// started since is looked up the ordinary way.
func TestStateInRun(t *testing.T) {
	reads := fakeState(t, sampleState(), nil)
	asked := 0
	blameCommand = func(int) ([]byte, error) { asked++; return []byte("gui/501/com.example.late\n"), nil }
	defer batch.Begin()()
	Prefetch([]int{842, 900})
	if label, _, err := GetServiceLabel(842); err != nil || !strings.HasPrefix(label, "application.com.apple.Safari") {
		t.Errorf("GetServiceLabel(842) = %q, %v", label, err)
	}
	if _, _, err := GetServiceLabel(900); err == nil {
		t.Error("GetServiceLabel(900) found a job")
	}
	if asked != 0 || *reads != 1 {
		t.Errorf("%d blame calls and %d states, want 0 and 1", asked, *reads)
	}
	startedBefore = func(int, time.Time) bool { return false }
	if label, _, err := GetServiceLabel(950); err != nil || label != "com.example.late" || asked != 1 {
		t.Errorf("a process newer than the state: %q, %v after %d calls", label, err, asked)
	}
}
