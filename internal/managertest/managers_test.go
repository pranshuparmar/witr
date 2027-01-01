package managertest

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/pranshuparmar/witr/pkg/model"
)

// harness is what every case shares: the programs built once, a folder to
// work in, and a suffix that tells this run's services from another's.
type harness struct {
	all    bool   // every manager must be there
	witr   string // witr, built from this tree
	probe  string // testdata/probe
	dir    string // outside the temporary folder, where running a program warns
	suffix string
}

// cases are this system's, by name.
type testCase func(t *testing.T, h *harness)

func TestManagers(t *testing.T) {
	mode := os.Getenv("WITR_TEST_MANAGERS")
	if mode == "" {
		t.Skip("starts real services and containers; set WITR_TEST_MANAGERS=1")
	}
	h := newHarness(t, mode == "all")
	t.Run("version and help", h.starts)
	for name, run := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			run(t, h)
		})
	}
}

// starts checks that the program built starts and answers, whatever this
// system's managers are.
func (h *harness) starts(t *testing.T) {
	for flag, want := range map[string]string{"--version": "witr v", "--help": "Usage:"} {
		if out, err := exec.Command(h.witr, flag).CombinedOutput(); err != nil || !strings.Contains(string(out), want) {
			t.Errorf("witr %s: %v\n%s", flag, err, out)
		}
	}
}

func newHarness(t *testing.T, all bool) *harness {
	t.Helper()
	home, err := os.UserHomeDir()
	if err != nil {
		t.Fatal(err)
	}
	dir, err := os.MkdirTemp(home, "witr-managers-")
	if err != nil {
		t.Fatal(err)
	}
	h := &harness{all: all, dir: dir, suffix: letters(os.Getpid())}
	t.Cleanup(func() {
		err := os.RemoveAll(dir)
		// Windows keeps a program's file until it has ended.
		for i := 0; err != nil && runtime.GOOS == "windows" && i < 20; i++ {
			time.Sleep(500 * time.Millisecond)
			err = os.RemoveAll(dir)
		}
		if err != nil && canRoot() && runtime.GOOS != "windows" { // root's services write here too
			err = rootCommand("rm", "-rf", dir).Run()
		}
		if err != nil {
			t.Errorf("clean up %s: %v", dir, err)
		}
	})
	// Services of other users run what's in it.
	if err := os.Chmod(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	h.witr = h.build(t, "witr", "../../cmd/witr")
	h.probe = h.build(t, "probe", "./testdata/probe")
	return h
}

func (h *harness) build(t *testing.T, name, pkg string) string {
	t.Helper()
	bin := filepath.Join(h.dir, name)
	if runtime.GOOS == "windows" {
		bin += ".exe"
	}
	cmd := exec.Command("go", "build", "-o", bin, pkg)
	// Static: the probe is also all there is in a container's image.
	cmd.Env = append(os.Environ(), "CGO_ENABLED=0")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("build %s: %v\n%s", pkg, err, out)
	}
	return bin
}

// letters writes n in letters alone, which every manager takes in a name and
// none reads as an instance number.
func letters(n int) string {
	var b []byte
	for ; n > 0; n /= 26 {
		b = append(b, byte('a'+n%26))
	}
	return string(b)
}

// need skips the case, or in CI fails it, when ok is false.
func (h *harness) need(t *testing.T, ok bool, what string) {
	t.Helper()
	switch {
	case ok:
	case h.all:
		t.Fatalf("needs %s", what)
	default:
		t.Skipf("needs %s", what)
	}
}

func hasProgram(name string) bool {
	_, err := exec.LookPath(name)
	return err == nil
}

// command runs a command and returns its output, failing the test when it
// fails.
func command(t *testing.T, cmd *exec.Cmd) string {
	t.Helper()
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("%s: %v\n%s", strings.Join(cmd.Args, " "), err, out)
	}
	return strings.TrimSpace(string(out))
}

// root runs a command as root (an administrator on Windows).
func (h *harness) root(t *testing.T, args ...string) string {
	t.Helper()
	h.need(t, canRoot(), "root (sudo without a password)")
	return command(t, rootCommand(args...))
}

// cleanUp runs a command when the test ends, which fails when that does: what
// a test started has to be gone.
func cleanUp(t *testing.T, as func(...string) *exec.Cmd, args ...string) {
	t.Helper()
	t.Cleanup(func() {
		t.Helper()
		if out, err := as(args...).CombinedOutput(); err != nil {
			t.Errorf("clean up with %s: %v\n%s", strings.Join(args, " "), err, out)
		}
	})
}

// write puts a file in the case's own folder and returns its path.
func (h *harness) write(t *testing.T, name string, mode os.FileMode, text string) string {
	t.Helper()
	path := h.path(t, name)
	if err := os.WriteFile(path, []byte(text), mode); err != nil {
		t.Fatal(err)
	}
	return path
}

// path is a file of the case's own.
func (h *harness) path(t *testing.T, name string) string {
	t.Helper()
	dir := filepath.Join(h.dir, filepath.Base(t.Name()))
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	return filepath.Join(dir, name)
}

// pidIn waits for the PID a probe writes to path.
func pidIn(t *testing.T, path string, within time.Duration) int {
	t.Helper()
	for deadline := time.Now().Add(within); time.Now().Before(deadline); time.Sleep(100 * time.Millisecond) {
		if b, err := os.ReadFile(path); err == nil {
			pid, err := strconv.Atoi(strings.TrimSpace(string(b)))
			if err != nil {
				t.Fatalf("%s holds %q, not a PID", path, b)
			}
			return pid
		}
	}
	t.Fatalf("no process wrote its PID to %s within %s", path, within)
	return 0
}

// want is the answer witr should give. An empty field isn't checked, but exit
// always is: 0 means that witr finds nothing wrong with an ordinary service.
type want struct {
	source   model.SourceType
	name     string
	unitFile string
	details  map[string]string // parts of what Details holds
	about    string            // part of the source's description
	warning  string            // part of a warning
	exit     int
}

// check asks witr about pid, as this user and as root, and compares.
func (h *harness) check(t *testing.T, pid int, w want) {
	t.Helper()
	h.checkTarget(t, w, pid, "--pid", strconv.Itoa(pid))
}

// checkTarget asks witr about a target and compares; pid is the process it
// should find, or 0 when any will do.
func (h *harness) checkTarget(t *testing.T, w want, pid int, target ...string) {
	t.Helper()
	h.checkAs(t, h.askers(), w, pid, target...)
}

func (h *harness) checkAs(t *testing.T, askers []asker, w want, pid int, target ...string) {
	t.Helper()
	for _, who := range askers {
		r, exit, out := h.ask(t, who, target...)
		as := fmt.Sprintf("%switr %s", who.name, strings.Join(target, " "))
		var wrong []string
		differs := func(what string, got, want any) {
			wrong = append(wrong, fmt.Sprintf("%s is %q, want %q", what, fmt.Sprint(got), fmt.Sprint(want)))
		}
		if pid != 0 && r.Process.PID != pid {
			differs("the process", r.Process.PID, pid)
		}
		if r.Source.Type != w.source {
			differs("Source.Type", r.Source.Type, w.source)
		}
		if r.Source.Name != w.name {
			differs("Source.Name", r.Source.Name, w.name)
		}
		if w.unitFile != "" && r.Source.UnitFile != w.unitFile {
			differs("Source.UnitFile", r.Source.UnitFile, w.unitFile)
		}
		if !strings.Contains(r.Source.Description, w.about) {
			differs("Source.Description", r.Source.Description, w.about)
		}
		for key, part := range w.details {
			if !strings.Contains(r.Source.Details[key], part) {
				differs("Source.Details["+key+"]", r.Source.Details[key], part)
			}
		}
		if !strings.Contains(strings.Join(r.Warnings, "\n"), w.warning) {
			differs("Warnings", r.Warnings, w.warning)
		}
		if exit != w.exit {
			differs("the exit code", exit, w.exit)
		}
		if len(wrong) > 0 {
			t.Errorf("%s: %s\n%s", as, strings.Join(wrong, "; "), out)
		}
	}
}

func thisUser(args ...string) *exec.Cmd { return exec.Command(args[0], args[1:]...) }

// asker is a user to run witr as: what a user may not see must not change the
// answer.
type asker struct {
	name string
	cmd  func(args ...string) *exec.Cmd
}

func (h *harness) askers() []asker {
	who := []asker{{"", thisUser}}
	if !isRoot() && canRoot() {
		who = append(who, asker{"sudo ", rootCommand})
	}
	return who
}

// ask runs witr --json and returns its answer, exit code and output.
func (h *harness) ask(t *testing.T, who asker, target ...string) (model.Result, int, string) {
	t.Helper()
	cmd := who.cmd(append(append([]string{h.witr}, target...), "--json")...)
	var out, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &stderr
	err := cmd.Run()
	var ee *exec.ExitError
	if err != nil && !errors.As(err, &ee) {
		t.Fatalf("%s: %v", strings.Join(cmd.Args, " "), err)
	}
	var r model.Result
	if err := json.Unmarshal(out.Bytes(), &r); err != nil {
		t.Fatalf("%s: %v\n%s%s", strings.Join(cmd.Args, " "), err, out.String(), stderr.String())
	}
	return r, cmd.ProcessState.ExitCode(), out.String()
}
