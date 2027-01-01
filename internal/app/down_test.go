//go:build linux || darwin || freebsd || windows

package app

import (
	"bytes"
	"cmp"
	"encoding/json"
	"errors"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/pranshuparmar/witr/internal/ending"
	"github.com/pranshuparmar/witr/internal/output"
	procpkg "github.com/pranshuparmar/witr/internal/proc"
	"github.com/pranshuparmar/witr/internal/target"
	"github.com/pranshuparmar/witr/pkg/model"
	"github.com/spf13/cobra"
)

func deadWeb() model.Ending {
	return model.Ending{Type: model.SourceSystemd, Name: "web.service", State: model.EndFailed, PID: 812,
		Chain: []model.EndStep{{Program: "caddy", PID: 812, What: "exited with code 1"}}, EndedAt: time.Now().Add(-time.Minute), LastOutput: []string{"no config"}}
}

func down(t *testing.T, found ending.Report, args ...string) (stdout, stderr string, since time.Time, err error) {
	t.Helper()
	old := findDown
	t.Cleanup(func() { findDown = old })
	findDown = func(s time.Time) ending.Report { since = s; return found }
	cmd := &cobra.Command{Use: "down", Args: cobra.ArbitraryArgs, RunE: runDown, SilenceUsage: true}
	addDownFlags(cmd)
	var out, errOut bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetErr(&errOut)
	cmd.SetArgs(append([]string{}, args...))
	err = cmd.Execute()
	return out.String(), errOut.String(), since, err
}

func TestDown(t *testing.T) {
	found := ending.Report{Endings: []model.Ending{deadWeb()}, Notes: []string{"sudo shows more"}}
	out, _, since, err := down(t, found)
	var code *exitCodeError
	if !errors.As(err, &code) || code.code != ExitWarnings {
		t.Errorf("something is down: %v, want exit code %d", err, ExitWarnings)
	}
	if !strings.Contains(out, "web.service [failed] systemd") || !strings.Contains(out, "Total       : 1 down since the system started") || !strings.Contains(out, "sudo shows more") {
		t.Errorf("report:\n%s", out)
	}
	if since.IsZero() || since.After(time.Now()) {
		t.Errorf("without --since: %v, want when the system started", since)
	}

	out, errOut, since, _ := down(t, found, "--short", "--since", "1h")
	if out != "web.service [failed] caddy (pid 812) exited with code 1\n" || !strings.Contains(errOut, "sudo shows more") {
		t.Errorf("--short: %q, stderr %q", out, errOut)
	}
	if d := time.Since(since); d < time.Hour || d > time.Hour+time.Minute {
		t.Errorf("--since 1h: %v ago", d)
	}

	out, _, _, _ = down(t, found, "--json")
	var r model.DownReport
	if err := json.Unmarshal([]byte(out), &r); err != nil || len(r.Down) != 1 || r.Down[0].Name != "web.service" || len(r.Notes) != 1 {
		t.Errorf("--json: %v\n%s", err, out)
	}

	out, _, _, err = down(t, ending.Report{})
	if err != nil || !strings.Contains(out, "Nothing has failed, crashed or been killed since the system started and stayed down.") {
		t.Errorf("nothing down: %v\n%s", err, out)
	}

	// --short says so apart from its lines, of which there are none.
	nothing := "Nothing has failed, crashed or been killed since the system started and stayed down.\n"
	out, errOut, _, err = down(t, ending.Report{}, "--short")
	if err != nil || out != "" || errOut != nothing {
		t.Errorf("nothing down, --short: %v, %q, stderr %q", err, out, errOut)
	}
	out, errOut, _, _ = down(t, ending.Report{Notes: []string{"sudo shows more"}}, "--short")
	if out != "" || errOut != "As far as witr could read, n"+nothing[1:]+"Note        : sudo shows more\n" {
		t.Errorf("nothing down that witr could read, --short: %q, stderr %q", out, errOut)
	}

	// A command line witr can't use: with --json stdout is still the report,
	// with the reason in Error and nothing on stderr.
	for _, args := range [][]string{{""}, {"--since", "yesterdayish"}, {"--since", ""}, {"--force-color", "--no-color"}} {
		out, errOut, _, err := down(t, found, args...)
		if !errors.As(err, &code) || code.code != ExitInvalidInput || out != "" || errOut != "Error: "+err.Error()+"\n" {
			t.Errorf("%q: %v, want exit code %d; stdout %q, stderr %q", args, err, ExitInvalidInput, out, errOut)
		}
		says := err.Error()
		out, errOut, _, err = down(t, found, append(args, "--json")...)
		var r model.DownReport
		if jerr := json.Unmarshal([]byte(out), &r); jerr != nil || r.Error != says || r.CapturedAt.IsZero() || !strings.Contains(out, `"Down": []`) {
			t.Errorf("%q --json: %v, want the report with %q:\n%s", args, jerr, says, out)
		}
		if !errors.As(err, &code) || code.code != ExitInvalidInput || errOut != "" {
			t.Errorf("%q --json: %v, want exit code %d; stderr %q", args, err, ExitInvalidInput, errOut)
		}
	}
}

// downNamed runs witr down with names, where found is what isn't running, and
// gives the names and the other options it looked for.
func downNamed(t *testing.T, found ending.Report, known []bool, args ...string) (stdout, stderr string, code int) {
	t.Helper()
	old := findDownNamed
	t.Cleanup(func() { findDownNamed = old })
	findDownNamed = func([]string, bool, bool, time.Time) (ending.Report, []bool) { return found, known }
	stdout, stderr, _, err := down(t, ending.Report{}, args...)
	var ece *exitCodeError
	if errors.As(err, &ece) {
		code = ece.code
	} else if err != nil {
		t.Fatal(err)
	}
	return stdout, stderr, code
}

func TestDownWithNames(t *testing.T) {
	oldFind, oldGroup, oldSystem := findName, groupNamed, hintSystem
	t.Cleanup(func() { findName, groupNamed, hintSystem = oldFind, oldGroup, oldSystem })
	hintSystem.Processes = func() ([]target.Candidate, map[int]bool) {
		return []target.Candidate{{PID: 9, Names: []string{"postgres"}}}, nil
	}
	self := os.Getpid()
	running := map[string]target.Fit{}
	findName = func(name string) ([]target.Found, error) {
		if fit, ok := running[name]; ok {
			return []target.Found{{PID: self, Fit: fit}}, nil
		}
		return nil, nil
	}
	groupNamed = func(_ string, found []target.Found) (out []target.Match) {
		for _, f := range found {
			out = append(out, target.Match{Process: model.Process{PID: f.PID}, Fit: f.Fit}) // a single one isn't read
		}
		return out
	}
	stopped := model.Ending{Type: model.SourceSystemd, Name: "web-old.service", State: model.EndStopped, Chain: []model.EndStep{{Program: "systemctl", What: "stopped it"}}}
	both := ending.Report{Endings: []model.Ending{deadWeb(), stopped}, Notes: []string{"sudo shows more"}}
	yes, no := []bool{true}, []bool{false}
	runs := "Running     : " + describeMatch(self).Command + " (pid " + strconv.Itoa(self) + "), see witr web\n"

	// Two: each in full below its name, then how many, and what runs.
	running["web"] = target.IsName
	out, _, code := downNamed(t, both, yes, "web")
	for _, want := range []string{"Down        : ", "----- [web.service] -----\nNot Running : web.service [failed]", "----- [web-old.service] -----\nNot Running : web-old.service [stopped]",
		"Why It Isn't Running", "no config", "Total       : 2 not running (1 failed, 1 stopped)\n", runs, "Note        : sudo shows more\n"} {
		if !strings.Contains(out, want) {
			t.Errorf("no %q in\n%s", want, out)
		}
	}
	if code != ExitWarnings {
		t.Errorf("one of them failed: exit code %d, want %d", code, ExitWarnings)
	}
	// One: no divider, no count. Stopped on purpose is no failure.
	out, _, code = downNamed(t, ending.Report{Endings: []model.Ending{stopped}}, yes, "web")
	if code != ExitOK || strings.Contains(out, "-----") || strings.Contains(out, "Total") || !strings.Contains(out, "web-old.service [stopped]") {
		t.Errorf("one that was stopped: exit code %d\n%s", code, out)
	}
	// None, but something runs.
	out, errOut, code := downNamed(t, ending.Report{}, no, "web", "--short")
	if code != ExitOK || out != "" || errOut != "Nothing called web is down.\n"+runs {
		t.Errorf("only what runs, --short: exit code %d, %q, stderr %q", code, out, errOut)
	}
	// A name that is only an argument of what runs isn't its name.
	running["web"] = target.Argument
	out, errOut, code = downNamed(t, ending.Report{}, no, "web")
	if code != ExitNotFound || out != "" || !strings.HasPrefix(errOut, `Error: no running process or service named "web"`) || !strings.Contains(errOut, "nothing on record") {
		t.Errorf("only an argument: exit code %d, %q, stderr %q", code, out, errOut)
	}
	running["web"] = target.NameStart
	if _, _, code = downNamed(t, ending.Report{}, no, "web", "--exact"); code != ExitNotFound {
		t.Errorf("--exact, and only part of a name runs: exit code %d", code)
	}
	// With a time: what is known, but ended before it.
	out, _, code = downNamed(t, ending.Report{}, yes, "gone", "--since", "2026-11-29 10:00")
	if code != ExitOK || !strings.Contains(out, "Nothing called gone has ended since Sun 2026-11-29 10:00:00 and stayed down.") {
		t.Errorf("--since: exit code %d\n%s", code, out)
	}
	// Of several names one is unknown.
	out, errOut, code = downNamed(t, both, []bool{true, false}, "web", "nope", "--short")
	if code != ExitNotFound || strings.Count(out, "\n") != 2 || !strings.Contains(errOut, "name nope: no running process or service named \"nope\"") {
		t.Errorf("one of two unknown: exit code %d, %q, stderr %q", code, out, errOut)
	}
	// What runs is looked up by its own name only, and lines without details
	// have no note on details.
	running["web"] = target.IsName
	many := ending.Report{Endings: both.Endings, Notes: []string{ending.FirstInFull, "sudo shows more"}}
	if _, errOut, _ = downNamed(t, many, []bool{true, false}, "nope", "web", "--short"); strings.Contains(errOut, ending.FirstInFull) || !strings.Contains(errOut, "sudo shows more") {
		t.Errorf("--short of many: stderr %q", errOut)
	}
	if out, _, _ = downNamed(t, many, []bool{false, true}, "nope", "web"); !strings.Contains(out, runs) || !strings.Contains(out, ending.FirstInFull) {
		t.Errorf("no %q and note in\n%s", runs, out)
	}
	out, errOut, code = downNamed(t, ending.Report{}, no, "nope", "--json")
	var r model.DownReport
	if err := json.Unmarshal([]byte(out), &r); err != nil || code != ExitNotFound || errOut != "" || !slices.Equal(r.Names, []string{"nope"}) || len(r.Errors) != 1 || r.Errors[0].Target.Value != "nope" || !r.Since.IsZero() {
		t.Errorf("unknown, --json: %v, exit code %d, stderr %q\n%s", err, code, errOut, out)
	}
	running["web"] = target.IsName
	out, _, _ = downNamed(t, both, yes, "web", "--json")
	r = model.DownReport{}
	if err := json.Unmarshal([]byte(out), &r); err != nil || len(r.Down) != 2 || len(r.Running) != 1 || r.Running[0].PID != self || r.Running[0].Command == "" || r.Errors != nil {
		t.Errorf("--json: %v\n%s", err, out)
	}
	if _, _, code = downNamed(t, both, yes, " "); code != ExitInvalidInput {
		t.Errorf("an empty name: exit code %d, want %d", code, ExitInvalidInput)
	}
}

// With --json, --short leaves out no suggestion of a lookup that finds
// nothing: only the line about what ended has no room for them.
func TestShortJSONKeepsSuggestions(t *testing.T) {
	oldEnding, oldSystem, oldArgs := findEnding, hintSystem, os.Args
	t.Cleanup(func() { findEnding, hintSystem, os.Args = oldEnding, oldSystem, oldArgs })
	hintSystem.Processes = func() ([]target.Candidate, map[int]bool) {
		return []target.Candidate{{PID: 9, Names: []string{"nginx"}}}, nil
	}
	os.Args = []string{"witr", "ngnix", "--json", "--short"}
	findEnding = func(model.Target, bool) ending.Report {
		return ending.Report{Notes: []string{"Some containers weren't read: podman didn't answer within 2s"}}
	}
	var out bytes.Buffer
	var results []string
	explainEnding(rootCmd, &out, model.Target{Type: model.TargetName, Value: "ngnix"}, "nothing", nil, appFlags{json: true, short: true}, false, &results)
	if !strings.Contains(out.String(), `"Suggestions"`) {
		t.Errorf("no suggestions:\n%s", out.String())
	}
}

// What a lookup says beyond that it found nothing stays, as a note, when it also
// explains a stopped container that publishes the port.
func TestLookupNoteWithEnding(t *testing.T) {
	old := findEnding
	t.Cleanup(func() { findEnding = old })
	findEnding = func(model.Target, bool) ending.Report {
		return ending.Report{Endings: []model.Ending{deadWeb()}, Notes: []string{"Some containers weren't read: no access to incus (try sudo)"}}
	}
	denied := &procpkg.RuntimeDeniedError{Runtimes: []string{"docker"}}
	for _, tc := range []struct {
		typ   model.TargetType
		value string
		err   error
		want  string // the note, "" for none
	}{
		{model.TargetPort, "80", target.NotFound("no process listening on port 80; a closed connection still holds it (TIME_WAIT)"),
			"No process listening on port 80; a closed connection still holds it (TIME_WAIT), Some containers"},
		{model.TargetPort, " 080 ", target.NotFound("no process listening on port 80; nginx (pid 7) listens on it in a network of its own, such as a container's (witr --pid 7)"),
			"No process listening on port 80; nginx (pid 7) listens on it in a network of its own"},
		{model.TargetPort, "80", target.NotFound("no process listening on port 80 that you can see: security.bsd.see_other_uids=0 hides other users' sockets (sudo can check them)"),
			"No process listening on port 80 that you can see: security.bsd"},
		{model.TargetPort, "80", maybePublished(target.NotFound("no process listening on port 80; a closed connection still holds it (TIME_WAIT)"), denied),
			"a closed connection still holds it (TIME_WAIT), Some containers"},
		{model.TargetPort, "80", target.NotFound("no process listening on port 80"), ""},
		{model.TargetPort, "80", maybePublished(target.NotFound("no process listening on port 80"), denied), ""},
		{model.TargetName, "web", target.NotFound("no running process or service named %q that you can see: /proc's hidepid hides other users' processes (sudo can check them)", "web"),
			`No running process or service named "web" that you can see: /proc's hidepid`},
		{model.TargetName, "no", target.NotFound("no running process or service named %q that you can see: kern.x=0 hides processes in jails (sudo can check them)", "no"), `named "no" that you can see: kern.x=0`},
		{model.TargetName, "web", target.NotFound("no running process or service named %q", "web"), ""},
		{model.TargetName, `a"; b`, target.NotFound("no running process or service named %q", `a"; b`), ""},
		{model.TargetPID, "812", errors.New("process 812 does not exist, or /proc's hidepid hides it (sudo can check)"), "Process 812 does not exist, or /proc's hidepid hides it"},
		{model.TargetPID, "812", errors.New("process 812 does not exist (it has exited)"), ""},
	} {
		var out bytes.Buffer
		var results []string
		tgt := model.Target{Type: tc.typ, Value: tc.value}
		if ok, _ := explainEnding(&cobra.Command{}, &out, tgt, tc.err.Error(), nil, appFlags{noColor: true}, false, &results); !ok {
			t.Fatalf("%v: not explained", tc.err)
		}
		_, notes, _ := strings.Cut(out.String(), "\nNotes       : ")
		if want := cmp.Or(tc.want, "Some containers weren't read: no access to incus (try sudo)\n"); !strings.Contains(notes, want) || tc.want == "" && notes != want {
			t.Errorf("%v:\nnotes %q\nwant %q", tc.err, notes, want)
		}
		if strings.Contains(notes, "may publish it") {
			t.Errorf("%v: a runtime without access is named twice: %q", tc.err, notes)
		}
	}
}

// A lookup that finds nothing running explains why, and still says so by its
// exit code.
func TestLookupExplainsEnding(t *testing.T) {
	old := findEnding
	t.Cleanup(func() { findEnding = old })
	findEnding = func(model.Target, bool) ending.Report {
		return ending.Report{Endings: []model.Ending{deadWeb()}}
	}
	look := func(flags appFlags) (string, int) {
		cmd := &cobra.Command{}
		var out, errOut bytes.Buffer
		cmd.SetOut(&out)
		cmd.SetErr(&errOut)
		var results []string
		code := handleResolveError(cmd, &out, output.NewPrinter(&out), model.Target{Type: model.TargetName, Value: "web"}, errors.New("no running process or service named \"web\""), flags, false, &results)
		return out.String() + errOut.String(), code
	}
	out, code := look(appFlags{noColor: true})
	if code != ExitNotFound || !strings.Contains(out, "Not Running : web.service [failed]") || strings.Contains(out, "No matching process") {
		t.Errorf("exit code %d:\n%s", code, out)
	}
	if out, _ := look(appFlags{noColor: true, short: true}); out != "web.service [failed] caddy (pid 812) exited with code 1\n" {
		t.Errorf("--short: %q", out)
	}
	if out, _ := look(appFlags{json: true}); !strings.Contains(out, `"NotRunning"`) || !strings.Contains(out, `"Error"`) {
		t.Errorf("--json:\n%s", out)
	}
	// The views that are about a process have nothing to show of one that's gone.
	for _, flags := range []appFlags{{tree: true}, {env: true}, {warn: true}} {
		if out, _ := look(flags); strings.Contains(out, "caddy") {
			t.Errorf("%+v:\n%s", flags, out)
		}
	}
}

func TestLastExitOnlyWhereShown(t *testing.T) {
	old := previousEnding
	t.Cleanup(func() { previousEnding = old })
	asked := 0
	previousEnding = func(model.Result) (*model.Ending, string) { asked++; e := deadWeb(); return &e, "" }
	for _, flags := range []appFlags{{short: true}, {tree: true}, {warn: true}} {
		var r model.Result
		if addLastExit(&r, flags); r.LastExit != nil || asked > 0 {
			t.Errorf("%+v: looked for the last exit", flags)
		}
	}
	var r model.Result
	if addLastExit(&r, appFlags{}); r.LastExit == nil || len(r.Notes) > 0 {
		t.Errorf("the report has the last exit %v and notes %q", r.LastExit, r.Notes)
	}
	// What the log may have had is said when it wasn't read.
	previousEnding = func(model.Result) (*model.Ending, string) { return nil, "not read" }
	r = model.Result{Notes: []string{"running as root"}}
	if addLastExit(&r, appFlags{}); r.LastExit != nil || !slices.Equal(r.Notes, []string{"running as root", "not read"}) {
		t.Errorf("without the log: last exit %v, notes %q", r.LastExit, r.Notes)
	}
}
