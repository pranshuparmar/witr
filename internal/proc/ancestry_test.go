package proc

import (
	"fmt"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/pranshuparmar/witr/pkg/model"
)

func processMapReader(processes map[int]model.Process) func(int) (model.Process, error) {
	return func(pid int) (model.Process, error) {
		process, ok := processes[pid]
		if !ok {
			return model.Process{}, fmt.Errorf("process %d not found", pid)
		}
		return process, nil
	}
}

func TestResolveAncestryOrdersParentChainFromRoot(t *testing.T) {
	now := time.Now()
	processes := map[int]model.Process{
		1:   {PID: 1, Command: "init", StartedAt: now.Add(-3 * time.Hour)},
		100: {PID: 100, PPID: 1, Command: "shell", StartedAt: now.Add(-2 * time.Hour)},
		200: {PID: 200, PPID: 100, Command: "worker", StartedAt: now.Add(-time.Hour)},
	}

	chain, err := resolveAncestry(200, processMapReader(processes), allGone)
	if err != nil {
		t.Fatalf("resolveAncestry: %v", err)
	}

	want := []int{1, 100, 200}
	if len(chain) != len(want) {
		t.Fatalf("chain length = %d, want %d: %+v", len(chain), len(want), chain)
	}
	for i, pid := range want {
		if chain[i].PID != pid {
			t.Errorf("chain[%d].PID = %d, want %d", i, chain[i].PID, pid)
		}
	}
}

func TestResolveAncestryStopsBeforeRecycledParentPID(t *testing.T) {
	now := time.Now()
	processes := map[int]model.Process{
		// PID 100 now belongs to an unrelated process that started after its
		// supposed child. It must not be included in the returned chain.
		100: {PID: 100, PPID: 1, Command: "unrelated-shell", StartedAt: now.Add(-30 * time.Minute)},
		200: {PID: 200, PPID: 100, Command: "parent", StartedAt: now.Add(-2 * time.Hour)},
		300: {PID: 300, PPID: 200, Command: "worker", StartedAt: now.Add(-time.Hour)},
	}

	chain, err := resolveAncestry(300, processMapReader(processes), allGone)
	if err != nil {
		t.Fatalf("resolveAncestry: %v", err)
	}

	want := []int{200, 300}
	if len(chain) != len(want) {
		t.Fatalf("chain length = %d, want %d: %+v", len(chain), len(want), chain)
	}
	for i, pid := range want {
		if chain[i].PID != pid {
			t.Errorf("chain[%d].PID = %d, want %d", i, chain[i].PID, pid)
		}
	}
	if !chain[0].ParentExited || chain[1].ParentExited {
		t.Errorf("only the process whose parent PID was reused should be marked: %+v", chain)
	}
}

func TestResolveAncestryMarksMissingParent(t *testing.T) {
	// Windows never re-parents, so a dead parent's PID simply stops existing.
	processes := map[int]model.Process{
		300: {PID: 300, PPID: 999, Command: "worker"},
	}

	chain, err := resolveAncestry(300, processMapReader(processes), allGone)
	if err != nil {
		t.Fatalf("resolveAncestry: %v", err)
	}
	if len(chain) != 1 || !chain[0].ParentExited {
		t.Fatalf("chain = %+v, want [300] marked ParentExited", chain)
	}
}

// allGone treats every unreadable PID as one that no longer exists.
func allGone(int) bool { return true }

func TestResolveAncestryExplainsUnreadableTarget(t *testing.T) {
	none := map[int]model.Process{}

	_, err := resolveAncestry(42, processMapReader(none), allGone)
	if err == nil || !strings.Contains(err.Error(), "process 42 does not exist") {
		t.Errorf("a missing target should say it does not exist, got %v", err)
	}
	_, err = resolveAncestry(42, processMapReader(none), func(int) bool { return false })
	if err == nil || !strings.Contains(err.Error(), "insufficient permissions") {
		t.Errorf("a hidden target should say it can't be read, got %v", err)
	}
	// Under hidepid the read itself says the process doesn't exist, as
	// Linux's ReadProcess does; the message mustn't repeat that after saying
	// it exists.
	hidden := func(pid int) (model.Process, error) {
		return model.Process{}, fmt.Errorf("process %d does not exist", pid)
	}
	_, err = resolveAncestry(1, hidden, func(int) bool { return false })
	if err == nil || strings.Contains(err.Error(), "does not exist") || !strings.Contains(err.Error(), "process 1 exists but can't be read") {
		t.Errorf("the hidden target's message contradicts itself: %v", err)
	}
}

// A FreeBSD jail and Linux's hidepid hide PID 1. A process it adopted still
// shows as one, unless it leads its own session (a daemon, or a service PID 1
// started) or its session can't be read.
func TestResolveAncestryBelowHiddenInit(t *testing.T) {
	if _, known := initSession(); !known {
		t.Skip("PID 1's session isn't known here")
	}
	for _, tt := range []struct {
		name          string
		ppid, session int
		want          bool
	}{
		{"adopted", 1, 299, true},
		{"session leader", 1, 300, false},
		{"unknown session", 1, 0, false},
		{"hidden parent that isn't PID 1", 250, 299, false},
	} {
		processes := map[int]model.Process{300: {PID: 300, PPID: tt.ppid, Command: "worker", Session: tt.session}}
		chain, err := resolveAncestry(300, processMapReader(processes), func(int) bool { return false })
		if err != nil {
			t.Fatalf("%s: resolveAncestry: %v", tt.name, err)
		}
		if len(chain) != 1 || chain[0].ParentExited != tt.want {
			t.Errorf("%s: chain = %+v, want [300] with ParentExited %v", tt.name, chain, tt.want)
		}
	}
}

func TestResolveAncestryDoesNotClaimHiddenParentExited(t *testing.T) {
	// The parent exists but can't be read (another user's under a hidden /proc).
	processes := map[int]model.Process{300: {PID: 300, PPID: 250, Command: "worker"}}

	chain, err := resolveAncestry(300, processMapReader(processes), func(int) bool { return false })
	if err != nil {
		t.Fatalf("resolveAncestry: %v", err)
	}
	if len(chain) != 1 || chain[0].ParentExited {
		t.Fatalf("chain = %+v, want [300] without ParentExited", chain)
	}
}

func TestResolveAncestryWindowsSessionProcesses(t *testing.T) {
	// Windows starts explorer.exe through userinit.exe, which always exits.
	processes := map[int]model.Process{5228: {PID: 5228, PPID: 10024, Command: "Explorer.EXE"}}

	chain, err := resolveAncestry(5228, processMapReader(processes), allGone)
	if err != nil {
		t.Fatalf("resolveAncestry: %v", err)
	}
	if want := runtime.GOOS != "windows"; chain[0].ParentExited != want {
		t.Errorf("ParentExited = %v, want %v on %s", chain[0].ParentExited, want, runtime.GOOS)
	}
}

// Only Windows' own copies of the session processes are vouched for; a bare
// name (a process witr may not open) isn't held against one.
func TestWindowsSessionProcessPath(t *testing.T) {
	t.Setenv("SystemRoot", `C:\WINDOWS`)
	for _, tc := range []struct {
		p    model.Process
		want bool
	}{
		{model.Process{Command: "csrss.exe", Exe: `C:\Windows\System32\csrss.exe`}, true},
		{model.Process{Command: "Explorer.EXE", Exe: `C:\WINDOWS\Explorer.EXE`}, true},
		{model.Process{Command: "winlogon.exe", Exe: "winlogon.exe"}, true},
		{model.Process{Command: "wininit.exe"}, true},
		{model.Process{Command: "csrss.exe", Exe: `C:\Users\me\AppData\Local\Temp\csrss.exe`}, false},
		{model.Process{Command: "explorer.exe", Exe: `C:\Windows\System32\explorer.exe`}, false},
		{model.Process{Command: "svchost.exe", Exe: `C:\Windows\System32\svchost.exe`}, false},
	} {
		if got := WindowsSessionProcess(tc.p); got != tc.want {
			t.Errorf("WindowsSessionProcess(%s, %s) = %v, want %v", tc.p.Command, tc.p.Exe, got, tc.want)
		}
	}
}

func TestResolveAncestryWindowsKernelChildren(t *testing.T) {
	// Windows records System's start a few seconds after Registry's.
	now := time.Now()
	processes := map[int]model.Process{
		4:   {PID: 4, Command: "System", StartedAt: now.Add(-time.Hour + 5*time.Second)},
		232: {PID: 232, PPID: 4, Command: "Registry", StartedAt: now.Add(-time.Hour)},
	}

	chain, err := resolveAncestry(232, processMapReader(processes), allGone)
	if err != nil {
		t.Fatalf("resolveAncestry: %v", err)
	}
	onWindows := runtime.GOOS == "windows"
	if want := map[bool]int{true: 2, false: 1}[onWindows]; len(chain) != want || chain[len(chain)-1].ParentExited == onWindows {
		t.Errorf("chain = %+v; on %s want %d processes, Registry's parent exited: %v", chain, runtime.GOOS, want, !onWindows)
	}
}

func TestResolveAncestryStopsAtUnverifiableSessionParent(t *testing.T) {
	// wininit.exe's launcher exited and its PID now belongs to a service host
	// whose parent is services.exe, a child of wininit. Without elevation none
	// of their start times can be read.
	processes := map[int]model.Process{
		1044: {PID: 1044, PPID: 1444, Command: "svchost.exe"},
		1320: {PID: 1320, PPID: 1044, Command: "wininit.exe"},
		1444: {PID: 1444, PPID: 1320, Command: "services.exe"},
		4980: {PID: 4980, PPID: 1444, Command: "spoolsv.exe"},
	}

	chain, err := resolveAncestry(4980, processMapReader(processes), allGone)
	if err != nil {
		t.Fatalf("resolveAncestry: %v", err)
	}
	want := []int{1044, 1320, 1444, 4980}
	if runtime.GOOS == "windows" {
		want = []int{1320, 1444, 4980}
	}
	var got []int
	for _, p := range chain {
		got = append(got, p.PID)
		if p.ParentExited {
			t.Errorf("pid %d marked ParentExited; session processes never are, and nothing else lost its parent", p.PID)
		}
	}
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Errorf("chain = %v, want %v on %s", got, want, runtime.GOOS)
	}
}

func TestResolveAncestryKeepsVerifiedSessionParent(t *testing.T) {
	// explorer.exe started from a shell that is still running keeps it.
	now := time.Now()
	processes := map[int]model.Process{
		900:  {PID: 900, Command: "cmd.exe", StartedAt: now.Add(-2 * time.Hour)},
		5228: {PID: 5228, PPID: 900, Command: "explorer.exe", StartedAt: now.Add(-time.Hour)},
	}

	chain, err := resolveAncestry(5228, processMapReader(processes), allGone)
	if err != nil {
		t.Fatalf("resolveAncestry: %v", err)
	}
	if len(chain) != 2 || chain[0].PID != 900 {
		t.Errorf("chain = %+v, want PIDs [900 5228]", chain)
	}
}

func TestResolveAncestryDetectsAdoption(t *testing.T) {
	now := time.Now()
	initProc := model.Process{PID: 1, Command: "init", Session: 1, StartedAt: now.Add(-3 * time.Hour)}

	tests := []struct {
		name   string
		child  model.Process
		leader *model.Process // the child's session leader, nil when it has exited
		want   bool
		traced bool // through leader
	}{
		{
			name:  "launching shell exited",
			child: model.Process{PID: 300, PPID: 1, Session: 250, StartedAt: now.Add(-time.Hour)},
			want:  true,
		},
		{
			// e.g. `bash -c 'cmd &'` from a terminal that stays open: the
			// intermediate shell exited, the terminal's shell did not.
			name:   "launching shell still running",
			child:  model.Process{PID: 300, PPID: 1, Session: 250, StartedAt: now.Add(-time.Hour)},
			leader: &model.Process{PID: 250, PPID: 1, Session: 250, StartedAt: now.Add(-2 * time.Hour)},
			want:   true,
			traced: true,
		},
		{
			name:   "session leader's PID now names a newer process",
			child:  model.Process{PID: 300, PPID: 1, Session: 250, StartedAt: now.Add(-time.Hour)},
			leader: &model.Process{PID: 250, PPID: 1, Session: 250, StartedAt: now.Add(-time.Minute)},
			want:   true,
		},
		{
			name:  "session leader, e.g. a service or daemon",
			child: model.Process{PID: 300, PPID: 1, Session: 300, StartedAt: now.Add(-time.Hour)},
			want:  false,
		},
		{
			name:  "parent in the same session",
			child: model.Process{PID: 300, PPID: 1, Session: 1, StartedAt: now.Add(-time.Hour)},
			want:  false,
		},
		{
			name:  "session unknown",
			child: model.Process{PID: 300, PPID: 1, StartedAt: now.Add(-time.Hour)},
			want:  false,
		},
	}
	for _, tt := range tests {
		processes := map[int]model.Process{1: initProc, 300: tt.child}
		if tt.leader != nil {
			processes[tt.leader.PID] = *tt.leader
		}

		chain, err := resolveAncestry(300, processMapReader(processes), allGone)
		if err != nil {
			t.Fatalf("%s: resolveAncestry: %v", tt.name, err)
		}
		want, leader := []int{1, 300}, 0
		if tt.traced {
			want, leader = []int{1, tt.leader.PID, 300}, tt.leader.PID
		}
		if got := chainPIDs(chain); !slices.Equal(got, want) {
			t.Fatalf("%s: chain = %v, want %v; adoption must not cut the chain", tt.name, got, want)
		}
		last := chain[len(chain)-1]
		if last.ParentExited != tt.want || last.SessionLeader != leader || last.Orphaned() != (tt.want && !tt.traced) {
			t.Errorf("%s: ParentExited %v, SessionLeader %d, Orphaned %v; want %v, %d", tt.name, last.ParentExited, last.SessionLeader, last.Orphaned(), tt.want, leader)
		}
	}
}

func chainPIDs(chain []model.Process) []int {
	var pids []int
	for _, p := range chain {
		pids = append(pids, p.PID)
	}
	return pids
}

// Where the process that started another has exited, the walk goes on from the
// leader of the session it was forked in, whatever its parent PID says now.
func TestResolveAncestryThroughSessionLeader(t *testing.T) {
	now := time.Now()
	at := func(hours int) time.Time { return now.Add(-time.Duration(hours) * time.Hour) }
	base := map[int]model.Process{
		1:   {PID: 1, Command: "init", Session: 1, StartedAt: at(20)},
		90:  {PID: 90, PPID: 1, Command: "terminal", Session: 90, StartedAt: at(10)},
		100: {PID: 100, PPID: 90, Command: "zsh", Session: 100, StartedAt: at(9)},
		300: {PID: 300, PPID: 1, Command: "node", Session: 100, StartedAt: at(5)},
		301: {PID: 301, PPID: 300, Command: "esbuild", Session: 100, StartedAt: at(4)},
	}
	for _, tt := range []struct {
		name    string
		target  int
		change  map[int]model.Process
		want    []int
		leaders map[int]int // SessionLeader of those that have one
	}{
		{"adopted by init", 300, nil, []int{1, 90, 100, 300}, map[int]int{300: 100}},
		{"started by the one adopted", 301, nil, []int{1, 90, 100, 300, 301}, map[int]int{300: 100}},
		{"parent gone, not re-parented yet", 300, map[int]model.Process{
			300: {PID: 300, PPID: 250, Command: "node", Session: 100, StartedAt: at(5)},
		}, []int{1, 90, 100, 300}, map[int]int{300: 100}},
		{"parent's PID reused", 300, map[int]model.Process{
			250: {PID: 250, PPID: 1, Command: "other", Session: 250, StartedAt: at(1)},
			300: {PID: 300, PPID: 250, Command: "node", Session: 100, StartedAt: at(5)},
		}, []int{1, 90, 100, 300}, map[int]int{300: 100}},
		// The terminal was itself started from a shell that is still there.
		{"twice in one chain", 300, map[int]model.Process{
			50:  {PID: 50, PPID: 1, Command: "bash", Session: 50, StartedAt: at(12)},
			90:  {PID: 90, PPID: 1, Command: "tmux: server", Session: 90, StartedAt: at(10)},
			95:  {PID: 95, PPID: 1, Command: "script", Session: 50, StartedAt: at(10)},
			100: {PID: 100, PPID: 95, Command: "zsh", Session: 100, StartedAt: at(9)},
		}, []int{1, 50, 95, 100, 300}, map[int]int{300: 100, 95: 50}},
		{"leader's own parent exited", 300, map[int]model.Process{
			100: {PID: 100, PPID: 90, Command: "zsh", Session: 100, StartedAt: at(11)},
		}, []int{100, 300}, map[int]int{300: 100}},
		{"leader exited", 300, map[int]model.Process{100: {}}, []int{1, 300}, nil},
		{"leader's PID is in another session", 300, map[int]model.Process{
			100: {PID: 100, PPID: 90, Command: "zsh", Session: 90, StartedAt: at(9)},
		}, []int{1, 300}, nil},
		{"leader is newer", 300, map[int]model.Process{
			100: {PID: 100, PPID: 90, Command: "zsh", Session: 100, StartedAt: at(1)},
		}, []int{1, 300}, nil},
		{"leader below it, which can't be", 300, map[int]model.Process{
			100: {PID: 100, PPID: 300, Command: "zsh", Session: 100, StartedAt: at(5)},
		}, []int{100, 300}, map[int]int{300: 100}},
	} {
		processes := map[int]model.Process{}
		for _, m := range []map[int]model.Process{base, tt.change} {
			for pid, p := range m {
				processes[pid] = p
				if p.PID == 0 {
					delete(processes, pid)
				}
			}
		}
		chain, err := resolveAncestry(tt.target, processMapReader(processes), allGone)
		if err != nil {
			t.Fatalf("%s: %v", tt.name, err)
		}
		if got := chainPIDs(chain); !slices.Equal(got, tt.want) {
			t.Errorf("%s: chain = %v, want %v", tt.name, got, tt.want)
		}
		for _, p := range chain {
			if p.SessionLeader != tt.leaders[p.PID] {
				t.Errorf("%s: SessionLeader of %d = %d, want %d", tt.name, p.PID, p.SessionLeader, tt.leaders[p.PID])
			}
		}
	}
}

// rc.d starts a service in the session of whoever runs its script, which says
// less than the service its pidfile names. Elsewhere a service manager starts
// each in a session of its own.
func TestResolveAncestrySessionOfRcService(t *testing.T) {
	now := time.Now()
	chain, err := resolveAncestry(300, processMapReader(map[int]model.Process{
		1:   {PID: 1, Command: "init", Session: 1, StartedAt: now.Add(-3 * time.Hour)},
		100: {PID: 100, PPID: 1, Command: "sh", Session: 100, StartedAt: now.Add(-2 * time.Hour)},
		300: {PID: 300, PPID: 1, Command: "app", Session: 100, Service: "app", StartedAt: now.Add(-time.Hour)},
	}), allGone)
	if err != nil {
		t.Fatal(err)
	}
	want := []int{1, 100, 300}
	if runtime.GOOS != "linux" { // a launchd job or a Windows service is no orphan
		want = []int{1, 300}
	}
	if got := chainPIDs(chain); !slices.Equal(got, want) {
		t.Errorf("chain = %v, want %v", got, want)
	}
}

// PID 1 of a small VM or container can be in session 0, which on Linux is a
// session like any other; elsewhere 0 means it couldn't be read.
func TestResolveAncestryAdoptedByInitInSessionZero(t *testing.T) {
	now := time.Now()
	for _, tt := range []struct {
		name    string
		session int
		want    bool
	}{
		{"launching shell exited", 250, runtime.GOOS == "linux"},
		{"session leader", 300, false},
		{"started by init itself", 0, false},
	} {
		chain, err := resolveAncestry(300, processMapReader(map[int]model.Process{
			1:   {PID: 1, Command: "init", StartedAt: now.Add(-3 * time.Hour)},
			300: {PID: 300, PPID: 1, Session: tt.session, StartedAt: now.Add(-time.Hour)},
		}), allGone)
		if err != nil || len(chain) != 2 {
			t.Fatalf("%s: chain = %+v, %v", tt.name, chain, err)
		}
		if got := chain[1].ParentExited; got != tt.want {
			t.Errorf("%s: ParentExited = %v, want %v", tt.name, got, tt.want)
		}
	}
}

// A parent that starts a child and then a session of its own (setsid) is
// in another session than its child, as an adopter is, but it's alive and the
// child's real parent: only a parent that adopts orphans counts as adopting.
func TestResolveAncestrySetsidParentDidNotAdopt(t *testing.T) {
	now := time.Now()
	processes := map[int]model.Process{
		1:   {PID: 1, Command: "init", Session: 1, StartedAt: now.Add(-3 * time.Hour)},
		400: {PID: 400, PPID: 1, Command: "python3", Session: 400, StartedAt: now.Add(-2 * time.Hour)},
		401: {PID: 401, PPID: 400, Command: "sleep", Session: 350, StartedAt: now.Add(-time.Hour)},
	}
	chain, err := resolveAncestry(401, processMapReader(processes), allGone)
	if err != nil {
		t.Fatal(err)
	}
	if len(chain) != 3 || chain[2].ParentExited {
		t.Errorf("chain = %+v; want init, python3, sleep with no exited parent", chain)
	}
}

func TestResolveAncestryKeepsParentsWithUnknownStartTimes(t *testing.T) {
	processes := map[int]model.Process{
		1:   {PID: 1, Command: "init"},
		200: {PID: 200, PPID: 1, Command: "worker"},
	}

	chain, err := resolveAncestry(200, processMapReader(processes), allGone)
	if err != nil {
		t.Fatalf("resolveAncestry: %v", err)
	}
	if len(chain) != 2 || chain[0].PID != 1 || chain[1].PID != 200 {
		t.Fatalf("chain = %+v, want PIDs [1 200]", chain)
	}
}

func TestResolveAncestryKeepsEqualStartTimes(t *testing.T) {
	startedAt := time.Now()
	processes := map[int]model.Process{
		1:   {PID: 1, Command: "init", StartedAt: startedAt.Add(-time.Hour)},
		100: {PID: 100, PPID: 1, Command: "fast-parent", StartedAt: startedAt},
		200: {PID: 200, PPID: 100, Command: "fast-child", StartedAt: startedAt},
	}

	chain, err := resolveAncestry(200, processMapReader(processes), allGone)
	if err != nil {
		t.Fatalf("resolveAncestry: %v", err)
	}
	if len(chain) != 3 || chain[0].PID != 1 || chain[1].PID != 100 || chain[2].PID != 200 {
		t.Fatalf("chain = %+v, want PIDs [1 100 200]", chain)
	}
}

// A chain deeper than deepChain is handed to prefetchChain once, from the
// process the walk has reached, so the rest reads ahead in one go.
func TestDeepChainPrefetch(t *testing.T) {
	old := prefetchChain
	t.Cleanup(func() { prefetchChain = old })
	var asked []int
	ended := 0
	prefetchChain = func(pid int) func() {
		asked = append(asked, pid)
		return func() { ended++ }
	}
	read := func(pid int) (model.Process, error) {
		return model.Process{PID: pid, PPID: pid - 1, Command: "p"}, nil
	}
	gone := func(int) bool { return false }

	if _, err := resolveAncestry(5, read, gone); err != nil || len(asked) != 0 {
		t.Errorf("a short chain shouldn't prefetch: %v (%v)", asked, err)
	}
	chain, err := resolveAncestry(30, read, gone)
	if err != nil || len(chain) != 30 {
		t.Fatalf("chain of %d (%v), want 30", len(chain), err)
	}
	if want := []int{30 - deepChain}; !slices.Equal(asked, want) || ended != 1 {
		t.Errorf("prefetch asked for %v and ended %d times, want %v once", asked, ended, want)
	}
}
