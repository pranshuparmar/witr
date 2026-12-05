//go:build darwin

package proc

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"testing"
	"time"

	"github.com/pranshuparmar/witr/pkg/model"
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
		if got := markDeletedDir(tc.cwd, fileKey{}, false); got != tc.want {
			t.Errorf("markDeletedDir(%q) = %q, want %q", tc.cwd, got, tc.want)
		}
	}
}

// A file a process holds is gone when nothing is at its path or, when the
// kernel gave its device and inode, another file is there: a folder removed
// and made again, or a new file renamed over the old. Without them, or when
// the path can't be checked, only a missing path counts.
func TestFileGone(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "file")
	if err := os.WriteFile(path, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	idOf := func(p string) fileKey {
		var st syscall.Stat_t
		if err := syscall.Stat(p, &st); err != nil {
			t.Fatal(err)
		}
		return fileKey{uint64(uint32(st.Dev)), st.Ino}
	}
	old := idOf(path)
	if fileGone(path, old, true) || fileGone(path, fileKey{}, false) {
		t.Error("the same file reads as gone")
	}
	// The kernel zeroes the device and inode when its own stat fails, but
	// still names the path.
	if fileGone(path, fileKey{}, true) || fileGone(path, fileKey{dev: old.dev}, true) {
		t.Error("a file the kernel gave no inode for reads as gone")
	}
	if err := os.WriteFile(path+".new", nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(path+".new", path); err != nil {
		t.Fatal(err)
	}
	if !fileGone(path, old, true) {
		t.Error("a file renamed over the old one doesn't read as gone")
	}
	if fileGone(path, old, false) {
		t.Error("a replaced file reads as gone without its device and inode")
	}
	missing := filepath.Join(dir, "missing")
	if !fileGone(missing, old, true) || !fileGone(missing, fileKey{}, false) {
		t.Error("a missing path doesn't read as gone")
	}
	if os.Geteuid() != 0 {
		locked := filepath.Join(dir, "locked")
		if err := os.Mkdir(locked, 0o700); err != nil {
			t.Fatal(err)
		}
		inside := filepath.Join(locked, "file")
		if err := os.WriteFile(inside, nil, 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.Chmod(locked, 0); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = os.Chmod(locked, 0o700) })
		if fileGone(inside, fileKey{}, true) {
			t.Error("a path that can't be checked reads as gone")
		}
	}
}

// TestReplacedFilesHelperProcess isn't a test: TestReadProcessMarksReplacedFiles
// runs a copy of the test binary with WITR_REPLACED_HELPER set. It says it's
// ready, then exits when its stdin closes, or after a few seconds.
func TestReplacedFilesHelperProcess(t *testing.T) {
	if os.Getenv("WITR_REPLACED_HELPER") == "" {
		t.Skip("helper process only")
	}
	if _, err := os.Stdout.WriteString("ready\n"); err != nil {
		os.Exit(1)
	}
	go func() {
		_, _ = io.Copy(io.Discard, os.Stdin)
		os.Exit(0)
	}()
	time.Sleep(5 * time.Second)
	os.Exit(0)
}

// A process whose executable was replaced (a new file renamed over it, as
// upgrades and builds do), and whose working directory was removed and made
// again, still runs the old file in the old folder. Linux marks both (the
// deleted-binary warning, "/path (deleted)"); here proc_pidpath and the
// kernel's folder path still name them, and something is at each path.
func TestReadProcessMarksReplacedFiles(t *testing.T) {
	base, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	bin := filepath.Join(base, "helper")
	copyExecutable(t, os.Args[0], bin)
	cwd := filepath.Join(base, "work")
	if err := os.Mkdir(cwd, 0o755); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(bin, "-test.run=^TestReplacedFilesHelperProcess$")
	cmd.Env = append(os.Environ(), "WITR_REPLACED_HELPER=1")
	cmd.Dir = cwd
	stdin, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = stdin.Close()
		_ = cmd.Wait()
	})
	if line, _ := bufio.NewReader(stdout).ReadString('\n'); line != "ready\n" {
		t.Fatalf("helper didn't start: %q", line)
	}

	p, err := ReadProcess(cmd.Process.Pid)
	if err != nil {
		t.Fatal(err)
	}
	if p.ExeDeleted || p.WorkingDir != cwd {
		t.Fatalf("before replacing: ExeDeleted = %v, WorkingDir = %q; want false, %q", p.ExeDeleted, p.WorkingDir, cwd)
	}

	copyExecutable(t, os.Args[0], bin+".new")
	if err := os.Rename(bin+".new", bin); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(cwd); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(cwd, 0o755); err != nil {
		t.Fatal(err)
	}
	if p, err = ReadProcess(cmd.Process.Pid); err != nil {
		t.Fatal(err)
	}
	if !p.ExeDeleted || p.Exe != bin {
		t.Errorf("replaced executable: Exe = %q, ExeDeleted = %v; want %q, true", p.Exe, p.ExeDeleted, bin)
	}
	if p.WorkingDir != cwd+" (deleted)" {
		t.Errorf("recreated working directory: WorkingDir = %q, want %q", p.WorkingDir, cwd+" (deleted)")
	}
}

func copyExecutable(t *testing.T, from, to string) {
	t.Helper()
	data, err := os.ReadFile(from)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(to, data, 0o755); err != nil {
		t.Fatal(err)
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

// ps names a zombie "<defunct>"; witr names it after the command the kernel
// still keeps for it, in the report and in both process lists, as on Linux.
func TestZombieKeepsItsName(t *testing.T) {
	cmd := exec.Command("/usr/bin/true")
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cmd.Wait() })
	pid := cmd.Process.Pid
	deadline := time.Now().Add(5 * time.Second)
	for {
		p, err := ReadProcess(pid)
		if err != nil {
			t.Fatal(err)
		}
		if p.Health == "zombie" {
			if p.Command != "true" || p.Cmdline != "true" {
				t.Errorf("ReadProcess: Command %q, Cmdline %q; want \"true\" for both", p.Command, p.Cmdline)
			}
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("pid %d never became a zombie (health %q)", pid, p.Health)
		}
		time.Sleep(20 * time.Millisecond)
	}
	for name, list := range map[string]func() ([]model.Process, error){
		"ListProcesses":       ListProcesses,
		"ListProcessSnapshot": ListProcessSnapshot,
	} {
		procs, err := list()
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		found := false
		for _, p := range procs {
			if p.PID != pid {
				continue
			}
			found = true
			if p.Command != "true" {
				t.Errorf("%s: Command %q, want \"true\"", name, p.Command)
			}
			if name == "ListProcesses" && p.Cmdline != "true" {
				t.Errorf("%s: Cmdline %q, want \"true\"", name, p.Cmdline)
			}
		}
		if !found {
			t.Errorf("%s: pid %d not listed", name, pid)
		}
	}
}
