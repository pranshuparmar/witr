package app

import (
	"bytes"
	"encoding/json"
	"errors"
	"maps"
	"math/rand"
	"net"
	"os"
	"os/exec"
	"reflect"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/pranshuparmar/witr/internal/batch"
	"github.com/pranshuparmar/witr/internal/ending"
	"github.com/pranshuparmar/witr/internal/hint"
	"github.com/pranshuparmar/witr/internal/output"
	procpkg "github.com/pranshuparmar/witr/internal/proc"
	"github.com/pranshuparmar/witr/internal/target"
	"github.com/pranshuparmar/witr/pkg/model"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

// The tests that fail a lookup in this process ask no system for hints.
func init() {
	hintSystem = hint.System{
		Processes:  func() ([]target.Candidate, map[int]bool) { return nil, nil },
		Services:   func(func(string) bool) []target.Service { return nil },
		Idle:       func(func(string) bool) []string { return nil },
		PortUse:    func(int) string { return "" },
		Containers: func() []hint.Container { return nil },
		PathKind:   func(string) string { return "" },
		PortOf:     func(string) int { return 0 },
		IsHere:     func(string) bool { return false },
	}
	findFailed = func(string, bool, bool) ([]model.Ending, string) { return nil, "" }
}

// Every command that explains processes is one hints know, with its flags.
func TestCommandLine(t *testing.T) {
	t.Parallel()
	l := commandLine(allCmd)
	if l.Command != "all" || l.Commands[0].Name != "" {
		t.Fatalf("commandLine(all) = %+v", l)
	}
	noNames := map[string]bool{"": false, "all": false, "down": false, "mcp": true, "skill": true}
	for _, c := range l.Commands {
		if want, ok := noNames[c.Name]; !ok || c.NoNames != want {
			t.Errorf("command %q takes no names: %v, want %v (known: %v)", c.Name, c.NoNames, want, ok)
		}
		delete(noNames, c.Name)
		if len(c.Flags) == 0 || !c.NoNames && len(c.Flags) < 6 || c.Short == "" {
			t.Errorf("command %q: %d flags, short help %q", c.Name, len(c.Flags), c.Short)
		}
	}
	if len(noNames) > 0 {
		t.Errorf("hints don't know %v", noNames)
	}
}

// What ended under the very name that was asked for answers it, so only another
// way to read the words follows it. After one that has the name in part,
// whatever may have been meant does.
func TestHintsAfterEnding(t *testing.T) {
	oldEnding, oldSystem, oldArgs := findEnding, hintSystem, os.Args
	t.Cleanup(func() { findEnding, hintSystem, os.Args = oldEnding, oldSystem, oldArgs })
	hintSystem.PortUse = func(port int) string { return map[int]string{80: "nginx (pid 9) uses port 80"}[port] }
	hintSystem.Processes = func() ([]target.Candidate, map[int]bool) {
		return []target.Candidate{{PID: 9, Names: []string{"nginx"}}}, nil
	}
	const (
		alike = "\n\nDid you mean:\n  witr nginx    nginx (pid 9) is running\n"
		port  = "\n\nDid you mean:\n  witr --port 80    nginx (pid 9) uses port 80\n"
	)
	for _, tc := range []struct {
		name  string
		flags appFlags
		named bool
		cmd   *cobra.Command
		want  string
	}{
		{"ngnix", appFlags{}, true, rootCmd, ""},
		{"ngnix", appFlags{}, false, rootCmd, alike},
		{"80", appFlags{}, true, rootCmd, port},
		{"80", appFlags{}, false, rootCmd, port},
		{"ngnix", appFlags{short: true}, false, rootCmd, ""},
		{"80", appFlags{json: true}, true, rootCmd, `"Suggestions"`},
		{"ngnix", appFlags{json: true}, true, rootCmd, ""},
		// A command that nobody typed, and that stands for no line, has none.
		{"80", appFlags{json: true}, true, &cobra.Command{}, ""},
		{"ngnix", appFlags{}, false, &cobra.Command{}, ""},
	} {
		os.Args = []string{"witr", tc.name}
		findEnding = func(model.Target, bool) ending.Report {
			return ending.Report{Endings: []model.Ending{deadWeb()}, Named: tc.named}
		}
		var out bytes.Buffer
		var results []string
		tgt := model.Target{Type: model.TargetName, Value: tc.name}
		if ok, _ := explainEnding(tc.cmd, &out, tgt, "nothing", nil, tc.flags, false, &results); !ok {
			t.Errorf("witr %s: the ending isn't explained", tc.name)
		}
		got := out.String()
		has := strings.Contains(got, "Did you mean") || strings.Contains(got, "Suggestions")
		if !strings.Contains(got, "web.service") || has != (tc.want != "") || !strings.Contains(got, tc.want) {
			t.Errorf("witr %s %+v, called so %v:\n%s\nwant the ending, then %q", tc.name, tc.flags, tc.named, got, tc.want)
		}
	}
	// "port 80" asks for no service with "port" in its name, unless it's
	// called that.
	for _, named := range []bool{true, false} {
		os.Args = []string{"witr", "port", "80"}
		findEnding = func(model.Target, bool) ending.Report {
			return ending.Report{Endings: []model.Ending{deadWeb()}, Named: named}
		}
		var out bytes.Buffer
		var results []string
		if got, _ := explainEnding(rootCmd, &out, model.Target{Type: model.TargetName, Value: "port"}, "nothing", nil, appFlags{}, true, &results); got != named {
			t.Errorf("witr port 80, with something called port %v: explained %v:\n%s", named, got, out.String())
		}
	}
	// A slow container runtime isn't waited for again, and is named.
	runtimesWaited = 0
	findEnding = func(model.Target, bool) ending.Report {
		return ending.Report{Late: "podman didn't answer within 2s", Notes: []string{"podman was slow"}}
	}
	var none bytes.Buffer
	if ok, late := explainEnding(rootCmd, &none, model.Target{Type: model.TargetName, Value: "ngnix"}, "nothing", nil, appFlags{}, false, &[]string{}); ok || none.Len() > 0 ||
		late != "\n\npodman didn't answer within 2s, so containers that aren't running weren't looked at (witr --container waits longer)" || runtimesWaited != hintWait {
		t.Errorf("a slow runtime: explained %v, waited %v, %q", ok, runtimesWaited, late)
	}
	runtimesWaited = 0
	// That it isn't known whether a service runs is said beside "nothing",
	// other notes only with --json.
	unknown := "Whether ngnixd runs isn't known: only its pidfile says, which wasn't read (try sudo)"
	findEnding = func(model.Target, bool) ending.Report {
		return ending.Report{Late: "podman didn't answer within 2s", Notes: []string{"the journal is hidden", unknown}, Unsure: []string{unknown}}
	}
	for _, seen := range []map[string]bool{{}, {"podman didn't answer within 2s": true}} {
		ok, late := explainEnding(rootCmd, &none, model.Target{Type: model.TargetName, Value: "ngnix"}, "nothing", nil, appFlags{given: seen}, false, &[]string{})
		if ok || !strings.HasPrefix(late, "\n\n"+unknown) || strings.Contains(late, "journal") {
			t.Errorf("a service that may run: explained %v, %q", ok, late)
		}
	}
	runtimesWaited = 0
	// With nothing on record but what couldn't be read, JSON has every hint.
	os.Args = []string{"witr", "ngnix", "--json"}
	findEnding = func(model.Target, bool) ending.Report { return ending.Report{Notes: []string{"the journal is hidden"}} }
	var out bytes.Buffer
	var results []string
	if ok, _ := explainEnding(rootCmd, &out, model.Target{Type: model.TargetName, Value: "ngnix"}, "nothing", nil, appFlags{json: true}, false, &results); !ok || !strings.Contains(out.String(), `"nginx"`) {
		t.Errorf("only notes: %s", out.String())
	}
}

// Whatever was typed, a suggestion is a command line that witr can read, for
// the command that was meant, with the options that weren't the mistake.
func TestSuggestionsRun(t *testing.T) {
	t.Parallel()
	sys := hint.System{
		Processes: func() ([]target.Candidate, map[int]bool) {
			return []target.Candidate{
				{PID: 900, Names: []string{"nginx"}}, {PID: 901, Names: []string{"python3.12"}}, {PID: 902, Names: []string{"help"}},
				{PID: 903, Names: []string{"all"}}, {PID: 904, Names: []string{"-dashed"}}, {PID: 905, Names: []string{"my app"}},
			}, nil
		},
		PortUse:    func(port int) string { return map[int]string{5432: "in use", 900: "in use"}[port] },
		Containers: func() []hint.Container { return []hint.Container{{Name: "checkout"}} },
		PathKind:   func(path string) string { return map[string]string{"/etc/hosts": "file"}[path] },
		PortOf:     func(service string) int { return map[string]int{"http": 80}[service] },
		IsHere:     func(host string) bool { return host == "localhost" },
	}
	root := newTree()
	words := []string{"ngnix", "nginx", "5432", "900", ":5432", "pid", "port", "process", "al", "all", "hlep", "help", "chekcout", "checkout", "/etc/hosts", "-- dahsed", "--"}
	options := []string{
		"-s", "-x", "-t", "-sx", "--json", "--exact=false", "--pid 900", "--pid nginx,900", "-sp 900", "-p 900", "-p900", "-xo nginx", "--port http",
		"--port :5432", "-xo help", "-c chekcout", "--container=chekcout,all", "--since 1h", "-u root,all", "--summary", "--sort cpu", "--pid 900,nginx",
	}
	r := rand.New(rand.NewSource(1))
	tried := 0
	for range 40000 {
		var args []string
		for range 1 + r.Intn(5) {
			from := words
			if r.Intn(2) == 0 {
				from = options
			}
			args = append(args, strings.Fields(from[r.Intn(len(from))])...)
		}
		ran, given, targets, err := read(root, args)
		if err != nil || ran != "" && ran != "all" {
			continue // help and completion explain no process
		}
		l := hint.Line{Args: args, Commands: HintCommands(root), Several: ran == "" && len(targets) > 1}
		l.Command = ran
		for _, target := range targets {
			for _, s := range hint.Failed(l, target, sys) {
				tried++
				want := ran
				if strings.HasPrefix(s.Reason, "explain every") {
					want = "all"
				}
				got, kept, _, err := read(root, s.Args)
				if err != nil || got != want {
					t.Errorf("witr %q: for %s %s, witr %q runs %q, want %q (%v)", args, target.Type, target.Value, s.Args, got, want, err)
					continue
				}
				if !maps.Equal(kept, given) {
					t.Errorf("witr %q: for %s, witr %q has the options %v, want %v", args, target.Value, s.Args, kept, given)
				}
			}
		}
	}
	if tried < 5000 {
		t.Errorf("only %d suggestions were tried", tried)
	}
}

// newTree is witr's commands with their flags, for tests that read command
// lines without running them.
func newTree() *cobra.Command {
	root := &cobra.Command{Use: "witr", Args: cobra.ArbitraryArgs, Run: func(*cobra.Command, []string) {}}
	all := &cobra.Command{Use: "all", Args: cobra.ArbitraryArgs, Short: allCmd.Short, Run: func(*cobra.Command, []string) {}}
	root.AddCommand(all)
	for from, to := range map[*cobra.Command]*cobra.Command{rootCmd: root, allCmd: all} {
		from.Flags().VisitAll(func(f *pflag.Flag) {
			switch {
			case f.Name == "help" || f.Name == "version":
			case f.Value.Type() == "bool":
				to.Flags().BoolP(f.Name, f.Shorthand, false, "")
			case f.Value.Type() == "stringSlice":
				to.Flags().StringSliceP(f.Name, f.Shorthand, nil, "")
			default:
				to.Flags().StringP(f.Name, f.Shorthand, "", "")
			}
		})
	}
	root.InitDefaultHelpCmd()
	root.InitDefaultCompletionCmd()
	return root
}

// read is the command that args run, "" for witr itself, with its options and
// targets.
func read(root *cobra.Command, args []string) (command string, options map[string]string, targets []model.Target, err error) {
	cmd, rest, err := root.Find(args)
	if err != nil {
		return "", nil, nil, err
	}
	if cmd != root {
		command = cmd.Name()
	}
	flags := pflag.NewFlagSet("", pflag.ContinueOnError)
	cmd.Flags().VisitAll(func(f *pflag.Flag) {
		switch f.Value.Type() {
		case "bool":
			flags.BoolP(f.Name, f.Shorthand, false, "")
		case "stringSlice":
			flags.StringSliceP(f.Name, f.Shorthand, nil, "")
		default:
			flags.StringP(f.Name, f.Shorthand, "", "")
		}
	})
	if err := flags.Parse(rest); err != nil {
		return "", nil, nil, err
	}
	options = map[string]string{}
	flags.Visit(func(f *pflag.Flag) {
		switch typ := model.TargetType(f.Name); typ {
		case model.TargetPID, model.TargetPort, model.TargetFile, model.TargetContainer:
			values, _ := flags.GetStringSlice(f.Name)
			for _, v := range values {
				targets = append(targets, model.Target{Type: typ, Value: v})
			}
		default:
			options[f.Name] = f.Value.String()
		}
	})
	for _, name := range flags.Args() {
		targets = append(targets, model.Target{Type: model.TargetName, Value: name})
	}
	return command, options, targets, nil
}

func TestIsHere(t *testing.T) {
	t.Parallel()
	host, err := os.Hostname()
	if err != nil {
		t.Skip(err)
	}
	for h, want := range map[string]bool{
		"localhost": true, "LOCALHOST.": true, "app.localhost": true, "127.0.0.1": true, "127.8.8.8": true, "::1": true,
		"0.0.0.0": true, host: true, "example.com": false, "192.0.2.7": false, "2001:db8::1": false, "": false,
	} {
		if got := isHere(h); got != want {
			t.Errorf("isHere(%q) = %v, want %v", h, got, want)
		}
	}
	addrs, _ := net.InterfaceAddrs()
	for _, a := range addrs {
		if ip, ok := a.(*net.IPNet); ok && !isHere(ip.IP.String()) {
			t.Errorf("isHere(%s) is false for an address of this machine", ip.IP)
		}
	}
}

func TestInTime(t *testing.T) {
	t.Parallel()
	if got := inTime(func() int { return 7 }); got != 7 {
		t.Errorf("inTime = %d, want 7", got)
	}
	start := time.Now()
	stuck := make(chan struct{})
	defer close(stuck)
	if got := inTime(func() int { <-stuck; return 7 }); got != 0 || time.Since(start) > 5*time.Second {
		t.Errorf("inTime of a stuck runtime = %d after %v, want 0 after a second", got, time.Since(start))
	}
}

// A name that is shown as something it isn't can't be pasted.
func TestTypable(t *testing.T) {
	t.Parallel()
	for name, want := range map[string]bool{
		"nginx": true, "my app": true, "Caf\u00e9 (v2)": true, "-- -dashed": true,
		"a\tb": false, "a\nb": false, "a\x1b[31mb": false, "a\u202eb": false, "a\u200bb": false, "a\xffb": false,
		`quo"te`: runtime.GOOS != "windows",
	} {
		if got := len(typable([]model.Suggestion{{Args: []string{"--short", name}}})) == 1; got != want {
			t.Errorf("witr --short %q can be typed: %v, want %v", name, got, want)
		}
	}
}

// Two words that were meant as one option have the same suggestion, which text
// gives once, and JSON in the entry of each.
func TestSuggestedOnce(t *testing.T) {
	t.Parallel()
	hints := func(args ...string) (out []model.Suggestion) {
		for _, a := range args {
			out = append(out, model.Suggestion{Args: strings.Fields(a)})
		}
		return out
	}
	text := appFlags{given: map[string]bool{}}
	if got := text.once(hints("--port 80", "nginx")); len(got) != 2 {
		t.Errorf("the first target's: %v", got)
	}
	if got := text.once(hints("--port 80", "--port 81")); len(got) != 1 || got[0].Args[1] != "81" {
		t.Errorf("the second target's: %v, want only the new one", got)
	}
	for range 2 {
		if got := (appFlags{json: true, given: map[string]bool{}}).once(hints("--port 80")); len(got) != 1 {
			t.Errorf("JSON: %v", got)
		}
	}
}

// That a runtime was too slow is said for the first target that it matters to,
// whether it was found or not; in JSON for each.
func TestSlowRuntimeOnce(t *testing.T) {
	oldFind, oldWaited := findEnding, runtimesWaited
	t.Cleanup(func() { findEnding, runtimesWaited = oldFind, oldWaited })
	const slow = "podman didn't answer within 2s"
	findEnding = func(tgt model.Target, _ bool) ending.Report {
		r := ending.Report{Late: slow, Missing: slow, Notes: []string{"the journal is hidden", "Some containers weren't read: " + slow}}
		if tgt.Value == "web" {
			r.Endings, r.Named = []model.Ending{deadWeb()}, true
		}
		return r
	}
	for _, tt := range []struct {
		names string
		json  bool
		want  []bool // whether each says it
	}{
		{"aaa bbb web", false, []bool{true, false, false}},
		{"web aaa web", false, []bool{true, false, false}},
		{"web aaa web", true, []bool{true, true, true}},
	} {
		flags := appFlags{json: tt.json, given: map[string]bool{}}
		for i, name := range strings.Fields(tt.names) {
			var out bytes.Buffer
			var results []string
			_, late := explainEnding(&cobra.Command{}, &out, model.Target{Type: model.TargetName, Value: name}, "nothing", nil, flags, true, &results)
			got := out.String() + strings.Join(results, "") + late
			if strings.Contains(got, slow) != tt.want[i] {
				t.Errorf("%s, JSON %v: %s says %q", tt.names, tt.json, name, got)
			}
			if name == "web" && !strings.Contains(got, "the journal is hidden") {
				t.Errorf("%s: the other note is gone: %q", tt.names, got)
			}
		}
	}
}

// One that is too slow takes no suggestion away that another's containers give.
func TestSlowRuntimeKeepsSuggestions(t *testing.T) {
	oldListed, oldWaited := listedContainers, runtimesWaited
	t.Cleanup(func() {
		listedContainers, runtimesWaited = oldListed, oldWaited
		batch.Expire()
	})
	batch.Expire()
	runtimesWaited = hintWait
	listedContainers = func() (up, ended []*model.ContainerMatch) {
		return []*model.ContainerMatch{{Name: "checkout", Runtime: "docker", State: "running"}}, []*model.ContainerMatch{{Name: "orders-db", Runtime: "docker", State: "exited"}}
	}
	want := []hint.Container{{Name: "checkout", Runtime: "docker", State: "running"}, {Name: "orders-db", Runtime: "docker", State: "exited", Down: true}}
	if got := containers(); !slices.Equal(got, want) {
		t.Errorf("containers = %+v, want %+v", got, want)
	}
}

// While a runtime refuses witr, or doesn't answer, nobody can say that a
// container isn't there: the exit code says so, and what another runtime has of
// almost that name is still suggested.
func TestUnsureContainerKeepsSuggestions(t *testing.T) {
	oldListed, oldKnown, oldWaited, oldStopped, oldArgs, oldSystem := listedContainers, knownContainers, runtimesWaited, stoppedContainers, os.Args, hintSystem
	t.Cleanup(func() {
		listedContainers, knownContainers, runtimesWaited, stoppedContainers, os.Args, hintSystem = oldListed, oldKnown, oldWaited, oldStopped, oldArgs, oldSystem
		batch.Expire()
	})
	hintSystem.Containers = containers // the package's tests have none
	stoppedContainers = func(string, bool) []*model.ContainerMatch { return nil }
	listedContainers = func() (up, ended []*model.ContainerMatch) {
		return []*model.ContainerMatch{{Name: "checkout", Runtime: "podman", State: "running"}}, nil
	}
	knownContainers = listedContainers
	os.Args = []string{"witr", "--container", "chekcout"}
	tgt := model.Target{Type: model.TargetContainer, Value: "chekcout"}
	for want, rerr := range map[int]error{
		ExitPermission:    &procpkg.RuntimeDeniedError{Runtimes: []string{"docker"}},
		ExitInternalError: &procpkg.RuntimeTimeoutError{Runtimes: []string{"docker"}},
	} {
		batch.Expire()
		runtimesWaited = 0
		var out, errOut bytes.Buffer
		rootCmd.SetErr(&errOut)
		code := handleResolveError(rootCmd, &out, output.NewPrinter(&out), tgt, noContainerError(tgt.Value, false, rerr), appFlags{}, false, nil)
		rootCmd.SetErr(nil)
		if got := errOut.String(); code != want || !strings.Contains(got, "can't tell whether a container matches") || !strings.Contains(got, "witr --container checkout") {
			t.Errorf("exit %d, want %d:\n%s", code, want, got)
		}
	}
	// Of anything else that witr may not see, a suggestion would be a guess.
	if got := suggestions(rootCmd, model.Target{Type: model.TargetName, Value: "chekcout"}, ExitPermission, false); got != nil {
		t.Errorf("a name out of sight: %v", got)
	}
}

// The runtime that was too slow is named in a paragraph of its own, above the
// processes that only mention the name too.
func TestSlowRuntimeWithMentions(t *testing.T) {
	oldFind, oldWaited := findEnding, runtimesWaited
	t.Cleanup(func() { findEnding, runtimesWaited = oldFind, oldWaited })
	findEnding = func(model.Target, bool) ending.Report {
		return ending.Report{Late: "podman didn't answer within 2s", Missing: "podman didn't answer within 2s"}
	}
	for _, multi := range []bool{false, true} {
		cmd := &cobra.Command{}
		var out, errOut bytes.Buffer
		cmd.SetErr(&errOut)
		tgt := model.Target{Type: model.TargetName, Value: "nosuch"}
		code := reportMentions(cmd, &out, output.NewPrinter(&out), tgt, []target.Found{{PID: os.Getpid()}}, appFlags{}, multi, nil)
		got := out.String() + errOut.String()
		if code != ExitNotFound || !strings.Contains(got, "\"nosuch\"\n\npodman didn't answer within 2s, so ") || !strings.Contains(got, "waits longer)\n\n1 process mentions it") {
			t.Errorf("several targets %v: exit %d,\n%s", multi, code, got)
		}
	}
}

// Not a test: a process for TestHints that has a number as its argument.
func TestHintHelper(t *testing.T) {
	if os.Getenv("WITR_TEST_HINT_HELPER") == "1" {
		time.Sleep(time.Minute)
	}
}

// Hints with the real witr and this machine: the text, the JSON and the exit
// codes, which stay what they were.
func TestHints(t *testing.T) {
	if testing.Short() {
		t.Skip("builds the witr binary; skipped under -short")
	}
	bin := buildWitr(t)
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	port := strconv.Itoa(ln.Addr().(*net.TCPAddr).Port)
	file := t.TempDir() + "/witr hint.txt"
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	quoted := "'" + file + "'"
	if runtime.GOOS == "windows" {
		quoted = `"` + file + `"`
	}
	self := strconv.Itoa(os.Getpid())
	run := func(args ...string) (stdout, stderr string, code int) {
		var out, errOut strings.Builder
		cmd := exec.Command(bin, args...)
		cmd.Stdout, cmd.Stderr = &out, &errOut
		err := cmd.Run()
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			code = exitErr.ExitCode()
		} else if err != nil {
			t.Fatal(err)
		}
		return out.String(), errOut.String(), code
	}
	for _, tc := range []struct {
		args []string
		want string
		code int
	}{
		{[]string{"--prot", port, "--json"}, "\n  witr --port " + port + " --json\n", ExitInvalidInput},
		{[]string{"--summary"}, "\n  witr all --summary\n", ExitInvalidInput},
		{[]string{"down", "--port", port}, "\n  witr --port " + port + "\n", ExitInvalidInput},
		{[]string{"mcp", "-x"}, "\n  witr -x -- mcp    a process called mcp\n", ExitInvalidInput},
		{[]string{"all", "--interactive"}, "\n  witr --interactive\n", ExitInvalidInput},
		{[]string{"localhost:" + port}, "\n  witr --port " + port + "    ", ExitNotFound},
		{[]string{"--pid", ":" + port}, "", ExitInvalidInput},
		{[]string{"--port", ":" + port}, "\n  witr --port " + port + "    ", ExitInvalidInput},
		{[]string{"all", "--port", ":" + port, "--short"}, "\n  witr all --port " + port + " --short    ", ExitInvalidInput},
		{[]string{file}, "\n  witr --file " + quoted + "    that file exists\n", ExitNotFound},
		{[]string{"-port", port}, "\n  witr --port " + port + "\n", 0},
		{[]string{"-i", "--port", ":" + port}, "\n  witr -i --port " + port + "    ", ExitInvalidInput},
		{[]string{"all", "--source", "systmd"}, "did you mean systemd?", ExitInvalidInput},
		{[]string{"--pid", "2147483646"}, "", ExitNotFound},
	} {
		out, errOut, code := run(tc.args...)
		if all := out + errOut; tc.want == "" && strings.Contains(all, "Did you mean") || !strings.Contains(all, tc.want) {
			t.Errorf("witr %q: %q, want it to have %q", tc.args, all, tc.want)
		}
		if tc.code != 0 && code != tc.code {
			t.Errorf("witr %q: exit %d, want %d", tc.args, code, tc.code)
		}
	}
	// A port this user's process holds is named with it, where the system
	// tells who holds a port.
	if out, errOut, _ := run("localhost:" + port); runtime.GOOS != "windows" && !strings.Contains(errOut, "(pid "+self+") uses port "+port) {
		t.Errorf("witr localhost:%s: %q %q, want pid %s named", port, out, errOut, self)
	}

	// Who only has the number as an argument is explained, and then the port.
	program, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	helper := exec.Command(program, "-test.run=^TestHintHelper$", port)
	helper.Env = append(os.Environ(), "WITR_TEST_HINT_HELPER=1")
	if err := helper.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = helper.Process.Kill(); _ = helper.Wait() }()
	meant := "\nDid you mean:\n  witr --port " + port + "    "
	out, errOut, _ := run(port)
	for i := 0; i < 20 && !strings.Contains(out, "\nMatched "); i++ { // it is still starting
		time.Sleep(100 * time.Millisecond)
		out, errOut, _ = run(port)
	}
	if !strings.Contains(out, "\nMatched ") || !strings.Contains(out, meant) {
		t.Errorf("witr %s: %q %q, want the process with that argument, then %q", port, out, errOut, meant)
	}
	if out, _, _ := run("port", port); strings.Count(out, "\n  witr --port "+port) != 1 {
		t.Errorf("witr port %s: %q, want the port suggested once", port, out)
	}
	if out, _, _ := run(port, "--short"); strings.Contains(out, "Did you mean") {
		t.Errorf("witr %s --short: %q", port, out)
	}
	var report model.Result
	if out, _, _ := run(port, "--json"); json.Unmarshal([]byte(out), &report) != nil || report.MatchedBy != "argument" ||
		len(report.Suggestions) != 1 || !reflect.DeepEqual(report.Suggestions[0].Args, []string{"--port", port, "--json"}) {
		t.Errorf("witr %s --json: %q, want the port suggested", port, out)
	}

	var entry struct{ Suggestions []model.Suggestion }
	want := []string{"--port", port, "--json"}
	if out, _, _ := run("localhost:"+port, "--json"); json.Unmarshal([]byte(out), &entry) != nil || len(entry.Suggestions) != 1 ||
		!reflect.DeepEqual(entry.Suggestions[0].Args, want) || entry.Suggestions[0].Reason == "" {
		t.Errorf("witr localhost:%s --json = %q, want a suggestion of %q", port, out, want)
	}
	var doc model.Snapshot
	for _, tc := range []struct {
		args, want []string
	}{
		{[]string{"all", "--json", "localhost:" + port}, []string{"all", "--json", "--port", port}},
		{[]string{"all", "--json", "--port", ":" + port}, []string{"all", "--json", "--port", port}},
		{[]string{"all", "--json", "--listenin"}, []string{"all", "--json", "--listening"}},
	} {
		doc = model.Snapshot{}
		out, _, _ := run(tc.args...)
		if json.Unmarshal([]byte(out), &doc) != nil || len(doc.Errors) != 1 || len(doc.Errors[0].Suggestions) != 1 ||
			!reflect.DeepEqual(doc.Errors[0].Suggestions[0].Args, tc.want) || strings.Contains(doc.Errors[0].Error, "mean") {
			t.Errorf("witr %q = %q, want a suggestion of %q", tc.args, out, tc.want)
		}
	}
}

// cobra adds --version only to the command that runs, and witr has it.
func TestHintCommandsHaveVersion(t *testing.T) {
	root := Root()
	for _, c := range HintCommands(root) {
		has := slices.ContainsFunc(c.Flags, func(f hint.Flag) bool { return f.Name == "version" })
		if has != (c.Name == "") {
			t.Errorf("%q has --version: %v", c.Name, has)
		}
	}
}
