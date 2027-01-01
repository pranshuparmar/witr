package output

import (
	"bytes"
	"encoding/json"
	"fmt"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/pranshuparmar/witr/internal/ending"
	"github.com/pranshuparmar/witr/pkg/model"
)

func failedUnit() model.Ending {
	at := time.Date(2024, 1, 1, 10, 0, 0, 0, time.UTC)
	code := 1
	return model.Ending{
		Type: model.SourceSystemd, Name: "web.service", Description: "The web server", File: "/etc/systemd/system/web.service", State: model.EndFailed,
		Chain: []model.EndStep{{Program: "nginx", PID: 41, What: "holds port 80"}, {Program: "caddy", PID: 812, What: "exited with code 1"},
			{Program: "systemd", PID: 1, What: "gave up after 5 restarts"}},
		PID: 812, Command: "caddy", Cmdline: "/usr/bin/caddy run", StartedAt: at, EndedAt: at.Add(46 * time.Millisecond), ExitCode: &code, Restarts: 5, RestartPolicy: "always",
		LastOutput: []string{"one", "Error: listen tcp :80: bind: address already in use", "three", "four", "five"},
		Starts:     []string{"at boot"}, Logs: "journalctl -u web.service", Notes: []string{"a note"},
	}
}

func TestRenderEnding(t *testing.T) {
	other := model.Ending{Name: "web-old", Type: model.SourceContainer, Manager: "docker", State: model.EndStopped, Chain: []model.EndStep{{What: "it was\nasked to"}}}
	var b bytes.Buffer
	RenderEnding(&b, model.Target{Type: model.TargetName, Value: "web"}, ending.Report{Endings: []model.Ending{failedUnit(), other}, Notes: []string{"another"}}, false, false)
	got := b.String()
	for _, want := range []string{
		"Target      : web\n",
		"Not Running : web.service [failed]\n",
		"Description : The web server\n",
		"Command     : /usr/bin/caddy run\n",
		", after 46 ms\n",
		"Restarts    : 5 (policy: always)\n",
		"Why It Isn't Running :\n  nginx (pid 41) holds port 80 → caddy (pid 812) exited with code 1 → systemd (pid 1) gave up after 5 restarts\n",
		"Source      : web.service (systemd)\nUnit File   : /etc/systemd/system/web.service\nStarts      : at boot\nLogs        : journalctl -u web.service\n",
		"Last Output :\n  Error: listen tcp :80: bind: address already in use\n  …\n  four\n  five\n",
		"Notes       : a note, another\n",
		"Also Not Running :\n  web-old [stopped] it was\\nasked to\n  see witr down web\n",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in:\n%s", want, got)
		}
	}
	if strings.Contains(got, "\x1b") {
		t.Errorf("colors without color:\n%s", got)
	}

	b.Reset()
	RenderEnding(&b, model.Target{Type: model.TargetName, Value: "web"}, ending.Report{Endings: []model.Ending{failedUnit()}}, true, true)
	if got := b.String(); !strings.Contains(got, "\x1b[") || !strings.Contains(got, "  one\n") || strings.Contains(got, "Also Not Running") {
		t.Errorf("in color, verbose:\n%s", got)
	}

	// What a program wrote can't act on the terminal.
	evil := failedUnit()
	evil.LastOutput, evil.Name = []string{"\x1b]0;owned\x07 hi"}, "x\x1b[2J"
	b.Reset()
	RenderEnding(&b, model.Target{Type: model.TargetName, Value: "web"}, ending.Report{Endings: []model.Ending{evil}}, false, false)
	RenderEndingShort(&b, evil, false)
	RenderDown(&b, model.DownReport{Down: []model.Ending{evil}}, false, false)
	if strings.ContainsAny(b.String(), "\x1b\x07") {
		t.Errorf("escape sequences get through: %q", b.String())
	}
}

func TestRenderDown(t *testing.T) {
	at := time.Date(2024, 1, 1, 10, 0, 0, 0, time.Local)
	r := model.DownReport{CapturedAt: at, Hostname: "box", BootedAt: at.Add(-time.Hour), Since: at.Add(-time.Hour), Down: []model.Ending{failedUnit()}, Notes: []string{"something is missing"}}
	var b bytes.Buffer
	RenderDown(&b, r, false, false)
	got := b.String()
	for _, want := range []string{"Down        : box · Mon 2024-01-01 10:00:00", "\nweb.service [failed] systemd · ", "\n  │ Error: listen tcp :80: bind: address already in use\n",
		"\nTotal       : 1 down since the system started\n", "something is missing"} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in:\n%s", want, got)
		}
	}
	// node's name doesn't say which program it ran.
	node := model.Ending{Type: model.SourceUnknown, Name: "node", State: model.EndCrashed, Cmdline: "node /srv/app.js", Notes: []string{"one", "two"},
		Chain: []model.EndStep{{Program: "node", PID: 7, What: "crashed"}}}
	b.Reset()
	RenderDown(&b, model.DownReport{Down: []model.Ending{node}}, false, false)
	if want := "\nnode [crashed]\n  node (pid 7) crashed\n  command node /srv/app.js\n  note one\n  note two\n"; !strings.Contains(b.String(), want) {
		t.Errorf("missing %q in:\n%s", want, b.String())
	}
	r.Down, r.Since = nil, at.Add(-time.Minute)
	b.Reset()
	RenderDown(&b, r, false, false)
	if !strings.Contains(b.String(), "As far as witr could read, nothing has failed, crashed or been killed since Mon 2024-01-01 09:59:00 and stayed down.") {
		t.Errorf("nothing down, with something missing:\n%s", b.String())
	}
	r.Notes = nil
	b.Reset()
	RenderDown(&b, r, false, false)
	if !strings.Contains(b.String(), "\nNothing has failed, crashed or been killed since Mon 2024-01-01 09:59:00 and stayed down.") {
		t.Errorf("nothing down:\n%s", b.String())
	}
	text, err := DownToJSON(r)
	if err != nil || !strings.Contains(text, `"Down": []`) {
		t.Errorf("%v\n%s", err, text)
	}
}

func TestFailureJSONNotRunning(t *testing.T) {
	text, err := ToFailureJSON(Failure{Target: model.Target{Type: model.TargetName, Value: "web"}, Error: "no process", NotRunning: []model.Ending{failedUnit()}})
	if err != nil {
		t.Fatal(err)
	}
	var got struct {
		Error      string
		NotRunning []model.Ending
	}
	if err := json.Unmarshal([]byte(text), &got); err != nil || got.Error != "no process" || len(got.NotRunning) != 1 || got.NotRunning[0].Chain[1].PID != 812 || *got.NotRunning[0].ExitCode != 1 {
		t.Errorf("%v\n%s", err, text)
	}
	if text, _ := ToFailureJSON(Failure{Error: "no process"}); strings.Contains(text, "NotRunning") {
		t.Errorf("without anything on record:\n%s", text)
	}
}

func TestLastExitLine(t *testing.T) {
	r := fixedFixture()
	e := failedUnit()
	e.Notes = []string{"Nothing on record says who sent the signal"}
	r.RestartCount, r.LastExit = 5, &e
	var b bytes.Buffer
	RenderStandard(&b, r, false, false)
	if want := "gave up after 5 restarts, "; !strings.Contains(b.String(), "Last Exit   : nginx (pid 41) holds port 80 → ") || !strings.Contains(b.String(), want) ||
		!strings.Contains(b.String(), "              │ Error: listen tcp :80") || !strings.Contains(b.String(), "\n              note Nothing on record says who sent the signal\n") {
		t.Errorf("%s", b.String())
	}
}

func TestSpanText(t *testing.T) {
	for d, want := range map[time.Duration]string{0: "less than 1 ms", 45 * time.Millisecond: "45 ms", 2 * time.Second: "2.0 s", 65 * time.Second: "65 s",
		3 * time.Minute: "3 min", 5*time.Hour + 12*time.Minute: "5 h 12 min", 5 * time.Hour: "5 h", 100 * time.Hour: "4 days"} {
		if got := spanText(d); got != want {
			t.Errorf("spanText(%v) = %q, want %q", d, got, want)
		}
	}
}

// Of many that aren't running, the first are explained in full and the rest
// named, as of many that run.
func TestRenderDownNamed(t *testing.T) {
	r := model.DownReport{Hostname: "box", Names: []string{"gone", "-web"}, RunningNames: []string{"-web"}}
	for i := range ending.MaxFull + 2 {
		e := failedUnit()
		e.Name = fmt.Sprintf("web-%d.service", i)
		if i > ending.MaxFull {
			e.State = model.EndStopped
		}
		r.Down = append(r.Down, e)
	}
	for i := range maxOthers + 2 {
		r.Running = append(r.Running, model.NearMatch{PID: 100 + i, Command: "web"})
	}
	var b bytes.Buffer
	RenderDownNamed(&b, r, false, false)
	got := b.String()
	for _, want := range []string{
		"----- [web-9.service] -----\nNot Running : web-9.service [failed]\n",
		"Also Not Running :\n  web-10.service [failed] nginx (pid 41) holds port 80",
		"  web-11.service [stopped] ",
		"Total       : 12 not running (11 failed, 1 stopped)\n",
		"Running     : web (pid 100), web (pid 101), web (pid 102), web (pid 103), web (pid 104) and 2 more, see witr -- -web\n",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("no %q in\n%s", want, got)
		}
	}
	if n := strings.Count(got, "Why It Isn't Running"); n != ending.MaxFull {
		t.Errorf("%d in full, want %d", n, ending.MaxFull)
	}
	b.Reset()
	RenderDownNamed(&b, r, false, true)
	if n := strings.Count(b.String(), "Why It Isn't Running"); n != len(r.Down) || strings.Contains(b.String(), "Also Not Running") {
		t.Errorf("--verbose: %d in full, want %d", n, len(r.Down))
	}
}

// The commands witr names for a name ask for that name.
func TestCommandsForNames(t *testing.T) {
	quoted := map[bool]string{false: "'Google Chrome' web", true: `"Google Chrome" web`}[runtime.GOOS == "windows"]
	for _, tc := range []struct {
		names        []string
		lookup, down string
	}{
		{[]string{"nginx"}, "witr nginx", "witr down nginx"},
		{[]string{"Google Chrome", "web"}, "witr " + quoted, "witr down " + quoted},
		{[]string{"all"}, "witr -- all", "witr down all"},
		{[]string{"web", "all"}, "witr web all", "witr down web all"},
		{[]string{"web", "-x"}, "witr -- web -x", "witr down -- web -x"},
	} {
		if got := LookupCommand(tc.names...); got != tc.lookup {
			t.Errorf("looking up %q: %s, want %s", tc.names, got, tc.lookup)
		}
		if got := DownCommand(tc.names...); got != tc.down {
			t.Errorf("witr down for %q: %s, want %s", tc.names, got, tc.down)
		}
	}
}

// What nothing manages has no block for its source, and no empty one either.
func TestRenderEndingWithoutSource(t *testing.T) {
	crash := model.Ending{Type: model.SourceUnknown, Name: "sync", State: model.EndCrashed, Chain: []model.EndStep{{Program: "sync", PID: 7, What: "crashed with SIGSEGV"}}}
	var b bytes.Buffer
	RenderDownNamed(&b, model.DownReport{Hostname: "box", Names: []string{"sync"}, Down: []model.Ending{crash, crash}}, false, false)
	if got := b.String(); strings.Contains(got, "\n\n\n") || !strings.Contains(got, "SIGSEGV\n\n----- [sync] -----\n") {
		t.Errorf("got\n%s", got)
	}
}
