package app

import (
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"

	procpkg "github.com/pranshuparmar/witr/internal/proc"
	"github.com/pranshuparmar/witr/internal/schema"
	"github.com/pranshuparmar/witr/pkg/model"
)

// noSuchName is a name that no process has. It differs from run to run: the
// name is on the command line of the witr that looks for it, where a run of
// these tests beside this one would find it.
func noSuchName() string { return fmt.Sprintf("witr-no-such-%d-process", os.Getpid()) }

// buildWitr compiles the real witr binary, once for all tests, so the process
// exit codes can be characterized end to end (Execute -> runApp -> os.Exit).
// The exit-code contract drives scripting and CI integrations, so it's asserted
// against the actual binary rather than internal helpers. The tests share the
// file: they only run it. TestMain removes it.
func buildWitr(t *testing.T) string {
	t.Helper()
	bin, err := builtWitr()
	if err != nil {
		t.Fatal(err)
	}
	return bin
}

// builtWitrDir is the folder of the built witr, or empty while no test needed
// it.
var builtWitrDir string

var builtWitr = sync.OnceValues(func() (string, error) {
	gomod, err := exec.Command("go", "env", "GOMOD").Output()
	if err != nil {
		return "", fmt.Errorf("go env GOMOD: %w", err)
	}
	if builtWitrDir, err = os.MkdirTemp("", "witr-test-"); err != nil {
		return "", err
	}
	bin := filepath.Join(builtWitrDir, "witr")
	if runtime.GOOS == "windows" {
		bin += ".exe"
	}
	build := exec.Command("go", "build", "-o", bin, "./cmd/witr")
	build.Dir = filepath.Dir(strings.TrimSpace(string(gomod)))
	if out, err := build.CombinedOutput(); err != nil {
		return "", fmt.Errorf("build witr: %w\n%s", err, out)
	}
	return bin, nil
})

func runExit(t *testing.T, bin string, args ...string) int {
	t.Helper()
	err := exec.Command(bin, args...).Run()
	if err == nil {
		return 0
	}
	if ee, ok := err.(*exec.ExitError); ok {
		return ee.ExitCode()
	}
	t.Fatalf("run witr %v: %v", args, err)
	return -1
}

func TestJSONFailureIsJSON(t *testing.T) {
	if testing.Short() {
		t.Skip("builds the witr binary; skipped under -short")
	}
	bin := buildWitr(t)

	out, err := exec.Command(bin, "--pid", "2147483646", "--json").Output()
	ee, ok := err.(*exec.ExitError)
	if !ok || ee.ExitCode() != ExitNotFound {
		t.Fatalf("exit = %v, want %d", err, ExitNotFound)
	}
	var entry struct {
		Target model.Target
		Error  string
	}
	if err := json.Unmarshal(out, &entry); err != nil || entry.Error == "" || entry.Target.Value != "2147483646" {
		t.Errorf("stdout should be a {Target, Error} JSON entry, got %q (%v)", out, err)
	}
}

// Cobra knows --version only once it has found the command, so the word after
// it is no command yet: witr --version all prints the version.
func TestVersion(t *testing.T) {
	if testing.Short() {
		t.Skip("builds the witr binary; skipped under -short")
	}
	bin := buildWitr(t)
	const line = `^witr v\S+ \(commit .+, built .+\)\n$`
	const noOutput = `^$`
	for _, tc := range []struct {
		args string
		want string
		code int
	}{
		{"--version", line, ExitOK},
		{"-v", line, ExitOK},
		{"-v --json", line, ExitOK},
		{"-sv --pid 1", line, ExitOK},
		{"-i --version", line, ExitOK},
		{"--version all", line, ExitOK},
		{"-v down", line, ExitOK},
		{"-v --help", `^(?s:.+)\nUsage:\n`, ExitOK},
		{"-v --no-such-flag", noOutput, ExitInvalidInput},
		{"all --version", noOutput, ExitInvalidInput},
		{"down -v", noOutput, ExitInvalidInput},
	} {
		out, err := exec.Command(bin, strings.Fields(tc.args)...).Output()
		code := 0
		if ee := (*exec.ExitError)(nil); errors.As(err, &ee) {
			code = ee.ExitCode()
		} else if err != nil {
			t.Fatal(err)
		}
		if code != tc.code || !regexp.MustCompile(tc.want).Match(out) {
			t.Errorf("witr %s: exit %d, want %d, output %.200q, want %s", tc.args, code, tc.code, out, tc.want)
		}
	}
}

func TestAllSourceCompletion(t *testing.T) {
	if testing.Short() {
		t.Skip("builds the witr binary; skipped under -short")
	}
	out, err := exec.Command(buildWitr(t), "__complete", "all", "--source", "").Output()
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"systemd\n", "windows_service\n", "unknown\n", ":4\n"} {
		if !strings.Contains(string(out), want) {
			t.Errorf("completion of --source lacks %q:\n%s", want, out)
		}
	}
}

// witr all --json prints one wrapper document, even when a filter matches
// nothing.
func TestAllJSON(t *testing.T) {
	if testing.Short() {
		t.Skip("builds the witr binary; skipped under -short")
	}
	bin := buildWitr(t)

	out, err := exec.Command(bin, "all", "--json").Output()
	if err != nil {
		t.Fatalf("witr all --json: %v", err)
	}
	var snap struct {
		Hostname  string
		Total     int
		Processes []model.Result
		Errors    []model.SnapshotError
	}
	if err := json.Unmarshal(out, &snap); err != nil {
		t.Fatalf("stdout should be one JSON document: %v", err)
	}
	if snap.Total == 0 || len(snap.Processes) == 0 || snap.Processes[0].Process.PID == 0 {
		t.Errorf("expected every process explained, got total %d and %d processes", snap.Total, len(snap.Processes))
	}

	out, _ = exec.Command(bin, "all", noSuchName(), "--json").Output()
	if err := json.Unmarshal(out, &snap); err != nil || len(snap.Processes) != 0 || len(snap.Errors) != 1 {
		t.Errorf("a name that matches nothing should still print the wrapper with its error, got %q (%v)", out, err)
	}

	// A bad value is a usage error, but with --json stdout is still the
	// wrapper, naming the target when the value was one.
	for _, tc := range []struct {
		args   []string
		target *model.Target
		error  string
	}{
		{[]string{"--pid", "x"}, &model.Target{Type: model.TargetPID, Value: "x"}, `invalid pid "x": must be a positive integer`},
		{[]string{"--port", "70000", "--summary"}, &model.Target{Type: model.TargetPort, Value: "70000"}, `invalid port "70000": must be between 1 and 65535`},
		{[]string{"--since", "yesterday", "--short"}, nil, `invalid --since "yesterday": use a duration (90m, 1h, 2d) or a time (2026-11-29 10:00)`},
	} {
		cmd := exec.Command(bin, append([]string{"all", "--json"}, tc.args...)...)
		var stderr strings.Builder
		cmd.Stderr = &stderr
		out, err := cmd.Output()
		var exitErr *exec.ExitError
		if !errors.As(err, &exitErr) || exitErr.ExitCode() != ExitInvalidInput {
			t.Errorf("%v: want exit %d, got %v", tc.args, ExitInvalidInput, err)
		}
		var failed struct {
			Total  int
			Errors []model.SnapshotError
		}
		want := []model.SnapshotError{{Target: tc.target, Error: tc.error}}
		if err := json.Unmarshal(out, &failed); err != nil || failed.Total != 0 || !reflect.DeepEqual(failed.Errors, want) {
			t.Errorf("%v: stdout = %q (%v), want the wrapper with %+v", tc.args, out, err, want)
		}
		if stderr.Len() != 0 {
			t.Errorf("%v: nothing should go to stderr with --json, got %q", tc.args, stderr.String())
		}
	}
}

// What witr prints with --json on this system follows the schemas on the
// project's site, with every field in them. The test starts its own server and
// child, so there is a port, a file and a chain to look up.
func TestJSONFollowsSchema(t *testing.T) {
	if testing.Short() {
		t.Skip("builds the witr binary; skipped under -short")
	}
	set, err := schema.Load("../..")
	if err != nil {
		t.Fatal(err)
	}
	bin := buildWitr(t)
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { l.Close() }) // after the parallel runs below, which a defer isn't
	file, err := os.Create(filepath.Join(t.TempDir(), "held"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { file.Close() })
	pid, port := strconv.Itoa(os.Getpid()), strconv.Itoa(l.Addr().(*net.TCPAddr).Port)

	for _, args := range [][]string{
		{"--pid", pid},
		{"--pid", pid, "--verbose"},
		{"--pid", pid, "--short"},
		{"--pid", pid, "--tree"},
		{"--pid", pid, "--warnings"},
		{"--pid", pid, "--env"},
		{"--port", port, "--verbose"},
		{"--file", file.Name()},
		{"--pid", "1", "--verbose"},
		{noSuchName()},
		{"--port", "70000"},
		{"--container", "witr-no-such-container"},
		{"--pid", pid, "--port", port, noSuchName()},
		{"--pid", pid, "--port", port, "--short"},
		{"all", "--verbose"},
		{"all", "--short"},
		{"all", "--tree"},
		{"all", "--warnings"},
		{"all", "--env"},
		{"all", "--summary"},
		{"all", "--summary", "--tree"},
		{"all", "--pid", pid, "--port", port, "--listening", "--since", "1d"},
		{"all", noSuchName(), "--short"},
		{"all", "--since", "yesterday"},
		{"all", "--listening"},
		{"all", "--listening", "--summary", "--tree"},
		{"down"},
		{"down", "--since", "30d"},
	} {
		name := strings.NewReplacer(pid, "self", port, "own", file.Name(), "own").Replace(strings.Join(args, " "))
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			out, err := exec.Command(bin, append(args, "--json")...).Output()
			var exit *exec.ExitError
			if err != nil && !errors.As(err, &exit) {
				t.Fatal(err)
			}
			problems := set.Check(out)
			for _, p := range problems[:min(len(problems), 10)] {
				t.Error(p)
			}
		})
	}
}

func TestExitCodes(t *testing.T) {
	if testing.Short() {
		t.Skip("builds the witr binary; skipped under -short")
	}
	bin := buildWitr(t)

	// PID 2147483646 is far above any real PID on Linux/macOS/Windows, so the
	// "not found" path is deterministic on CI runners.
	const ghostPID = "2147483646"

	tests := []struct {
		name string
		args []string
		want int
	}{
		{"invalid pid (non-numeric)", []string{"--pid", "notanumber"}, ExitInvalidInput},
		{"invalid pid (zero)", []string{"--pid", "0"}, ExitInvalidInput},
		{"invalid port (out of range)", []string{"--port", "70000"}, ExitInvalidInput},
		{"unknown flag", []string{"--no-such-flag"}, ExitInvalidInput},
		{"flag missing its value", []string{"--pid"}, ExitInvalidInput},
		{"no target without a terminal", []string{"--no-color"}, ExitInvalidInput},
		{"output mode without a target", []string{"--json"}, ExitInvalidInput},
		{"interactive without a terminal", []string{"-i", "--pid", "1"}, ExitInvalidInput},
		{"not found (ghost pid)", []string{"--pid", ghostPID}, ExitNotFound},
		{"not found with --env", []string{"--pid", ghostPID, "--env"}, ExitNotFound},
		{"no such container", []string{"--container", "witr-no-such-container"}, ExitNotFound},
		{"no such container with --env", []string{"--container", "witr-no-such-container", "--env"}, ExitNotFound},
		// A value that holds the words of another failure is still not found.
		{"no such name, holding a permission error's words", []string{noSuchName() + " permission denied"}, ExitNotFound},
		{"no such container, holding a permission error's words", []string{"--container", "witr-no-such permission denied"}, ExitNotFound},
		{"all: no such name, holding a permission error's words", []string{"all", noSuchName() + " permission denied", "--short"}, ExitNotFound},
		{"combined short flags", []string{"-sp", ghostPID}, ExitNotFound},
		{"attached short flag value", []string{"-p" + ghostPID}, ExitNotFound},
		// Multi-target exit code is the highest severity among targets, not the
		// first or last — assert with both orderings of a not-found(2) and an
		// invalid(4) target.
		{"multi: not-found then invalid", []string{"--pid", ghostPID, "--port", "70000"}, ExitInvalidInput},
		{"multi: invalid then not-found", []string{"--port", "70000", "--pid", ghostPID}, ExitInvalidInput},
		{"both color flags", []string{"--pid", ghostPID, "--no-color", "--force-color"}, ExitInvalidInput},
		{"all: both color flags", []string{"all", "--no-color", "--force-color"}, ExitInvalidInput},
		{"all: every process", []string{"all", "--summary", "--no-color"}, ExitOK},
		{"all: filters that leave nothing", []string{"all", "--user", "witr-no-such-user", "--short"}, ExitOK},
		{"all: name that matches nothing", []string{"all", noSuchName(), "--short"}, ExitNotFound},
		{"all: ghost pid", []string{"all", "--pid", ghostPID, "--json"}, ExitNotFound},
		{"all: unknown source", []string{"all", "--source", "nope"}, ExitInvalidInput},
		{"all: unreadable since", []string{"all", "--since", "yesterday"}, ExitInvalidInput},
		{"all: invalid port", []string{"all", "--port", "70000"}, ExitInvalidInput},
		{"all: a flag it doesn't take", []string{"all", "-i"}, ExitInvalidInput},
		// Cobra's own commands: help text where a script expects a result is
		// a usage error.
		{"completion without a shell", []string{"completion"}, ExitInvalidInput},
		{"completion for a shell it doesn't know", []string{"completion", "tcsh"}, ExitInvalidInput},
		{"completion for bash", []string{"completion", "bash"}, ExitOK},
		{"help on an unknown topic", []string{"help", "nosuch"}, ExitInvalidInput},
		{"help on witr all", []string{"help", "all"}, ExitOK},
	}

	// A runtime here that refuses this user leaves a container lookup that
	// finds nothing without an answer.
	noContainer := []int{ExitNotFound}
	_, err := procpkg.ListAllContainers()
	if runtimeDenied(err) {
		noContainer = []int{ExitPermission}
	} else if err != nil {
		// A busy machine: it ran out of time here and may not in witr.
		noContainer = []int{ExitNotFound, ExitPermission, ExitInternalError}
	}

	for _, tc := range tests {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			want := []int{tc.want}
			if slices.Contains(tc.args, "--container") && tc.want == ExitNotFound {
				want = noContainer
			}
			if got := runExit(t, bin, tc.args...); !slices.Contains(want, got) {
				t.Errorf("witr %v exit = %d, want %d", tc.args, got, want)
			}
		})
	}
}

// An output mode with nothing to explain is a usage error, in a terminal or
// not; only a bare `witr` (or one with display modifiers) opens the TUI.
func TestOutputModeNeedsATarget(t *testing.T) {
	if testing.Short() {
		t.Skip("builds the witr binary; skipped under -short")
	}
	bin := buildWitr(t)

	tests := []struct {
		args []string
		want string
	}{
		{[]string{"--short"}, "must specify"},
		{[]string{"--tree"}, "must specify"},
		{[]string{"--json"}, "must specify"},
		{[]string{"--warnings"}, "must specify"},
		{[]string{"--verbose"}, "must specify"},
		{[]string{"--env"}, "must specify"},
		{[]string{}, "interactive mode needs a terminal"},
		{[]string{"--no-color"}, "interactive mode needs a terminal"},
	}
	for _, tc := range tests {
		out, err := exec.Command(bin, tc.args...).CombinedOutput()
		ee, ok := err.(*exec.ExitError)
		if !ok || ee.ExitCode() != ExitInvalidInput {
			t.Errorf("witr %v: exit = %v, want %d", tc.args, err, ExitInvalidInput)
		}
		if !strings.Contains(string(out), tc.want) {
			t.Errorf("witr %v: output %q, want it to mention %q", tc.args, out, tc.want)
		}
	}
}

// An environment witr can't read is a permission error, not an empty one.
func TestEnvUnreadableIsPermissionDenied(t *testing.T) {
	if testing.Short() {
		t.Skip("builds the witr binary; skipped under -short")
	}
	if runtime.GOOS == "windows" || os.Geteuid() == 0 {
		t.Skip("needs a process whose environment this user can't read: PID 1, without root")
	}
	if uid, ok := pid1UID(); !ok || uid == os.Geteuid() {
		t.Skip("PID 1 is this user's own (a build sandbox), or its owner can't be told")
	}
	out, err := exec.Command(buildWitr(t), "--pid", "1", "--env", "--json").Output()
	var exitErr *exec.ExitError
	if !errors.As(err, &exitErr) || exitErr.ExitCode() != ExitPermission {
		t.Errorf("want exit %d, got %v", ExitPermission, err)
	}
	var res struct{ Error string }
	if err := json.Unmarshal(out, &res); err != nil || res.Error != "can't read the environment of process 1 (insufficient permissions)" {
		t.Errorf("stdout = %q (%v)", out, err)
	}
}

// A file nothing visible holds: a missing path is not found; another user's
// file may be held by a process hidden from this user, so it's a permission
// problem with a sudo hint.
func TestFileLookupErrors(t *testing.T) {
	if testing.Short() {
		t.Skip("builds the witr binary; skipped under -short")
	}
	bin := buildWitr(t)
	missing := filepath.Join(t.TempDir(), "no-such-file")
	// A path that holds the words of other failures is still not found.
	wordy := filepath.Join(t.TempDir(), "permission denied", "not supported on")
	cases := []struct {
		path  string
		code  int
		error string
	}{
		{missing, ExitNotFound, "file " + missing + " does not exist"},
		{wordy, ExitNotFound, "file " + wordy + " does not exist"},
	}
	// Another user's file: one of root's that no program has open while the
	// tests run, as any that looks up a user's name has /etc/passwd.
	for _, path := range []string{"/etc/fstab", "/etc/ttys"} {
		if uid, ok := fileUID(path); ok && uid == 0 && os.Geteuid() != 0 {
			cases = append(cases, struct {
				path  string
				code  int
				error string
			}{path, ExitPermission, "no visible process holds file: " + path + "; it belongs to root (try sudo)"})
			break
		}
	}
	for _, tc := range cases {
		// --env looks the file up as the main command does.
		for _, sub := range [][]string{{"--file", tc.path, "--json"}, {"--file", tc.path, "--env", "--json"}, {"all", "--file", tc.path, "--json"}} {
			out, err := exec.Command(bin, sub...).Output()
			var exitErr *exec.ExitError
			if !errors.As(err, &exitErr) || exitErr.ExitCode() != tc.code {
				t.Errorf("witr %v: exit %v, want %d", sub, err, tc.code)
			}
			if !strings.Contains(string(out), strconvQuote(tc.error)) {
				if slices.Contains(sub, "--env") {
					out = nil // it could hold an environment
				}
				t.Errorf("witr %v: output %s lacks %q", sub, out, tc.error)
			}
		}
	}
}

// strconvQuote is s as it appears in JSON output.
func strconvQuote(s string) string {
	b, _ := json.Marshal(s)
	return string(b)
}

// Output that can't be written (a full disk) is a failure, not a success with
// nothing printed. A closed stdout can't be told apart: Go reopens it on
// /dev/null before witr runs.
func TestUnwritableStdout(t *testing.T) {
	if testing.Short() {
		t.Skip("builds the witr binary; skipped under -short")
	}
	if _, err := os.Stat("/dev/full"); err != nil {
		t.Skip("needs /dev/full")
	}
	bin := buildWitr(t)
	for _, args := range []string{"--pid " + strconv.Itoa(os.Getpid()) + " --short", "all --summary", "all --short --json"} {
		cmd := exec.Command("sh", "-c", bin+" "+args+" >/dev/full")
		var stderr strings.Builder
		cmd.Stderr = &stderr
		err := cmd.Run()
		var exitErr *exec.ExitError
		if !errors.As(err, &exitErr) || exitErr.ExitCode() != ExitInternalError {
			t.Errorf("witr %s >/dev/full: exit %v, want %d", args, err, ExitInternalError)
		}
		if !strings.HasPrefix(stderr.String(), "witr: can't write the output") {
			t.Errorf("witr %s >/dev/full: stderr %q", args, stderr.String())
		}
	}
}

// Every shell's completion script goes out through witr's output, so one that
// can't be written exits 5, as any output does, not 4. Stdout here is a file
// opened only for reading.
func TestUnwritableCompletionScript(t *testing.T) {
	if testing.Short() {
		t.Skip("builds the witr binary; skipped under -short")
	}
	if runtime.GOOS == "windows" {
		t.Skip("a read-only stdout is checked on Unix")
	}
	bin := buildWitr(t)
	readOnly := filepath.Join(t.TempDir(), "read-only")
	if err := os.WriteFile(readOnly, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	for _, shell := range []string{"bash", "zsh", "fish", "powershell"} {
		stdout, err := os.Open(readOnly)
		if err != nil {
			t.Fatal(err)
		}
		cmd := exec.Command(bin, "completion", shell)
		var stderr strings.Builder
		cmd.Stdout, cmd.Stderr = stdout, &stderr
		err = cmd.Run()
		stdout.Close()
		var exitErr *exec.ExitError
		if !errors.As(err, &exitErr) || exitErr.ExitCode() != ExitInternalError || !strings.Contains(stderr.String(), "witr: can't write the output") {
			t.Errorf("witr completion %s to a read-only stdout: exit %v, stderr %q; want exit %d", shell, err, stderr.String(), ExitInternalError)
		}
	}
}

// A command line witr all can't parse (an unknown flag, a flag missing its
// value) is a usage error before the run starts; with --json among the
// arguments stdout is still the snapshot document, with the error in Errors,
// in the view the flags ask for. The message stays on stderr.
func TestAllJSONFlagErrors(t *testing.T) {
	if testing.Short() {
		t.Skip("builds the witr binary; skipped under -short")
	}
	bin := buildWitr(t)
	for _, tc := range []struct {
		args    []string
		error   string
		summary bool
	}{
		{[]string{"--json", "--bogus"}, "unknown flag: --bogus", false},
		{[]string{"--bogus", "--json"}, "unknown flag: --bogus", false},
		{[]string{"--json", "--since"}, "flag needs an argument: --since", false},
		{[]string{"--summary", "--bogus", "--json"}, "unknown flag: --bogus", true},
		{[]string{"-x", "--json", "-q"}, "unknown shorthand flag: 'q' in -q", false},
	} {
		cmd := exec.Command(bin, append([]string{"all"}, tc.args...)...)
		var stderr strings.Builder
		cmd.Stderr = &stderr
		out, err := cmd.Output()
		var exitErr *exec.ExitError
		if !errors.As(err, &exitErr) || exitErr.ExitCode() != ExitInvalidInput {
			t.Errorf("%v: want exit %d, got %v", tc.args, ExitInvalidInput, err)
		}
		var doc map[string]json.RawMessage
		var errs []model.SnapshotError
		if err := json.Unmarshal(out, &doc); err != nil || json.Unmarshal(doc["Errors"], &errs) != nil ||
			!reflect.DeepEqual(errs, []model.SnapshotError{{Error: tc.error}}) {
			t.Errorf("%v: stdout = %q (%v), want the snapshot document with %q", tc.args, out, err, tc.error)
		}
		if _, ok := doc["Sources"]; ok != tc.summary {
			t.Errorf("%v: stdout = %q, want the summary view: %v", tc.args, out, tc.summary)
		}
		if !strings.Contains(stderr.String(), tc.error) {
			t.Errorf("%v: stderr = %q, want %q", tc.args, stderr.String(), tc.error)
		}
	}
	// witr down's report has it in Error, with what may have been meant.
	for _, tc := range []struct {
		args  []string
		error string
		meant [][]string
	}{
		{[]string{"--json", "--since"}, "flag needs an argument: --since", nil},
		{[]string{"--shrt", "--json"}, "unknown flag: --shrt", [][]string{{"down", "--short", "--json"}}},
		{[]string{"--json", "--shrt"}, "unknown flag: --shrt", [][]string{{"down", "--json", "--short"}}}, // --json is parsed by then
	} {
		cmd := exec.Command(bin, append([]string{"down"}, tc.args...)...)
		var stderr strings.Builder
		cmd.Stderr = &stderr
		out, err := cmd.Output()
		var exitErr *exec.ExitError
		if !errors.As(err, &exitErr) || exitErr.ExitCode() != ExitInvalidInput || !strings.Contains(stderr.String(), tc.error) {
			t.Errorf("down %v: %v, stderr %q; want exit %d and %q", tc.args, err, stderr.String(), ExitInvalidInput, tc.error)
		}
		var r model.DownReport
		if err := json.Unmarshal(out, &r); err != nil || r.Error != tc.error || !strings.Contains(string(out), `"Down": []`) {
			t.Errorf("down %v: stdout = %q (%v), want the report with %q", tc.args, out, err, tc.error)
		}
		var meant [][]string
		for _, s := range r.Suggestions {
			meant = append(meant, s.Args)
		}
		if !reflect.DeepEqual(meant, tc.meant) {
			t.Errorf("down %v: suggestions %q, want %q", tc.args, meant, tc.meant)
		}
	}
	// Without --json (off, or the value of another flag) nothing changes:
	// stdout stays empty.
	for _, args := range [][]string{{"--bogus"}, {"--json=false", "--bogus"}, {"--user", "--json", "--bogus"}} {
		cmd := exec.Command(bin, append([]string{"all"}, args...)...)
		out, err := cmd.Output()
		var exitErr *exec.ExitError
		if !errors.As(err, &exitErr) || exitErr.ExitCode() != ExitInvalidInput || len(out) != 0 {
			t.Errorf("%v: exit %v, stdout %q; want exit %d and nothing on stdout", args, err, out, ExitInvalidInput)
		}
	}
}

// -i checks its targets and refuses output modes before it needs a terminal,
// as the other commands do.
func TestInteractiveRejectsBadInput(t *testing.T) {
	if testing.Short() {
		t.Skip("builds the witr binary; skipped under -short")
	}
	bin := buildWitr(t)
	for _, tc := range []struct {
		args []string
		want string
	}{
		{[]string{"-i", "--pid", "x"}, "invalid pid"},
		{[]string{"-i", "--pid", "0"}, "invalid pid: must be a positive integer"},
		{[]string{"-i", "--port", "99999"}, "invalid port: must be between 1 and 65535"},
		{[]string{"-i", "--json", "--pid", "1"}, "--json can't be used with --interactive"},
		{[]string{"-i", "-s"}, "--short can't be used with --interactive"},
	} {
		out, err := exec.Command(bin, tc.args...).CombinedOutput()
		var exitErr *exec.ExitError
		if !errors.As(err, &exitErr) || exitErr.ExitCode() != ExitInvalidInput || !strings.Contains(string(out), tc.want) {
			t.Errorf("witr %v: exit %v, output %q; want exit %d and %q", tc.args, err, out, ExitInvalidInput, tc.want)
		}
	}
}

// An empty target value (an unset variable: --pid "$PID") is a usage error,
// never a lookup that quietly drops it and opens the TUI or explains the
// other targets only.
func TestEmptyTargetValues(t *testing.T) {
	if testing.Short() {
		t.Skip("builds the witr binary; skipped under -short")
	}
	bin := buildWitr(t)
	for _, args := range [][]string{
		{"--pid", ""}, {"--port", ""}, {"--file", ""}, {"--container", ""}, {""},
		{"--pid", " "}, {"--pid=1,"}, {"-i", "--pid", ""}, {"--pid", "", "--pid", "1", "--short"},
		{"--pid", "", "--json"}, {"--pid", "", "--env"},
	} {
		out, err := exec.Command(bin, args...).CombinedOutput()
		var exitErr *exec.ExitError
		if !errors.As(err, &exitErr) || exitErr.ExitCode() != ExitInvalidInput || !strings.Contains(string(out), "must not be empty") {
			t.Errorf("witr %q: exit %v, output %q; want exit %d and an empty value named", args, err, out, ExitInvalidInput)
		}
	}
}

// A target that fails prints its message and next step: one target's on
// stderr, --env and -i included; with several, in the target's own section on
// stdout, so the sections keep their order.
func TestFailureOutput(t *testing.T) {
	if testing.Short() {
		t.Skip("builds the witr binary; skipped under -short")
	}
	bin := buildWitr(t)
	const ghost = "2147483646"
	run := func(args ...string) (string, string) {
		var out, errOut strings.Builder
		cmd := exec.Command(bin, args...)
		cmd.Stdout, cmd.Stderr = &out, &errOut
		_ = cmd.Run()
		return out.String(), errOut.String()
	}
	for _, args := range [][]string{{"--pid", ghost}, {"--pid", ghost, "--env"}, {"--pid", "x", "--env"}, {"-i", "--pid", "x"}} {
		out, errOut := run(args...)
		if out != "" || strings.HasPrefix(errOut, "Error:") || !strings.Contains(errOut, "For usage and options, run: witr --help") {
			t.Errorf("witr %q: stdout %q, stderr %q; want the message and hint on stderr", args, out, errOut)
		}
	}
	out, errOut := run("--pid", ghost, "--pid", "zz-none", "--no-color")
	first := "----- [pid: " + ghost + "] -----\nError: process " + ghost + " does not exist\n\nNo matching process or service found."
	if errOut != "" || !strings.HasPrefix(out, first) || !strings.Contains(out, "----- [pid: zz-none] -----\nError: invalid pid\n\nFor usage and options, run: witr --help\n") {
		t.Errorf("several targets: stdout %q, stderr %q", out, errOut)
	}
}

// --force-color colors what goes to a pipe, whatever NO_COLOR says, with the
// palette TERM names; JSON stays plain.
func TestForceColor(t *testing.T) {
	if testing.Short() {
		t.Skip("builds the witr binary; skipped under -short")
	}
	bin := buildWitr(t)
	pid := strconv.Itoa(os.Getpid())
	run := func(args ...string) string {
		cmd := exec.Command(bin, args...)
		cmd.Env = append(os.Environ(), "NO_COLOR=1", "TERM=xterm-256color")
		out, _ := cmd.Output() // warnings make the exit code 1 or 6
		return string(out)
	}
	for _, args := range [][]string{{"--pid", pid}, {"--pid", pid, "--short"}, {"--pid", pid, "--tree"}, {"all", "--pid", pid}} {
		if out := run(args...); out == "" || strings.Contains(out, "\x1b[") {
			t.Errorf("witr %v in a pipe: want plain output, got %q", args, out)
		}
		if out := run(append(args, "--force-color")...); !strings.Contains(out, "\x1b[38;5;") {
			t.Errorf("witr %v --force-color: want colors, got %q", args, out)
		}
		if out := run(append(args, "--force-color", "--json")...); !json.Valid([]byte(out)) {
			t.Errorf("witr %v --force-color --json: want plain JSON, got %q", args, out)
		}
	}
}
