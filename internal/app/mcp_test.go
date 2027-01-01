package app

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/spf13/cobra"

	"github.com/pranshuparmar/witr/internal/ending"
	"github.com/pranshuparmar/witr/internal/hint"
	"github.com/pranshuparmar/witr/internal/mcp"
	"github.com/pranshuparmar/witr/internal/output"
	"github.com/pranshuparmar/witr/internal/pipeline"
	"github.com/pranshuparmar/witr/internal/schema"
	"github.com/pranshuparmar/witr/internal/skill"
	"github.com/pranshuparmar/witr/internal/snapshot"
	"github.com/pranshuparmar/witr/internal/target"
	"github.com/pranshuparmar/witr/pkg/model"
)

// The tools' names, arguments and outcomes are a contract, as the JSON output
// is: apps and saved prompts name them. Adding is fine; a change or a removal
// breaks them.
func TestMCPToolsContract(t *testing.T) {
	const want = `down
  exact boolean
  name [string]
  since string
explain
  container string
  exact boolean
  file string
  name string
  pid integer
  port integer
  verbose boolean
list
  container [string]
  exact boolean
  file [string]
  listening boolean
  name [string]
  parent [integer]
  pid [integer]
  port [integer]
  since string
  source [string] container|ssh|shell|systemd|launchd|bsdrc|supervisor|cron|windows_service|init|unknown
  user [string]
  view string summary|tree|short|full
  warnings boolean
`
	var b strings.Builder
	tools := mcpTools()
	slices.SortFunc(tools, func(a, b mcp.Tool) int { return strings.Compare(a.Name, b.Name) })
	for _, tool := range tools {
		fmt.Fprintln(&b, tool.Name)
		data, err := json.Marshal(tool.InputSchema)
		if err != nil {
			t.Fatal(err)
		}
		type prop struct {
			Type, Description string
			Enum              []string
			Items             *struct {
				Type string
				Enum []string
			}
		}
		var s struct {
			Type                 string
			Properties           map[string]prop
			AdditionalProperties *bool
		}
		if err := json.Unmarshal(data, &s); err != nil {
			t.Fatal(err)
		}
		if s.Type != "object" || s.AdditionalProperties == nil || *s.AdditionalProperties {
			t.Errorf("%s should take an object with only its own arguments: %s", tool.Name, data)
		}
		// Some apps refuse a schema with alternatives at its top.
		for _, key := range []string{`"oneOf"`, `"anyOf"`, `"allOf"`} {
			if strings.Contains(string(data), key) {
				t.Errorf("%s's schema has %s", tool.Name, key)
			}
		}
		names := make([]string, 0, len(s.Properties))
		for name := range s.Properties {
			names = append(names, name)
		}
		slices.Sort(names)
		for _, name := range names {
			p := s.Properties[name]
			typ, enum := p.Type, p.Enum
			if p.Items != nil {
				typ, enum = "["+p.Items.Type+"]", p.Items.Enum
			}
			line := "  " + name + " " + typ
			if enum != nil {
				line += " " + strings.Join(enum, "|")
			}
			fmt.Fprintln(&b, line)
			if p.Description == "" {
				t.Errorf("%s's %s has no description", tool.Name, name)
			}
		}
	}
	if b.String() != want {
		t.Errorf("the tools changed:\n%s\nwant:\n%s", b.String(), want)
	}
	// Apps may cut long instructions, and what comes last matters too.
	if n := len(mcpGuide); n > 2000 {
		t.Errorf("the instructions have %d characters, too many", n)
	}
	// What nothing here may offer: environments hold secrets.
	if strings.Contains(b.String(), "env") {
		t.Error("the tools must not offer environment variables")
	}
}

// ask calls a tool with arguments as an app sends them.
func ask(t *testing.T, tool, args string) (toolAnswer, mcp.Answer) {
	t.Helper()
	tools := mcpTools()
	i := slices.IndexFunc(tools, func(x mcp.Tool) bool { return x.Name == tool })
	raw := tools[i].Call(t.Context(), json.RawMessage(args))
	var a toolAnswer
	if err := json.Unmarshal([]byte(raw.Text), &a); err != nil {
		t.Fatalf("%s %s: not JSON: %v\n%s", tool, args, err, raw.Text)
	}
	if strings.Contains(raw.Text, "\n") {
		t.Errorf("%s %s: the answer should have no indentation", tool, args)
	}
	if a.Report != nil {
		followsSchema(t, a.Report)
	}
	return a, raw
}

var schemas = sync.OnceValues(func() (schema.Set, error) { return schema.Load("../..") })

// followsSchema checks a report against the schema that it names: what the
// server leaves out to keep it short must be what the schema lets it leave out.
func followsSchema(t *testing.T, report json.RawMessage) {
	t.Helper()
	set, err := schemas()
	if err != nil {
		t.Fatal(err)
	}
	if p := set.Check(report); len(p) > 0 {
		t.Errorf("%s\n%.300s", strings.Join(p[:min(len(p), 10)], "\n"), report)
	}
}

func TestMCPExplain(t *testing.T) {
	pid := strconv.Itoa(os.Getpid())
	for _, args := range []string{`{"pid":` + pid + `}`, `{"pid":"` + pid + `"}`, `{"pid":` + pid + `.0,"name":null}`} {
		a, raw := ask(t, "explain", args)
		if !strings.HasPrefix(a.Outcome, "found") || raw.Failed {
			t.Fatalf("%s: outcome %q: %.300s", args, a.Outcome, raw.Text)
		}
		var r model.Result
		if err := json.Unmarshal(a.Report, &r); err != nil {
			t.Fatal(err)
		}
		if r.Process.PID != os.Getpid() || r.Target != (model.Target{Type: model.TargetPID, Value: pid}) {
			t.Errorf("%s: explained %v (pid %d)", args, r.Target, r.Process.PID)
		}
	}
	if a, _ := ask(t, "explain", `{"pid":`+pid+`,"verbose":true}`); !strings.Contains(string(a.Report), `"ThreadCount":`) {
		t.Error("verbose should add the threads")
	}
}

// sleeper starts a process with a secret in its environment. The secret is
// made here, so that no command line above the test can hold it.
func sleeper(t *testing.T) (pid, secret string) {
	t.Helper()
	secret = rand.Text()
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	child := exec.Command(self, "-test.run=TestMCPSleeper")
	child.Env = append(os.Environ(), "WITR_MCP_SLEEPER="+secret)
	in, err := child.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	out, err := child.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := child.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = in.Close(); _ = child.Wait() })
	if _, err := out.Read(make([]byte, 1)); err != nil { // it runs
		t.Fatal(err)
	}
	return strconv.Itoa(child.Process.Pid), secret
}

// TestMCPSleeper is the process sleeper starts.
func TestMCPSleeper(t *testing.T) {
	if os.Getenv("WITR_MCP_SLEEPER") == "" {
		t.Skip("run by sleeper")
	}
	fmt.Print(".")
	_, _ = os.Stdin.Read(make([]byte, 1))
}

// Never an environment variable, whatever is asked: they hold secrets. (That
// list shows none is checked with the real binary, since witr leaves out of
// its lists what it started itself.)
func TestMCPShowsNoEnvironment(t *testing.T) {
	pid, secret := sleeper(t)
	a, raw := ask(t, "explain", `{"verbose":true,"pid":`+pid+`}`)
	if !strings.HasPrefix(a.Outcome, "found") || !strings.Contains(raw.Text, `"PID":`+pid) {
		t.Errorf("explain should find the process: %.300s", raw.Text)
	}
	if strings.Contains(raw.Text, secret) {
		t.Error("explain shows the process's environment")
	}
	for _, tool := range []string{"explain", "list", "down"} {
		if a, raw := ask(t, tool, `{"env":true}`); a.Outcome != outcomeInvalid || !raw.Failed {
			t.Errorf("%s took env: %s", tool, raw.Text)
		}
	}
}

func TestMCPExplainOutcomes(t *testing.T) {
	oldResolve, oldFind, oldHidden, oldPtrace, oldElevated, oldByPort := resolveTarget, findName, ownersHidden, rootLacksPtrace, elevated, containerByPort
	t.Cleanup(func() {
		resolveTarget, findName, ownersHidden, rootLacksPtrace, elevated, containerByPort = oldResolve, oldFind, oldHidden, oldPtrace, oldElevated, oldByPort
	})
	ownersHidden = func() bool { return true }
	rootLacksPtrace = func() bool { return false }
	elevated = func() bool { return false }
	containerByPort = func(int, string) (*model.ContainerMatch, error) { return nil, nil }
	resolveTarget = func(t model.Target, _ bool) ([]int, error) {
		if t.Value == "81" {
			return nil, target.ErrSocketOwnerUnknown
		}
		return nil, target.NotFound("no process on port %s", t.Value)
	}
	findName = func(name string) ([]target.Found, error) {
		if name == "broken" {
			return nil, errors.New("it went wrong")
		}
		return nil, target.NameNotFound(name)
	}
	long := strings.Repeat("x", maxArguments)
	for _, tc := range []struct {
		args, outcome, says string
		failed              bool
	}{
		{`{"name":"nope"}`, outcomeNotFound, `named \"nope\"`, false},
		{`{"port":81}`, outcomeNoAccess, `--port 81`, false},
		{`{"name":"broken"}`, outcomeFailed, `it went wrong`, true},
		{`{"port":70000}`, outcomeInvalid, `invalid port`, true},
		{`{"port":80.5}`, outcomeInvalid, `invalid port`, true},
		{`{"name":""}`, outcomeInvalid, `must not be empty`, true},
		{`{"port":[80,81]}`, outcomeInvalid, `port takes one value`, true},
		{`{"port":true}`, outcomeInvalid, `port: must be a whole number`, true},
		{`{"name":{"a":1}}`, outcomeInvalid, `name: must be a string`, true},
		{`{"pid":1,"exact":"maybe"}`, outcomeInvalid, `exact: must be true or false`, true},
		{`{}`, outcomeInvalid, `exactly one`, true},
		// A list of one is its value, and an empty one is no value.
		{`{"port":[81],"name":[],"exact":[]}`, outcomeNoAccess, `--port 81`, false},
		{`{"port":[],"name":[]}`, outcomeInvalid, `exactly one`, true},
		{`{"exact":true}`, outcomeInvalid, `exactly one`, true},
		{`{"port":80,"pid":1}`, outcomeInvalid, `exactly one`, true},
		{`{"prot":80}`, outcomeInvalid, `unknown argument \"prot\": use port, pid`, true},
		{`{"name":"` + long + `"}`, outcomeInvalid, `the arguments are too long: 16395 bytes, at most 16384`, true},
		{`{"` + long + long + `":1}`, outcomeInvalid, `too long: 32774 bytes`, true},
		{`[1]`, outcomeInvalid, `must be a JSON object`, true},
		{`null`, outcomeInvalid, `exactly one`, true},
	} {
		a, raw := ask(t, "explain", tc.args)
		if a.Outcome != tc.outcome || raw.Failed != tc.failed || !strings.Contains(raw.Text, tc.says) {
			t.Errorf("%.200s: want %s (failed %v) saying %q, got failed %v: %.500s", tc.args, tc.outcome, tc.failed, tc.says, raw.Failed, raw.Text)
		}
		if len(raw.Text) > 1000 {
			t.Errorf("%.200s: the answer repeats too much: %d bytes", tc.args, len(raw.Text))
		}
	}
}

// What isn't running is explained too, and what may have been meant instead is
// passed on, as for a command line that asks the same.
func TestMCPExplainsWhatIsNotRunning(t *testing.T) {
	oldResolve, oldFind, oldByPort, oldEnding, oldSystem, oldArgs := resolveTarget, findName, containerByPort, findEnding, hintSystem, os.Args
	t.Cleanup(func() {
		resolveTarget, findName, containerByPort, findEnding, hintSystem, os.Args = oldResolve, oldFind, oldByPort, oldEnding, oldSystem, oldArgs
	})
	os.Args = []string{"witr", "mcp"} // no part of any question
	containerByPort = func(int, string) (*model.ContainerMatch, error) { return nil, nil }
	resolveTarget = func(t model.Target, _ bool) ([]int, error) {
		return nil, target.NotFound("no process on port %s", t.Value)
	}
	findName = func(name string) ([]target.Found, error) { return nil, target.NameNotFound(name) }
	hintSystem.PortUse = func(port int) string { return map[int]string{80: "nginx (pid 9) uses port 80"}[port] }
	hintSystem.PortOf = func(name string) int { return map[string]int{"http": 80}[name] }
	hintSystem.Processes = func() ([]target.Candidate, map[int]bool) {
		return []target.Candidate{{PID: 9, Names: []string{"nginx"}}, {PID: 10, Names: []string{"mcpd"}}}, nil
	}
	findEnding = func(t model.Target, _ bool) ending.Report {
		switch t.Value {
		case "web", "8080":
			return ending.Report{Endings: []model.Ending{deadWeb()}, Named: true}
		case "ngin":
			return ending.Report{Endings: []model.Ending{deadWeb()}}
		}
		return ending.Report{Notes: []string{"the journal wasn't read"}}
	}
	const (
		why   = `"NotRunning":[{"Type":"systemd","Name":"web.service"`
		meant = `"Suggestions":[{"Args":["`
		nginx = `"Suggestions":[{"Args":["--","nginx"],"Reason":"nginx (pid 9) is running"}]`
	)
	for _, tc := range []struct {
		tool, args, outcome string
		has                 []string
		not                 string
	}{
		{"explain", `{"name":"web"}`, outcomeNotFound, []string{why, `NotRunning has`}, meant},
		{"explain", `{"port":8080}`, outcomeNotFound, []string{why, `NotRunning has`}, meant},
		{"explain", `{"name":"ngnix"}`, outcomeNotFound, []string{nginx, `Suggestions has`, `[\"--\",\"web\"] the name web`, `"Notes":["the journal wasn't read"]`}, why},
		{"explain", `{"name":"ngnix","exact":true}`, outcomeNotFound, []string{`{"Args":["--exact","--","nginx"]`}, why},
		{"explain", `{"name":"ngin"}`, outcomeNotFound, []string{why, nginx, `NotRunning has`, `Suggestions has`}, "\x00"},
		{"explain", `{"name":"80"}`, outcomeNotFound, []string{`{"Args":["--port","80"],"Reason":"nginx (pid 9) uses port 80"}`}, why},
		{"explain", `{"port":"http"}`, outcomeInvalid, []string{`{"Args":["--port","80"],"Reason":"http is port 80"}`, `Suggestions has`}, why},
		{"explain", `{"name":"mcp"}`, outcomeNotFound, []string{`"Error"`, `down what failed`}, "NotRunning"},
		{"explain", `{"port":81}`, outcomeNotFound, []string{`"Error"`}, "Advice"},
		{"list", `{"name":["ngnix"]}`, outcomeNotFound, []string{`{"Args":["all","--summary","--","nginx"]`, `Suggestions has`}, "call explain"},
		{"list", `{"name":["ngnix"],"view":"full","listening":true}`, outcomeNotFound, []string{`{"Args":["all","--listening","--","nginx"]`}, "call explain"},
		{"list", `{"port":["http"]}`, outcomeInvalid, []string{`"--port","80"],"Reason":"http is port 80"}`, `Suggestions has`}, "call explain"},
		{"list", `{"name":["qwzx-nothing-has-this"]}`, outcomeNotFound, []string{`call explain`}, meant},
	} {
		a, raw := ask(t, tc.tool, tc.args)
		if a.Outcome != tc.outcome || strings.Contains(raw.Text, tc.not) {
			t.Errorf("%s %s: want %s without %q, got %s", tc.tool, tc.args, tc.outcome, tc.not, raw.Text)
		}
		for _, has := range tc.has {
			if !strings.Contains(raw.Text, has) {
				t.Errorf("%s %s: should have %s, got %s", tc.tool, tc.args, has, raw.Text)
			}
		}
	}
}

func TestMCPDown(t *testing.T) {
	old := findDown
	t.Cleanup(func() { findDown = old })
	var since time.Time
	found := ending.Report{}
	findDown = func(s time.Time) ending.Report { since = s; return found }

	a, raw := ask(t, "down", `{}`)
	if a.Outcome != outcomeListed || raw.Failed || a.Advice != "" || !strings.Contains(raw.Text, `"Down":[]`) {
		t.Errorf("nothing down: %s", raw.Text)
	}

	web := deadWeb()
	web.LastOutput = nil
	for i := range 20 {
		web.LastOutput = append(web.LastOutput, fmt.Sprintf("line %d", i))
	}
	web.LastOutput[3] = "panic: no config"
	found = ending.Report{Endings: []model.Ending{web}, Notes: []string{"sudo shows more"}}
	a, raw = ask(t, "down", `{"since":"2h"}`)
	var r model.DownReport
	if err := json.Unmarshal(a.Report, &r); err != nil || a.Outcome != outcomeListed || raw.Failed || len(r.Down) != 1 || len(r.Notes) != 1 || !strings.Contains(a.Advice, "Notes") {
		t.Fatalf("%v: %s", err, raw.Text)
	}
	if want := []string{"panic: no config", "line 16", "line 17", "line 18", "line 19"}; !slices.Equal(r.Down[0].LastOutput, want) {
		t.Errorf("last output %q, want %q", r.Down[0].LastOutput, want)
	}
	if ago := time.Since(since); ago < 2*time.Hour || ago > 2*time.Hour+time.Minute {
		t.Errorf("since 2h looked %v back", ago)
	}

	// Too many for one answer: those that ended last are kept.
	web.Cmdline = strings.Repeat("x", 900)
	found.Endings = slices.Repeat([]model.Ending{web}, 100)
	found.Endings[0].Name = "last.service"
	a, _ = ask(t, "down", `{}`)
	r = model.DownReport{}
	if err := json.Unmarshal(a.Report, &r); err != nil || a.Outcome != outcomeListed || len(a.Report) > maxReport || len(a.Report) < maxReport*9/10 {
		t.Fatalf("%v: %s with %d bytes", err, a.Outcome, len(a.Report))
	}
	if want := fmt.Sprintf("only the %d of 100 that ended last", len(r.Down)); r.Down[0].Name != "last.service" || !strings.Contains(a.Advice, want) || !strings.Contains(a.Advice, "Notes") {
		t.Errorf("%d entries, the first %s, advice %q", len(r.Down), r.Down[0].Name, a.Advice)
	}

	// What a command line lost is counted once, and < and & as one character.
	web.Cmdline = strings.Repeat("<&", 3000)
	found.Endings = slices.Repeat([]model.Ending{web}, 60)
	a, _ = ask(t, "down", `{}`)
	r = model.DownReport{}
	if err := json.Unmarshal(a.Report, &r); err != nil || len(a.Report) > maxReport || len(a.Report) < maxReport*9/10 || !strings.HasSuffix(r.Down[0].Cmdline, "& … (5000 more characters)") {
		t.Errorf("%v: %d bytes, %d entries, %s", err, len(a.Report), len(r.Down), r.Down[0].Cmdline[990:])
	}

	for args, says := range map[string]string{
		`{"since":"soon"}`:      `invalid --since`,
		`{"since":["1h","2h"]}`: `since takes one value`,
		`{"names":"web"}`:       `unknown argument \"names\": use name, exact, since`,
		`{"name":""}`:           `invalid name: must not be empty`,
	} {
		if a, raw := ask(t, "down", args); a.Outcome != outcomeInvalid || !raw.Failed || !strings.Contains(raw.Text, says) {
			t.Errorf("%s should say %q: %s", args, says, raw.Text)
		}
	}
}

// With names the tool answers as witr down <name> does.
func TestMCPDownWithNames(t *testing.T) {
	oldDown, oldFind, oldGroup := findDownNamed, findName, groupNamed
	t.Cleanup(func() { findDownNamed, findName, groupNamed = oldDown, oldFind, oldGroup })
	runs := false
	findName = func(string) ([]target.Found, error) {
		if !runs {
			return nil, nil
		}
		return []target.Found{{PID: os.Getpid(), Fit: target.IsName}}, nil
	}
	groupNamed = func(_ string, found []target.Found) (out []target.Match) {
		for _, f := range found {
			out = append(out, target.Match{Process: model.Process{PID: f.PID}, Fit: f.Fit})
		}
		return out
	}
	web := deadWeb()
	web.LastOutput = nil
	for i := range 20 {
		web.LastOutput = append(web.LastOutput, fmt.Sprintf("line %d", i))
	}
	found, known := ending.Report{Endings: []model.Ending{web}}, true
	var asked []string
	var exactly bool
	findDownNamed = func(names []string, exact, _ bool, _ time.Time) (ending.Report, []bool) {
		asked, exactly = names, exact
		return found, slices.Repeat([]bool{known}, len(names))
	}

	runs = true
	a, raw := ask(t, "down", `{"name":["web","api"],"exact":true}`)
	var r model.DownReport
	if err := json.Unmarshal(a.Report, &r); err != nil || a.Outcome != outcomeListed || raw.Failed || !slices.Equal(asked, []string{"web", "api"}) || !exactly {
		t.Fatalf("%v, asked for %q, exact %v: %s", err, asked, exactly, raw.Text)
	}
	if len(r.Down) != 1 || len(r.Down[0].LastOutput) != 20 || len(r.Running) != 1 || !strings.Contains(a.Advice, "Running has what runs") {
		t.Errorf("one entry keeps its output, and what runs is there: %s", raw.Text)
	}

	// --verbose, which the note tells of, is the command line's.
	found.Notes = []string{ending.FirstInFull}
	if a, raw = ask(t, "down", `{"name":"web"}`); strings.Contains(raw.Text, "--verbose") || strings.Contains(a.Advice, "Notes say") || !strings.Contains(a.Advice, "Only the first 10 of Down have all their details") {
		t.Errorf("more than are explained in full: %s", raw.Text)
	}

	runs, found, known = false, ending.Report{}, false
	a, raw = ask(t, "down", `{"name":"web"}`)
	if a.Outcome != outcomeNotFound || raw.Failed || !strings.Contains(a.Advice, "Nothing on record") || !strings.Contains(string(a.Report), `"Errors":[{`) {
		t.Errorf("unknown: %s", raw.Text)
	}
}

// A question the app cancels stops what witr waits for, here a container
// runtime that has ten seconds to answer, and the next one is answered as if
// it had never been asked.
func TestMCPCancelledQuestion(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the stand-in runtime is a shell script")
	}
	dir := t.TempDir()
	asked := filepath.Join(dir, "asked")
	script := "#!/bin/sh\n: > '" + asked + "'\nexec sleep 30\n"
	if err := os.WriteFile(filepath.Join(dir, "docker"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	if os.Geteuid() == 0 {
		t.Skip("root runs no runtime from a folder that others can change")
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Cleanup(func() { newQuestion(context.Background())() })

	tools := mcpTools()
	explain := tools[slices.IndexFunc(tools, func(t mcp.Tool) bool { return t.Name == "explain" })].Call
	ctx, cancel := context.WithCancel(t.Context())
	var since time.Time
	go func() {
		for end := time.Now().Add(20 * time.Second); time.Now().Before(end); time.Sleep(5 * time.Millisecond) {
			if _, err := os.Stat(asked); err == nil {
				break
			}
		}
		since = time.Now()
		cancel()
	}()
	explain(ctx, json.RawMessage(`{"container":"witr-no-such-container"}`))
	<-ctx.Done()
	if took := time.Since(since); took > 4*time.Second {
		t.Errorf("a cancelled question ran for another %v", took)
	}
	if got := explain(t.Context(), json.RawMessage(`{"pid":`+strconv.Itoa(os.Getpid())+`}`)); got.Failed || !strings.Contains(got.Text, `"PID":`+strconv.Itoa(os.Getpid())) {
		t.Errorf("the question after it: %s", got.Text)
	}
}

// Every question starts over: what an earlier one read or waited for says
// nothing about the next.
func TestMCPQuestionsStartOver(t *testing.T) {
	t.Cleanup(func() { newQuestion(context.Background())() })
	kept := func(name string) string {
		return containersListed.Get(time.Hour, func() []hint.Container { return []hint.Container{{Name: name}} })[0].Name
	}
	newQuestion(t.Context())()
	if first, again := kept("a"), kept("b"); first != "a" || again != "a" {
		t.Errorf("one question should list the containers once, got %s and %s", first, again)
	}
	runtimesWaited = hintWait
	ask(t, "explain", `{}`) // a wrong question is none
	ask(t, "list", `{"pid":[`+strconv.Itoa(os.Getpid())+`]}`)
	if got := kept("c"); got != "c" || runtimesWaited != 0 {
		t.Errorf("the next question should list them again: got %s, after waiting %v", got, runtimesWaited)
	}
}

func TestMCPExplainAmbiguous(t *testing.T) {
	oldFind, oldGroup := findName, groupNamed
	t.Cleanup(func() { findName, groupNamed = oldFind, oldGroup })
	self := os.Getpid()
	findName = func(string) ([]target.Found, error) {
		return []target.Found{{PID: self, Fit: target.IsName}, {PID: os.Getppid(), Fit: target.IsName}}, nil
	}
	groupNamed = func(string, []target.Found) []target.Match {
		return []target.Match{{Process: model.Process{PID: self}, Fit: target.IsName}, {Process: model.Process{PID: os.Getppid()}, Fit: target.IsName}}
	}
	a, raw := ask(t, "explain", `{"name":"x"}`)
	var r struct{ Matches []output.Candidate }
	if err := json.Unmarshal(a.Report, &r); err != nil {
		t.Fatal(err)
	}
	if a.Outcome != outcomeAmbiguous || raw.Failed || len(r.Matches) != 2 || !strings.Contains(a.Advice, "pid") {
		t.Errorf("got %s", raw.Text)
	}
}

func TestMCPAccessAdvice(t *testing.T) {
	oldPtrace, oldElevated := rootLacksPtrace, elevated
	t.Cleanup(func() { rootLacksPtrace, elevated = oldPtrace, oldElevated })
	rootLacksPtrace = func() bool { return false }
	elevated = func() bool { return false }
	for _, tc := range []struct {
		target model.Target
		exact  bool
		want   string
	}{
		{model.Target{Type: model.TargetPort, Value: "80"}, false, " --port 80"},
		{model.Target{Type: model.TargetName, Value: "all"}, true, " --exact -- all"},
		{model.Target{Type: model.TargetFile, Value: "/a"}, false, " --file /a"},
	} {
		if got := accessAdvice(explainCommand(tc.target, tc.exact)); !strings.HasSuffix(got, tc.want) {
			t.Errorf("%v: %q should end with %q", tc.target, got, tc.want)
		}
	}
	// What the user is told to paste says the same to their shell.
	for name, want := range map[string]string{
		"web&calc":   map[bool]string{true: ` --container "web&calc"`, false: ` --container 'web&calc'`}[runtime.GOOS == "windows"],
		"my web":     map[bool]string{true: ` --container "my web"`, false: ` --container 'my web'`}[runtime.GOOS == "windows"],
		"web$(calc)": map[bool]string{true: ` administrator terminal.`, false: ` --container 'web$(calc)'`}[runtime.GOOS == "windows"],
	} {
		if got := accessAdvice(explainCommand(model.Target{Type: model.TargetContainer, Value: name}, false)); !strings.HasSuffix(got, want) {
			t.Errorf("%s: %q should end with %q", name, got, want)
		}
	}
	elevated = func() bool { return true }
	if got := accessAdvice([]string{"all"}); got != "" {
		t.Errorf("no advice helps an administrator, got %q", got)
	}
	rootLacksPtrace = func() bool { return true }
	if got := accessAdvice([]string{"all"}); !strings.Contains(got, "CAP_SYS_PTRACE") {
		t.Errorf("got %q", got)
	}
}

func TestMCPList(t *testing.T) {
	pid := strconv.Itoa(os.Getpid())
	parent := strconv.Itoa(os.Getppid())
	// witr leaves itself out of its lists, and here it is this test: its
	// parent stands for a process that is listed.
	for _, tc := range []struct{ args, outcome, has string }{
		{`{}`, outcomeListed, `"Sources":[{`},
		{`{"view":"summary","pid":[` + parent + `]}`, outcomeListed, `"PIDs":[` + parent + `]`},
		{`{"view":"tree","pid":` + parent + `}`, outcomeListed, `"Tree":[{`},
		{`{"view":"short","pid":["` + parent + `"]}`, outcomeListed, `"Processes":[[{`},
		{`{"view":"full","pid":[` + parent + `],"listening":false}`, outcomeListed, `"Ancestry":[{`},
		{`{"view":"full","pid":[` + parent + `],"source":[]}`, outcomeListed, `"Filters":{"PIDs":[` + parent + `]}`},
		{`{"warnings":true,"view":"full","pid":[` + parent + `]}`, outcomeListed, `"Warnings":true`},
		{`{"parent":[1],"since":"1000d"}`, outcomeListed, `"Since":`},
		{`{"name":["` + noSuchName() + `"]}`, outcomeNotFound, `"Errors":[{`},
		{`{"view":"everything"}`, outcomeInvalid, `use one of summary, tree, short, full`},
		{`{"source":["magic"]}`, outcomeInvalid, `use one of container, ssh`},
		{`{"since":"soon"}`, outcomeInvalid, `invalid --since`},
		{`{"user":[""]}`, outcomeInvalid, `must not be empty`},
		{`{"port":[80,"x"]}`, outcomeInvalid, `invalid port`},
		{`{"pid":[-1]}`, outcomeInvalid, `invalid pid`},
		{`{"names":["x"]}`, outcomeInvalid, `unknown argument`},
	} {
		a, raw := ask(t, "list", tc.args)
		if a.Outcome != tc.outcome || !strings.Contains(raw.Text, tc.has) || raw.Failed != (tc.outcome == outcomeInvalid) {
			t.Errorf("%s: want %s with %s, got failed %v: %.400s", tc.args, tc.outcome, tc.has, raw.Failed, raw.Text)
		}
	}
	cmd := &cobra.Command{}
	addAllFlags(cmd)
	if got := slices.Concat(flagWords(cmd, "tree", "true"), flagWords(cmd, "user", "true")); !slices.Equal(got, []string{"--tree", "--user", "true"}) {
		t.Errorf("the command for the user true: %q", got)
	}
	if _, raw := ask(t, "list", `{"view":"full","pid":[`+parent+`]}`); strings.Contains(raw.Text, `"Processes":[{"Target":{"Type":"pid","Value":"`+pid+`"`) {
		t.Error("witr shouldn't list itself")
	}
}

func TestMCPTooLargeAList(t *testing.T) {
	doc := func(n int, one string) json.RawMessage {
		return json.RawMessage(`{"Processes":[` + strings.TrimSuffix(strings.Repeat(one+",", n), ",") + `]}`)
	}
	kb := `{"Command":"` + strings.Repeat("x", 1000) + `"}`
	small := toolAnswer{Outcome: outcomeListed, Report: doc(45, kb)}
	if got := fitReport(small, nil); got.Outcome != outcomeListed || len(got.Report) != len(small.Report) || got.Advice != "" {
		t.Errorf("an answer that fits was changed: %+v", got)
	}
	got := fitReport(toolAnswer{Outcome: outcomeListed, Ports: []mcpPort{{Port: 80}}, Report: doc(60, kb)}, nil)
	if got.Outcome != outcomeTooLarge || got.Report != nil || !strings.Contains(got.Error, "60 processes") || got.Advice == "" || len(got.Ports) != 1 {
		t.Errorf("got %+v", got)
	}

	// Lists inside the processes are cut first; the list of processes never is.
	busy := `{"Sockets":[` + strings.TrimSuffix(strings.Repeat(`{"Port":80,"RemotePort":5},`, 1000), ",") + `,{"Port":81}]}`
	got = fitReport(toolAnswer{Outcome: outcomeListed, Report: doc(3, busy)}, nil)
	if got.Outcome != outcomeListed || !strings.Contains(got.Advice, "first 50 entries") {
		t.Fatalf("got %.300s", fmt.Sprintf("%+v", got))
	}
	if n, want := strings.Count(string(got.Report), `"Port":`), 3*maxEntries[0]; n != want {
		t.Errorf("%d sockets left, want %d", n, want)
	}
	if n := strings.Count(string(got.Report), `"Port":81`); n != 3 {
		t.Errorf("listeners should come before connections: %d of 3 left", n)
	}
	tree := toolAnswer{Outcome: outcomeListed, Report: json.RawMessage(`{"Tree":[` + strings.TrimSuffix(strings.Repeat(kb+",", 60), ",") + `]}`)}
	if got := fitReport(tree, nil); got.Outcome != outcomeTooLarge {
		t.Errorf("a tree must not lose processes: %s", got.Outcome)
	}

	// Lists of long command lines are cut further.
	mentions := json.RawMessage(`{"Error":"none","NearMatches":[` + strings.TrimSuffix(strings.Repeat(kb+",", 100), ",") + `]}`)
	short, advice := fitLists(mentions, "", maxReport)
	cut := func(report json.RawMessage, inside string, n int) string {
		doc := readReport(report)
		cutLists(doc, inside, n)
		return string(plainJSON(doc))
	}
	// The last lines of an output say why it ended.
	output := json.RawMessage(`{"NotRunning":[{"LastOutput":["a","b","c"],"Notes":["a","b","c"]}]}`)
	if got := cut(output, "", 2); got != `{"NotRunning":[{"LastOutput":["b","c"],"Notes":["a","b"]}]}` {
		t.Errorf("got %s", got)
	}
	// A chain of processes ends with the one it's about.
	chain := json.RawMessage(`{"Ancestry":[{"PID":1},{"PID":2},{"PID":3}],"Process":{"PID":3}}`)
	if got := cut(chain, "", 2); got != `{"Ancestry":[{"PID":2},{"PID":3}],"Process":{"PID":3}}` {
		t.Errorf("got %s", got)
	}
	list := json.RawMessage(`{"Processes":[[{"PID":1},{"PID":2},{"PID":3}],[{"PID":1},{"PID":4}],[{"PID":5}]]}`)
	if got := cut(list, "Processes", 2); got != `{"Processes":[[{"PID":2},{"PID":3}],[{"PID":1},{"PID":4}],[{"PID":5}]]}` {
		t.Errorf("view short: got %s", got)
	}
	// Cut again, to fewer, it's what cutting it once to those gives.
	for _, inside := range []string{"", "Processes"} {
		mixed := json.RawMessage(`{"Processes":[{"Ancestry":[1,2,3,4,5],"Sockets":[{"RemotePort":1},{"Port":2},{"RemotePort":3},{"Port":4}]},[1,2,3,4,5]]}`)
		doc := readReport(mixed)
		cutLists(doc, inside, 3)
		cutLists(doc, inside, 2)
		if got, want := string(plainJSON(doc)), cut(mixed, inside, 2); got != want {
			t.Errorf("cut twice: got %s, want %s", got, want)
		}
	}
	if n := strings.Count(string(short), `"Command":`); len(short) > maxReport || n != 20 || !strings.Contains(advice, "first 20 entries") || !strings.Contains(advice, "keep their last 20") {
		t.Errorf("%d bytes, %d entries, advice %q", len(short), n, advice)
	}

	var ports []mcpPort
	for i := range 1000 {
		ports = append(ports, mcpPort{Port: i + 1, Protocol: "TCP", Addresses: []string{"0.0.0.0", "::"}, Command: "server", PIDs: []int{100000 + i}})
	}
	got = fitReport(toolAnswer{Outcome: outcomeListed, Ports: ports, Report: doc(40, kb)}, nil)
	if got.Outcome != outcomeTooLarge || len(got.Ports) < 100 || len(got.Ports) == 1000 {
		t.Errorf("%s with %d ports", got.Outcome, len(got.Ports))
	}
	got = fitReport(toolAnswer{Outcome: outcomeListed, Ports: ports, Report: doc(1, kb)}, nil)
	if size := len(plainJSON(got)); got.Outcome != outcomeListed || size > maxReport+1000 || !strings.Contains(got.Advice, "of 1000 open ports") {
		t.Errorf("%s, %d bytes, advice %q", got.Outcome, size, got.Advice)
	}
}

// A list is given up without cutting it only when no cut could make it fit.
func TestMCPUncut(t *testing.T) {
	for report, want := range map[string]int{
		`{"PID":1}`:                             9,
		`{"PID":1,"Sockets":[{"Port":80},[1]]}`: len(`{"PID":1,"Sockets":}`) + 1,
		`{"Cmdline":"[\"\\","Env":["]"]}`:       len(`{"Cmdline":"[""","Env":}`) + 1,
		`{"Cmdline":"\u202e[é]"}`:               len(`{"Cmdline":" [é]"}`),
		`["chain"]`:                             1,
	} {
		got := uncut([]byte(report))
		if got != want {
			t.Errorf("uncut(%s) = %d, want %d", report, got, want)
		}
		doc := readReport(json.RawMessage(`{"Processes":[` + report + `]}`))
		cutLists(doc, "Processes", 1)
		if least := len(plainJSON(doc)) - len(`{"Processes":[]}`); got > least {
			t.Errorf("uncut(%s) = %d, but it can be cut to %d", report, got, least)
		}
	}
}

// A summary always answers, however many groups a machine has: a Mac runs
// hundreds of system jobs, each a group of its own.
func TestMCPSummaryAlwaysFits(t *testing.T) {
	var groups []snapshot.Group
	add := func(typ model.SourceType, name string, count int, warned ...int) {
		g := snapshot.Group{Type: typ, Name: name, Count: count, PIDs: []int{}, WarningPIDs: append([]int{}, warned...), Commands: []string{"a <b>", "c"}}
		for i := range count {
			g.PIDs = append(g.PIDs, 10000+len(groups)+i)
		}
		groups = append(groups, g)
	}
	add(model.SourceLaunchd, "com.apple.many", 9000)
	add(model.SourceLaunchd, "com.apple.busy", 3)
	for i := range 700 {
		add(model.SourceLaunchd, fmt.Sprintf("com.apple.some.system.service.with.a.long.name.%d", i), 1)
	}
	add(model.SourceLaunchd, "com.apple.syslogd", 1)
	listens := map[int]bool{groups[702].PIDs[0]: true}
	add(model.SourceLaunchd, "com.apple.warned", 1, 7)
	add(model.SourceLaunchd, "homebrew.mxcl.postgresql@17", 1)
	add(model.SourceShell, "zsh", 1)
	add(model.SourceUnknown, "", 1)
	doc := func(groups []snapshot.Group, errs int) json.RawMessage {
		return plainJSON(map[string]any{"$schema": output.SchemaURL("all-summary"), "CapturedAt": time.Now(), "Hostname": "mac", "Version": "v0.0.0", "Total": 9708,
			"Sources": groups, "Errors": slices.Repeat([]model.SnapshotError{{Error: strings.Repeat("e", 48)}}, errs)})
	}

	small := toolAnswer{Outcome: outcomeListed, Report: doc(groups[701:], 1)}
	if got := fitReport(small, nil); string(got.Report) != string(small.Report) || got.Advice != "" {
		t.Errorf("a summary that fits was changed: %+v", got)
	}

	if got := fitReport(toolAnswer{Outcome: outcomeListed, Report: doc([]snapshot.Group{}, 2000)}, nil); got.Outcome != outcomeListed || len(got.Report) > maxReport || !strings.Contains(string(got.Report), `"Sources":[]`) {
		t.Errorf("a summary of nothing should fit too: %.300s", plainJSON(got))
	}

	got := fitReport(toolAnswer{Outcome: outcomeListed, Report: doc(groups, 2000)}, listens)
	var r struct {
		Total   int
		Sources []struct {
			snapshot.Group
			Count       *int
			WarningPIDs *[]int
			Commands    *[]string
		}
		Errors []model.SnapshotError
	}
	followsSchema(t, got.Report)
	if err := json.Unmarshal(got.Report, &r); err != nil || got.Outcome != outcomeListed || got.Error != "" {
		t.Fatalf("%v: %.500s", err, plainJSON(got))
	}
	if len(got.Report) > maxReport || len(got.Report) < maxReport*9/10 || r.Total != 9708 || len(r.Errors) != 50 {
		t.Errorf("%d bytes, total %d, %d errors", len(got.Report), r.Total, len(r.Errors))
	}
	var order []int
	processes := 0
	for _, g := range r.Sources {
		order = append(order, slices.IndexFunc(groups, func(o snapshot.Group) bool { return o.Name == g.Name }))
		count := groups[order[len(order)-1]].Count
		processes += count
		if one := count == 1; one != (g.Count == nil) || one != (g.Commands == nil) || !one && *g.Count != count || len(g.PIDs) != min(count, 50) {
			t.Errorf("%s: count %v, commands %v, %d PIDs of %d", g.Name, g.Count, g.Commands, len(g.PIDs), count)
		}
		if (g.Name == "com.apple.warned") != (g.WarningPIDs != nil) {
			t.Errorf("%s: WarningPIDs %v", g.Name, g.WarningPIDs)
		}
	}
	if !slices.IsSorted(order) {
		t.Error("the groups should stay in their order")
	}
	for _, i := range []int{0, 1, 702, 703, 704, 705, 706} {
		if !slices.Contains(order, i) {
			t.Errorf("%q should be kept", groups[i].Name)
		}
	}
	const whole = "No source is left out."
	left := len(groups) - len(r.Sources)
	if want := fmt.Sprintf("%d sources with %d processes are left out altogether (%d launchd), none with warnings.", left, 9708-processes, left); left == 0 || !strings.Contains(got.Advice, want+" To see them, filter by user,") || strings.Contains(got.Advice, whole) {
		t.Errorf("advice %q should say %q", got.Advice, want)
	}

	// An ordinary Mac's sources all fit: 579 of them on one.
	groups = groups[:2]
	for i := range 577 {
		add(model.SourceLaunchd, fmt.Sprintf("com.apple.%-22d", i), 1)
	}
	got = fitReport(toolAnswer{Outcome: outcomeListed, Report: doc(groups, 0)}, nil)
	if n := strings.Count(string(got.Report), `"Name":`); n != 579 || !strings.HasSuffix(got.Advice, whole) || strings.Contains(got.Advice, "left out altogether") {
		t.Errorf("%d of 579 sources in %d bytes, advice %q", n, len(got.Report), got.Advice)
	}
}

// Reports are shortened without harm to what they say.
func TestMCPShortenedReport(t *testing.T) {
	long := strings.Repeat("é", 1500)
	doc := `{
  "Process": {"PID": 1, "Capabilities": ["CAP_CHOWN", "CAP_KILL"], "Cmdline": "app --x=\"Cmdline\":\"y\" ,\"Capabilities\":[1] <a>&", "User": "root"},
  "Ancestry": [{"PID": 1, "Cmdline": "` + long + `", "Capabilities": ["CAP_CHOWN"]}]
}`
	var got struct {
		Process  model.Process
		Ancestry []model.Process
	}
	short := shorten([]byte(doc), false)
	if err := json.Unmarshal(short, &got); err != nil {
		t.Fatalf("%v: %s", err, short)
	}
	if want := `app --x="Cmdline":"y" ,"Capabilities":[1] <a>&`; got.Process.Cmdline != want || got.Process.User != "root" {
		t.Errorf("command line %q, want %q", got.Process.Cmdline, want)
	}
	if got.Process.Capabilities != nil || got.Ancestry[0].Capabilities != nil {
		t.Error("capabilities should go")
	}
	if c := got.Ancestry[0].Cmdline; !strings.HasPrefix(c, strings.Repeat("é", 1000)+" …") || strings.HasPrefix(c, strings.Repeat("é", 1001)) {
		t.Errorf("a long command line should end after 1000 characters: %d bytes", len(c))
	}
	if !strings.Contains(string(shorten([]byte(doc), true)), `"Capabilities":["CAP_CHOWN","CAP_KILL"]`) {
		t.Error("verbose keeps the capabilities")
	}
	// Whatever else has a command line, with <, > and & as they are.
	line := strings.Repeat("<&>", 500)
	want := strings.Repeat("<&>", 333) + "< … (500 more characters)"
	for _, name := range []string{"Cmdline", "Command", "MatchedArgument"} {
		got := shorten([]byte(`{"`+name+`": "`+line+`"}`), false)
		if string(got) != `{"`+name+`":"`+want+`"}` {
			t.Errorf("%s: %s", name, got)
		}
		// What is cut once says how much is missing, also when the lists are cut.
		doc := readReport(got)
		cutLists(doc, "", 5)
		if again := plainJSON(doc); string(again) != string(got) {
			t.Errorf("%s, cut again: %s", name, again)
		}
	}
	// A document names its schema, and can have lists with nothing in them.
	named := `{"$schema":"https://example.com/all.json","Processes":[{"Cmdline":"jq {\"$schema\":\"x\"}","Capabilities":[]}],"HiddenPorts":[],"Errors":[]}`
	if got := portsField.ReplaceAll(shorten([]byte(named), false), nil); string(got) != `{"$schema":"https://example.com/all.json","Processes":[{"Cmdline":"jq {\"$schema\":\"x\"}"}],"Errors":[]}` {
		t.Errorf("got %s", got)
	}
}

// machineOf makes witr all find these processes, for what would depend on how
// many this machine runs.
func machineOf(t *testing.T, results ...model.Result) {
	t.Helper()
	old := analyzeAll
	t.Cleanup(func() { analyzeAll = old })
	analyzeAll = func(cfg pipeline.AllConfig) (model.Snapshot, map[int]bool, error) {
		snap := model.Snapshot{CapturedAt: time.Now(), Hostname: "web", Total: len(results)}
		if cfg.OnStart != nil {
			cfg.OnStart(snap)
		}
		matched := map[int]bool{}
		for _, r := range results {
			if !cfg.Filter.Match(r) {
				continue
			}
			matched[r.Process.PID] = true
			if cfg.OnResult != nil {
				cfg.OnResult(r)
			}
			if !cfg.Discard {
				snap.Results = append(snap.Results, r)
			}
		}
		return snap, matched, nil
	}
}

// server is a process of a systemd unit that listens on port, 0 for none.
func server(pid int, name string, port int) model.Result {
	p := model.Process{PID: pid, PPID: 1, Command: name, Cmdline: name, User: "root", StartedAt: time.Now()}
	if port > 0 {
		p.Sockets = []model.Socket{{Protocol: "TCP", Port: port, Address: "0.0.0.0", State: "LISTEN"}}
	}
	return model.Result{Target: model.Target{Type: model.TargetPID, Value: strconv.Itoa(pid)}, Process: p,
		Ancestry: []model.Process{{PID: 1, Command: "systemd"}, p}, Source: model.Source{Type: model.SourceSystemd, Name: name + ".service"}}
}

// With listening, list sums up the ports, those of hidden processes too.
func TestMCPListPorts(t *testing.T) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = l.Close() })
	port := l.Addr().(*net.TCPAddr).Port
	old := hiddenPorts // the ones here have a port no system has
	t.Cleanup(func() { hiddenPorts = old })
	hiddenPorts = func() []model.ListeningPort {
		return []model.ListeningPort{{Port: 70001, Protocol: "TCP", Addresses: []string{"127.0.0.1", "::1"}, User: "postgres"}}
	}
	find := func(a toolAnswer, port int) *mcpPort {
		for i := range a.Ports {
			if a.Ports[i].Port == port {
				return &a.Ports[i]
			}
		}
		return nil
	}

	// witr leaves itself out of its lists, so this test's own port isn't there.
	if a, raw := ask(t, "list", fmt.Sprintf(`{"listening":true,"port":[%d]}`, port)); find(a, port) != nil {
		t.Errorf("witr's own port is listed: %s", raw.Text)
	}

	machineOf(t, server(900, "nginx", 80), server(700, "sshd", 22), server(800, "cron", 0))
	a, _ := ask(t, "list", `{"listening":true}`)
	if web := find(a, 80); web == nil || web.Source != "nginx.service (systemd)" || !slices.Equal(web.PIDs, []int{900}) || len(a.Ports) != 3 {
		t.Errorf("got %+v, want nginx's port, sshd's and the hidden one", a.Ports)
	}
	pg := find(a, 70001)
	if pg == nil || !slices.Equal(pg.Addresses, []string{"127.0.0.1", "::1"}) || pg.User != "postgres" || pg.PIDs != nil {
		t.Errorf("the hidden port should be one entry with its owner: %+v", pg)
	}
	// The report doesn't say it a second time.
	for _, view := range []string{"summary", "tree", "short"} {
		if a, _ := ask(t, "list", `{"listening":true,"view":"`+view+`"}`); bytes.Contains(a.Report, []byte(`Ports":[`)) || !json.Valid(a.Report) {
			t.Errorf("%s: ports in the report too: %s", view, a.Report)
		}
	}
	if !slices.IsSortedFunc(a.Ports, func(x, y mcpPort) int { return x.Port - y.Port }) {
		t.Error("ports should be in order")
	}
	if want := accessAdvice([]string{"all", "--listening"}); want != "" && !strings.Contains(a.Advice, want) {
		t.Errorf("advice %q, want %q", a.Advice, want)
	}
	// Nobody can say whether a hidden process passes another filter.
	if a, _ := ask(t, "list", `{"listening":true,"user":["witr-nobody"],"exact":false}`); find(a, 70001) != nil {
		t.Error("a filtered list should leave out what it can't check")
	}
	if a, _ := ask(t, "list", `{"listening":true,"warnings":false,"exact":false,"view":"tree"}`); find(a, 70001) == nil {
		t.Error("arguments that filter nothing shouldn't hide ports")
	}
	if a, _ := ask(t, "list", `{}`); a.Ports != nil {
		t.Error("Ports come only with listening")
	}

	docker := model.Result{Source: model.Source{Type: model.SourceContainer, Name: "docker"}, Process: model.Process{Container: "docker: web"}}
	if got := portSource(docker); got != "web (docker)" {
		t.Errorf("a container should be named: %q", got)
	}
	systemd := model.Result{Source: model.Source{Type: model.SourceSystemd, Name: "nginx.service"}}
	if got := portSource(systemd); got != "nginx.service (systemd)" {
		t.Errorf("a unit should be named: %q", got)
	}

	var ports []mcpPort
	for _, p := range []mcpPort{
		{Port: 80, Protocol: "TCP", Addresses: []string{"0.0.0.0"}, Command: "nginx", Source: "nginx.service (systemd)", PIDs: []int{10}},
		{Port: 80, Protocol: "TCP6", Addresses: []string{"::"}, Command: "nginx", Source: "nginx.service (systemd)", PIDs: []int{10}},
		{Port: 80, Protocol: "TCP", Addresses: []string{"0.0.0.0"}, Command: "nginx", Source: "nginx.service (systemd)", PIDs: []int{11}},
		{Port: 80, Protocol: "UDP", Addresses: []string{"0.0.0.0"}, Command: "nginx", Source: "nginx.service (systemd)", PIDs: []int{10}},
	} {
		ports = addPort(ports, p)
	}
	if len(ports) != 2 || !slices.Equal(ports[0].PIDs, []int{10, 11}) || !slices.Equal(ports[0].Addresses, []string{"0.0.0.0", "::"}) {
		t.Errorf("one program's sockets on a port should be one entry: %+v", ports)
	}
}

// What a name found is said to be worth when no process is called that:
// snapfuse's "nodev" isn't node.
func TestMCPNameAdvice(t *testing.T) {
	old := services
	t.Cleanup(func() { services = old })
	services = func(alike func(string) bool) []target.Service {
		if !alike("quokka") {
			return nil
		}
		return []target.Service{{Name: "quokka", PIDs: []int{80}}}
	}
	fuse := target.Candidate{Names: []string{"snapfuse"}, Path: "/usr/bin/snapfuse", Cmdline: "snapfuse -o ro,nodev /snap"}
	for _, c := range []struct {
		names  []string
		listed []target.Candidate
		want   string
	}{
		{[]string{"node"}, []target.Candidate{fuse}, `No process is named "node":`},
		{[]string{"NODE"}, []target.Candidate{fuse, {Names: []string{"node"}, Cmdline: "node app.js"}}, ""},
		{[]string{"snapfuse", "node"}, []target.Candidate{fuse}, `No process is named "node":`},
		{[]string{"web"}, []target.Candidate{{Names: []string{"app", "app", "web.service"}, Cmdline: "app --web"}}, ""},
		// A service runs under more names than its process's report has.
		{[]string{"quokka"}, []target.Candidate{{PID: 80, Names: []string{"node", "node", "web.service"}, Cmdline: "node /srv/a.js quokka"}}, ""},
		// A script's name is a name.
		{[]string{"checkout"}, []target.Candidate{{Names: []string{"python3"}, Cmdline: "python3 /srv/checkout.py"}}, ""},
		{[]string{"node"}, nil, ""},
		// Found some other way, such as by its container.
		{[]string{"db"}, []target.Candidate{{Names: []string{"postgres"}, Cmdline: "postgres"}}, ""},
	} {
		if got := onlyInCommandLines(c.names, c.listed); c.want == "" && got != "" || !strings.HasPrefix(got, c.want) {
			t.Errorf("%v: got %q, want %q", c.names, got, c.want)
		}
	}
	for report, want := range map[string]string{
		`{"Process":{},"MatchedBy":"name"}`:                        "",
		`{"Process":{},"MatchedBy":"name","NearMatches":[{}]}`:     "",
		`{"Process":{},"MatchedBy":"name-start"}`:                  `No process is called exactly "x"`,
		`{"Process":{},"MatchedBy":"argument","NearMatches":[{}]}`: `it isn't running: down with that name says why`,
		`{"Process":{},"MatchedBy":"argument","NotRunning":[{}]}`:  "", // missAdvice's
		`{"Error":"none","NearMatches":[{}]}`:                      `the ones in NearMatches only mention it`,
		`{"Error":"none"}`:                                         "",
		`{"Error":"several","Matches":[{},{}],"NearMatches":[{}]}`: "",
	} {
		if got := nameAdvice("x", json.RawMessage(report)); want == "" && got != "" || !strings.Contains(got, want) {
			t.Errorf("%s: got %q, want %q", report, got, want)
		}
	}
	for report, want := range map[string]string{
		`{"Error":"none","NotRunning":[{}]}`:                      `It isn't running.`,
		`{"Error":"none","NotRunning":[{}],"NearMatches":[{}]}`:   `It isn't running.`,
		`{"Error":"several","Matches":[{}],"NotRunning":[{}]}`:    `Nothing that runs is called exactly that`,
		`{"Process":{},"MatchedBy":"argument","NotRunning":[{}]}`: `Nothing that runs is called exactly that`,
		`{"Process":{},"NotRunning":[{}]}`:                        `Nothing that runs is called exactly that`, // --exact
		`{"Process":{},"MatchedBy":"argument"}`:                   "",
	} {
		if got := missAdvice(json.RawMessage(report)); want == "" && got != "" || !strings.HasPrefix(got, want) {
			t.Errorf("%s: got %q, want %q", report, got, want)
		}
	}
	pid, _ := sleeper(t)
	a, raw := ask(t, "explain", `{"name":"test.run=TestMCPSleeper"}`)
	if !strings.Contains(raw.Text, pid) || !strings.Contains(a.Advice, "No process is named") {
		t.Errorf("got %.600s", raw.Text)
	}
}

// A server with many connections still fits in one answer.
func TestMCPExplainBusyServer(t *testing.T) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = l.Close() })
	for range 200 {
		c, err := net.Dial("tcp", l.Addr().String())
		if err != nil {
			t.Skip("can't open enough connections:", err)
		}
		t.Cleanup(func() { _ = c.Close() })
		s, err := l.Accept()
		if err != nil {
			t.Skip("can't open enough connections:", err)
		}
		t.Cleanup(func() { _ = s.Close() })
	}
	port := l.Addr().(*net.TCPAddr).Port
	a, raw := ask(t, "explain", fmt.Sprintf(`{"port":%d}`, port))
	if strings.Contains(raw.Text, "no answer within") {
		t.Skip("sockstat is too slow here: this machine is busy")
	}
	if len(a.Report) > maxReport || !strings.Contains(a.Advice, "The report was too long") {
		t.Errorf("%d bytes, advice %q", len(a.Report), a.Advice)
	}
	if !strings.HasPrefix(a.Outcome, "found") || !strings.Contains(raw.Text, `"State":"LISTEN"`) {
		t.Errorf("the listening socket should be kept: %.300s", raw.Text)
	}
}

// Each answer shows the system as it is, not as an earlier answer read it: an
// app asks again right after stopping something.
func TestMCPAnswersAreFresh(t *testing.T) {
	bySelf := fmt.Sprintf(`{"pid":%d}`, os.Getpid())
	listen := func() (l net.Listener, byPort, listed string) {
		l, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		port := l.Addr().(*net.TCPAddr).Port
		return l, fmt.Sprintf(`{"port":%d}`, port), fmt.Sprintf(`"Port":%d,`, port)
	}
	explained := func(byPort, listed string) {
		t.Helper()
		if _, raw := ask(t, "explain", bySelf); !strings.Contains(raw.Text, listed) {
			t.Error("the open socket isn't in the process's report")
		}
		if a, raw := ask(t, "explain", byPort); !strings.HasPrefix(a.Outcome, "found") {
			t.Errorf("the open port should be found: %.400s", raw.Text)
		}
	}
	gone := func(byPort, listed string) {
		t.Helper()
		if _, raw := ask(t, "explain", bySelf); strings.Contains(raw.Text, listed) {
			t.Error("the closed socket is still in the process's report")
		}
		want := outcomeNotFound
		if socketTableHidden() {
			want = outcomeNoAccess // macOS hides others' sockets from what an ad-hoc-signed app starts
		}
		if a, raw := ask(t, "explain", byPort); a.Outcome != want {
			t.Errorf("the closed port should not be found: %.400s", raw.Text)
		}
	}

	first, byPort, listed := listen()
	explained(byPort, listed)
	if err := first.Close(); err != nil {
		t.Fatal(err)
	}
	gone(byPort, listed)

	// A list reads in a run, where what was read stays fresh at any age.
	ask(t, "list", `{"listening":true}`)
	second, byPort, listed := listen()
	t.Cleanup(func() { _ = second.Close() })
	explained(byPort, listed)
}

// The real binary, over its input and output, as an app runs it.
func TestMCPAndSkillCommands(t *testing.T) {
	if testing.Short() {
		t.Skip("builds the witr binary; skipped under -short")
	}
	bin := buildWitr(t)
	pid, secret := sleeper(t)

	cmd := exec.Command(bin, "mcp")
	cmd.Stdin = strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-11-25","capabilities":{},"clientInfo":{"name":"t","version":"1"}}}
{"jsonrpc":"2.0","method":"notifications/initialized"}
{"jsonrpc":"2.0","id":2,"method":"tools/list"}
{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"explain","arguments":{"pid":` + pid + `}}}
{"jsonrpc":"2.0","id":4,"method":"tools/call","params":{"name":"list","arguments":{"view":"full","pid":[` + pid + `]}}}
{"jsonrpc":"2.0","id":5,"method":"tools/call","params":{"name":"down","arguments":{"since":"1s"}}}
`)
	var stderr strings.Builder
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil || stderr.Len() > 0 {
		t.Fatalf("witr mcp: %v, stderr %q", err, stderr.String())
	}
	lines := strings.Split(strings.TrimSuffix(string(out), "\n"), "\n")
	if len(lines) != 5 {
		t.Fatalf("want 5 answers, got %d:\n%.1000s", len(lines), out)
	}
	for i, l := range lines {
		var r struct {
			ID     int
			Result json.RawMessage
		}
		if err := json.Unmarshal([]byte(l), &r); err != nil || r.ID != i+1 || r.Result == nil {
			t.Errorf("answer %d: %v: %.300s", i+1, err, l)
		}
	}
	if !strings.Contains(lines[4], `\"Outcome\":\"listed\"`) || !strings.Contains(lines[4], `\"Down\":[`) {
		t.Errorf("what is down should be listed: %.300s", lines[4])
	}
	for _, l := range lines[2:4] {
		if !strings.Contains(l, `\"PID\":`+pid) || !strings.Contains(l, `\"Ancestry\"`) {
			t.Errorf("the process should be explained: %.300s", l)
		}
	}
	if strings.Contains(string(out), secret) {
		t.Error("an answer shows the process's environment")
	}

	out, err = exec.Command(bin, "skill").Output()
	if err != nil || string(out) != skill.Guide {
		t.Errorf("witr skill should print the guide byte for byte (%v, %d bytes, want %d)", err, len(out), len(skill.Guide))
	}
	for args, want := range map[string]int{
		"skill x": ExitInvalidInput, "skill --json": ExitInvalidInput, "mcp x": ExitInvalidInput, "mcp --port 80": ExitInvalidInput,
	} {
		if got := runExit(t, bin, strings.Fields(args)...); got != want {
			t.Errorf("witr %s: exit %d, want %d", args, got, want)
		}
	}
	// After --, they are names to look up, whatever this machine runs.
	for _, name := range []string{"all", "down", "skill", "mcp", "completion", "help"} {
		out, _ := exec.Command(bin, "--json", "--", name).Output()
		var got struct{ Target model.Target }
		if err := json.Unmarshal(out, &got); err != nil || got.Target != (model.Target{Type: model.TargetName, Value: name}) {
			t.Errorf("witr --json -- %s should look the name up: %v, %.200s", name, err, out)
		}
	}
}
