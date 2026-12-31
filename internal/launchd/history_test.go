package launchd

import (
	"slices"
	"strings"
	"testing"
	"time"
)

func histories(log string) map[string]*JobHistory { return Histories(ParseLog([]byte(log))) }

func TestHistories(t *testing.T) {
	jobs := histories(`2026-12-24 10:00:00.000000 (gui/501/com.example.web [100]) <Notice>: Successfully spawned web[100] because speculative
2026-12-24 10:00:01.000000 (gui/501/com.example.web [100]) <Notice>: exited due to exit(1), ran for 1000ms
2026-12-24 10:00:01.000001 (gui/501/com.example.web) <Notice>: service spawn deferred by 9 seconds due to throttle
2026-12-24 10:00:10.000000 (gui/501/com.example.web [101]) <Notice>: Successfully spawned web[101] because semaphore
2026-12-24 10:00:11.000000 (gui/501/com.example.web [101]) <Notice>: exited due to exit(1), ran for 1000ms
2026-12-24 10:00:11.000001 (gui/501/com.example.web) <Notice>: service spawn deferred by 9 seconds due to throttle
2026-12-24 10:00:12.000000 (gui/501/com.example.off [102]) <Notice>: Successfully spawned off[102] because speculative
2026-12-24 10:00:13.000000 (gui/501/com.example.off [102]) <Notice>: signal service: caller = launchctl[103]<-zsh[90], value = 0xf
2026-12-24 10:00:13.100000 (gui/501/com.example.off [102]) <Notice>: exited due to SIGTERM | sent by launchd[1], ran for 1100ms
2026-12-24 10:00:14.000000 (gui/501/com.example.cut [55]) <Notice>: exited due to exit(0), ran for 60000ms
2026-12-24 10:00:15.000000 (gui/501/com.example.up [104]) <Notice>: Successfully spawned up[104] because speculative
`)
	booted := time.Date(2026, 12, 24, 9, 0, 0, 0, time.Local)
	web := jobs["gui/501/com.example.web"]
	if web == nil || web.Failed != 2 || web.Throttled != 9*time.Second || len(web.Runs) != 2 {
		t.Fatalf("web: %+v", web)
	}
	if r := web.Last(booted); r.PID != 101 || r.Exit.Code != 1 || web.Running(booted) != 0 {
		t.Errorf("web's last run: %+v", r)
	}
	off := jobs["gui/501/com.example.off"].Last(booted)
	if off.Stop == nil || off.Stop.By[1].Name != "zsh" || jobs["gui/501/com.example.off"].Failed != 0 {
		t.Errorf("off's last run: %+v", off)
	}
	// The log begins after it started: its end says how long it ran.
	if r := jobs["gui/501/com.example.cut"].Last(booted); !r.StartedAt().Equal(r.EndedAt().Add(-time.Minute)) {
		t.Errorf("cut: started %v, ended %v", r.StartedAt(), r.EndedAt())
	}
	up := jobs["gui/501/com.example.up"]
	if up.Running(booted) != 104 || up.Last(booted) != nil {
		t.Errorf("up: %+v", up)
	}
	// After a restart of the system, it's a run without an end.
	if r := up.Last(booted.Add(24 * time.Hour)); r == nil || r.PID != 104 || up.Running(booted.Add(24*time.Hour)) != 0 {
		t.Errorf("up, a boot later: %+v", r)
	}
}

// The log may begin after a job started: who stopped it is told all the same.
func TestStoppedWithoutAStart(t *testing.T) {
	const (
		asked = "2026-12-24 10:00:13.000000 (gui/501/com.example.db [102]) <Notice>: signal service: caller = launchctl[103]<-zsh[90], value = 0x%s\n"
		out   = "2026-12-24 10:00:13.000000 (gui/501/com.example.db [102]) <Notice>: bootout initiated by: launchctl[103]<-zsh[90]\n"
		idle  = "2026-12-24 10:00:13.050000 (gui/501/com.example.db [102]) <Notice>: exited with exit reason (namespace: 1 code: 0x9) - OS_REASON_JETSAM | <x>, ran for 100ms\n"
		end   = "2026-12-24 10:00:13.100000 (gui/501/com.example.db [102]) <Notice>: exited due to SIGTERM | sent by launchd[1], ran for 90000ms\n"
	)
	booted := time.Date(2026, 12, 24, 9, 0, 0, 0, time.Local)
	term := strings.ReplaceAll(asked, "%s", "f")
	for _, tt := range []struct {
		name, log             string
		runs, running, failed int
		stop, reason, unload  bool
	}{
		{"asked to stop", term + end, 1, 0, 0, true, false, false},
		{"unloaded", out + end, 1, 0, 0, true, false, true},
		{"ended by macOS", idle + end, 1, 0, 1, false, true, false},
		{"asked, and still there", strings.ReplaceAll(asked, "%s", "1"), 1, 102, 0, true, false, false},
		{"asked after its end", end + term, 1, 0, 1, false, false, false},
	} {
		h := histories(tt.log)["gui/501/com.example.db"]
		if len(h.Runs) != tt.runs || h.Running(booted) != tt.running || h.Failed != tt.failed || (h.Unload != nil) != tt.unload {
			t.Errorf("%s: %+v", tt.name, h)
			continue
		}
		if r := h.Runs[0]; (r.Stop != nil) != tt.stop || (r.Reason != nil) != tt.reason || (h.Last(booted) == nil) != (tt.running > 0) {
			t.Errorf("%s: %+v", tt.name, r)
		}
		// Of an earlier start of the system, it's a run that this one cut short.
		if later := booted.Add(24 * time.Hour); h.Running(later) != 0 || h.Last(later) == nil {
			t.Errorf("%s, a boot later: running %d", tt.name, h.Running(later))
		}
	}
}

// launchd logs the system's reason for an end in place of the end itself.
func TestEndedForAReason(t *testing.T) {
	const (
		start  = "2026-12-24 10:00:00.000000 (gui/501/com.example.db [102]) <Notice>: Successfully spawned db[102] because speculative\n"
		reason = "2026-12-24 10:00:01.000000 (gui/501/com.example.db [102]) <Notice>: exited with exit reason (namespace: 3 code: 0x2) - OS_REASON_CODESIGNING, ran for 308ms\n"
		end    = "2026-12-24 10:00:01.000100 (gui/501/com.example.db [102]) <Notice>: exited due to SIGKILL, ran for 309ms\n"
	)
	booted := time.Date(2026, 12, 24, 9, 0, 0, 0, time.Local)
	for name, log := range map[string]string{"the reason": start + reason, "both": start + reason + end, "without its start": reason} {
		h := histories(log)["gui/501/com.example.db"]
		if len(h.Runs) != 1 || h.Failed != 1 || h.Running(booted) != 0 {
			t.Errorf("%s: %+v", name, h)
			continue
		}
		r := h.Last(booted)
		if r == nil || r.Exit.Signal != "SIGKILL" || r.Exit.Code != 0 || r.Exit.RanFor < 300*time.Millisecond || r.Reason == nil || r.Reason.Because != "OS_REASON_CODESIGNING" {
			t.Errorf("%s: %+v", name, r)
		}
	}
}

// A job that was unloaded isn't held back any more.
func TestHeldBack(t *testing.T) {
	const (
		held = "2026-12-24 10:00:01.000001 (gui/501/com.example.web) <Notice>: service spawn deferred by 9 seconds due to throttle\n"
		out  = "2026-12-24 10:00:02.000000 (gui/501/com.example.web) <Notice>: bootout initiated by: launchctl[103]<-zsh[90]\n"
		gone = "2026-12-24 10:00:02.000001 (gui/501 [100002]) <Notice>: removing service: com.example.web\n"
	)
	for log, want := range map[string]time.Duration{held: 9 * time.Second, held + out: 0, held + gone: 0, held + out + gone + held: 9 * time.Second} {
		if h := histories(log)["gui/501/com.example.web"]; h.Throttled != want {
			t.Errorf("%s: %v, want %v", log, h.Throttled, want)
		}
	}
}

func TestParseJobState(t *testing.T) {
	st := parseJobState("gui/501/com.example.web = {\n\tactive count = 0\n\tpath = /x.plist\n\tstate = spawn scheduled\n\n\tprogram = /usr/bin/web\n\targuments = {\n\t\tstate = running\n\t}\n\truns = 12\n\tlast exit code = 78: EX_CONFIG\n\tpid-local endpoints = {\n\t\tpid = 7\n\t}\n}\n")
	if !st.Loaded || !st.Throttled || st.Program != "/usr/bin/web" || st.Runs != 12 || !st.Exited || st.Code != 78 || st.PID != 0 {
		t.Errorf("%+v", st)
	}
	st = parseJobState("x = {\n\tstate = not running\n\truns = 1\n\tlast terminating signal = Killed: 9\n}\n")
	if st.Signal != "SIGKILL" || !st.Exited || st.Throttled {
		t.Errorf("%+v", st)
	}
	st = parseJobState("x = {\n\tstate = not running\n\truns = 1\n\tlast exit reason = OS_REASON_DYLD\n}\n")
	if st.Signal != "SIGABRT" || st.Reason != "OS_REASON_DYLD" || !st.Exited {
		t.Errorf("%+v", st)
	}
	if st = parseJobState("x = {\n\tpid = 41\n\tstate = running\n\tlast exit code = (never exited)\n}\n"); st.PID != 41 || st.Exited {
		t.Errorf("%+v", st)
	}
}

func TestEndedAs(t *testing.T) {
	killed, failed := &LogEntry{Signal: "SIGKILL"}, &LogEntry{Code: 3}
	for _, tt := range []struct {
		name string
		st   JobState
		x    *LogEntry
		want bool
	}{
		{"the same signal", JobState{Exited: true, Signal: "SIGKILL"}, killed, true},
		{"another signal", JobState{Exited: true, Signal: "SIGTERM"}, killed, false},
		{"no signal", JobState{Exited: true}, killed, false},
		{"the same code", JobState{Exited: true, Code: 3}, failed, true},
		{"a signal, and no code", JobState{Exited: true, Signal: "SIGKILL"}, &LogEntry{}, false},
		{"another code", JobState{Exited: true}, failed, false},
		{"nothing of its end", JobState{}, failed, false},
		{"the same reason", JobState{Exited: true, Signal: "SIGKILL", Reason: "OS_REASON_CODESIGNING"}, (&LogEntry{Kind: LogReason, Because: "OS_REASON_CODESIGNING"}).exit(), true},
		{"another reason", JobState{Exited: true, Signal: "SIGKILL", Reason: "OS_REASON_CODESIGNING"}, (&LogEntry{Kind: LogReason, Because: "OS_REASON_JETSAM | <x>"}).exit(), false},
		{"nothing in the log", JobState{Exited: true}, nil, false},
	} {
		if got := tt.st.EndedAs(tt.x); got != tt.want {
			t.Errorf("%s: %v", tt.name, got)
		}
	}
}

func TestInstances(t *testing.T) {
	jobs := histories(`2026-12-24 10:00:00.000000 (system/com.example.login.E85B4AA5-57B6-4F6E-9D0A-3C1B2A4D5E6F [7]) <Notice>: Successfully spawned logind[7] because ipc (socket)
2026-12-24 10:00:01.000000 (system/com.example.login.E85B4AA5-57B6-4F6E-9D0A-3C1B2A4D5E6F [7]) <Notice>: exited due to exit(255), ran for 1000ms
2026-12-24 10:00:02.000000 (system/com.example.login.F85B4AA5-57B6-4F6E-9D0A-3C1B2A4D5E6F [8]) <Notice>: exited due to exit(0), ran for 1000ms
2026-12-24 10:00:03.000000 (gui/501/application.com.example.App.1.2 [9]) <Notice>: Successfully spawned App[9] because ipc (mach)
2026-12-24 10:00:04.000000 (system/com.example.web [10]) <Notice>: Successfully spawned web[10] because speculative
`)
	for key, want := range map[string][]bool{"system/com.example.login": {true, true}, "gui/501/com.example.App": {false}, "system/com.example.web": {false}} {
		var got []bool
		for _, r := range jobs[key].Runs {
			got = append(got, r.Instance)
		}
		if !slices.Equal(got, want) {
			t.Errorf("%s: %v, want %v", key, got, want)
		}
	}
}

// launchd logs the domain that was named, and disables the job in both of the
// user's.
func TestLastDisable(t *testing.T) {
	jobs := histories(`2026-12-24 10:00:01.000000 (gui/501) <Notice>: Setting service com.example.a to disabled (initiated by launchctl[1]<-zsh[2])
2026-12-24 10:00:02.000000 (user/501) <Notice>: Setting service com.example.a to disabled (initiated by launchctl[3]<-zsh[2])
2026-12-24 10:00:03.000000 (user/501) <Notice>: Setting service com.example.b to disabled (initiated by launchctl[4]<-zsh[2])
2026-12-24 10:00:04.000000 (user/502) <Notice>: Setting service com.example.c to disabled (initiated by launchctl[5]<-zsh[2])
2026-12-24 10:00:05.000000 (system) <Notice>: Setting service com.example.c to disabled (initiated by launchctl[6]<-zsh[2])
`)
	for _, tt := range []struct {
		domain, label string
		by            int
	}{
		{"gui/501", "com.example.a", 3},
		{"user/501", "com.example.a", 3},
		{"gui/501", "com.example.b", 4},
		{"gui/501", "com.example.c", 0},
		{"system", "com.example.c", 6},
		{"system", "com.example.a", 0},
	} {
		by := 0
		if e := LastDisable(jobs, tt.domain, tt.label); e != nil {
			by = e.By[0].PID
		}
		if by != tt.by {
			t.Errorf("%s/%s: disabled by %d, want %d", tt.domain, tt.label, by, tt.by)
		}
	}
}

func TestParseDisabled(t *testing.T) {
	got := parseDisabled("disabled services = {\n\t\"com.example.a\" => disabled\n\t\"com.example.b\" => enabled\n\t\"com.example.c\" => true\n\t\"com.example.d\" => false\n}\n")
	if len(got) != 2 || !got["com.example.a"] || !got["com.example.c"] {
		t.Errorf("%v", got)
	}
}

// A run whose end isn't in the log counts as running only until five others
// have followed it.
func TestRunningWithoutAnEnd(t *testing.T) {
	booted := time.Date(2026, 12, 24, 9, 0, 0, 0, time.UTC)
	h := &JobHistory{}
	at := booted
	line := func(kind LogKind, pid int) {
		at = at.Add(time.Minute)
		h.add(&LogEntry{Kind: kind, At: at, Label: "com.example.web", PID: pid})
	}
	line(LogSpawned, 100)
	for pid := 101; pid <= 105; pid++ {
		if got := h.Running(booted); got != 100 {
			t.Fatalf("before pid %d: running %d, want 100", pid, got)
		}
		line(LogSpawned, pid)
		line(LogExited, pid)
	}
	if got := h.Running(booted); got != 0 {
		t.Errorf("after five others: running %d", got)
	}
	for pid := 200; pid < 300; pid++ {
		line(LogSpawned, pid)
		line(LogExited, pid+1000)
	}
	if n := len(h.Runs); n > 2*maxRuns {
		t.Errorf("%d runs kept", n)
	}
}
