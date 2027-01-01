//go:build darwin

package target

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/pranshuparmar/witr/internal/batch"
	"github.com/pranshuparmar/witr/internal/launchd"
	"github.com/pranshuparmar/witr/internal/sysbin"
)

// The process list, and the TUI's -x, name a process after the file it runs;
// ps names it after what it was started as. A name lookup finds it by the
// file's name too: run through a link, or with argv[0] changed, as a login
// shell's "-zsh" or a retitled server is.
func TestResolveNameMatchesExecutable(t *testing.T) {
	dir := t.TempDir()
	name := "witrexe" + strconv.Itoa(os.Getpid())
	self, err := os.Executable()
	if err != nil {
		t.Skip(err)
	}
	data, err := os.ReadFile(self)
	if err != nil {
		t.Skip(err)
	}
	exe := filepath.Join(dir, name)
	if err := os.WriteFile(exe, data, 0o755); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(dir, "witrlnk")
	if err := os.Symlink(exe, link); err != nil {
		t.Fatal(err)
	}
	start := func(path, argv0 string) int {
		cmd := exec.Command(path, "-test.run=^TestHelperSleeper$")
		cmd.Args[0] = argv0
		cmd.Env = append(os.Environ(), "WITR_TEST_SLEEPER=1")
		if err := cmd.Start(); err != nil {
			t.Skip(err)
		}
		t.Cleanup(func() { _ = cmd.Process.Kill(); _, _ = cmd.Process.Wait() })
		return cmd.Process.Pid
	}
	viaLink := start(link, link)
	renamed := start(exe, "-witralias")

	for _, exact := range []bool{true, false} {
		pids := resolveUntil(name, exact, func(p []int) bool {
			return slices.Contains(p, viaLink) && slices.Contains(p, renamed)
		})
		if !slices.Contains(pids, viaLink) || !slices.Contains(pids, renamed) {
			t.Errorf("ResolveName(%q, exact %v) = %v, want the process run through a link (%d) and the one with argv[0] changed (%d)",
				name, exact, pids, viaLink, renamed)
		}
	}
}

// ownPSListed returns the PID of a ps that nameRows ran, if its rows list one.
func ownPSListed(t *testing.T, _ int) int {
	t.Helper()
	dir := t.TempDir()
	ran, ps := filepath.Join(dir, "ran"), filepath.Join(dir, "ps")
	if err := os.WriteFile(ps, []byte("#!/bin/sh\necho $$ >>'"+ran+"'\nexec /bin/ps \"$@\"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	defer func(path string) { sysbin.Locations["ps"] = path }(sysbin.Locations["ps"])
	sysbin.Locations["ps"] = ps
	rows, err := nameRows()
	if err != nil {
		t.Skip(err)
	}
	pids, _ := os.ReadFile(ran)
	if n := len(strings.Fields(string(pids))); n != 2 {
		t.Fatalf("nameRows ran ps %d times", n)
	}
	for _, r := range rows {
		if slices.Contains(strings.Fields(string(pids)), strconv.Itoa(r.pid)) {
			return r.pid
		}
	}
	return 0
}

// A macOS app is called by its bundle's name, whatever its program is called,
// and a folder on a program's path is no name of it.
func TestFindNameAppAndPath(t *testing.T) {
	id := strconv.Itoa(os.Getpid())
	dir := filepath.Join(t.TempDir(), "witrfolder"+id, "Witr App"+id+".app", "Contents", "MacOS")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	pid := startNamed(t, dir, "witrmain"+id).Process.Pid
	for name, want := range map[string]Fit{
		"witr app" + id:       IsName,
		"witrmain" + id:       IsName,
		"witrfolder" + id:     Argument,
		"itrfolder" + id[:2]:  InCommandLine,
		"witrmain" + id + "x": NoFit,
	} {
		got := NoFit
		resolveUntil("witrmain"+id, false, func(p []int) bool { return slices.Contains(p, pid) })
		found, _ := FindName(name)
		for _, f := range found {
			if f.PID == pid {
				got = f.Fit
			}
		}
		if got != want {
			t.Errorf("FindName(%q) fits %q, want %q", name, got, want)
		}
	}
}

// --exact finds an app by its own name when no program is called that. A
// program of that name comes first, and part of the app's name finds nothing.
func TestResolveExactApp(t *testing.T) {
	id := strconv.Itoa(os.Getpid())
	contents := filepath.Join(t.TempDir(), "Witr Exact"+id+".app", "Contents")
	for _, dir := range []string{"MacOS", "Resources"} {
		if err := os.MkdirAll(filepath.Join(contents, dir), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	// macOS lets nobody add a file to an app that has been started.
	startMain := copyNamed(t, filepath.Join(contents, "MacOS"), "witrexactmain"+id)
	startTool := copyNamed(t, filepath.Join(contents, "Resources"), "witrexacttool"+id)
	main, tool := startMain().Process.Pid, startTool().Process.Pid
	for _, name := range []string{"witrexactmain" + id, "witrexacttool" + id} {
		resolveUntil(name, true, func(p []int) bool { return len(p) == 1 })
	}
	if pids, err := resolveExact("witr exact" + id); err != nil || !slices.Equal(pids, []int{main}) {
		t.Errorf("the app's name: %v, %v; want its main program (%d), not its tool (%d)", pids, err, main, tool)
	}
	if pids, err := resolveExact("exact" + id); err == nil {
		t.Errorf("a part of the app's name found %v", pids)
	}
	named := startNamed(t, t.TempDir(), "witr exact"+id).Process.Pid
	if pids := resolveUntil("Witr Exact"+id, true, func(p []int) bool { return slices.Equal(p, []int{named}) }); !slices.Equal(pids, []int{named}) {
		t.Errorf("with a program of that name: %v, want only it (%d)", pids, named)
	}
}

// A job whose processes have labels of their own is found by the job's label,
// with every process it has now.
func TestResolveNameOfJobWithInstances(t *testing.T) {
	old := instancePIDs
	t.Cleanup(func() { instancePIDs = old })
	self := os.Getpid()
	asked := 0
	instancePIDs = func(label string) []int {
		if asked++; label != "com.example.witr-connections" {
			return nil
		}
		return []int{self, 1}
	}
	for _, exact := range []bool{true, false} {
		if pids, err := ResolveName("com.example.witr-connections", exact); err != nil || !slices.Contains(pids, self) || !slices.Contains(pids, 1) {
			t.Errorf("exact %v: %v, %v", exact, pids, err)
		}
	}
	if asked = 0; len(jobPIDs("no-such-witr-job")) != 0 || asked != 0 {
		t.Errorf("a name that is no label was looked up %d times", asked)
	}
}

func TestValidServiceLabel(t *testing.T) {
	for label, want := range map[string]bool{
		"com.apple.mds": true, "sh.brew.mysql@8.4": true, "homebrew.mxcl.libsigc++@2": true,
		"": false, "a b": false, "a/b": false, "a;b": false, "$(a)": false,
	} {
		if got := isValidServiceLabel(label); got != want {
			t.Errorf("isValidServiceLabel(%q) = %v, want %v", label, got, want)
		}
	}
}

// A running Homebrew service is found by either of its labels, but when jobs
// have both, by its own only: also when that one isn't running, or is the
// user's and the other the system's.
func TestBrewLabelsOfRunningJob(t *testing.T) {
	domains := launchd.UserDomains()
	if len(domains) < 2 {
		t.Skip("no user's launchd domain")
	}
	fakeJobs(t, map[string]string{
		domains[0]: "4242 - sh.brew.witr-test@1\n4243 - sh.brew.witr-both\n4243 - sh.brew.witr-two\n0 0 homebrew.mxcl.witr-both",
		"system":   "4244 - homebrew.mxcl.witr-two",
	})
	for name, want := range map[string][]int{
		"sh.brew.witr-test@1": {4242}, "homebrew.mxcl.witr-test@1": {4242}, "homebrew.mxcl.witr-test": nil,
		"sh.brew.witr-both": {4243}, "homebrew.mxcl.witr-both": nil,
		"sh.brew.witr-two": {4243}, "homebrew.mxcl.witr-two": {4244},
	} {
		if pids := jobPIDs(name); !slices.Equal(pids, want) {
			t.Errorf("%s: %v, want %v", name, pids, want)
		}
	}
}

// fakeJobs has launchctl list jobs, lines of "PID status label" by domain, as
// all that's loaded.
func fakeJobs(t *testing.T, jobs map[string]string) {
	t.Helper()
	script := "#!/bin/sh\ncase \"$1 $2\" in\n"
	for domain, list := range jobs {
		script += "\"print " + domain + "\") printf '" + domain + " = {\\n\\tservices = {\\n" + list + "\\n\\t}\\n}\\n' ;;\n"
	}
	launchctl := filepath.Join(t.TempDir(), "launchctl")
	if err := os.WriteFile(launchctl, []byte(script+"*) exit 113 ;;\nesac\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	old := sysbin.Locations["launchctl"]
	t.Cleanup(func() { sysbin.Locations["launchctl"] = old; batch.Expire() })
	sysbin.Locations["launchctl"] = launchctl
	batch.Expire()
}

// A job is found by its plist's name too, when its label is another.
func TestJobByItsPlist(t *testing.T) {
	dir := t.TempDir()
	plist := func(file, label string) launchd.JobPlist {
		path := filepath.Join(dir, file+".plist")
		text := `<?xml version="1.0" encoding="UTF-8"?><plist version="1.0"><dict><key>Label</key><string>` + label + `</string></dict></plist>`
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
		return launchd.JobPlist{Path: path, Label: file, Domains: []string{"system"}}
	}
	fakeJobs(t, map[string]string{"system": "4242 - com.example.witr-sshd\n4242 - witr-own"})
	oldPlists := jobPlists
	t.Cleanup(func() { jobPlists = oldPlists })
	list := []launchd.JobPlist{plist("witr-ssh", "com.example.witr-sshd"), plist("witr-own", "com.example.witr-none"), plist("witr-same", "witr-same")}
	jobPlists = func() []launchd.JobPlist { return list }
	for name, want := range map[string][]int{"witr-ssh": {4242}, "witr-own": {4242}, "witr-same": nil, "witr-other": nil} {
		if pids := jobPIDs(name); !slices.Equal(pids, want) {
			t.Errorf("%s: %v, want %v", name, pids, want)
		}
	}
}

// A program with a system job's label as an argument isn't the job.
func TestResolveExactSystemJob(t *testing.T) {
	const label = "com.apple.mDNSResponder"
	job, err := resolveLaunchdServicePID(jobLabel(label))
	if err != nil {
		t.Skip(err)
	}
	startMention(t, label)
	time.Sleep(50 * time.Millisecond) // a process just forked has its parent's arguments
	if pids, err := resolveExact(label); err != nil || !slices.Equal(pids, []int{job}) {
		t.Errorf("found %v, %v, want the job's process %d", pids, err, job)
	}
}
