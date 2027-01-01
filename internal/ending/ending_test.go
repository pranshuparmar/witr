package ending

import (
	"strings"
	"testing"
	"time"

	"github.com/pranshuparmar/witr/pkg/model"
)

func TestMatchName(t *testing.T) {
	tests := []struct {
		query, name string
		exact       bool
		want        int
	}{
		{"nginx", "Nginx", false, matchExact},
		{"nginx", "Nginx", true, matchExact},
		{"nginx", "nginx-proxy", false, matchWord},
		{"nginx", "nginx-proxy", true, matchNone},
		{"red", "redis", false, matchPart},
		{"edi", "redis", false, matchNone},
		{"node", "com.apple.ionodecache", false, matchNone},
		{"node", "node-exporter.service", false, matchWord},
		{"bluetooth", "bluetoothd", false, matchWord},
		{"python", "python3.12", false, matchExact},
		{"python", "python3.12", true, matchNone},
		{"dash", "com.example.dash", false, matchWord},
		{"1000", "user@1000", false, matchNone}, // a PID, more likely
		{"1000", "1000", false, matchExact},
		{"nginx", "apache", false, matchNone},
		{"", "apache", false, matchNone},
		{"/", "docker.io/library/alpine", false, matchNone},
		{"./", "docker.io/library/alpine", false, matchNone},
		{"/", "/", false, matchExact},
	}
	for _, tt := range tests {
		if got := matchName(tt.query, tt.name, tt.exact); got != tt.want {
			t.Errorf("matchName(%q, %q, %v) = %d, want %d", tt.query, tt.name, tt.exact, got, tt.want)
		}
	}
}

func TestResultsReport(t *testing.T) {
	at := time.Date(2026, 12, 24, 12, 0, 0, 0, time.UTC)
	mk := func(name string, match int, state model.EndState, ended time.Time) found {
		return found{Ending: model.Ending{Name: name, State: state, EndedAt: ended}, match: match, more: func(e *model.Ending) { e.Description = "read" }}
	}
	r := results{found: []found{
		mk("never", matchExact, model.EndNotStarted, time.Time{}),
		mk("word", matchWord, model.EndCrashed, at.Add(time.Hour)),
		mk("older", matchExact, model.EndFailed, at),
		mk("newer", matchExact, model.EndFailed, at.Add(time.Minute)),
		mk("stopped", matchExact, model.EndStopped, at.Add(time.Hour)),
		mk("waits", matchExact, model.EndNotStarted, time.Time{}),
		mk("before the start", matchExact, model.EndCrashed, at.Add(-48*time.Hour)),
	}}
	r.found[5].loaded = true
	rep := r.report(2, at.Add(-time.Hour))
	if !rep.Named {
		t.Error("the first is called what was asked for, but isn't Named")
	}
	if part := (results{found: []found{mk("word", matchWord, model.EndCrashed, at)}}); part.report(1, at).Named || (results{}).report(1, at).Named {
		t.Error("something that only has the name in it, or nothing, is Named")
	}
	var names, read []string
	for _, e := range rep.Endings {
		names = append(names, e.Name)
		if e.Description != "" {
			read = append(read, e.Name)
		}
	}
	if got := strings.Join(names, " "); got != "newer older waits stopped before the start never word" {
		t.Errorf("order: %s", got)
	}
	if got := strings.Join(read, " "); got != "newer older" {
		t.Errorf("details read of: %s", got)
	}
}

// A program's crashes are one thing that's down, but two that a node ran may
// have been different programs: without their command lines, a few are listed
// and the rest named.
func TestOnePerProgram(t *testing.T) {
	at := time.Now()
	mk := func(name, cmdline string, pid int) found {
		return found{Ending: model.Ending{Type: model.SourceUnknown, Name: name, Cmdline: cmdline, PID: pid, State: model.EndCrashed, EndedAt: at.Add(-time.Duration(pid) * time.Minute)}}
	}
	path := func(pid int) found {
		f := mk("node.exe", `C:\Program Files\nodejs\node.exe`, pid)
		f.Command = "node.exe"
		return f
	}
	unit := found{Ending: model.Ending{Type: model.SourceSystemd, Name: "node", PID: 9}}
	list := func(ends ...found) string {
		var out []string
		for _, f := range onePerProgram(ends) {
			out = append(out, itoa(f.PID))
			out = append(out, f.Notes...)
		}
		return strings.Join(out, " ")
	}
	for _, tt := range []struct {
		name string
		ends []found
		want string
	}{
		{"a program of its own", []found{mk("webd", "", 1), mk("webd", "", 2), mk("db", "", 3)}, "1 3"},
		{"with command lines", []found{mk("node", "node a.js", 1), mk("node", "node b.js", 2), mk("node", `"node" a.js`, 3)}, "1 2"},
		{"without", []found{mk("node", "", 1), mk("node", "", 2), unit, mk("python3.12", "", 3)}, "1 2 9 3"},
		{"with a path alone", []found{path(1), path(2)}, "1 2"},
		{"without, and many", []found{mk("node", "", 1), mk("node", "", 2), mk("node", "", 3), mk("node", "", 4)},
			"1 2 3 1 more node ended badly before it (pid 4, 4 min ago); nothing on record says what each of them ran"},
		{"without, and very many", []found{mk("node", "", 1), mk("node", "", 2), mk("node", "", 3), mk("node", "", 4), mk("node", "", 5), mk("node", "", 6), mk("node", "", 7)},
			"1 2 3 4 more node ended badly before it (pid 4, 4 min ago; pid 5, 5 min ago; pid 6, 6 min ago; …); nothing on record says what each of them ran"},
	} {
		if got := list(tt.ends...); got != tt.want {
			t.Errorf("%s:\n got %s\nwant %s", tt.name, got, tt.want)
		}
	}
}

// A process killed, or that crashed, inside a container that's listed is
// told of once, with the container.
func TestResultsWithContainers(t *testing.T) {
	at := time.Date(2026, 12, 24, 12, 0, 0, 0, time.UTC)
	const id = "0123456789abcdef"
	system := results{found: []found{
		{Ending: model.Ending{Name: "sh", Type: model.SourceUnknown, State: model.EndKilled, Under: "docker-" + id + ".scope"}},
		{Ending: model.Ending{Name: "app", Type: model.SourceUnknown, State: model.EndCrashed, Signal: "SIGSEGV", EndedAt: at}},
		{Ending: model.Ending{Name: "other", Type: model.SourceUnknown, State: model.EndCrashed, Signal: "SIGABRT", EndedAt: at}},
	}}
	got := system.with(results{found: []found{{container: id, Ending: model.Ending{Name: "web", State: model.EndCrashed, Signal: "SIGSEGV", EndedAt: at.Add(time.Second)}}}})
	if len(got.found) != 2 || got.found[0].Name != "other" || got.found[1].Name != "web" {
		t.Errorf("%+v", got.found)
	}
	// LXC's containers have only names, which other things can hold.
	web := found{container: "web", Ending: model.Ending{Name: "web", State: model.EndFailed}}
	nginx := found{Ending: model.Ending{Name: "nginx", State: model.EndKilled, Under: "my-web.service"}}
	inside := found{inside: "web", Ending: model.Ending{Name: "sh", State: model.EndKilled}}
	if got := (results{found: []found{nginx, inside}}).with(results{found: []found{web}}); len(got.found) != 2 || got.found[0].Name != "nginx" {
		t.Errorf("of LXC's web: %+v", got.found)
	}
}

func TestObstacle(t *testing.T) {
	old := portHolder
	defer func() { portHolder = old }()
	at := time.Date(2026, 12, 24, 12, 0, 0, 0, time.UTC)
	portHolder = func(port int) (holder, bool) {
		switch port {
		case 8080:
			return holder{name: "node", pid: 41, started: at.Add(-time.Hour), what: "holds"}, true
		case 8081:
			return holder{name: "late", pid: 42, started: at.Add(time.Hour), what: "holds"}, true
		case 8082:
			return holder{name: "container web", what: "publishes"}, true
		}
		return holder{}, false
	}
	tests := []struct {
		out, cmd, chain, note string
	}{
		{"listen tcp :8080: bind: address already in use", "", "node (pid 41) holds port 8080 → failed", ""},
		{"listen tcp :8081: bind: address already in use", "", "failed", "late (pid 42) holds port 8081 now, and started after this ended"},
		{"listen tcp :8082: bind: address already in use", "", "container web publishes port 8082 → failed", ""},
		{"listen tcp :8083: bind: address already in use", "", "failed", "No process that witr can see holds port 8083 now"},
		{"Address already in use", "app --port=8080 --workers 4", "node (pid 41) holds port 8080, which its command names → failed", ""},
		{"Address already in use", "app 8083", "failed", ""},
		{"no such file", "app 8080", "failed", ""},
	}
	for _, tt := range tests {
		e := model.Ending{State: model.EndFailed, EndedAt: at, Cmdline: tt.cmd, LastOutput: []string{tt.out}, Chain: []model.EndStep{happened("failed")}}
		addObstacle(&e)
		if got := chainText(e.Chain); got != tt.chain || strings.Join(e.Notes, "|") != tt.note {
			t.Errorf("%s: got %q, notes %q", tt.out, got, e.Notes)
		}
	}
	const taken = "listen tcp :8080: bind: address already in use"
	for name, e := range map[string]model.Ending{
		"something that was stopped":   {State: model.EndStopped, LastOutput: []string{taken}},
		"something that was killed":    {State: model.EndKilled, LastOutput: []string{taken}},
		"something that went on":       {State: model.EndFailed, LastOutput: []string{"Port 8080 is in use, trying another one..."}},
		"what may be an earlier run's": {State: model.EndFailed, OutputMixed: true, LastOutput: []string{taken, "no such file"}},
	} {
		if addObstacle(&e); len(e.Chain) != 0 {
			t.Errorf("an obstacle of %s: %s", name, chainText(e.Chain))
		}
	}
	e := model.Ending{State: model.EndFailed, OutputGap: true, LastOutput: []string{taken, "served a page", "fatal: lost the database"}}
	if addObstacle(&e); len(e.Chain) != 0 {
		t.Errorf("an obstacle that it got over: %s", chainText(e.Chain))
	}
	e = model.Ending{State: model.EndFailed, OutputGap: true, LastOutput: []string{taken, "\tat a.b(C.java:1)", "\tat a.c(C.java:2)"}}
	if addObstacle(&e); len(e.Chain) != 1 {
		t.Error("what is above a long trace doesn't count")
	}
	e = model.Ending{State: model.EndFailed, OutputMixed: true, LastOutput: []string{"no such file", taken}}
	if addObstacle(&e); len(e.Chain) != 1 {
		t.Error("the last line of a file that earlier runs share isn't believed")
	}
}

func TestEndedSince(t *testing.T) {
	booted := time.Date(2026, 12, 24, 12, 0, 0, 0, time.UTC)
	since := booted.Add(5 * time.Hour)
	for _, tt := range []struct {
		name string
		e    model.Ending
		at   time.Time
		want bool
	}{
		{"before", model.Ending{EndedAt: since.Add(-time.Hour)}, since, false},
		{"after", model.Ending{EndedAt: since.Add(time.Hour)}, since, true},
		{"unknown, since the start", model.Ending{}, booted, true},
		{"unknown, since later", model.Ending{}, since, false},
		{"restarting", model.Ending{State: model.EndRestarting, EndedAt: since.Add(-time.Hour)}, since, true},
	} {
		if got := endedSince(tt.e, tt.at, booted); got != tt.want {
			t.Errorf("%s: %v", tt.name, got)
		}
	}
}

func TestExitText(t *testing.T) {
	for code, want := range map[int]string{0: "exited with code 0", 7: "exited with code 7", 143: "exited with code 143, as after SIGTERM", 255: "exited with code 255"} {
		if got := exitText(code); got != want {
			t.Errorf("exitText(%d) = %q, want %q", code, got, want)
		}
	}
	if baseName(`C:\a b\x.exe`) != "x.exe" || baseName("/usr/bin/x") != "x" || baseName("") != "" {
		t.Error("baseName")
	}
}

// One program of a name that runs says nothing of another: which one it is
// shows in when it started, and for node or java in what it was told to run.
func TestRunningAgain(t *testing.T) {
	ended := time.Date(2026, 12, 24, 12, 0, 0, 0, time.UTC)
	before, after := ended.Add(-time.Hour), ended.Add(time.Minute)
	now := runningNow([]model.Process{
		{Command: "webd", StartedAt: after},
		{Command: "old", StartedAt: before},
		{Command: "same-second", StartedAt: ended.Add(-900 * time.Millisecond)},
		{Command: "unknown"},
		{Command: "node", StartedAt: before, Cmdline: "node /srv/old.js"},
		{Command: "Claude.exe", StartedAt: after},
		{Command: "python3", StartedAt: after, Cmdline: "python3 /srv/my app.py --port 80"},
		{Command: "java", StartedAt: after},
		{Command: "nu", StartedAt: after, Cmdline: "nu"},
		{Command: "xonsh --no-rc", StartedAt: after, Cmdline: "xonsh --no-rc"}, // Linux has its options in its name
	})
	for _, tt := range []struct {
		name, cmdline string
		again, unsure bool
	}{
		{"webd", "", true, false},
		{"webd", "webd --other", true, false},
		{"old", "", false, false},
		{"same-second", "", true, false},
		{"unknown", "", true, false},
		{"none", "", false, false},
		{"claude.exe", "", true, false},
		{"node", "", false, false},
		{"node", "node /srv/old.js", false, false},
		{"python3", "", false, true},
		{"python3", `python3 "/srv/my app.py" --port 80`, true, false},
		{"python3.12", `python3 '/srv/my app.py' --port 80`, true, false},
		{"python3.12", "", false, true},
		{"python3", `python3 /srv/my\ app.py --port 80`, true, false},
		{"python3", "python3 /srv/other.py", false, false},
		{"java", "java -jar app.jar", false, true},
		{"nu", "nu /srv/backup.nu", false, false}, // somebody's own shell is another run
		{"xonsh", "xonsh /srv/backup.xsh", false, false},
		{"xonsh /srv/back", "", false, true}, // the kernel's 15 characters
		{"xonsh --no-rc", "xonsh --no-rc", true, false},
	} {
		if again, unsure := now.again(tt.name, tt.cmdline, ended); again != tt.again || unsure != tt.unsure {
			t.Errorf("again(%q, %q) = %v, %v; want %v, %v", tt.name, tt.cmdline, again, unsure, tt.again, tt.unsure)
		}
	}
	if programOf(model.Ending{Name: "node", Cmdline: "node a.js"}) == programOf(model.Ending{Name: "node", Cmdline: "node b.js"}) {
		t.Error("two programs that node ran count as one")
	}
	if programOf(model.Ending{Name: "webd", Cmdline: "webd -a"}) != programOf(model.Ending{Name: "webd", Cmdline: "webd -b"}) {
		t.Error("two crashes of one program count as two programs")
	}
}

// The kernel's messages have only the start of a long name.
func TestRunningAgainUnderACutName(t *testing.T) {
	old := nameCut
	t.Cleanup(func() { nameCut = old })
	nameCut = 15
	ended := time.Date(2026, 12, 24, 12, 0, 0, 0, time.UTC)
	now := runningNow([]model.Process{{Command: "prometheus-node-exporter", StartedAt: ended.Add(time.Minute)}, {Command: "app", StartedAt: ended.Add(time.Minute)}})
	for name, want := range map[string]bool{"prometheus-node": true, "prometheus-nod": false, "prometheus-xode": false, "app": true} {
		if again, _ := now.again(name, "", ended); again != want {
			t.Errorf("again(%q) = %v", name, again)
		}
	}
	if !cutName("Prometheus-node", "prometheus-node-exporter") || cutName("prometheus-node", "prometheus-node") || cutName("prometheus", "prometheus-node") {
		t.Error("cutName")
	}
}
