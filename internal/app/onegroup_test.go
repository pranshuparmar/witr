package app

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"

	"github.com/pranshuparmar/witr/internal/target"
	"github.com/pranshuparmar/witr/pkg/model"
)

// Several matches that are one program are explained by the process that
// started the rest, in every view, with the report's own exit code; separate
// programs are still listed, each once.
func TestOneProgramIsOneAnswer(t *testing.T) {
	origFind, origGroup := findName, groupNamed
	defer func() { findName, groupNamed = origFind, origGroup }()
	self := os.Getpid()
	under := []model.Process{{PID: 900001, Command: "helper"}, {PID: 900002, Command: "helper"}}
	findName = func(string) ([]target.Found, error) {
		return []target.Found{{PID: self, Fit: target.IsName}, {PID: 900001, Fit: target.IsName}, {PID: 900002, Fit: target.IsName}}, nil
	}
	tgt := model.Target{Type: model.TargetName, Value: "x"}

	groupNamed = func(string, []target.Found) []target.Match {
		return []target.Match{{Process: model.Process{PID: self}, Under: under}}
	}
	line := "Also matched: 2 helper processes under it (pid 900001, 900002)\n"
	for name, flags := range map[string]appFlags{"report": {}, "--warnings": {warn: true}, "--env": {env: true}} {
		if code, out, errOut := runTarget(tgt, flags); code == ExitInvalidInput || !strings.Contains(out, line) {
			t.Errorf("%s: exit %d, want the report with %q:\n%s%s", name, code, line, out, errOut)
		}
	}
	for name, flags := range map[string]appFlags{"--json": {}, "--short": {short: true}, "--tree": {tree: true}, "--warnings": {warn: true}, "--env": {env: true}} {
		flags.json = true
		code, out, _ := runTarget(tgt, flags)
		type entry struct{ AlsoMatched []model.ProcessMatch }
		var e entry
		if flags.short {
			var chain []entry
			if err := json.Unmarshal([]byte(out), &chain); err != nil || len(chain) == 0 {
				t.Errorf("--short --json: %v:\n%s", err, out)
				continue
			}
			e = chain[len(chain)-1]
		} else if err := json.Unmarshal([]byte(out), &e); err != nil {
			t.Errorf("%s: %v:\n%s", name, err, out)
			continue
		}
		if code == ExitInvalidInput || len(e.AlsoMatched) != 2 || e.AlsoMatched[1].PID != 900002 {
			t.Errorf("%s as JSON: exit %d, AlsoMatched %v, want both helpers", name, code, e.AlsoMatched)
		}
	}

	groupNamed = func(string, []target.Found) []target.Match {
		return []target.Match{{Process: model.Process{PID: self}, Under: under[:1]}, {Process: under[1]}}
	}
	code, out, _ := runTarget(tgt, appFlags{})
	if code != ExitInvalidInput || !strings.Contains(out, "), and 1 under it (pid 900001)\n") || !strings.Contains(out, "\n[2] ") || strings.Contains(out, "\n[3] ") {
		t.Errorf("two programs: exit %d, want a list of two:\n%s", code, out)
	}
	code, out, _ = runTarget(tgt, appFlags{json: true})
	var amb struct {
		Error   string
		Matches []struct{ PID, Under int }
	}
	if err := json.Unmarshal([]byte(out), &amb); err != nil || code != ExitInvalidInput || len(amb.Matches) != 3 ||
		amb.Matches[0].Under != 0 || amb.Matches[1].Under != self || amb.Matches[2].Under != 0 {
		t.Errorf("two programs as JSON: exit %d, err %v, want all three matches with the helper under %d:\n%s", code, err, self, out)
	}
}

// The real lookup and grouping, on a program that starts a copy of itself.
func TestWorkersAreOneAnswerLive(t *testing.T) {
	if runtime.GOOS == "windows" || testing.Short() {
		t.Skip("needs a Unix shell")
	}
	name := "witr-onegroup.sh"
	script := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(script, []byte("echo up; (sleep 30; :) & (sleep 30; :) & wait\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	c := exec.Command("sh", script)
	ready, err := c.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := c.Start(); err != nil {
		t.Skipf("start sh: %v", err)
	}
	t.Cleanup(func() {
		_ = exec.Command("pkill", "-P", strconv.Itoa(c.Process.Pid)).Run()
		_ = c.Process.Kill()
		_, _ = c.Process.Wait()
	})
	if _, err := ready.Read(make([]byte, 3)); err != nil {
		t.Fatal(err)
	}
	code, out, errOut := runTarget(model.Target{Type: model.TargetName, Value: name}, appFlags{json: true})
	var r model.Result
	if err := json.Unmarshal([]byte(out), &r); err != nil || code == ExitInvalidInput || r.Process.PID != c.Process.Pid {
		t.Errorf("exit %d, err %v, want the script (pid %d) explained:\n%s%s", code, err, c.Process.Pid, out, errOut)
	}
}
