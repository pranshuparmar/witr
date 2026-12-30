package app

import (
	"bytes"
	"encoding/json"
	"os"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/pranshuparmar/witr/internal/output"
	"github.com/pranshuparmar/witr/internal/target"
	"github.com/pranshuparmar/witr/pkg/model"
	"github.com/spf13/cobra"
)

// A lookup that finds something not called what was asked for names what is,
// and failed. The process found stays the answer, with its exit code.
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
	findFailed = func(name string, containers bool) ([]model.Ending, string) {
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
		{"web", []target.Fit{target.IsName}, plain, "", nil},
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
	for name, want := range map[string]bool{"web": false, "api": true} {
		asked = nil
		how, _ := failedByName(&cobra.Command{}, model.Target{Type: model.TargetName, Value: name}, appFlags{exact: true}, func() target.Fit { return exactFit(name) })
		if (len(how) > 0) != want {
			t.Errorf("--exact %s: %v, want something %v", name, how, want)
		}
	}
}
