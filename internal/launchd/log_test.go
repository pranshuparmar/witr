package launchd

import (
	"slices"
	"testing"
	"time"
)

const sampleLog = `2026-12-24 23:13:51.615684 (gui/501/com.example.kill [61100]) <Notice>: Successfully spawned sh[61100] because speculative
2026-12-24 23:13:51.615700 (gui/501/com.example.kill [61100]) <Notice>: internal event: INIT, code = 0
2026-12-24 23:13:52.670138 (gui/501/com.example.kill [61100]) <Notice>: signal service: caller = launchctl[61126]<-zsh[61092]<-Claude[805], value = 0xf
2026-12-24 23:13:52.670872 (gui/501/com.example.kill [61100]) <Notice>: exited due to SIGTERM | sent by launchd[1], ran for 1059ms
2026-12-24 23:13:52.677074 (gui/501/com.example.stop [61103]) <Notice>: legacy-stop service: caller = launchctl[61127]<-zsh[61092], value = 0x0
2026-12-24 23:13:52.682380 (gui/501/com.example.unload [61106]) <Notice>: booting out service: caller = launchctl[61128]<-zsh[61092], value = 0x0
2026-12-24 23:13:52.687610 (gui/501/com.example.remove [61109]) <Notice>: caller removing service: caller = launchctl[61129]
2026-12-24 23:13:52.692378 (gui/501 [100020]) <Notice>: Setting service com.example.disable to disabled (initiated by launchctl[61130]<-zsh[61092])
2026-12-24 23:13:52.697214 (gui/501/com.example.loop) <Notice>: service spawn deferred by 9 seconds due to throttle
2026-12-24 23:13:53.076177 (gui/501 [100020]) <Notice>: service inactive: com.example.loop
2026-12-24 23:14:01.673162 (gui/501/com.example.loop [61133]) <Notice>: exited due to exit(7), ran for 16ms
2026-12-24 23:14:02.840588 (system/com.example.d [61134]) <Notice>: exited due to SIGKILL | sent by GitHub Desktop[61161], ran for 1134ms
2026-12-24 23:14:03.000000 (gui/501/com.example.disable) <Notice>: bootout initiated by: launchctl[60956]<-zsh[60954]<-Claude[805]
2026-12-24 23:14:03.000001 (gui/501 [100020]) <Notice>: removing service: com.example.disable
2026-12-24 23:14:04.000000 (pid/893/com.apple.X [962]) <Notice>: exited due to SIGKILL | sent by runningboardd[538] during teardown of process-scoped services after host exited, ran for 497ms
2026-12-24 23:14:05.000000 (gui/501/application.com.example.App.1.2 [7]) <Notice>: exited with exit reason (namespace: 15 code: 0x2) - OS_REASON_RUNNINGBOARD | <RBSTerminateContext| explanation:Jetsam>
2026-12-24 23:14:06.000000 <Notice>: Last log repeated 3 times
not a log line
2026-12-24 23:14:07.000000 (gui/501/com.example.cut [1`

func TestParseLog(t *testing.T) {
	es := ParseLog([]byte(sampleLog))
	byLabel := map[string][]LogEntry{}
	for _, e := range es {
		byLabel[e.Label] = append(byLabel[e.Label], e)
	}
	one := func(label string, n int) LogEntry {
		t.Helper()
		if len(byLabel[label]) <= n {
			t.Fatalf("%s has %d entries, want more than %d", label, len(byLabel[label]), n)
		}
		return byLabel[label][n]
	}
	if e := one("com.example.kill", 0); e.Kind != LogSpawned || e.Program != "sh" || e.PID != 61100 || e.Because != "speculative" || e.Domain != "gui/501" {
		t.Errorf("start: %+v", e)
	}
	chain := []LogCaller{{"launchctl", 61126}, {"zsh", 61092}, {"Claude", 805}}
	if e := one("com.example.kill", 1); e.Kind != LogStopped || e.Signal != "SIGTERM" || e.Unloads || !slices.Equal(e.By, chain) {
		t.Errorf("signal request: %+v", e)
	}
	if e := one("com.example.kill", 2); e.Kind != LogExited || e.Signal != "SIGTERM" || e.RanFor != 1059*time.Millisecond || !slices.Equal(e.By, []LogCaller{{"launchd", 1}}) {
		t.Errorf("end by a signal: %+v", e)
	}
	if e := one("com.example.stop", 0); e.Kind != LogStopped || e.Unloads || len(e.By) != 2 {
		t.Errorf("stop: %+v", e)
	}
	if e := one("com.example.unload", 0); !e.Unloads || e.By[0].PID != 61128 {
		t.Errorf("unload: %+v", e)
	}
	if e := one("com.example.remove", 0); !e.Unloads || len(e.By) != 1 {
		t.Errorf("remove: %+v", e)
	}
	if e := one("com.example.disable", 0); e.Kind != LogDisabled || e.By[1].Name != "zsh" || e.Domain != "gui/501" || e.PID != 0 {
		t.Errorf("disable: %+v", e)
	}
	if e := one("com.example.disable", 1); !e.Unloads || len(e.By) != 3 {
		t.Errorf("bootout: %+v", e)
	}
	if e := one("com.example.disable", 2); e.Kind != LogRemoved {
		t.Errorf("removal: %+v", e)
	}
	if e := one("com.example.loop", 0); e.Kind != LogThrottled || e.Wait != 9*time.Second {
		t.Errorf("throttle: %+v", e)
	}
	if e := one("com.example.loop", 1); e.Kind != LogExited || e.Code != 7 || e.Signal != "" {
		t.Errorf("exit code: %+v", e)
	}
	if e := one("com.example.d", 0); e.Domain != "system" || e.By[0] != (LogCaller{"GitHub Desktop", 61161}) {
		t.Errorf("a killer with a space in its name: %+v", e)
	}
	if e := one("com.apple.X", 0); e.Domain != "pid/893" || e.Because == "" || e.By[0].Name != "runningboardd" {
		t.Errorf("teardown: %+v", e)
	}
	if e := one("application.com.example.App.1.2", 0); e.Kind != LogReason || e.Because == "" {
		t.Errorf("reason: %+v", e)
	}
	if len(es) != 14 {
		t.Errorf("%d entries, want 14", len(es))
	}
}
