package ending

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/pranshuparmar/witr/pkg/model"
)

// chainText is a chain as the report prints it.
func chainText(steps []model.EndStep) string {
	var parts []string
	for _, s := range steps {
		parts = append(parts, strings.TrimSpace(withPID(s.Program, s.PID)+" "+s.What))
	}
	return strings.Join(parts, " → ")
}

// journalFile reads entries of an Ubuntu 24.04 system's journal, as
// `journalctl -o json` wrote them.
func journalFile(t *testing.T, name string) []entry {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", "journal", name+".jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	es := parseJournal(data)
	if len(es) == 0 {
		t.Fatalf("no entries in %s", name)
	}
	return es
}

// secondBoot and firstBoot are the boots the journal files are of.
const (
	firstBoot  = "a42061777c344400a09fbdaeab5e0b8c"
	secondBoot = "3a9cdca393b648bbafbd5cbff9b2a3f2"
)

func TestUnitEndings(t *testing.T) {
	kernel := parseOOMKills(journalFile(t, "kernel"))
	tests := []struct {
		file  string
		boot  string
		unit  unit
		want  string
		state model.EndState
	}{
		{"port", secondBoot, unit{program: "/usr/bin/python3"}, "python3 (pid 5428) exited with code 1", model.EndFailed},
		{"port", "another", unit{program: "/usr/bin/python3"},
			"python3 (pid 5428) exited with code 1 → nothing has started it since the system started again", model.EndFailed},
		{"exit", secondBoot, unit{program: "/bin/sh"}, "sh (pid 5445) exited with code 3 → systemd (pid 1) gave up after 5 restarts", model.EndFailed},
		{"loop", firstBoot, unit{program: "/bin/sh", sub: "auto-restart", active: "activating", restartDelay: time.Minute, policy: "always"},
			"sh (pid 4226) exited with code 4 → systemd (pid 1) starts it again after 60 s", model.EndRestarting},
		{"badexec", secondBoot, unit{program: "/nonexistent/prog", missing: true},
			"/nonexistent/prog doesn't exist → systemd (pid 1) couldn't start it: its program (code 203)", model.EndFailed},
		{"kill", firstBoot, unit{program: "/usr/bin/sleep"}, "sleep was ended by SIGKILL", model.EndKilled},
		{"segv", secondBoot, unit{program: "/bin/sh"}, "sh crashed with SIGSEGV", model.EndCrashed},
		{"oom", secondBoot, unit{program: "/usr/bin/python3", memoryMax: 60 << 20, oom: kernel},
			"it went over its memory limit of 60 MB → the kernel killed python3 (pid 5432), which had 59 MB", model.EndKilled},
		{"oom", secondBoot, unit{program: "/usr/bin/python3", oom: kernel},
			"demo-oom.service went over its memory limit → the kernel killed python3 (pid 5432), which had 59 MB", model.EndKilled},
		{"oom", secondBoot, unit{program: "/usr/bin/python3"}, "it ran out of memory → the kernel killed python3", model.EndKilled},
		{"dep", firstBoot, unit{program: "/usr/bin/sleep", failedNeeds: []string{"demo-exit.service"}},
			"demo-exit.service, which it needs, failed → systemd (pid 1) didn't start it", model.EndFailed},
		{"cond", firstBoot, unit{program: "/usr/bin/sleep"}, "ConditionPathExists=/nope isn't met → systemd (pid 1) skipped it", model.EndNotStarted},
		{"slow", firstBoot, unit{program: "/usr/bin/sleep"}, "it took too long to start → systemd (pid 1) ended sleep", model.EndFailed},
	}
	for _, tt := range tests {
		u := tt.unit
		u.name, u.manager, u.boot = "demo-"+tt.file+".service", -1, tt.boot
		u.entries = journalFile(t, tt.file)
		e, ok := u.ending()
		if got := chainText(e.Chain); !ok || got != tt.want || e.State != tt.state {
			t.Errorf("%s:\n got [%s] %s\nwant [%s] %s", tt.file, e.State, got, tt.state, tt.want)
		}
	}
}

// Who asked for a stop is in sudo's own entries, which only sudo can write.
func TestUnitStopped(t *testing.T) {
	stopped := journalFile(t, "stop")[:4]
	u := unit{name: "demo-stop.service", manager: -1, program: "/usr/bin/sleep", boot: firstBoot, entries: stopped, requests: journalFile(t, "sudo")}
	e, _ := u.ending()
	if got, want := chainText(e.Chain), `alice ran "sudo systemctl stop demo-stop" → systemd (pid 1) stopped it`; got != want || e.State != model.EndStopped {
		t.Errorf("got [%s] %s, want %s", e.State, got, want)
	}
	if e.StartedAt.IsZero() || !e.EndedAt.After(e.StartedAt) {
		t.Errorf("started %v, ended %v", e.StartedAt, e.EndedAt)
	}

	for i := range u.requests {
		u.requests[i].fields["_EXE"] = "/home/mallory/sudo"
	}
	e, _ = u.ending()
	if got := chainText(e.Chain); got != "systemd (pid 1) stopped it" {
		t.Errorf("a user's own program called sudo is believed: %s", got)
	}

	// Later, the system was restarted.
	u.boot = secondBoot
	e, _ = u.ending()
	if got := chainText(e.Chain); !strings.HasSuffix(got, "nothing has started it since the system started again") || e.State != model.EndStopped {
		t.Errorf("after a restart: [%s] %s", e.State, got)
	}
}

// What a unit's own processes, or another's, log can't pass for systemd's
// words, nor can a unit's name in somebody's message.
func TestUnitForgedEntries(t *testing.T) {
	es := journalFile(t, "kill")
	forged := entry{at: es[2].at.Add(time.Second), id: msgStopping, message: "Stopping", fields: map[string]string{
		"MESSAGE_ID": msgStopping, "UNIT": "demo-kill.service", "_PID": "4000", "_COMM": "logger", "_BOOT_ID": firstBoot, "_SYSTEMD_UNIT": "demo-kill.service"}}
	u := unit{name: "demo-kill.service", manager: -1, program: "/usr/bin/sleep", boot: firstBoot, entries: append(es, forged)}
	e, _ := u.ending()
	if e.State == model.EndStopped {
		t.Errorf("a forged entry says systemd stopped it: %s", chainText(e.Chain))
	}
}

func TestUnitWithoutJournal(t *testing.T) {
	at := time.Date(2026, 12, 24, 20, 0, 0, 0, time.UTC)
	base := unit{name: "web.service", manager: -1, program: "/usr/sbin/nginx", active: "failed", sub: "failed", pid: 812, started: at, exited: at.Add(time.Second)}
	tests := []struct {
		name  string
		set   func(*unit)
		want  string
		state model.EndState
	}{
		{"exit", func(u *unit) { u.result, u.code, u.status = "exit-code", waitExited, 1 }, "nginx (pid 812) exited with code 1", model.EndFailed},
		{"signal", func(u *unit) { u.result, u.code, u.status = "signal", waitKilled, 9 }, "nginx (pid 812) was ended by SIGKILL", model.EndKilled},
		{"asked by a signal", func(u *unit) { u.result, u.code, u.status, u.active = "success", waitKilled, 15, "inactive" }, "nginx (pid 812) was ended by SIGTERM", model.EndStopped},
		{"dump", func(u *unit) { u.result, u.code, u.status = "core-dump", waitDumped, 6 }, "nginx (pid 812) crashed with SIGABRT", model.EndCrashed},
		{"finished", func(u *unit) { u.result, u.code, u.active, u.sub = "success", waitExited, "inactive", "dead" }, "nginx (pid 812) finished, with exit code 0", model.EndExited},
		{"watchdog", func(u *unit) { u.result, u.code, u.status = "watchdog", waitDumped, 6 }, "it didn't report to systemd in time → systemd (pid 1) killed nginx (pid 812)", model.EndKilled},
		{"start limit", func(u *unit) { u.result, u.code, u.status, u.restarts = "start-limit-hit", waitExited, 1, 5 },
			"nginx (pid 812) exited with code 1 → systemd (pid 1) gave up after 5 restarts", model.EndFailed},
		{"never ran", func(u *unit) { u.pid, u.started, u.exited, u.active = 0, time.Time{}, time.Time{}, "inactive" }, "nothing on record has started it", model.EndNotStarted},
		{"unmet", func(u *unit) {
			u.pid, u.started, u.exited, u.conditions = 0, time.Time{}, time.Time{}, []string{"ConditionPathExists=/etc/x"}
		},
			"ConditionPathExists=/etc/x isn't met → systemd (pid 1) skipped it", model.EndNotStarted},
		{"masked", func(u *unit) { u.pid, u.exited, u.load = 0, time.Time{}, "masked" }, "it's masked, so systemd may not start it", model.EndDisabled},
		{"bad file", func(u *unit) { u.pid, u.exited, u.loadError = 0, time.Time{}, "Invalid argument" }, "systemd (pid 1) can't load its unit file: Invalid argument", model.EndFailed},
	}
	for _, tt := range tests {
		u := base
		tt.set(&u)
		e, ok := u.ending()
		if got := chainText(e.Chain); !ok || got != tt.want || e.State != tt.state {
			t.Errorf("%s:\n got [%s] %s\nwant [%s] %s", tt.name, e.State, got, tt.state, tt.want)
		}
	}
	for _, active := range []string{"active", "reloading", "deactivating", "activating"} {
		if _, ok := (unit{name: "web.service", active: active, sub: "running"}).ending(); ok {
			t.Errorf("a unit that is %s is told of as not running", active)
		}
	}
	if _, ok := (unit{name: "once.service", active: "active", sub: "exited"}).ending(); !ok {
		t.Error("a unit whose processes have exited is told of as running")
	}
}

// The run before the one a unit is on, by its entries alone.
func TestUnitPreviousRun(t *testing.T) {
	var run []entry
	for _, e := range journalFile(t, "flap") {
		id := e.invocation()
		if e.get("_PID") != "1" {
			id = e.get("_SYSTEMD_INVOCATION_ID")
		}
		if strings.HasPrefix(id, "b0cbc") {
			run = append(run, e)
		}
	}
	u := unit{name: "demo-flap.service", manager: -1, program: "/bin/sh", entries: run, pid: 5311, started: time.Now()}
	e := u.runEnding()
	if got := chainText(e.Chain); got != "sh (pid 5307) exited with code 4" || strings.Join(e.LastOutput, "|") != "starting|Error: cannot reach database" {
		t.Errorf("got %s, output %q", got, e.LastOutput)
	}
}

func TestBytesAndTimes(t *testing.T) {
	for n, want := range map[int64]string{512 << 10: "512 kB", 61184 << 10: "59 MB", 3 << 29: "1.5 GB", 64 << 30: "64 GB"} {
		if got := bytesText(n); got != want {
			t.Errorf("bytesText(%d) = %q, want %q", n, got, want)
		}
	}
	for d, want := range map[time.Duration]string{100 * time.Millisecond: "100 ms", 10 * time.Second: "10 s", 1500 * time.Millisecond: "1.5 s", 5 * time.Minute: "5 min", 3 * time.Hour: "3 hours"} {
		if got := spell(d); got != want {
			t.Errorf("spell(%v) = %q, want %q", d, got, want)
		}
	}
	if a, b := count(1, "restart"), count(2, "restart"); a != "1 restart" || b != "2 restarts" {
		t.Errorf("count: %q, %q", a, b)
	}
}

// A start that systemd skipped before the system started again says nothing of
// now.
func TestUnitSkippedInAnEarlierBoot(t *testing.T) {
	u := unit{name: "demo-cond.service", manager: -1, program: "/usr/bin/sleep", boot: "another", entries: journalFile(t, "cond")}
	e, _ := u.ending()
	if got := chainText(e.Chain); strings.Contains(got, "ConditionPathExists") || e.State != model.EndNotStarted {
		t.Errorf("[%s] %s", e.State, got)
	}
}

func TestUnitMemoryKills(t *testing.T) {
	at := time.Date(2026, 12, 24, 20, 0, 0, 0, time.UTC)
	kill := func(pid int, before time.Duration) []oomKill {
		return []oomKill{{pid: pid, name: "worker", group: "/system.slice/web.service", at: at.Add(-before)}}
	}
	base := unit{name: "web.service", manager: -1, program: "/usr/sbin/nginx", active: "failed", sub: "failed", result: "exit-code", code: waitExited, status: 3,
		pid: 812, started: at.Add(-100 * time.Hour), exited: at}
	for _, tt := range []struct {
		name  string
		set   func(*unit)
		state model.EndState
		want  string
	}{
		{"a worker, days before", func(u *unit) { u.oom = kill(900, 95*time.Hour) }, model.EndFailed, "nginx (pid 812) exited with code 3"},
		{"a worker, right before", func(u *unit) { u.oom = kill(900, time.Second) }, model.EndKilled,
			"the system ran out of memory → the kernel killed worker (pid 900) → nginx (pid 812) exited with code 3"},
		{"a worker, and systemd stops the rest", func(u *unit) { u.oom, u.result, u.code, u.status = kill(900, time.Minute), "oom-kill", waitKilled, 15 }, model.EndKilled,
			"the system ran out of memory → the kernel killed worker (pid 900) → nginx (pid 812) was ended by SIGTERM"},
		{"the main process", func(u *unit) { u.oom, u.result, u.code, u.status = kill(812, 0), "oom-kill", waitKilled, 9 }, model.EndKilled,
			"the system ran out of memory → the kernel killed worker (pid 812)"},
	} {
		u := base
		tt.set(&u)
		e, _ := u.ending()
		if got := chainText(e.Chain); got != tt.want || e.State != tt.state {
			t.Errorf("%s:\n got [%s] %s\nwant [%s] %s", tt.name, e.State, got, tt.state, tt.want)
		}
	}
}

// Without systemd's answer, only what the journal has counts: that nothing
// started a unit would be a guess.
func TestUnitWithoutAnswer(t *testing.T) {
	u := unit{name: "nginx.service", manager: -1}
	if e, ok := u.ending(); !ok || e.State != model.EndNotStarted {
		t.Errorf("answered: [%s] %v", e.State, ok)
	}
	u.silent = true
	if e, ok := u.ending(); ok {
		t.Errorf("not answered: [%s] %s", e.State, chainText(e.Chain))
	}
	u.pid, u.exited, u.result, u.code, u.status = 812, time.Now(), "exit-code", waitExited, 1
	if e, ok := u.ending(); !ok || e.State != model.EndFailed {
		t.Errorf("not answered, but on record: [%s] %v", e.State, ok)
	}
}
