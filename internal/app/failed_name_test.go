package app

import (
	"bytes"
	"encoding/json"
	"maps"
	"os"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/pranshuparmar/witr/internal/ending"
	"github.com/pranshuparmar/witr/internal/output"
	"github.com/pranshuparmar/witr/internal/target"
	"github.com/pranshuparmar/witr/pkg/model"
	"github.com/spf13/cobra"
)

// A lookup that finds something that runs also names what failed under that
// name. The process found stays the answer, with its exit code.
func TestNamesWhatFailed(t *testing.T) {
	oldFind, oldFailed, oldCandidates, oldArgs, oldWaited := findName, findFailed, procCandidates, os.Args, runtimesWaited
	t.Cleanup(func() {
		findName, findFailed, procCandidates, os.Args, runtimesWaited = oldFind, oldFailed, oldCandidates, oldArgs, oldWaited
	})
	os.Args = []string{"witr"}
	type question struct {
		name       string
		containers bool
	}
	var asked []question
	findFailed = func(name string, exact, containers bool) ([]model.Ending, string) {
		asked = append(asked, question{name, containers})
		if name == "slow" {
			return nil, "podman didn't answer within 1s"
		}
		return []model.Ending{deadWeb()}, ""
	}
	system := 1 // a process that started no other match, as far as a lookup goes
	if runtime.GOOS == "windows" {
		system = 4
	}
	look := func(name string, fits []target.Fit, flags appFlags) (string, int) {
		asked = nil
		findName = func(string) ([]target.Found, error) {
			var out []target.Found
			for i, f := range fits {
				out = append(out, target.Found{PID: []int{os.Getpid(), system}[i], Fit: f})
			}
			return out, nil
		}
		cmd := &cobra.Command{}
		var out bytes.Buffer
		cmd.SetOut(&out)
		cmd.SetErr(&out)
		code := processName(cmd, &out, output.NewPrinter(&out), model.Target{Type: model.TargetName, Value: name}, flags, false, &[]string{})
		return out.String(), code
	}
	const line = "Not Running : web.service [failed] caddy (pid 812) exited with code 1"
	plain := appFlags{noColor: true}
	_, clean := look("web", []target.Fit{target.IsName}, plain)
	for _, tc := range []struct {
		name  string
		fits  []target.Fit
		flags appFlags
		want  string
		asked []question
	}{
		{"web", []target.Fit{target.Argument}, plain, line, []question{{"web", true}}},
		{"web", []target.Fit{target.NameStart}, plain, line, []question{{"web", false}}},
		// What is called that runs, and a service of the name failed.
		{"web", []target.Fit{target.IsName}, plain, line, []question{{"web", false}}},
		{"web", []target.Fit{target.Argument}, appFlags{json: true}, `"NotRunning"`, []question{{"web", true}}},
		{"8080", []target.Fit{target.Argument}, plain, line, []question{{"8080", false}}},
		// The views that are about the process alone.
		{"web", []target.Fit{target.Argument}, appFlags{short: true}, "", nil},
		{"web", []target.Fit{target.Argument}, appFlags{tree: true}, "", nil},
		{"web", []target.Fit{target.Argument}, appFlags{warn: true}, "", nil},
		{"web", []target.Fit{target.Argument}, appFlags{env: true}, "", nil},
	} {
		out, code := look(tc.name, tc.fits, tc.flags)
		if has := strings.Contains(strings.ToLower(out), "not running") || strings.Contains(out, "NotRunning"); has != (tc.want != "") || !strings.Contains(out, tc.want) || !slices.Equal(asked, tc.asked) {
			t.Errorf("witr %s %v %+v: asked %v, want %v and %q:\n%s", tc.name, tc.fits, tc.flags, asked, tc.asked, tc.want, out)
		}
		if !tc.flags.env && code != clean {
			t.Errorf("witr %s %v: exit code %d, want %d", tc.name, tc.fits, code, clean)
		}
	}
	// Among several to pick from, too.
	for _, flags := range []appFlags{plain, {json: true}} {
		out, code := look("web", []target.Fit{target.Argument, target.Argument}, flags)
		if want := map[bool]string{false: line, true: `"NotRunning"`}[flags.json]; code != ExitInvalidInput || !strings.Contains(out, want) {
			t.Errorf("several, %+v: exit code %d, want %q:\n%s", flags, code, want, out)
		}
	}
	// A runtime that didn't answer isn't waited for again.
	// It's named, after the report, since that is no fact about the process, and
	// once for several names.
	const slow = "podman didn't answer within 1s, so failed containers of that name weren't looked for (witr --container waits longer)"
	for _, several := range [][]target.Fit{{target.Argument}, {target.Argument, target.Argument}} {
		runtimesWaited = 0
		once := appFlags{noColor: true, given: map[string]bool{}}
		if out, _ := look("slow", several, once); !strings.HasSuffix(out, "\n\n"+slow+"\n") || runtimesWaited != hintWait {
			t.Errorf("a slow runtime, %d found: the suggestions still have %s for it:\n%s", len(several), hintWait-runtimesWaited, out)
		}
		if out, _ := look("slow", several, once); strings.Contains(out, "podman") {
			t.Errorf("a slow runtime is named again for the next name:\n%s", out)
		}
		out, _ := look("slow", several, appFlags{json: true})
		var got struct{ Notes []string }
		if err := json.Unmarshal([]byte(out), &got); err != nil || !slices.Contains(got.Notes, slow) {
			t.Errorf("a slow runtime in JSON: %v, notes %q", err, got.Notes)
		}
	}
	// "port 22" is about a port, not about a service called port.
	os.Args = []string{"witr", "port", "22"}
	asked = nil
	if got, _ := failedByName(rootCmd, model.Target{Type: model.TargetName, Value: "port"}, plain, func() target.Fit { return target.Argument }); got != nil || asked != nil {
		t.Errorf("witr port 22: asked %v, got %v", asked, got)
	}
	// --exact finds a process by its name or by an argument.
	procCandidates = func() ([]target.Candidate, map[int]bool) {
		return []target.Candidate{{PID: 9, Names: []string{"web"}}, {PID: 10, Names: []string{"python3"}, Cmdline: "python3 run api"}}, nil
	}
	for name, want := range map[string]bool{"web": false, "api": true} { // whether containers are looked for
		asked = nil
		failedByName(&cobra.Command{}, model.Target{Type: model.TargetName, Value: name}, appFlags{exact: true}, func() target.Fit { return exactFit(name) })
		if !slices.Equal(asked, []question{{name, want}}) {
			t.Errorf("--exact %s: asked %v, want containers %v", name, asked, want)
		}
	}
}

// listed is what a lookup's JSON has of the processes found. The text of the
// document can hold anything: the shells above the tests are in it with their
// command lines.
type listed struct {
	Error                             string
	Process                           struct{ PID int }
	Matches, NearMatches, AlsoMatched []struct{ PID int }
}

func listedIn(doc string) (l listed, err error) {
	err = json.Unmarshal([]byte(doc), &l)
	return l, err
}

func (l listed) has(pid int) bool {
	return l.Process.PID == pid || slices.ContainsFunc(slices.Concat(l.Matches, l.NearMatches, l.AlsoMatched), func(p struct{ PID int }) bool { return p.PID == pid })
}

// Processes that exit while a lookup waits for a container runtime are left out
// of its answer, and don't answer it.
func TestExitedWhileWaiting(t *testing.T) {
	oldFind, oldFailed, oldEnding, oldResolve, oldExited, oldArgs, oldWaited := findName, findFailed, findEnding, resolveTarget, exited, os.Args, runtimesWaited
	t.Cleanup(func() {
		findName, findFailed, findEnding, resolveTarget, exited, os.Args, runtimesWaited = oldFind, oldFailed, oldEnding, oldResolve, oldExited, oldArgs, oldWaited
	})
	os.Args = []string{"witr"}
	self, waited := os.Getpid(), false
	const goneA, goneB = 900001, 900002
	exited = func(pid int) bool { return waited && pid != self }
	findFailed = func(string, bool, bool) ([]model.Ending, string) {
		waited = true
		return nil, "podman didn't answer within 1s"
	}
	findEnding = func(model.Target, bool) ending.Report {
		waited = true
		return ending.Report{Late: "podman didn't answer within 1s"}
	}
	const missing, late, nothing = `no running process or service named "zzqx"`, "podman didn't answer within 1s, so ", "No matching process or service found."
	for _, tc := range []struct {
		name  string
		found []target.Found
		want  []string
		not   []string
		near  int // in JSON
	}{
		{"one of two mentions", []target.Found{{PID: goneA, Fit: target.InCommandLine}, {PID: self, Fit: target.InCommandLine}},
			[]string{missing, late, "1 process mentions it"}, []string{"900001", nothing}, 1},
		{"every mention", []target.Found{{PID: goneA, Fit: target.InCommandLine}, {PID: goneB, Fit: target.InCommandLine}},
			[]string{missing, late, nothing}, []string{"mention", "90000"}, 0},
		{"the only answer", []target.Found{{PID: goneA, Fit: target.Argument}},
			[]string{missing, late, nothing}, []string{"does not exist", "90000"}, 0},
		{"the answer, not a mention", []target.Found{{PID: goneA, Fit: target.Argument}, {PID: self, Fit: target.InCommandLine}},
			[]string{missing, late, "1 process mentions it"}, []string{"does not exist", "900001"}, 1},
		{"one of two answers", []target.Found{{PID: goneA, Fit: target.Argument}, {PID: self, Fit: target.Argument}},
			[]string{"Process     : ", late}, []string{"Multiple", "900001", missing}, 0},
	} {
		for _, flags := range []appFlags{{noColor: true, given: map[string]bool{}}, {json: true}} {
			findName = func(string) ([]target.Found, error) { return tc.found, nil }
			waited, runtimesWaited = false, 0
			code, out, errOut := runTarget(model.Target{Type: model.TargetName, Value: "zzqx"}, flags)
			got := out + errOut
			if notFound := tc.want[0] == missing; notFound != (code == ExitNotFound) {
				t.Errorf("%s, %+v: exit code %d:\n%s", tc.name, flags, code, got)
			}
			if flags.json {
				e, err := listedIn(got)
				if err != nil || len(e.NearMatches) != tc.near || e.has(goneA) || e.has(goneB) || strings.Contains(e.Error, "does not exist") {
					t.Errorf("%s, as JSON: %v\n%s", tc.name, err, got)
				}
				continue
			}
			for _, w := range tc.want {
				if !strings.Contains(got, w) {
					t.Errorf("%s: no %q in\n%s", tc.name, w, got)
				}
			}
			for _, w := range tc.not {
				if strings.Contains(got, w) {
					t.Errorf("%s: %q in\n%s", tc.name, w, got)
				}
			}
		}
	}
	// --exact too.
	waited, runtimesWaited = false, 0
	resolveTarget = func(model.Target, bool) ([]int, error) { return []int{goneA}, nil }
	if code, out, errOut := runTarget(model.Target{Type: model.TargetName, Value: "zzqx"}, appFlags{exact: true}); code != ExitNotFound || !strings.Contains(errOut, missing) || strings.Contains(out+errOut, "does not exist") {
		t.Errorf("--exact: exit code %d:\n%s%s", code, out, errOut)
	}
}

// Nor are they listed as unknown when they exit later still, while the
// processes found are read.
func TestExitedWhileRead(t *testing.T) {
	oldFind, oldGroup, oldFailed, oldEnding, oldExited, oldArgs := findName, groupNamed, findFailed, findEnding, exited, os.Args
	t.Cleanup(func() {
		findName, groupNamed, findFailed, findEnding, exited, os.Args = oldFind, oldGroup, oldFailed, oldEnding, oldExited, oldArgs
	})
	os.Args = []string{"witr"}
	// Both run and can be read anywhere: a FreeBSD jail hides PID 1.
	self := os.Getpid()
	started, _ := sleeper(t)
	child, err := strconv.Atoi(started)
	if err != nil {
		t.Fatal(err)
	}
	const goneA, goneB = 900001, 900002
	checked := map[int]bool{}
	exited = func(pid int) bool { // the first look still finds it
		again := checked[pid]
		checked[pid] = true
		return again && pid != self && pid != child
	}
	findFailed = func(string, bool, bool) ([]model.Ending, string) { return nil, "" }
	findEnding = func(model.Target, bool) ending.Report { return ending.Report{} }
	under := map[int]int{} // by the PID that started it
	groupNamed = func(_ string, found []target.Found) (out []target.Match) {
		for _, f := range found {
			if slices.Contains(slices.Collect(maps.Values(under)), f.PID) {
				continue
			}
			m := target.Match{Process: model.Process{PID: f.PID, Command: "p"}, Fit: f.Fit}
			if pid := under[f.PID]; pid != 0 {
				m.Under = []model.Process{{PID: pid, Command: "p"}}
			}
			out = append(out, m)
		}
		return out
	}
	const missing = `no running process or service named "zzqx"`
	for _, tc := range []struct {
		name  string
		fit   target.Fit
		pids  []int
		under map[int]int
		want  string
		code  int // -1 for that of a process that was explained
		list  int // the processes listed in JSON
	}{
		{"a mention", target.InCommandLine, []int{goneA, self}, nil, "1 process mentions it", ExitNotFound, 1},
		{"every mention", target.InCommandLine, []int{goneA, goneB}, nil, "No matching process", ExitNotFound, 0},
		{"the only answer", target.Argument, []int{goneA}, nil, missing, ExitNotFound, 0},
		{"one of two answers", target.Argument, []int{goneA, self}, nil, "Process     : ", -1, 0},
		{"one of three answers", target.Argument, []int{goneA, self, child}, nil, "Multiple matching processes", ExitInvalidInput, 2},
		{"both answers", target.Argument, []int{goneA, goneB}, nil, missing, ExitNotFound, 0},
		{"what started another", target.Argument, []int{goneA, self, child}, map[int]int{goneA: self}, "Multiple matching processes", ExitInvalidInput, 2},
		{"what another started", target.Argument, []int{self, goneA, child}, map[int]int{self: goneA}, "Multiple matching processes", ExitInvalidInput, 2},
	} {
		for _, flags := range []appFlags{{noColor: true}, {json: true}} {
			clear(checked)
			under = tc.under
			findName = func(string) (found []target.Found, _ error) {
				for _, pid := range tc.pids {
					found = append(found, target.Found{PID: pid, Fit: tc.fit})
				}
				return found, nil
			}
			code, out, errOut := runTarget(model.Target{Type: model.TargetName, Value: "zzqx"}, flags)
			got := out + errOut
			if answered := code != ExitNotFound && code != ExitInvalidInput; code != tc.code && !(tc.code == -1 && answered) {
				t.Errorf("%s, %+v: exit code %d, want %d", tc.name, flags, code, tc.code)
			}
			if !flags.json {
				if !strings.Contains(got, tc.want) || strings.Contains(got, "unknown (pid") || strings.Contains(got, "90000") || strings.Contains(got, "does not exist") {
					t.Errorf("%s: want %q, and nothing that has exited, in\n%s", tc.name, tc.want, got)
				}
				continue
			}
			e, err := listedIn(got)
			if err != nil || len(e.Matches)+len(e.NearMatches) != tc.list || e.has(goneA) || e.has(goneB) || strings.Contains(e.Error, "does not exist") {
				t.Errorf("%s, as JSON: %v, want %d listed, and nothing that has exited:\n%s", tc.name, err, tc.list, got)
			}
		}
	}
}
