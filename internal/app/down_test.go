//go:build linux || darwin || freebsd || windows

package app

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/pranshuparmar/witr/internal/ending"
	"github.com/pranshuparmar/witr/internal/output"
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
	cmd := &cobra.Command{Use: "down", Args: downArgs, RunE: runDown, SilenceUsage: true}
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

	// A command line witr can't use: with --json stdout is still the report,
	// with the reason in Error and nothing on stderr.
	for _, args := range [][]string{{"nginx"}, {"--since", "yesterdayish"}, {"--since", ""}, {"--force-color", "--no-color"}} {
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

// The command that witr down suggests for a name asks for that name.
func TestNamesAsTyped(t *testing.T) {
	quoted := map[bool]string{false: "'Google Chrome' web", true: `"Google Chrome" web`}[runtime.GOOS == "windows"]
	for want, names := range map[string][]string{"nginx": {"nginx"}, quoted: {"Google Chrome", "web"}, "-- all": {"all"}, "-- web -x": {"web", "-x"}, "web all": {"web", "all"}} {
		if got := namesAsTyped(rootCmd, names); got != want {
			t.Errorf("%q: %s, want %s", names, got, want)
		}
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
