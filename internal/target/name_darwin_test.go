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
