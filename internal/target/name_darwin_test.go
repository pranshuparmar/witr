//go:build darwin

package target

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"testing"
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

// ownPSListed returns the PID of the ps psColumn ran, if its rows list it:
// a child of this test other than the one named ps, that has exited.
func ownPSListed(t *testing.T, named int) int {
	t.Helper()
	rows, err := psColumn("ppid")
	if err != nil {
		t.Skip(err)
	}
	self := strconv.Itoa(os.Getpid())
	for pid, ppid := range rows {
		if ppid == self && pid != named && gone(pid) {
			return pid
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
