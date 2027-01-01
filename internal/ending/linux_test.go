//go:build linux

package ending

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	procpkg "github.com/pranshuparmar/witr/internal/proc"
	"github.com/pranshuparmar/witr/pkg/model"
)

// The journal is asked for its latest entries with all of their text, and
// gives them oldest first. One that never ends is cut off.
func TestJournalWithin(t *testing.T) {
	old := journalctl
	t.Cleanup(func() { journalctl = old })
	var asked []string
	says := `echo '{"__REALTIME_TIMESTAMP":"2000000","MESSAGE":"last"}'; echo '{"__REALTIME_TIMESTAMP":"1000000","MESSAGE":"first"}'`
	journalctl = func(ctx context.Context, args ...string) *exec.Cmd {
		asked = args
		return exec.CommandContext(ctx, "sh", "-c", says)
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	entries, _, ok := journalWithin(ctx, "-n", "2")
	if !ok || len(entries) != 2 || entries[0].message != "first" || entries[1].message != "last" {
		t.Errorf("%+v, ok %v", entries, ok)
	}
	if !slices.Contains(asked, "--all") || !slices.Contains(asked, "--reverse") {
		t.Errorf("asked for %q", asked)
	}
	// An entry of many megabytes, which anyone can log, is left out, and of a
	// journal without an end only so much is read, which counts as not all.
	says = `echo '{"MESSAGE":"last"}'; printf '{"MESSAGE":"'; head -c 5000000 /dev/zero | tr '\0' x; echo '"}'; echo '{"MESSAGE":"first"}'`
	if entries, _, ok := journalWithin(ctx); !ok || len(entries) != 2 || entries[0].message != "first" {
		t.Errorf("%d entries, ok %v", len(entries), ok)
	}
	says = `while echo '{"__REALTIME_TIMESTAMP":"1000000","MESSAGE":"` + strings.Repeat("x", 100000) + `"}'; do :; done`
	entries, _, ok = journalWithin(ctx)
	if ok || len(entries) == 0 || len(entries) > maxJournal/maxField+1 || len(entries[0].message) != maxField || ctx.Err() != nil {
		t.Errorf("%d entries of a journal without an end, ok %v, %v", len(entries), ok, ctx.Err())
	}
}

// A helper that a service's script ran for a moment doesn't make the service
// the program that was looked up; what the script starts for good does.
func TestUnitRuns(t *testing.T) {
	old := journalctl
	t.Cleanup(func() { journalctl = old })
	journalctl = func(ctx context.Context, _ ...string) *exec.Cmd { return exec.CommandContext(ctx, "true") }
	at := time.Date(2026, 12, 24, 18, 0, 0, 0, time.UTC)
	from := func(pid string, after time.Duration) entry {
		return entry{at: at.Add(after), fields: map[string]string{"_PID": pid, "_COMM": "tool"}}
	}
	u := unit{program: "/usr/bin/backup.sh", pid: 50}
	for _, tt := range []struct {
		name    string
		program string
		traces  []entry
		want    bool
	}{
		{"a helper", "tool", []entry{from("61", 0)}, false},
		{"a helper at every run", "tool", []entry{from("61", 0), from("71", time.Hour), from("81", 2*time.Hour)}, false},
		{"what a wrapper starts", "tool", []entry{from("61", 0), from("61", time.Minute)}, true},
		{"the main process", "tool", []entry{from("50", 0)}, true},
		{"its program", "Backup.sh", []entry{from("61", 0)}, true},
	} {
		if got := u.runs(tt.program, tt.traces); got != tt.want {
			t.Errorf("%s: %v", tt.name, got)
		}
	}
	// One that writes many lines wrote the last ones within seconds.
	journalctl = func(ctx context.Context, args ...string) *exec.Cmd {
		if slices.Contains(args, "_PID=61") && slices.Contains(args, "--until") {
			return exec.CommandContext(ctx, "echo", `{"MESSAGE":"started"}`)
		}
		return exec.CommandContext(ctx, "true")
	}
	if u := (unit{pid: 50}); !u.runs("tool", []entry{from("61", 0), from("61", time.Second)}) || u.runs("tool", []entry{from("62", 0), from("62", time.Second)}) {
		t.Error("whether it was there before its last lines")
	}
}

func TestEarlier(t *testing.T) {
	at := time.Date(2026, 12, 24, 18, 0, 0, 0, time.UTC)
	for _, tt := range []struct{ kernel, noted, want time.Time }{
		{at, time.Time{}, at},
		{at, at.Add(-18 * time.Hour), at.Add(-18 * time.Hour)}, // the clock was set forward since
		{at, at.Add(time.Second), at},
	} {
		if got := earlier(tt.kernel, tt.noted); !got.Equal(tt.want) {
			t.Errorf("earlier(%v, %v) = %v", tt.kernel, tt.noted, got)
		}
	}
	if boot := BootTime(); boot.IsZero() || boot.After(time.Now()) || boot.After(procpkg.BootTime()) {
		t.Errorf("this system started %v", boot)
	}
}

// Where the clock was set forward after a crash, a process that ran all the
// time seems to have started since: the kernel gives its start by today's clock.
func TestRunningAgainAfterAClockChange(t *testing.T) {
	oldList := listProcesses
	t.Cleanup(func() { listProcesses = oldList })
	kernelBoot := procpkg.BootTime()
	const change = 18 * time.Hour
	m := machine{boot: "b1", booted: kernelBoot.Add(-change)}
	// It crashed an hour after the start of the system.
	m.faults = []fault{{pid: 812, name: "shopd", signal: "SIGSEGV", at: m.booted.Add(time.Hour), when: moment{time.Hour, "b1"}}}
	for _, tt := range []struct {
		name    string
		started time.Duration // after the start, by the clock that only runs forward
		down    bool
	}{{"one that ran before it", time.Minute, true}, {"one that was started after it", 2 * time.Hour, false}} {
		listProcesses = func() ([]model.Process, error) {
			return []model.Process{{PID: 9, Command: "shopd", StartedAt: kernelBoot.Add(tt.started)}}, nil
		}
		if found := m.processes(search{since: m.booted}, nil, map[int]bool{}, false); len(found) == 1 != tt.down {
			t.Errorf("%s: %+v", tt.name, found)
		}
	}
}

// A program of the same name that another user runs isn't the one that crashed.
func TestRunningAgainAsAnotherUser(t *testing.T) {
	oldList := listProcesses
	t.Cleanup(func() { listProcesses = oldList })
	now := time.Now()
	m := machine{boot: "b1", booted: procpkg.BootTime(), faults: []fault{{pid: 812, name: "shopd", uid: "0", signal: "SIGSEGV", at: now.Add(-time.Minute)}}}
	for user, down := range map[string]bool{"root": false, "0": false, "nobody": true} {
		listProcesses = func() ([]model.Process, error) {
			return []model.Process{{PID: 9, Command: "shopd", User: user, StartedAt: now}}, nil
		}
		if found := m.processes(search{since: m.booted}, nil, map[int]bool{}, false); len(found) == 1 != down {
			t.Errorf("run by %s: %+v", user, found)
		}
	}
}

// A service that crashed as root, before it changed to its own user, runs again
// as that user. A program of its name that isn't its main process is another
// one's: cron.service has every user's jobs.
func TestRunningAgainInItsService(t *testing.T) {
	oldList, oldMain := listProcesses, isMain
	t.Cleanup(func() { listProcesses, isMain = oldList, oldMain })
	now := time.Now()
	listProcesses = func() ([]model.Process, error) {
		return []model.Process{{PID: 9, Command: "shopd", User: "shop", StartedAt: now}}, nil
	}
	for _, tc := range []struct {
		crashed, mainOf string
		down            bool
	}{{"shop.service", "shop.service", false}, {"cron.service", "", true}, {"user@1000.service", "user@1000.service", true}, {"", "", true}} {
		isMain = func(_ int, service string) bool { return service == tc.mainOf }
		m := machine{boot: "b1", booted: procpkg.BootTime(), faults: []fault{{pid: 812, name: "shopd", uid: "0", unit: tc.crashed, signal: "SIGSEGV", at: now.Add(-time.Minute)}}}
		if found := m.processes(search{since: m.booted}, nil, map[int]bool{}, false); len(found) == 1 != tc.down {
			t.Errorf("crashed in %q, the main process of %q: %+v", tc.crashed, tc.mainOf, found)
		}
	}
}

// A program that only logged something, in a service that explains nothing
// about it, is told of with that service.
func TestLastWordsInAService(t *testing.T) {
	oldList := listProcesses
	t.Cleanup(func() { listProcesses = oldList })
	listProcesses = func() ([]model.Process, error) { return nil, nil }
	said := entry{at: time.Now().Add(-time.Hour), message: "ready", fields: map[string]string{"_COMM": "chatd", "_PID": "999999999", "_SYSTEMD_UNIT": "chat.service", "_BOOT_ID": "b1"}}
	m := machine{boot: "b1", booted: procpkg.BootTime()}
	for alone, want := range map[bool]int{true: 1, false: 0} {
		found := m.processes(search{name: "chatd"}, []entry{said}, map[int]bool{}, alone)
		if len(found) != want || want == 1 && (found[0].Under != "chat.service" || found[0].State != model.EndEnded) {
			t.Errorf("alone %v: %+v", alone, found)
		}
	}
}

// Root sees the services of so many users, and is told when there are more.
func TestManagersIn(t *testing.T) {
	dir := t.TempDir()
	add := func(name string) {
		if err := os.MkdirAll(filepath.Join(dir, name, "systemd", "private"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	for i := range maxManagers {
		add(itoa(1000 + i))
	}
	add("0")
	if err := os.Mkdir(filepath.Join(dir, "2000"), 0o755); err != nil { // without a manager
		t.Fatal(err)
	}
	if uids, more := managersIn(dir); len(uids) != maxManagers || more {
		t.Errorf("%v %v", uids, more)
	}
	add("1500")
	if uids, more := managersIn(dir); len(uids) != maxManagers || !more {
		t.Errorf("with one more: %v %v", uids, more)
	}
}

// What one answer lacks is said in that one and in no later one: an earlier
// question that had to do without the journal says nothing about this one.
func TestNotesOfOneAnswer(t *testing.T) {
	oldJournal, oldManagers := journalctl, userManagers
	t.Cleanup(func() {
		journalctl, userManagers = oldJournal, oldManagers
		journalSlow.Store(false)
		systemdSlow.Store(false)
	})
	journalctl = func(ctx context.Context, _ ...string) *exec.Cmd { return exec.CommandContext(ctx, "true") }
	more := false
	userManagers = func() ([]int, bool) { return nil, more }
	has := func(word string) bool {
		notes := systemEndings(search{name: "witr-no-such-name"}).notes
		return slices.ContainsFunc(notes, func(n string) bool { return strings.Contains(n, word) })
	}

	if has("systemd didn't answer") {
		t.Skip("systemd doesn't answer here")
	}
	journalSlow.Store(true)
	systemdSlow.Store(true)
	if has("systemd didn't answer about") {
		t.Error("an earlier question's silent systemd is told again")
	}
	journalSlow.Store(true)
	if has("took too long") {
		t.Error("an earlier question's slow journal is told again")
	}

	if _, err := os.Stat("/run/systemd/system"); err != nil {
		t.Skip("no systemd, so no users' service managers")
	}
	if has("users' own services") {
		t.Error("nobody's services were left out")
	}
	if more = true; !has("Only 8 users' own services") {
		t.Error("the answer should say that more users have services")
	}
}

// The kernel names the thread that crashed; the service that it ended has told
// of it already.
func TestThreadOfAService(t *testing.T) {
	if _, err := os.Stat("/run/systemd/system"); err != nil {
		t.Skip("no systemd")
	}
	faults := parseFaults(journalFile(t, "thread-kernel"))
	u := unit{name: "demo-thread.service", manager: -1, boot: thirdBoot, program: "/usr/bin/python3", entries: journalFile(t, "thread"), faults: faults}
	e, _ := u.ending()
	if len(faults) != 1 || faults[0].name != "tokio-runtime-w" || e.State != model.EndCrashed || !faults[0].thread(fault{pid: -1, name: e.Command, signal: e.Signal, at: e.EndedAt}) {
		t.Errorf("%+v isn't of [%s] %s", faults, e.State, chainText(e.Chain))
	}
	if faults[0].thread(fault{pid: -1, signal: e.Signal, at: e.EndedAt.Add(time.Minute)}) || faults[0].thread(fault{pid: -1, signal: "SIGABRT", at: e.EndedAt}) {
		t.Error("a crash at another time, or by another signal, is the same one")
	}
}

func TestUnmetConditions(t *testing.T) {
	c := func(kind string, either, not bool, value string, state int32) []any {
		return []any{kind, either, not, value, state}
	}
	for _, tt := range []struct {
		conditions [][]any
		want       string
	}{
		{nil, ""},
		{[][]any{c("ConditionPathExists", false, false, "/a", 1), c("ConditionPathExists", false, true, "/b", -1), c("ConditionACPower", false, false, "true", 0)}, "ConditionPathExists=!/b isn't met"},
		{[][]any{c("ConditionPathExists", true, false, "/a", -1)}, "ConditionPathExists=/a isn't met"},
		{[][]any{c("ConditionPathExists", true, false, "/a", -1), c("ConditionPathExists", true, true, "/b", -1)}, "none of ConditionPathExists=/a, ConditionPathExists=!/b is met"},
		{[][]any{c("ConditionPathExists", true, false, "/a", -1), c("ConditionPathExists", true, false, "/b", 1)}, ""},
		{[][]any{c("ConditionPathExists", true, false, "/a", 1), c("ConditionHost", false, false, "web", -1)}, "ConditionHost=web isn't met"},
		{[][]any{{"ConditionPathExists"}}, ""}, // not as systemd gives it
	} {
		if got := strings.Join(unmet(tt.conditions), "; "); got != tt.want {
			t.Errorf("%v: %q, want %q", tt.conditions, got, tt.want)
		}
	}
}

// A unit that runs once can have several commands: how it ended is about the
// one that was its main process.
func TestMainCommand(t *testing.T) {
	c := func(pid uint32, argv ...string) []any {
		return []any{argv[0], argv, false, uint64(1), uint64(1), uint64(2), uint64(2), pid, int32(1), int32(0)}
	}
	two := [][]any{c(450, "/usr/bin/install", "-d", "/var/cache/man"), c(452, "/usr/bin/mandb", "--quiet")}
	for _, tt := range []struct {
		execs [][]any
		pid   int
		want  string
	}{
		{two, 452, "/usr/bin/mandb: /usr/bin/mandb --quiet"},
		{two, 450, "/usr/bin/install: /usr/bin/install -d /var/cache/man"},
		{two, 0, "/usr/bin/install: /usr/bin/install -d /var/cache/man"},
		{two, 9, "/usr/bin/install: /usr/bin/install -d /var/cache/man"},
		{[][]any{c(0, "/bin/a"), c(0, "/bin/b")}, 0, "/bin/a: /bin/a"},
		{nil, 9, ": "},
	} {
		if program, cmdline := mainCommand(tt.execs, tt.pid); program+": "+cmdline != tt.want {
			t.Errorf("pid %d: %s: %s, want %s", tt.pid, program, cmdline, tt.want)
		}
	}
}

// Every process is read only when there is an end to compare it with.
func TestProcessesReadOnlyForAnEnd(t *testing.T) {
	oldList := listProcesses
	t.Cleanup(func() { listProcesses = oldList })
	read := 0
	listProcesses = func() ([]model.Process, error) { read++; return nil, nil }
	m := machine{boot: "b1", booted: procpkg.BootTime()}
	m.processes(search{name: "shopd"}, nil, map[int]bool{}, true)
	m.processes(search{pid: 812}, nil, map[int]bool{}, true)
	if read != 0 {
		t.Errorf("read %d times with nothing on record", read)
	}
	m.faults = []fault{{pid: 812, name: "shopd", signal: "SIGSEGV", at: time.Now()}, {pid: 813, name: "shopd", signal: "SIGSEGV", at: time.Now()}}
	if m.processes(search{name: "shopd"}, nil, map[int]bool{}, true); read != 1 {
		t.Errorf("read %d times for two crashes, want once", read)
	}
}
