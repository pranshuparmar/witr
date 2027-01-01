package app

import (
	"encoding/json"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/spf13/cobra"

	"github.com/pranshuparmar/witr/internal/ending"
	"github.com/pranshuparmar/witr/internal/output"
	"github.com/pranshuparmar/witr/internal/target"
	"github.com/pranshuparmar/witr/pkg/model"
)

// What witr <name> makes of each kind of match: the closest is explained and
// the others named, equally close ones are listed, and ones that only mention
// the name answer nothing.
func TestNameAnswers(t *testing.T) {
	origFind, origGroup, origExited := findName, groupNamed, exited
	defer func() { findName, groupNamed, exited = origFind, origGroup, origExited }()
	exited = func(int) bool { return false } // the PIDs from 900001 are made up
	self := os.Getpid()
	tgt := model.Target{Type: model.TargetName, Value: " x "}
	set := func(found ...target.Found) {
		findName = func(name string) ([]target.Found, error) {
			if name != "x" {
				t.Errorf("looked up %q, want the name without the spaces around it", name)
			}
			return found, nil
		}
		groupNamed = func(_ string, found []target.Found) (out []target.Match) {
			for _, f := range found {
				out = append(out, target.Match{Process: model.Process{PID: f.PID, Command: "p" + strconv.Itoa(f.PID)}, Fit: f.Fit})
			}
			return out
		}
	}
	type entry struct {
		Process     struct{ PID int }
		Error       string
		MatchedBy   string
		Matches     []struct{ PID int }
		NearMatches []model.NearMatch
		NotRunning  []model.Ending
	}
	asJSON := func() (int, entry) {
		code, out, _ := runTarget(tgt, appFlags{json: true})
		var e entry
		if err := json.Unmarshal([]byte(out), &e); err != nil {
			t.Fatalf("%v:\n%s", err, out)
		}
		return code, e
	}
	nearPIDs := func(e entry) (pids []int) {
		for _, m := range e.NearMatches {
			pids = append(pids, m.PID)
		}
		return pids
	}

	// An argument doesn't count beside a name.
	set(target.Found{PID: self, Fit: target.IsName}, target.Found{PID: 900001, Fit: target.NameWord}, target.Found{PID: 900002, Fit: target.Argument}, target.Found{PID: 900003, Fit: target.InCommandLine})
	if code, out, _ := runTarget(tgt, appFlags{}); code == ExitInvalidInput || code == ExitNotFound || !strings.Contains(out, "\nNear matches: p900001 (pid 900001)\n") || strings.Contains(out, "Matched ") {
		t.Errorf("one by name: exit %d:\n%s", code, out)
	}
	if code, e := asJSON(); code == ExitInvalidInput || e.Process.PID != self || e.MatchedBy != "name" || !slices.Equal(nearPIDs(e), []int{900001}) || e.NearMatches[0].MatchedBy != "name-word" {
		t.Errorf("one by name as JSON: exit %d, %+v", code, e)
	}

	// Equally close.
	set(target.Found{PID: self, Fit: target.NameWord}, target.Found{PID: 900001, Fit: target.NameWord}, target.Found{PID: 900002, Fit: target.NamePart})
	code, out, _ := runTarget(tgt, appFlags{})
	if code != ExitInvalidInput || !strings.Contains(out, "\n[2] ") || strings.Contains(out, "\n[3] ") || !strings.Contains(out, "\nNear matches: p900002 (pid 900002)\n") {
		t.Errorf("two alike: exit %d:\n%s", code, out)
	}
	if code, e := asJSON(); code != ExitInvalidInput || len(e.Matches) != 2 || !slices.Equal(nearPIDs(e), []int{900002}) {
		t.Errorf("two alike as JSON: exit %d, %+v", code, e)
	}

	// Only by an argument.
	set(target.Found{PID: self, Fit: target.Argument}, target.Found{PID: 900001, Fit: target.InCommandLine})
	if code, e := asJSON(); code == ExitNotFound || e.Process.PID != self || e.MatchedBy != "argument" || len(e.NearMatches) != 0 {
		t.Errorf("by an argument: exit %d, %+v", code, e)
	}

	// Only mentioned.
	set(target.Found{PID: self, Fit: target.InCommandLine})
	code, out, errOut := runTarget(tgt, appFlags{})
	if code != ExitNotFound || out != "" || !strings.HasPrefix(errOut, "no running process or service named \"x\"") || !strings.Contains(errOut, "\n  witr --pid "+strconv.Itoa(self)) {
		t.Errorf("mentioned: exit %d:\n%s%s", code, out, errOut)
	}
	if code, e := asJSON(); code != ExitNotFound || e.Error == "" || e.MatchedBy != "" || !slices.Equal(nearPIDs(e), []int{self}) || e.NearMatches[0].MatchedBy != "command-line" {
		t.Errorf("mentioned, as JSON: exit %d, %+v", code, e)
	}

	// With several targets they are in the target's own section, on stdout.
	var multi, multiErr strings.Builder
	cmd := &cobra.Command{}
	cmd.SetErr(&multiErr)
	code = processTarget(cmd, &multi, output.NewPrinter(&multi), tgt, appFlags{}, true, nil)
	if code != ExitNotFound || !strings.HasPrefix(multi.String(), "Error: no running process or service named \"x\"\n\n1 process mentions it on its command line:\n  ") || multiErr.String() != "" {
		t.Errorf("mentioned, among several: exit %d:\n%s%s", code, multi.String(), multiErr.String())
	}

	// What stopped under that name comes before who mentions it.
	origEnding := findEnding
	defer func() { findEnding = origEnding }()
	findEnding = func(model.Target, bool) ending.Report {
		return ending.Report{Endings: []model.Ending{{Name: "x.service", State: "failed"}}}
	}
	if code, out, errOut := runTarget(tgt, appFlags{}); code != ExitNotFound || !strings.Contains(out, "x.service") || strings.Contains(out+errOut, "mentions it") {
		t.Errorf("stopped, and mentioned: exit %d:\n%s%s", code, out, errOut)
	}
	if code, e := asJSON(); code != ExitNotFound || len(e.NotRunning) != 1 || !slices.Equal(nearPIDs(e), []int{self}) {
		t.Errorf("stopped, and mentioned, as JSON: exit %d, %+v", code, e)
	}
	findEnding = origEnding

	// A long list has every PID.
	var many []target.Found
	for i := range 13 {
		many = append(many, target.Found{PID: 900001 + i, Fit: target.NameStart})
	}
	set(many...)
	if code, out, _ := runTarget(tgt, appFlags{}); code != ExitInvalidInput || !strings.Contains(out, "(pid 900001, 900002, ") || !strings.Contains(out, ", 900013)\n") {
		t.Errorf("many: exit %d:\n%s", code, out)
	}
	if _, e := asJSON(); len(e.Matches) != 13 {
		t.Errorf("many, as JSON: %d matches, want all 13", len(e.Matches))
	}
}
