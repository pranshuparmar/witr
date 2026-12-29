package app

import (
	"errors"
	"math"
	"reflect"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/pranshuparmar/witr/internal/output"
	"github.com/pranshuparmar/witr/pkg/model"
	"github.com/spf13/cobra"
)

func TestAllView(t *testing.T) {
	cases := []struct {
		name    string
		f       appFlags
		summary bool
		want    output.AllView
	}{
		{"default", appFlags{}, false, output.AllStandard},
		{"env wins", appFlags{env: true, tree: true, json: true}, true, output.AllEnv},
		{"summary", appFlags{short: true, warn: true}, true, output.AllSummary},
		{"summary tree", appFlags{tree: true, json: true}, true, output.AllSummaryTree},
		{"json: short before tree", appFlags{json: true, short: true, tree: true, warn: true}, false, output.AllShort},
		{"json: tree before warnings", appFlags{json: true, tree: true, warn: true}, false, output.AllTree},
		{"json: warnings", appFlags{json: true, warn: true}, false, output.AllWarnings},
		{"text: warnings before tree", appFlags{warn: true, tree: true, short: true}, false, output.AllWarnings},
		{"text: tree before short", appFlags{tree: true, short: true}, false, output.AllTree},
		{"text: short", appFlags{short: true}, false, output.AllShort},
	}
	for _, tc := range cases {
		if got := allView(tc.f, tc.summary); got != tc.want {
			t.Errorf("%s: view %d, want %d", tc.name, got, tc.want)
		}
	}
}

func TestParseSince(t *testing.T) {
	now := time.Date(2026, 11, 29, 12, 30, 0, 0, time.Local)
	cases := map[string]time.Time{
		"90m":                 now.Add(-90 * time.Minute),
		"1h":                  now.Add(-time.Hour),
		"2d":                  now.Add(-48 * time.Hour),
		"1d12h":               now.Add(-36 * time.Hour),
		"1.5d":                now.Add(-36 * time.Hour),
		".5d":                 now.Add(-12 * time.Hour),
		"1.5d12h":             now.Add(-48 * time.Hour),
		"12h1d":               now.Add(-36 * time.Hour),
		"1d1d":                now.Add(-48 * time.Hour),
		"+1d":                 now.Add(-24 * time.Hour),
		"0.1d":                now.Add(-144 * time.Minute),
		"2026-11-29 10:00":    time.Date(2026, 11, 29, 10, 0, 0, 0, time.Local),
		"2026-11-28":          time.Date(2026, 11, 28, 0, 0, 0, 0, time.Local),
		"2026-11-29T10:00:05": time.Date(2026, 11, 29, 10, 0, 5, 0, time.Local),
		"09:15":               time.Date(2026, 11, 29, 9, 15, 0, 0, time.Local),
	}
	for in, want := range cases {
		got, err := parseSince(in, now)
		if err != nil || !got.Equal(want) {
			t.Errorf("parseSince(%q) = %v, %v; want %v", in, got, err, want)
		}
	}
	for _, bad := range []string{"yesterday", "-1h", "-1d", "2026-13-01", "1x", "1.5.5d", "d", "1dd", "1d x", "999999999999d"} {
		if _, err := parseSince(bad, now); err == nil {
			t.Errorf("parseSince(%q) should fail", bad)
		}
	}
}

func TestAllFileFlagKeepsPaths(t *testing.T) {
	cmd := allFlagsCmd(t, "--file", "/tmp/witr a,b.dat", "-f", `/tmp/witr q"x.dat`, "--file=/tmp/ünï", "--file", "")
	want := []string{"/tmp/witr a,b.dat", `/tmp/witr q"x.dat`, "/tmp/ünï", ""}
	if got := stringsFlag(cmd, "file"); !slices.Equal(got, want) {
		t.Errorf("stringsFlag(file) = %q, want %q", got, want)
	}
	if got := stringsFlag(allFlagsCmd(t, "--pid", "1, 2"), "pid"); !slices.Equal(got, []string{"1", "2"}) {
		t.Errorf("--pid is still a comma list: got %q", got)
	}
}

// allFlagsCmd is a fresh command with witr all's flags, so tests don't share
// flag values through the package's command.
func allFlagsCmd(t *testing.T, args ...string) *cobra.Command {
	t.Helper()
	cmd := &cobra.Command{}
	addAllFlags(cmd)
	if err := cmd.ParseFlags(args); err != nil {
		t.Fatal(err)
	}
	return cmd
}

func TestParseAllSpec(t *testing.T) {
	now := time.Date(2026, 11, 29, 12, 0, 0, 0, time.Local)
	cmd := allFlagsCmd(t, "--pid", "10,20", "--port", "80", "-u", "root", "--source", "Systemd",
		"--since", "1h", "--listening", "--parent", "1", "--warnings", "-x")
	spec, err := parseAllSpec(cmd, []string{"nginx"}, appFlags{warn: true, exact: true}, now)
	if err != nil {
		t.Fatal(err)
	}
	if !spec.hasTargets() || len(spec.pids) != 2 || spec.ports[0] != 80 || spec.names[0] != "nginx" {
		t.Errorf("targets wrong: %+v", spec)
	}
	f := spec.filter
	if f.Sources[0] != model.SourceSystemd || !f.Listening || f.Parents[0] != 1 || !f.Warnings || !f.Since.Equal(now.Add(-time.Hour)) {
		t.Errorf("filter wrong: %+v", f)
	}
	r := spec.record
	if r == nil || !r.Exact || r.Sources[0] != "systemd" || r.Users[0] != "root" || !r.Warnings {
		t.Errorf("record wrong: %+v", r)
	}

	spec, err = parseAllSpec(allFlagsCmd(t), nil, appFlags{}, now)
	if err != nil || spec.record != nil || spec.hasTargets() {
		t.Errorf("no filters should record none: %+v, %v", spec, err)
	}

	for _, args := range [][]string{
		{"--source", "nope"},
		{"--port", "0"},
		{"--pid", "-3"},
		{"--parent", "x"},
		{"--since", "soon"},
	} {
		if _, err := parseAllSpec(allFlagsCmd(t, args...), nil, appFlags{}, now); err == nil {
			t.Errorf("%v should be rejected", args)
		}
	}
	if _, err := parseAllSpec(allFlagsCmd(t), []string{" "}, appFlags{}, now); err == nil {
		t.Error("an empty name should be rejected")
	}

	// An empty value (an unset shell variable) is an error, not a filter
	// that quietly disappears and leaves every process matching.
	for _, tc := range []struct {
		args   []string
		target *model.Target
		error  string
	}{
		{[]string{"--pid", ""}, &model.Target{Type: model.TargetPID}, `invalid pid "": must be a positive integer`},
		{[]string{"--pid=1,,2"}, &model.Target{Type: model.TargetPID}, `invalid pid "": must be a positive integer`},
		{[]string{"--port", " "}, &model.Target{Type: model.TargetPort}, `invalid port "": must be between 1 and 65535`},
		{[]string{"--file", ""}, &model.Target{Type: model.TargetFile}, "invalid file: must not be empty"},
		{[]string{"--file", "  "}, &model.Target{Type: model.TargetFile, Value: "  "}, "invalid file: must not be empty"},
		{[]string{"--container", ""}, &model.Target{Type: model.TargetContainer}, "invalid container: must not be empty"},
		{[]string{"--parent", ""}, nil, `invalid parent "": must be a positive integer`},
		{[]string{"--user", "", "--pid", "1"}, nil, "invalid user: must not be empty"},
		{[]string{"--source="}, nil, `invalid source "": use one of ` + strings.Join(sourceTypes(), ", ")},
		{[]string{"--since", ""}, nil, `invalid --since "": use a duration (90m, 1h, 2d) or a time (2026-11-29 10:00)`},
		// "" as typed (jq prints an empty string so) is a list of one empty
		// value, as pflag parses it, not an empty list.
		{[]string{"--pid", `""`}, &model.Target{Type: model.TargetPID}, `invalid pid "": must be a positive integer`},
		{[]string{"--port", `""`}, &model.Target{Type: model.TargetPort}, `invalid port "": must be between 1 and 65535`},
		{[]string{"--container", `""`}, &model.Target{Type: model.TargetContainer}, "invalid container: must not be empty"},
		{[]string{"--parent", `""`}, nil, `invalid parent "": must be a positive integer`},
		{[]string{"--user", `""`, "--pid", "1"}, nil, "invalid user: must not be empty"},
		{[]string{"--source", `""`}, nil, `invalid source "": use one of ` + strings.Join(sourceTypes(), ", ")},
	} {
		_, err := parseAllSpec(allFlagsCmd(t, tc.args...), nil, appFlags{}, now)
		var bad *filterError
		target := (*model.Target)(nil)
		if errors.As(err, &bad) {
			target = bad.target
		}
		if err == nil || err.Error() != tc.error || !reflect.DeepEqual(target, tc.target) {
			t.Errorf("%q: got %v (target %+v), want %q (target %+v)", tc.args, err, target, tc.error, tc.target)
		}
	}
}

func TestAllHint(t *testing.T) {
	cases := []struct {
		t          model.Target
		exact, env bool
		want       string
	}{
		{model.Target{Type: model.TargetName, Value: "nginx"}, false, false, "witr all nginx"},
		{model.Target{Type: model.TargetName, Value: "my app"}, true, false, "witr all 'my app' --exact"},
		{model.Target{Type: model.TargetPort, Value: "80"}, true, true, "witr all --port 80 --env"},
		{model.Target{Type: model.TargetFile, Value: "/var/lib/it's"}, false, false, `witr all --file '/var/lib/it'\''s'`},
		{model.Target{Type: model.TargetPID, Value: "1"}, false, false, ""},
		// A name that looks like a flag goes after "--".
		{model.Target{Type: model.TargetName, Value: "-bash"}, true, true, "witr all --exact --env -- -bash"},
		{model.Target{Type: model.TargetName, Value: "--x y"}, false, false, "witr all -- '--x y'"},
		// zsh reads a word that starts with "=" as a command's path.
		{model.Target{Type: model.TargetName, Value: "=foo"}, false, false, "witr all '=foo'"},
		{model.Target{Type: model.TargetFile, Value: "=data/a=b"}, false, false, "witr all --file '=data/a=b'"},
		{model.Target{Type: model.TargetName, Value: "a=b"}, false, false, "witr all a=b"},
	}
	if runtime.GOOS == "windows" { // cmd.exe and PowerShell agree on double quotes alone
		cases[1].want = `witr all "my app" --exact`
		cases[3].want = `witr all --file "/var/lib/it's"`
		cases[6].want = `witr all -- "--x y"`
		cases[7].want, cases[8].want = "witr all =foo", "witr all --file =data/a=b"
	}
	for _, tc := range cases {
		if got := allHint(tc.t, tc.exact, tc.env); got != tc.want {
			t.Errorf("allHint(%+v) = %q, want %q", tc.t, got, tc.want)
		}
	}
}

func TestSourceTypesCoverDetection(t *testing.T) {
	// Every source type detection can report must be one --source accepts.
	for _, st := range []model.SourceType{
		model.SourceContainer, model.SourceSystemd, model.SourceLaunchd, model.SourceBsdRc,
		model.SourceSupervisor, model.SourceCron, model.SourceSSH, model.SourceShell,
		model.SourceWindowsService, model.SourceInit, model.SourceUnknown,
	} {
		if !strings.Contains(strings.Join(sourceTypes(), ","), string(st)) {
			t.Errorf("--source doesn't take %q", st)
		}
	}
}

func TestHiddenListenersNote(t *testing.T) {
	got := hiddenListenersNote(3, []string{"postgres", "root"})
	want := "3 listening sockets belong to processes witr can't see (owned by postgres, root); running witr with sudo may include them"
	if got != want {
		t.Errorf("got %q", got)
	}
	if got := hiddenListenersNote(1, nil); got != "1 listening socket belongs to a process witr can't see; running witr with sudo may include them" {
		t.Errorf("one socket, no owners known: %q", got)
	}
	// Root without CAP_SYS_PTRACE (a container's, by default): sudo can't
	// help, the capability does.
	orig := rootLacksPtrace
	defer func() { rootLacksPtrace = orig }()
	rootLacksPtrace = func() bool { return true }
	if got := hiddenListenersNote(1, []string{"postgres"}); got != "1 listening socket belongs to a process witr can't see (owned by postgres); running witr with CAP_SYS_PTRACE may include them" {
		t.Errorf("root without CAP_SYS_PTRACE: %q", got)
	}
}

// A --pid the run doesn't list gets an error entry saying why, rather than
// disappearing without a word: one of the kernel's own processes, which the
// run leaves out; a Linux thread, named with its process, which witr all
// explains as a whole (witr --pid explains a thread as a process of its
// own); a process this user can't see (Linux hidepid, FreeBSD
// see_other_uids=0), which is a permission problem (exit 3), as for witr
// --pid; and one that exited since it was checked.
func TestResolveAllTargetsLeftOutPID(t *testing.T) {
	oldGone, oldListed, oldKernel, oldThread := gonePID, listedPIDs, kernelPID, threadGroup
	t.Cleanup(func() { gonePID, listedPIDs, kernelPID, threadGroup = oldGone, oldListed, oldKernel, oldThread })
	checks7 := 0 // pid 7 exits after its first check, before it is explained
	gonePID = func(pid int) bool {
		if pid == 7 {
			checks7++
			return checks7 > 1
		}
		return pid == 99
	}
	listedPIDs = func() map[int]bool { return map[int]bool{1: true, 300: true} }
	kernelPID = func(pid int) bool { return pid == 2 }
	threadGroup = func(pid int) int {
		if pid == 301 {
			return 300
		}
		return 0
	}

	found, err := resolveAllTargets(allCmd, allSpec{pids: []int{1, 2, 99, 301, 5, 7}}, false)
	only, errs, code := found.only, found.errs, found.code
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(only, map[int]bool{1: true}) {
		t.Errorf("only = %v, want just pid 1", only)
	}
	pidErr := func(pid, msg string) model.SnapshotError {
		return model.SnapshotError{Target: &model.Target{Type: model.TargetPID, Value: pid}, Error: msg}
	}
	want := []model.SnapshotError{
		pidErr("2", "process 2 belongs to the kernel, which witr all leaves out"),
		pidErr("99", "process 99 does not exist"),
		pidErr("301", "301 is a thread of process 300, which witr all explains as a whole: witr all --pid 300"),
		pidErr("5", "process 5 exists but can't be read (insufficient permissions)"),
		pidErr("7", "process 7 does not exist"),
	}
	if !reflect.DeepEqual(errs, want) || code != ExitPermission {
		t.Errorf("errors = %+v (code %d), want %+v (code %d)", errs, code, want, ExitPermission)
	}

	// Without the hidden one, nothing matched is "not found".
	if found, _ := resolveAllTargets(allCmd, allSpec{pids: []int{2, 301}}, false); found.code != ExitNotFound {
		code := found.code
		t.Errorf("kernel process and thread: code %d, want %d", code, ExitNotFound)
	}
}

// A port launchd holds for a job is explained by the job, so it's kept apart
// from the processes; another holder of the port is still one of them.
func TestResolveAllTargetsJobPort(t *testing.T) {
	oldResolve, oldHeld := portHolders, heldForJob
	t.Cleanup(func() { portHolders, heldForJob = oldResolve, oldHeld })
	holders := map[string][]int{"22": {1}, "80": {1, math.MaxInt32}, "111": {1}}
	portHolders = func(t model.Target, _ bool) ([]int, error) { return holders[t.Value], nil }
	heldForJob = func(port int) bool { return port != 111 }

	found, err := resolveAllTargets(allCmd, allSpec{ports: []int{22, 80}}, false)
	only, jobPorts, errs := found.only, found.jobPorts, found.errs
	if err != nil || len(errs) != 0 || !slices.Equal(jobPorts, []int{22, 80}) || !reflect.DeepEqual(only, map[int]bool{math.MaxInt32: true}) {
		t.Errorf("ports 22 and 80: only %v, job ports %v, errors %v, %v; want the other holder of 80 and both ports", only, jobPorts, errs, err)
	}
	found, _ = resolveAllTargets(allCmd, allSpec{ports: []int{111}}, false)
	only, jobPorts = found.only, found.jobPorts
	if len(jobPorts) != 0 || !reflect.DeepEqual(only, map[int]bool{1: true}) {
		t.Errorf("a port of PID 1's own: only %v, job ports %v; want just pid 1", only, jobPorts)
	}
}
