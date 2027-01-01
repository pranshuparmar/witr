package ending

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/pranshuparmar/witr/internal/launchd"
	"github.com/pranshuparmar/witr/pkg/model"
)

const jobLog = `2026-12-24 10:00:00.000000 (gui/501/com.example.web [100]) <Notice>: Successfully spawned web[100] because speculative
2026-12-24 10:00:01.000000 (gui/501/com.example.web [100]) <Notice>: exited due to exit(1), ran for 1000ms
2026-12-24 10:00:01.000001 (gui/501/com.example.web) <Notice>: service spawn deferred by 9 seconds due to throttle
2026-12-24 10:00:12.000000 (gui/501/com.example.off [102]) <Notice>: Successfully spawned off[102] because speculative
2026-12-24 10:00:13.000000 (gui/501/com.example.off [102]) <Notice>: signal service: caller = launchctl[103]<-zsh[90]<-Terminal[80], value = 0xf
2026-12-24 10:00:13.100000 (gui/501/com.example.off [102]) <Notice>: exited due to SIGTERM | sent by launchd[1], ran for 1100ms
2026-12-24 10:00:15.000000 (gui/501/com.example.killed [104]) <Notice>: Successfully spawned db[104] because speculative
2026-12-24 10:00:16.000000 (gui/501/com.example.killed [104]) <Notice>: exited due to SIGKILL | sent by zsh[90], ran for 1000ms
2026-12-24 10:00:17.000000 (gui/501/com.example.gone [105]) <Notice>: Successfully spawned gone[105] because speculative
2026-12-24 10:00:18.000000 (gui/501/com.example.gone [105]) <Notice>: exited due to exit(0), ran for 1000ms
2026-12-24 10:00:19.000000 (gui/501/com.example.gone) <Notice>: bootout initiated by: launchctl[106]<-zsh[90]
2026-12-24 10:00:20.000000 (gui/501/com.example.crash [107]) <Notice>: Successfully spawned bad[107] because speculative
2026-12-24 10:00:21.000000 (gui/501/com.example.crash [107]) <Notice>: exited due to SIGSEGV | sent by exc handler[107], ran for 1000ms
2026-12-24 10:00:21.100000 (gui/501/com.example.hup [110]) <Notice>: Successfully spawned api[110] because speculative
2026-12-24 10:00:21.200000 (gui/501/com.example.hup [110]) <Notice>: signal service: caller = launchctl[111]<-zsh[90], value = 0x1
2026-12-24 10:30:21.300000 (gui/501/com.example.hup [110]) <Notice>: exited due to SIGSEGV | sent by exc handler[110], ran for 1800200ms
2026-12-24 10:00:21.400000 (gui/501/com.example.fat [112]) <Notice>: Successfully spawned fat[112] because speculative
2026-12-24 10:00:21.500000 (gui/501/com.example.fat [112]) <Notice>: exited with exit reason (namespace: 1 code: 0x7) - OS_REASON_JETSAM | <RBSTerminateContext>, ran for 100ms
2026-12-24 10:00:21.500001 (gui/501/com.example.fat [112]) <Notice>: exited due to SIGKILL, ran for 100ms
2026-12-24 10:00:21.600000 (gui/501/com.example.late [113]) <Notice>: Successfully spawned late[113] because speculative
2026-12-24 10:00:21.700000 (gui/501/com.example.late [113]) <Notice>: exited due to SIGKILL | sent by launchd[1], ran for 100ms
2026-12-24 10:00:21.800000 (gui/501/com.example.term [114]) <Notice>: Successfully spawned term[114] because speculative
2026-12-24 10:00:21.900000 (gui/501/com.example.term [114]) <Notice>: exited due to SIGTERM | sent by launchd[1], ran for 100ms
2026-12-24 10:00:21.910000 (gui/501/com.example.done [115]) <Notice>: Successfully spawned done[115] because speculative
2026-12-24 10:00:21.920000 (gui/501/com.example.done [115]) <Notice>: exited due to exit(0), ran for 10ms
2026-12-24 10:00:21.930000 (gui/501/com.example.lib [116]) <Notice>: Successfully spawned lib[116] because speculative
2026-12-24 10:00:21.940000 (gui/501/com.example.lib [116]) <Notice>: exited with exit reason (namespace: 6 code: 0x1) - OS_REASON_DYLD | Library not loaded: @rpath/libx.dylib
  Reason: no LC_RPATH's found, ran for 319ms
2026-12-24 10:00:21.950000 (gui/501/com.example.sign [117]) <Notice>: Successfully spawned sign[117] because speculative
2026-12-24 10:00:21.960000 (gui/501/com.example.sign [117]) <Notice>: exited with exit reason (namespace: 3 code: 0x2) - OS_REASON_CODESIGNING, ran for 308ms
2026-12-24 10:00:21.970000 (gui/501/com.example.task [118]) <Notice>: Successfully spawned task[118] because xpc
2026-12-24 10:00:21.980000 (gui/501/com.example.task [118]) <Notice>: exited with exit reason (namespace: 15 code: 0x0) - OS_REASON_RUNNINGBOARD | <RBSTerminateContext| explanation:Task hourly has completed with status: taskCompleted. reportType:None maxTerminationResistance:None>, ran for 1064ms
2026-12-24 10:00:21.990000 (gui/501/com.example.un [125]) <Notice>: Successfully spawned un[125] because speculative
2026-12-24 10:00:21.991000 (gui/501/com.example.un [125]) <Notice>: booting out service: caller = launchctl[126]<-zsh[90], value = 0x0
2026-12-24 10:00:21.992000 (gui/501/com.example.un [125]) <Notice>: exited due to SIGTERM | sent by launchd[1], ran for 2ms
2026-12-24 10:00:22.000000 (gui/501/com.example.up [108]) <Notice>: Successfully spawned up[108] because speculative
2026-12-24 10:00:23.000000 (gui/501/com.example.login.E85B4AA5-57B6-4F6E-9D0A-3C1B2A4D5E6F [120]) <Notice>: Successfully spawned logind[120] because ipc (socket)
2026-12-24 10:00:24.000000 (gui/501/com.example.login.E85B4AA5-57B6-4F6E-9D0A-3C1B2A4D5E6F [120]) <Notice>: exited due to exit(255), ran for 1000ms
2026-12-24 10:00:25.000000 (gui/501/com.example.busy.E85B4AA5-57B6-4F6E-9D0A-3C1B2A4D5E6F [121]) <Notice>: Successfully spawned logind[121] because ipc (socket)
2026-12-24 10:00:26.000000 (gui/501/com.example.busy.E85B4AA5-57B6-4F6E-9D0A-3C1B2A4D5E6F [121]) <Notice>: exited due to SIGKILL | sent by zsh[90], ran for 1000ms
2026-12-24 10:00:27.000000 (gui/501/com.example.busy.F85B4AA5-57B6-4F6E-9D0A-3C1B2A4D5E6F [122]) <Notice>: Successfully spawned logind[122] because ipc (socket)
2026-12-24 10:00:28.000000 (gui/501/com.example.first.E85B4AA5-57B6-4F6E-9D0A-3C1B2A4D5E6F [123]) <Notice>: Successfully spawned logind[123] because ipc (socket)
`

func TestJobEndings(t *testing.T) {
	jobs := launchd.Histories(launchd.ParseLog([]byte(jobLog)))
	booted := time.Date(2026, 12, 24, 9, 0, 0, 0, time.Local)
	loaded := launchd.JobState{Loaded: true}
	tests := []struct {
		name  string
		label string
		set   func(*job)
		state model.EndState
		want  string
	}{
		{"kept alive", "web", func(j *job) { j.state = launchd.JobState{Loaded: true, Throttled: true} }, model.EndRestarting, "web (pid 100) exited with code 1 → launchd (pid 1) waits before it starts it again: up to 9 s"},
		// Loaded again since, for one: the wait was the job's before that.
		{"no longer held back", "web", func(j *job) { j.state = launchd.JobState{Loaded: true, Exited: true, Code: 1} }, model.EndFailed, "web (pid 100) exited with code 1"},
		{"signalled through launchctl", "off", func(j *job) { j.state = loaded }, model.EndStopped,
			"Terminal (pid 80) → zsh (pid 90) → launchctl (pid 103) sent it SIGTERM → off (pid 102) ended"},
		{"killed", "killed", func(j *job) { j.state = loaded }, model.EndKilled, "zsh (pid 90) sent SIGKILL → db (pid 104) ended"},
		{"unloaded while it ran", "un", nil, model.EndStopped, "zsh (pid 90) → launchctl (pid 126) unloaded it"},
		{"the same, and loaded again since", "un", func(j *job) { j.state = loaded }, model.EndStopped,
			"zsh (pid 90) → launchctl (pid 126) unloaded it → it has been loaded again since, but nothing has started it"},
		{"the same, and run since, as launchd has it", "un", func(j *job) { j.state = launchd.JobState{Loaded: true, Exited: true, Signal: "SIGTERM"} }, model.EndStopped,
			"zsh (pid 90) → launchctl (pid 126) unloaded it"},
		{"unloaded later", "gone", nil, model.EndStopped, "gone (pid 105) finished, with exit code 0 → zsh (pid 90) → launchctl (pid 106) unloaded it"},
		{"crashed", "crash", func(j *job) { j.state = loaded }, model.EndCrashed, "bad (pid 107) crashed with SIGSEGV"},
		{"crashed, with a report", "crash", func(j *job) {
			j.state = loaded
			j.crash = &crash{pid: 107, name: "bad", signal: "SIGSEGV", detail: "it used a null pointer"}
		}, model.EndCrashed, "bad (pid 107) crashed with SIGSEGV: it used a null pointer"},
		{"signalled long before", "hup", func(j *job) { j.state = loaded }, model.EndCrashed, "api (pid 110) crashed with SIGSEGV"},
		{"crashed, then unloaded", "gone", func(j *job) { j.crash = &crash{pid: 105, name: "gone", signal: "SIGSEGV"} }, model.EndStopped,
			"gone (pid 105) finished, with exit code 0 → zsh (pid 90) → launchctl (pid 106) unloaded it"},
		{"over its limit", "fat", func(j *job) { j.state = loaded }, model.EndKilled, "it went over its memory limit → macOS ended fat (pid 112)"},
		{"out of memory", "killed", func(j *job) { j.state, j.killed = loaded, &memoryKill{pid: 104, why: "the system ran out of memory"} }, model.EndKilled,
			"the system ran out of memory → macOS killed db (pid 104)"},
		{"disabled", "none", func(j *job) { j.disabled = true }, model.EndDisabled, "it's disabled in launchd"},
		{"never started", "none", func(j *job) { j.state = loaded }, model.EndNotStarted, "nothing has started it yet"},
		{"not loaded", "none", nil, model.EndNotStarted, "launchd hasn't loaded it"},
		{"the log is gone", "none", func(j *job) { j.state = launchd.JobState{Loaded: true, Exited: true, Code: 3, Program: "/usr/bin/x"} }, model.EndFailed, "x exited with code 3"},
		{"one process for each connection", "login", func(j *job) { j.state = loaded }, model.EndNotStarted,
			"launchd (pid 1) starts a process of it each time one is needed, and none runs now"},
		{"the same, unloaded", "login", nil, model.EndFailed, "logind (pid 120) exited with code 255"},
		{"the same, with a run of its own", "login", func(j *job) { j.state = launchd.JobState{Loaded: true, Exited: true, Code: 1, Program: "/usr/bin/own"} }, model.EndFailed,
			"own exited with code 1"},
		{"launchd says the same as its log, which names nobody", "web", func(j *job) { j.state = launchd.JobState{Loaded: true, Exited: true, Code: 1, Throttled: true} }, model.EndRestarting,
			"web (pid 100) exited with code 1 → launchd (pid 1) waits before it starts it again: up to 9 s"},
		{"disabled, by somebody", "off", func(j *job) {
			j.disabled, j.state, j.history = true, loaded, nil
			j.disable = &launchd.LogEntry{By: []launchd.LogCaller{{Name: "launchctl", PID: 5}}}
		}, model.EndDisabled, "launchctl (pid 5) disabled it"},
		{"launchd says the same as its log", "killed", func(j *job) { j.state = launchd.JobState{Loaded: true, Exited: true, Signal: "SIGKILL"} }, model.EndKilled,
			"zsh (pid 90) sent SIGKILL → db (pid 104) ended"},
		// Any user can add a line that names launchd. What launchd remembers
		// of the kill stays one, whoever sent it.
		{"killed, by launchd as its log says", "late", func(j *job) {
			j.state = launchd.JobState{Loaded: true, Exited: true, Signal: "SIGKILL", Program: "/usr/bin/db"}
		}, model.EndKilled, "launchd (pid 1) ended db (pid 113) with SIGKILL"},
		{"killed, while its log has another end", "done", func(j *job) {
			j.state = launchd.JobState{Loaded: true, Exited: true, Signal: "SIGKILL", Program: "/usr/bin/db"}
		}, model.EndKilled, "db ended by SIGKILL"},
		{"killed, and the log is gone", "none", func(j *job) {
			j.state = launchd.JobState{Loaded: true, Exited: true, Signal: "SIGKILL", Program: "/usr/bin/db"}
		},
			model.EndStopped, "db ended by SIGKILL"},
		{"ended by launchd", "term", func(j *job) { j.state = launchd.JobState{Loaded: true, Exited: true, Signal: "SIGTERM"} }, model.EndStopped,
			"launchd (pid 1) ended term (pid 114) with SIGTERM"},
		{"ended by launchd, which says it never exited", "term", func(j *job) { j.state = loaded }, model.EndStopped, "launchd (pid 1) ended term (pid 114) with SIGTERM"},
		{"finished, and launchd says it never exited", "done", func(j *job) { j.state = loaded }, model.EndExited, "done (pid 115) finished, with exit code 0"},
		{"finished", "done", func(j *job) { j.state = launchd.JobState{Loaded: true, Exited: true} }, model.EndExited, "done (pid 115) finished, with exit code 0"},
		{"finished, and gone, as an app that was quit", "done", nil, model.EndExited, "done (pid 115) finished, with exit code 0"},
		{"failed, of a program with another name in the log", "web", func(j *job) {
			j.state = launchd.JobState{Loaded: true, Exited: true, Code: 1, Program: "/bin/sh", Throttled: true}
		}, model.EndRestarting, "sh (pid 100) exited with code 1 → launchd (pid 1) waits before it starts it again: up to 9 s"},
		{"a line that isn't launchd's", "killed", func(j *job) { j.state = launchd.JobState{Loaded: true, Exited: true, Program: "/usr/bin/db"} }, model.EndExited,
			"db finished, with exit code 0"},
		// Of these ends launchd logs only the reason.
		{"a library is missing", "lib", func(j *job) {
			j.state = launchd.JobState{Loaded: true, Exited: true, Signal: "SIGABRT", Reason: "OS_REASON_DYLD"}
		}, model.EndCrashed, "a library it needs couldn't be loaded → lib (pid 116) crashed with SIGABRT"},
		{"a library is missing, with a report", "lib", func(j *job) {
			j.state = launchd.JobState{Loaded: true, Exited: true, Signal: "SIGABRT", Reason: "OS_REASON_DYLD"}
			j.crash = &crash{pid: 116, name: "lib", signal: "SIGABRT", detail: "dyld: Library missing"}
		}, model.EndCrashed, "lib (pid 116) crashed with SIGABRT: dyld: Library missing"},
		{"a library is missing, and the log is gone", "none", func(j *job) {
			j.state = launchd.JobState{Loaded: true, Exited: true, Signal: "SIGABRT", Reason: "OS_REASON_DYLD", Program: "/usr/bin/lib"}
		}, model.EndCrashed, "a library it needs couldn't be loaded → lib crashed with SIGABRT"},
		{"a bad signature", "sign", func(j *job) {
			j.state = launchd.JobState{Loaded: true, Exited: true, Signal: "SIGKILL", Reason: "OS_REASON_CODESIGNING"}
		}, model.EndKilled, "its code signature isn't valid → macOS ended sign (pid 117)"},
		{"a bad signature, and the log is gone", "none", func(j *job) {
			j.state = launchd.JobState{Loaded: true, Exited: true, Signal: "SIGKILL", Reason: "OS_REASON_CODESIGNING", Program: "/usr/bin/sign"}
		}, model.EndKilled, "its code signature isn't valid → sign ended by SIGKILL"},
		{"macOS was done with it", "task", nil, model.EndStopped, "Task hourly has completed with status: taskCompleted → macOS ended task (pid 118)"},
		{"macOS was done with it, and the log is gone", "none", func(j *job) {
			j.state = launchd.JobState{Loaded: true, Exited: true, Signal: "SIGKILL", Reason: doneWith, Program: "/usr/bin/task"}
		}, model.EndStopped, "macOS's RunningBoard, which manages apps, was done with it → task ended by SIGKILL"},
		{"since a restart", "up", func(j *job) { j.booted = booted.Add(24 * time.Hour) }, model.EndStopped, "the system went down → nothing has started it since"},
	}
	for _, tt := range tests {
		j := job{domain: "gui/501", label: "com.example." + tt.label, booted: booted, history: jobs["gui/501/com.example."+tt.label]}
		if tt.set != nil {
			tt.set(&j)
		}
		e, ok := j.ending()
		if got := chainText(e.Chain); !ok || got != tt.want || e.State != tt.state {
			t.Errorf("%s:\n got [%s] %s\nwant [%s] %s", tt.name, e.State, got, tt.state, tt.want)
		}
		if tt.name == "one process for each connection" && (len(e.Notes) != 2 || !strings.HasPrefix(e.Notes[0], "The last one, logind (pid 120), exited with code 255 ")) {
			t.Errorf("%s: notes %q", tt.name, e.Notes)
		}
		// Only the log tells who ended or unloaded a job, and how one ended
		// that launchd says never exited and that left no report.
		confirmed := []string{"crashed, with a report", "out of memory", "disabled", "never started", "not loaded", "the log is gone", "since a restart",
			"the same, with a run of its own", "launchd says the same as its log, which names nobody", "a line that isn't launchd's",
			"killed, while its log has another end", "killed, and the log is gone", "finished", "finished, and gone, as an app that was quit",
			"failed, of a program with another name in the log", "no longer held back",
			"a library is missing, with a report", "a library is missing, and the log is gone", "a bad signature, and the log is gone", "macOS was done with it, and the log is gone"}
		if n := len(e.Notes); slices.Contains(confirmed, tt.name) != (n == 0) || n > 0 && e.Notes[n-1] != onlyLogged {
			t.Errorf("%s: notes %q", tt.name, e.Notes)
		}
	}
	for name, j := range map[string]job{
		"with a process":            {label: "x", state: launchd.JobState{Loaded: true, PID: 5}},
		"with a connection":         {label: "com.example.busy", booted: booted, state: loaded, history: jobs["gui/501/com.example.busy"]},
		"with its first connection": {label: "com.example.first", booted: booted, state: loaded, history: jobs["gui/501/com.example.first"]},
		"running, not listed as so": {label: "com.example.up", booted: booted, history: jobs["gui/501/com.example.up"]},
	} {
		if e, ok := j.ending(); ok {
			t.Errorf("%s: told of as not running: %s", name, chainText(e.Chain))
		}
	}
}

const ipsHead = `{"app_name":"segv","timestamp":"2026-12-24 23:20:13.00 +0530","bug_type":"309","os_version":"macOS 27.3.1 (26C91)","name":"segv"}` + "\n"

// Any user can add an end to launchd's log. The one that launchd remembers is
// looked for before it, so that a kill keeps its time and its sender.
func TestLastRun(t *testing.T) {
	const (
		killed = "2026-12-24 10:00:02.000000 (gui/501/com.example.db [104]) <Notice>: exited due to SIGKILL | sent by zsh[90], ran for 1000ms\n"
		madeUp = "2026-12-24 11:00:00.000000 (gui/501/com.example.db [200]) <Notice>: exited due to exit(0), ran for 10ms\n"
		one    = "2026-12-24 11:30:00.000000 (gui/501/com.example.db.E85B4AA5-57B6-4F6E-9D0A-3C1B2A4D5E6F [%d]) <Notice>: Successfully spawned db[%[1]d] because ipc (socket)\n" +
			"2026-12-24 11:30:01.000000 (gui/501/com.example.db.E85B4AA5-57B6-4F6E-9D0A-3C1B2A4D5E6F [%[1]d]) <Notice>: exited due to exit(0), ran for 1000ms\n"
		starts = "2026-12-%d 11:50:00.000000 (gui/501/com.example.db [%d]) <Notice>: Successfully spawned db[%[2]d] because speculative\n"
		ends   = "2026-12-23 11:55:00.000000 (gui/501/com.example.db [%d]) <Notice>: exited due to %s, ran for 10ms\n"
		again  = "2026-12-24 11:40:00.000000 (gui/501/com.example.db [%d]) <Notice>: Successfully spawned db[%[1]d] because speculative\n" +
			"2026-12-24 11:40:01.000000 (gui/501/com.example.db [%[1]d]) <Notice>: exited due to exit(0), ran for 1000ms\n"
	)
	several := func(line string) string {
		s := ""
		for pid := 300; pid < 310; pid++ {
			s += fmt.Sprintf(line, pid)
		}
		return s
	}
	// Seven lines, more than the runs that are kept.
	var today, yesterday, finished, killedBefore, mixed string
	for pid := 400; pid < 407; pid++ {
		today += fmt.Sprintf(starts, 24, pid)
		yesterday += fmt.Sprintf(starts, 23, pid)
		finished += fmt.Sprintf(ends, pid, "exit(0)")
		killedBefore += fmt.Sprintf(ends, pid, "SIGKILL | sent by launchd[1]")
		mixed += fmt.Sprintf(starts, 23, pid) + fmt.Sprintf(ends, pid, "exit(0)") + fmt.Sprintf(starts, 24, pid+10) + fmt.Sprintf(ends, pid+20, "SIGKILL")
	}
	booted := time.Date(2026, 12, 24, 9, 0, 0, 0, time.Local)
	kill := launchd.JobState{Loaded: true, Exited: true, Signal: "SIGKILL", Program: "/usr/bin/db"}
	for _, tt := range []struct {
		name, log string
		state     launchd.JobState
		crash     *crash
		pid       int
		other     bool
	}{
		{"as launchd remembers", killed, kill, nil, 104, false},
		{"with a made-up end after it", killed + madeUp, kill, nil, 104, false},
		{"with a made-up end, and the log rotated", madeUp, kill, nil, 0, true},
		{"from before the start of the system", strings.ReplaceAll(killed, "12-24", "12-23") + madeUp, kill, nil, 0, true},
		{"with ten made-up runs", killed + several(again), kill, nil, 0, true},
		{"with made-up starts", killed + today, kill, nil, 104, false},
		{"with made-up starts of yesterday", killed + yesterday, kill, nil, 104, false},
		{"with made-up ends of yesterday", killed + finished, kill, nil, 104, false},
		{"with made-up kills of yesterday", killed + killedBefore, kill, nil, 104, false},
		{"with all of these mixed", killed + mixed, kill, nil, 104, false},
		{"with processes of its own label after it", killed + several(one), kill, nil, 104, false},
		{"with only such processes on record", several(one), kill, nil, 0, false},
		{"never exited, as launchd has it", killed + madeUp, launchd.JobState{Loaded: true}, nil, 200, false},
		{"with a report of the last one", killed + madeUp, kill, &crash{pid: 200}, 200, false},
		{"with a report of another", killed + madeUp, kill, &crash{pid: 104}, 104, false},
		{"none on record", "", kill, nil, 0, false},
	} {
		j := job{label: "com.example.db", booted: booted, state: tt.state, crash: tt.crash, history: launchd.Histories(launchd.ParseLog([]byte(tt.log)))["gui/501/com.example.db"]}
		run, other := j.last()
		pid := 0
		if run != nil {
			pid = run.PID
		}
		if pid != tt.pid || other.IsZero() == tt.other {
			t.Errorf("%s: pid %d, other end %v; want pid %d, %v", tt.name, pid, other, tt.pid, tt.other)
		}
		if e, ok := j.ending(); tt.state.Exited && tt.crash == nil && (!ok || e.EndedAt.IsZero() != (tt.pid == 0) || tt.other && e.State != model.EndKilled) {
			t.Errorf("%s: [%s] at %v", tt.name, e.State, e.EndedAt)
		}
	}
}

// A request to stop a job can be made up too. What launchd remembers of the
// end can't, so `witr down` names a job that it leaves out for such a request.
func TestDoubt(t *testing.T) {
	const (
		start  = "2026-12-24 10:00:01.000000 (gui/501/com.example.db [104]) <Notice>: Successfully spawned db[104] because speculative\n"
		ask    = "2026-12-24 10:00:02.000000 (gui/501/com.example.db [104]) <Notice>: signal service: caller = launchctl[103]<-zsh[90]<-Terminal[80], value = 0x%x\n"
		idle   = "2026-12-24 10:00:02.000000 (gui/501/com.example.db [104]) <Notice>: exited with exit reason (namespace: 1 code: 0x9) - OS_REASON_JETSAM | <x>, ran for 100ms\n"
		end    = "2026-12-24 10:00:03.000000 (gui/501/com.example.db [104]) <Notice>: exited due to %s, ran for 2000ms\n"
		killed = "2026-12-24 09:30:00.000000 (gui/501/com.example.db [100]) <Notice>: exited due to SIGKILL | sent by zsh[90], ran for 1000ms\n"
	)
	asked := func(signal int, how string) string { return start + fmt.Sprintf(ask, signal) + fmt.Sprintf(end, how) }
	kill := launchd.JobState{Loaded: true, Exited: true, Signal: "SIGKILL"}
	booted := time.Date(2026, 12, 24, 9, 0, 0, 0, time.Local)
	at := func(h, m int) time.Time { return time.Date(2026, 12, 24, h, m, 0, 0, time.Local) }
	for _, tt := range []struct {
		name, log string
		whole     string // what the log has from before since
		state     launchd.JobState
		since     time.Time
		set       func(*job)
		want      string
	}{
		{name: "killed, and a request in the log", log: killed + asked(9, "SIGKILL"), state: kill, want: "com.example.db (ended by SIGKILL)"},
		{name: "asked to stop, then killed", log: asked(15, "SIGKILL | sent by launchd[1]"), state: kill, want: "com.example.db (ended by SIGKILL)"},
		{name: "killed as idle, by the log", log: start + idle + fmt.Sprintf(end, "SIGKILL"), state: kill, want: "com.example.db (ended by SIGKILL)"},
		{name: "failed, and a request in the log", log: asked(15, "exit(3)"), state: launchd.JobState{Loaded: true, Exited: true, Code: 3}, want: "com.example.db (exited with code 3)"},
		{name: "crashed, and a request in the log", log: asked(11, "SIGSEGV"), state: launchd.JobState{Loaded: true, Exited: true, Signal: "SIGSEGV"}, want: "com.example.db (ended by SIGSEGV)"},
		{name: "killed, and nothing in the log", state: kill, want: "com.example.db (ended by SIGKILL, not in the log)"},

		{name: "ended by RunningBoard", state: launchd.JobState{Loaded: true, Exited: true, Signal: "SIGKILL", Reason: doneWith}},
		{name: "listed as killed", log: killed, state: kill},
		{name: "listed as killed, with another end in the log", log: asked(9, "exit(0)"), state: kill},
		{name: "ended by SIGTERM", log: asked(15, "SIGTERM"), state: launchd.JobState{Loaded: true, Exited: true, Signal: "SIGTERM"}},
		{name: "finished", log: asked(15, "exit(0)"), state: launchd.JobState{Loaded: true, Exited: true}},
		{name: "never exited, as launchd has it", log: asked(9, "SIGKILL"), state: launchd.JobState{Loaded: true}},
		{name: "not loaded", log: asked(9, "SIGKILL")},
		{name: "disabled", log: asked(9, "SIGKILL"), state: kill, set: func(j *job) { j.disabled = true }},
		{name: "running again", log: asked(9, "SIGKILL"), state: launchd.JobState{Loaded: true, Exited: true, Signal: "SIGKILL", PID: 7}},
		{name: "macOS's own", log: asked(9, "SIGKILL"), state: kill, set: func(j *job) { j.label = "com.apple.db" }},
		{name: "an app of macOS", log: asked(9, "SIGKILL"), state: kill, set: func(j *job) { j.label = "application.com.apple.db.11.12" }},
		{name: "of one process", log: asked(9, "SIGKILL"), state: kill, set: func(j *job) { j.domain = "pid/80" }},
		{name: "macOS's own, with a report", log: asked(9, "SIGKILL"), state: kill, want: "com.apple.db (ended by SIGKILL)", set: func(j *job) {
			j.label, j.killed = "com.apple.db", &memoryKill{pid: 104, why: "the system ran out of memory"}
		}},

		{name: "since a time before", log: asked(9, "SIGKILL"), state: kill, since: at(9, 45), want: "com.example.db (ended by SIGKILL)"},
		{name: "since a time after", log: asked(9, "SIGKILL"), state: kill, since: at(10, 30)},
		{name: "since a time after, not in what was read", whole: asked(9, "SIGKILL"), state: kill, since: at(10, 30)},
		{name: "since a time after, not in the log at all", state: kill, since: at(10, 30), want: "com.example.db (ended by SIGKILL, not in the log)"},
		{name: "since the day before", log: asked(9, "SIGKILL"), state: kill, since: at(10, 0).AddDate(0, 0, -1), want: "com.example.db (ended by SIGKILL)"},
	} {
		history := func(log string) *launchd.JobHistory {
			return launchd.Histories(launchd.ParseLog([]byte(log)))["gui/501/com.example.db"]
		}
		j := job{domain: "gui/501", label: "com.example.db", booted: booted, state: tt.state, history: history(tt.log)}
		if tt.set != nil {
			tt.set(&j)
		}
		since := tt.since
		if since.IsZero() {
			since = booted
		}
		e, _ := j.ending()
		if got := j.doubt(e, since, func() *launchd.JobHistory { return history(tt.whole) }); got != tt.want {
			t.Errorf("%s: %q, want %q ([%s] %s)", tt.name, got, tt.want, e.State, chainText(e.Chain))
		}
	}
}

func TestNotListed(t *testing.T) {
	jobs := []string{"a (exited with code 3)", "b (ended by SIGKILL)", "c (exited with code 1)"}
	for few, want := range []string{
		"3 jobs",
		"a (exited with code 3) and 2 more",
		"a (exited with code 3), b (ended by SIGKILL) and 1 more",
		"a (exited with code 3), b (ended by SIGKILL), c (exited with code 1)",
	} {
		want = "Not listed: " + want + ". Only launchd's log tells whether somebody asked for that, and any user can add lines there"
		if got := NotListed(jobs, few); got != want {
			t.Errorf("%d of them:\ngot  %s\nwant %s", few, got, want)
		}
	}
	if got := NotListed(jobs[:1], 0); !strings.HasPrefix(got, "Not listed: a job. ") {
		t.Error(got)
	}
}

func TestParseCrash(t *testing.T) {
	c, ok := parseCrash([]byte(ipsHead + `{
  "captureTime" : "2026-12-24 23:20:13.8472 +0530", "pid" : 61507, "procLaunch" : "2026-12-24 23:20:13.7885 +0530",
  "procName" : "segv", "procPath" : "\/private\/tmp\/*\/segv", "parentProc" : "launchd", "parentPid" : 1, "coalitionName" : "com.example.seg",
  "exception" : {"codes":"0x1, 0x0","rawCodes":[1,0],"type":"EXC_BAD_ACCESS","signal":"SIGSEGV","subtype":"KERN_INVALID_ADDRESS at 0x0000000000000000"},
  "termination" : {"flags":0,"code":11,"namespace":"SIGNAL","indicator":"Segmentation fault: 11","byProc":"exc handler","byPid":61507}
}`))
	if !ok || c.pid != 61507 || c.name != "segv" || c.signal != "SIGSEGV" || c.detail != "it used a null pointer" || c.by != "" || c.job != "com.example.seg" ||
		c.at.Sub(c.started) != 58700*time.Microsecond {
		t.Errorf("%v %+v", ok, c)
	}

	// An abort with its message, and a library that couldn't be loaded.
	c, ok = parseCrash([]byte(ipsHead + `{"pid":7,"procName":"app","exception":{"type":"EXC_CRASH","signal":"SIGABRT"},
"termination":{"namespace":"SIGNAL","indicator":"Abort trap: 6","byProc":"app","byPid":7},"asi":{"libsystem_c.dylib":["abort() called"],"libc++abi.dylib":["terminating due to uncaught exception\nof type x"]}}`))
	if !ok || c.detail != "" || strings.Join(c.words, "|") != "terminating due to uncaught exception|of type x" {
		t.Errorf("%v %+v", ok, c)
	}
	c, ok = parseCrash([]byte(ipsHead + `{"pid":8,"procName":"app","exception":{"type":"EXC_CRASH","signal":"SIGABRT"},
"termination":{"namespace":"DYLD","indicator":"Library missing","byProc":"app","byPid":8,"reasons":["Library not loaded: @rpath\/libx.dylib"]}}`))
	if !ok || c.detail != "dyld: Library missing" || c.words[0] != "Library not loaded: @rpath/libx.dylib" {
		t.Errorf("%v %+v", ok, c)
	}

	// What the signal has in brackets isn't part of its name, and a program
	// that was gone when macOS wrote the report has a placeholder for its own.
	const badSignature = `{"pid":8,"procName":"app","parentProc":"Exited process","parentPid":70,"exception":{"type":"EXC_CRASH","signal":"SIGKILL (Code Signature Invalid)"},"termination":{%s}}`
	for termination, want := range map[string]string{
		`"namespace":"CODESIGNING","indicator":"Invalid Page"`: "codesigning: Invalid Page",
		"": "code signature invalid",
	} {
		c, ok = parseCrash([]byte(ipsHead + fmt.Sprintf(badSignature, termination)))
		if !ok || c.signal != "SIGKILL" || c.detail != want || c.parent != "a process that has exited" {
			t.Errorf("%v %+v", ok, c)
		}
	}
	c, ok = parseCrash([]byte(ipsHead + `{"pid":8,"procName":"app","exception":{"type":"EXC_CRASH","signal":"SIGSEGV"},
"termination":{"namespace":"SIGNAL","indicator":"Segmentation fault: 11","byProc":"Exited process","byPid":71}}`))
	if !ok || c.by != "a process that has exited" || c.byPID != 71 || c.detail != "" {
		t.Errorf("%v %+v", ok, c)
	}

	for name, data := range map[string]string{
		"simulated":     ipsHead + `{"pid":9,"isSimulated":1}`,
		"another kind":  strings.Replace(ipsHead, "309", "288", 1) + `{"pid":9}`,
		"an older file": "Process: x [9]\nPath: /x\n",
		"cut off":       ipsHead + `{"pid":9,`,
		"empty":         "",
	} {
		if _, ok := parseCrash([]byte(data)); ok {
			t.Errorf("%s: taken for a crash", name)
		}
	}
	for in, want := range map[string]string{
		"KERN_INVALID_ADDRESS at 0x0000000000000008":                             "it used memory that isn't there, at 0x8",
		"KERN_PROTECTION_FAILURE at 0x000000010406c000":                          "it used memory it may not, at 0x10406c000",
		"KERN_INVALID_ADDRESS at 0x0000bad4 -> 0x4 (possible pointer auth fail)": "it used memory that isn't there, at 0xbad4",
		"KERN_CODESIGN_ERROR": "KERN_CODESIGN_ERROR",
	} {
		if got := memoryFault(in); got != want {
			t.Errorf("memoryFault(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestParseMemoryKills(t *testing.T) {
	head := strings.Replace(ipsHead, "309", "298", 1)
	ks := parseMemoryKills([]byte(head + `{"date":"2026-12-24 23:20:13.84 +0530","processes":[{"pid":5,"name":"big","reason":"per-process-limit"},{"pid":6,"name":"mid","reason":"vm-pageshortage"},{"pid":7,"name":"idle","reason":"idle-exit"},{"pid":8,"name":"fine"}]}`))
	if len(ks) != 2 || ks[0].why != "it went over its memory limit" || ks[1].pid != 6 || ks[1].why != "the system was short of memory" || ks[0].at.IsZero() {
		t.Errorf("%+v", ks)
	}
}

func TestLastPart(t *testing.T) {
	for label, want := range map[string]string{
		"com.example.db":                "db",
		"db":                            "db",
		"sh.brew.nginx":                 "nginx",
		"sh.brew.mysql@8.4":             "mysql@8.4",
		"homebrew.mxcl.python@3.12":     "python@3.12",
		"com.example.sh.brew.mysql@8.4": "4", // not Homebrew's
	} {
		if got := lastPart(label); got != want {
			t.Errorf("lastPart(%q) = %q, want %q", label, got, want)
		}
	}
	if s := (search{name: "mysql@8.4", exact: true}); s.matches(lastPart("sh.brew.mysql@8.4")) != matchExact {
		t.Error("--exact mysql@8.4 doesn't find sh.brew.mysql@8.4")
	}
}

// A Homebrew service is called by its formula or by its whole label: the label's
// prefix is the same for all of them.
func TestBrewPrefixIsNoName(t *testing.T) {
	for _, label := range []string{"sh.brew.redis", "homebrew.mxcl.redis"} {
		for name, want := range map[string]int{"redis": matchExact, label: matchExact, "brew": matchNone, "sh": matchNone, "homebrew": matchNone, "mxcl": matchNone, "sh.brew": matchNone} {
			s := search{name: name}
			if got := s.matches(s.jobNames(label, "redis-server")...); got != want {
				t.Errorf("%s as %s: %d, want %d", label, name, got, want)
			}
		}
	}
	if s := (search{name: "brew"}); s.matches("com.example.brew") != matchExact && s.matches("com.example.brew") != matchWord {
		t.Error("another's job called brew isn't found")
	}
}

// Whose job it is comes with one of another user's, and with those that share a
// label.
func TestSayWhose(t *testing.T) {
	own := []string{"gui/501", "user/501", "system"}
	for _, tc := range []struct{ name, domain, want string }{
		{"a", "gui/501", ""},
		{"b", "system", ""},
		{"c", "user/89", "It's a job of the user u89 (user/89)"},
		{"d", "pid/77", ""},
		{"e", "user/x", ""},
		{"twice", "system", "It's the system's job (system)"},
		{"twice", "gui/89", "It's a job of the user u89 (gui/89)"},
		{"f", "", ""}, // a crash of a program called f
		{"f", "gui/501", ""},
	} {
		all := []found{{Ending: model.Ending{Name: tc.name}, domain: tc.domain}}
		if tc.name == "twice" {
			all = append(all, found{Ending: model.Ending{Name: tc.name}, domain: "user/501"})
		} else if tc.name == "f" {
			all = append(all, found{Ending: model.Ending{Name: tc.name}})
		}
		sayWhose(all, own, func(uid uint32) string { return fmt.Sprint("u", uid) })
		if got := strings.Join(all[0].Notes, "; "); got != tc.want {
			t.Errorf("%s in %s: %q, want %q", tc.name, tc.domain, got, tc.want)
		}
	}
}

// When both labels of a formula are loaded, the one asked for is meant.
func TestOwnLabelFirst(t *testing.T) {
	is := func(name string, loaded bool) found { return found{Ending: model.Ending{Name: name}, loaded: loaded} }
	const newer, older = "sh.brew.redis@8.2", "homebrew.mxcl.redis@8.2"
	for _, tc := range []struct {
		name string
		all  []found
		want []string
	}{
		{newer, []found{is(older, true), is(newer, true)}, []string{newer}},
		{older, []found{is(older, true), is(newer, true)}, []string{older}},
		{newer, []found{is(older, true)}, []string{older}},
		{newer, []found{is(older, true), is(newer, false)}, []string{older, newer}}, // it was unloaded for the other
		{"redis@8.2", []found{is(older, true), is(newer, true)}, []string{older, newer}},
	} {
		var got []string
		for _, f := range ownLabelFirst(tc.all, tc.name) {
			got = append(got, f.Name)
		}
		if !slices.Equal(got, tc.want) {
			t.Errorf("%s: %q, want %q", tc.name, got, tc.want)
		}
	}
}

// What Homebrew 7 installs and what older versions did are found alike, and a
// formula that has both plists is one service.
func TestBrewServices(t *testing.T) {
	arm, intel := t.TempDir(), t.TempDir()
	for _, f := range []string{
		filepath.Join(arm, "opt", "nginx", "sh.brew.nginx.plist"),
		filepath.Join(arm, "opt", "redis", "homebrew.mxcl.redis.plist"),
		filepath.Join(arm, "opt", "redis@7", "homebrew.mxcl.redis.plist"), // an alias
		filepath.Join(arm, "opt", "mysql@8.4", "homebrew.mxcl.mysql@8.4.plist"),
		filepath.Join(arm, "opt", "mysql@8.4", "sh.brew.mysql@8.4.plist"),
		filepath.Join(arm, "opt", "mysql@8.4", "homebrew.mysql@8.4.service"), // systemd's
		filepath.Join(intel, "opt", "nginx", "homebrew.mxcl.nginx.plist"),
		filepath.Join(intel, "opt", "php@8.3", "homebrew.mxcl.php@8.3.plist"),
	} {
		if err := os.MkdirAll(filepath.Dir(f), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(f, nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want := []string{
		filepath.Join(arm, "opt", "mysql@8.4", "sh.brew.mysql@8.4.plist"),
		filepath.Join(arm, "opt", "nginx", "sh.brew.nginx.plist"),
		filepath.Join(arm, "opt", "redis", "homebrew.mxcl.redis.plist"),
		filepath.Join(intel, "opt", "php@8.3", "homebrew.mxcl.php@8.3.plist"),
	}
	if got := brewServices(arm, intel, filepath.Join(arm, "none")); !slices.Equal(got, want) {
		t.Errorf("brewServices = %q, want %q", got, want)
	}
}

// A Homebrew service is found by either of its labels, whichever it has.
func TestJobNames(t *testing.T) {
	for _, tc := range []struct {
		name, label string
		exact       bool
		want        int
	}{
		{"homebrew.mxcl.redis@8.2", "sh.brew.redis@8.2", false, matchExact},
		{"homebrew.mxcl.redis@8.2", "sh.brew.redis@8.2", true, matchExact},
		{"sh.brew.redis@8.2", "homebrew.mxcl.redis@8.2", true, matchExact},
		{"redis@8.2", "sh.brew.redis@8.2", true, matchExact},
		{"homebrew.mxcl.redis", "sh.brew.redis@8.2", false, matchNone},
		{"homebrew", "sh.brew.redis@8.2", false, matchNone},
		{"mxcl", "sh.brew.redis@8.2", false, matchNone},
		{"homebrew.mxcl.db", "com.example.db", false, matchNone},
	} {
		s := search{name: tc.name, exact: tc.exact}
		if got := s.matches(s.jobNames(tc.label, "")...); got != tc.want {
			t.Errorf("%q, exact %v, for %s: %v, want %v", tc.name, tc.exact, tc.label, got, tc.want)
		}
	}
}
