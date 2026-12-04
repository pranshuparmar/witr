//go:build darwin

package proc

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// lsof is asked only for an executable proc_pidpath can't name; its first
// txt mapping is the executable.
func TestLsofExecutable(t *testing.T) {
	binPath := filepath.Join(t.TempDir(), "fakebin")
	lsofScript := filepath.Join(t.TempDir(), "lsof")
	script := fmt.Sprintf("#!/bin/sh\nprintf 'p123\\nftxt\\nn%s\\nftxt\\nn/usr/lib/dyld\\n'", binPath)
	if err := os.WriteFile(lsofScript, []byte(script), 0o755); err != nil {
		t.Fatalf("write lsof script: %v", err)
	}
	useFakeTool(t, "lsof", lsofScript)
	if got := lsofExecutable(123); got != binPath {
		t.Fatalf("lsofExecutable(123) = %q, want %q", got, binPath)
	}
}

// The working directory comes from the kernel as it is: lsof wrote what it
// couldn't print (a tab, an RLM, a flag's tag characters) as \xNN text. One
// removed afterwards keeps its path and reads as deleted.
func TestReadProcessWorkingDirAsIs(t *testing.T) {
	base, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(base, "flag \U0001F3F4\U000E0067\U000E0062\U000E0065\U000E006E\U000E0067\U000E007F rlm\u200f tab\t end")
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("/bin/sleep", "30")
	cmd.Dir = dir
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
	})
	p, err := ReadProcess(cmd.Process.Pid)
	if err != nil {
		t.Fatal(err)
	}
	if p.WorkingDir != dir {
		t.Errorf("WorkingDir = %q, want %q", p.WorkingDir, dir)
	}
	if err := os.Remove(dir); err != nil {
		t.Fatal(err)
	}
	if p, err = ReadProcess(cmd.Process.Pid); err != nil || p.WorkingDir != dir+" (deleted)" {
		t.Errorf("after removing it: WorkingDir = %q (%v), want %q", p.WorkingDir, err, dir+" (deleted)")
	}
	if got := workingDir(os.Getpid()); got == "" {
		t.Error("workingDir of witr's own process is empty")
	}
}

func TestUnescapeLsof(t *testing.T) {
	for printed, want := range map[string]string{
		"/usr/sbin/cron":             "/usr/sbin/cron",
		`/tmp/a\tb`:                  "/tmp/a\tb",
		`/tmp/line\nbreak`:           "/tmp/line\nbreak",
		"/tmp/esc^[[31m":             "/tmp/esc\x1b[31m",
		`/tmp/caf\xc3\xa9`:           "/tmp/café",
		"/tmp/del^?":                 "/tmp/del\x7f",
		`/tmp/not\qan escape^`:       `/tmp/not\qan escape^`,
		"/Applications/A^B Tool.app": "/Applications/A\x02 Tool.app",
	} {
		if got := unescapeLsof(printed); got != want {
			t.Errorf("unescapeLsof(%q) = %q, want %q", printed, got, want)
		}
	}
}

// An executable is reported deleted only when lsof printed its path as is
// and nothing is there: a path lsof escaped isn't the file's real name.
func TestExecutableDeleted(t *testing.T) {
	dir := t.TempDir()
	tabbed := filepath.Join(dir, "with\ttab")
	if err := os.WriteFile(tabbed, nil, 0o755); err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		printed string
		want    bool
	}{
		{"", false},
		{tabbed, false},
		{filepath.Join(dir, `with\ttab`), false},
		{filepath.Join(dir, `gone\ttoo`), false},
		{filepath.Join(dir, "gone"), true},
	}
	for _, tc := range cases {
		if got := executableDeleted(tc.printed); got != tc.want {
			t.Errorf("executableDeleted(%q) = %v, want %v", tc.printed, got, tc.want)
		}
	}
}

// A working directory removed after the process started reads as deleted,
// as on Linux. The kernel names it as it is, so a path with a space, an
// accent or a tab is checked like any other.
func TestMarkDeletedDir(t *testing.T) {
	dir := t.TempDir()
	accented := filepath.Join(dir, "café dir")
	tabbed := filepath.Join(dir, "with\ttab")
	for _, d := range []string{accented, tabbed} {
		if err := os.Mkdir(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	cases := []struct{ cwd, want string }{
		{"unknown", "unknown"},
		{"", ""},
		{dir, dir},
		{accented, accented},
		{filepath.Join(dir, "gone"), filepath.Join(dir, "gone") + " (deleted)"},
		{tabbed, tabbed},
		{filepath.Join(dir, "gone\ttoo"), filepath.Join(dir, "gone\ttoo") + " (deleted)"},
	}
	for _, tc := range cases {
		if got := markDeletedDir(tc.cwd); got != tc.want {
			t.Errorf("markDeletedDir(%q) = %q, want %q", tc.cwd, got, tc.want)
		}
	}
}

// macOS gives other processes no environment for its own programs; an empty
// environment from any other program is a real one.
func TestEnvHiddenFor(t *testing.T) {
	cases := []struct {
		name       string
		err        error
		env        []string
		unreadable bool
		bin        string
		want       bool
	}{
		{"Apple's zsh", nil, nil, false, "/bin/zsh", true},
		{"Apple's sshd-session", nil, nil, false, "/usr/libexec/sshd-session", true},
		{"a system app", nil, nil, false, "/System/Applications/Calculator.app/Contents/MacOS/Calculator", true},
		{"Homebrew", nil, nil, false, "/usr/local/bin/node", false},
		{"an app of the user's", nil, nil, false, "/Applications/Foo.app/Contents/MacOS/Foo", false},
		{"variables read", nil, []string{"A=1"}, false, "/bin/zsh", false},
		{"another user's, without root", nil, nil, true, "/bin/zsh", false},
		{"the read failed", fmt.Errorf("gone"), nil, false, "/bin/zsh", false},
		{"no executable path", nil, nil, false, "", false},
	}
	for _, tc := range cases {
		if got := envHiddenFor(tc.err, tc.env, tc.unreadable, tc.bin); got != tc.want {
			t.Errorf("%s: %v, want %v", tc.name, got, tc.want)
		}
	}
}

// A PID no process has says so as the other views do, without ps's exit
// status ("process N not found: exit status 1" before).
func TestReadProcessGone(t *testing.T) {
	const pid = 2147483646
	_, err := ReadProcess(pid)
	if err == nil || err.Error() != fmt.Sprintf("process %d does not exist", pid) {
		t.Errorf("ReadProcess(%d) error = %v", pid, err)
	}
}
