package app

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"runtime"
	"strings"
	"testing"

	"github.com/pranshuparmar/witr/internal/output"
	procpkg "github.com/pranshuparmar/witr/internal/proc"
	"github.com/pranshuparmar/witr/internal/target"
	"github.com/pranshuparmar/witr/pkg/model"
	"github.com/spf13/cobra"
)

func TestHandleResolveError(t *testing.T) {
	newCmd := func() *cobra.Command {
		cmd := &cobra.Command{}
		var errBuf bytes.Buffer
		cmd.SetErr(&errBuf)
		cmd.SetOut(&errBuf)
		return cmd
	}

	t.Run("generic not-found maps to ExitNotFound", func(t *testing.T) {
		var outw bytes.Buffer
		var jsonResults []string
		code := handleResolveError(newCmd(), &outw, output.NewPrinter(&outw),
			model.Target{Type: model.TargetName, Value: "ghost"},
			errors.New("no matching process found"),
			appFlags{}, false, &jsonResults)
		if code != ExitNotFound {
			t.Errorf("code = %d, want %d (ExitNotFound)", code, ExitNotFound)
		}
	})

	t.Run("unsupported target maps to ExitInvalidInput", func(t *testing.T) {
		var outw bytes.Buffer
		var jsonResults []string
		code := handleResolveError(newCmd(), &outw, output.NewPrinter(&outw),
			model.Target{Type: model.TargetFile, Value: "/x"},
			target.ErrUnsupported,
			appFlags{}, false, &jsonResults)
		if code != ExitInvalidInput {
			t.Errorf("code = %d, want %d (ExitInvalidInput)", code, ExitInvalidInput)
		}
	})

	t.Run("multi-mode JSON appends an error entry", func(t *testing.T) {
		var outw bytes.Buffer
		var jsonResults []string
		handleResolveError(newCmd(), &outw, output.NewPrinter(&outw),
			model.Target{Type: model.TargetName, Value: "ghost"},
			errors.New("no matching process found"),
			appFlags{json: true}, true, &jsonResults)
		if len(jsonResults) != 1 {
			t.Errorf("expected 1 JSON error entry, got %d", len(jsonResults))
		}
	})
}

// A port no visible process holds is explained by the container publishing it
// when there is one; otherwise it is a permission problem (exit 3), with the
// sudo hint in text and a {Target, Error} entry under --json.
func TestHandleResolveErrorOwnerUnknown(t *testing.T) {
	orig, origHidden := containerByPort, ownersHidden
	defer func() { containerByPort, ownersHidden = orig, origHidden }()
	ownersHidden = func() bool { return true }
	lookups := 0
	containerByPort = func(port int, proto string) (*model.ContainerMatch, error) {
		if port != 18090 || proto != "" {
			t.Errorf("container lookup for %d/%q, want 18090 over either protocol", port, proto)
		}
		lookups++
		return nil, nil
	}
	port := model.Target{Type: model.TargetPort, Value: "18090"}
	run := func(err error, flags appFlags, multi bool) (int, string, string, []string) {
		cmd := &cobra.Command{}
		var out, errOut bytes.Buffer
		cmd.SetOut(&out)
		cmd.SetErr(&errOut)
		var jsonResults []string
		code := handleResolveError(cmd, &out, output.NewPrinter(&out), port, err, flags, multi, &jsonResults)
		return code, out.String(), errOut.String(), jsonResults
	}

	if code, _, errOut, _ := run(target.ErrSocketOwnerUnknown, appFlags{}, false); code != ExitPermission || !strings.Contains(errOut, "Try running with sudo") {
		t.Errorf("text: exit %d, stderr %q", code, errOut)
	}
	code, out, _, _ := run(target.ErrSocketOwnerUnknown, appFlags{json: true}, false)
	var entry struct {
		Target model.Target
		Error  string
	}
	if code != ExitPermission || json.Unmarshal([]byte(out), &entry) != nil || entry.Target.Value != "18090" || !strings.Contains(entry.Error, "try sudo") {
		t.Errorf("json: exit %d, stdout %q", code, out)
	}
	if code, out, _, _ := run(target.ErrSocketOwnerUnknown, appFlags{}, true); code != ExitPermission || !strings.Contains(out, "Error: socket found but owning process not detected") {
		t.Errorf("multi-target: exit %d, output %q", code, out)
	}
	if code, _, _, results := run(target.ErrSocketOwnerUnknown, appFlags{json: true}, true); code != ExitPermission || len(results) != 1 {
		t.Errorf("multi-target json: exit %d, %d entries", code, len(results))
	}
	if code, _, _, _ := run(errors.New("no process listening on port 18090"), appFlags{}, false); code != ExitNotFound {
		t.Errorf("nothing on the port: exit %d, want %d", code, ExitNotFound)
	}
	if lookups != 5 {
		t.Errorf("container lookups = %d, want one per port failure", lookups)
	}

	// A name target never goes looking for containers.
	lookups = 0
	cmd := &cobra.Command{}
	cmd.SetErr(&bytes.Buffer{})
	var buf bytes.Buffer
	handleResolveError(cmd, &buf, output.NewPrinter(&buf), model.Target{Type: model.TargetName, Value: "ghost"}, errors.New("no matching process found"), appFlags{}, false, nil)
	if lookups != 0 {
		t.Errorf("a name target looked up containers")
	}
}

// A container runtime that didn't answer may publish the port, so a port no
// visible process holds is neither "try sudo" nor "nothing there": witr says
// it can't tell (exit 5).
func TestHandleResolveErrorRuntimeTimeout(t *testing.T) {
	orig, origHidden := containerByPort, ownersHidden
	defer func() { containerByPort, ownersHidden = orig, origHidden }()
	ownersHidden = func() bool { return true }
	containerByPort = func(int, string) (*model.ContainerMatch, error) {
		return nil, &procpkg.RuntimeTimeoutError{Runtimes: []string{"podman"}}
	}
	port := model.Target{Type: model.TargetPort, Value: "18093"}
	cmd := &cobra.Command{}
	var out, errOut bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetErr(&errOut)
	code := handleResolveError(cmd, &out, output.NewPrinter(&out), port, target.ErrSocketOwnerUnknown, appFlags{}, false, nil)
	if code != ExitInternalError || !strings.Contains(errOut.String(), "can't tell which container publishes port 18093: podman didn't answer") || strings.Contains(errOut.String(), "sudo") {
		t.Errorf("exit %d, stderr %q", code, errOut.String())
	}
}

// When the port's socket shows whose it is, every output mode says so.
func TestHandleResolveErrorNamesHiddenOwner(t *testing.T) {
	orig, origHidden := containerByPort, ownersHidden
	defer func() { containerByPort, ownersHidden = orig, origHidden }()
	ownersHidden = func() bool { return true }
	containerByPort = func(int, string) (*model.ContainerMatch, error) { return nil, nil }
	err := fmt.Errorf("%w; it belongs to postgres", target.ErrSocketOwnerUnknown)
	port := model.Target{Type: model.TargetPort, Value: "5432"}

	cmd := &cobra.Command{}
	var out, errOut bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetErr(&errOut)
	if code := handleResolveError(cmd, &out, output.NewPrinter(&out), port, err, appFlags{}, false, nil); code != ExitPermission || !strings.Contains(errOut.String(), "it belongs to postgres") || !strings.Contains(errOut.String(), "sudo") {
		t.Errorf("text: exit %d, stderr %q", code, errOut.String())
	}

	out.Reset()
	var entry struct{ Error string }
	if code := handleResolveError(cmd, &out, output.NewPrinter(&out), port, err, appFlags{json: true}, false, nil); code != ExitPermission || json.Unmarshal(out.Bytes(), &entry) != nil ||
		entry.Error != "socket found but owning process not detected; it belongs to postgres (try sudo)" {
		t.Errorf("json: exit %d, stdout %q", code, out.String())
	}
}

// Run as root (or on Windows), a socket no process holds isn't hidden: it's
// held from outside this system, so the answer is "not found here", not sudo.
func TestHandleResolveErrorHeldOutside(t *testing.T) {
	orig, origHidden, origWSL := containerByPort, ownersHidden, onWSL
	defer func() { containerByPort, ownersHidden, onWSL = orig, origHidden, origWSL }()
	containerByPort = func(int, string) (*model.ContainerMatch, error) { return nil, nil }
	ownersHidden = func() bool { return false }
	err := fmt.Errorf("%w; it belongs to root", target.ErrSocketOwnerUnknown)
	port := model.Target{Type: model.TargetPort, Value: "6443"}
	run := func(flags appFlags) (int, string, string) {
		cmd := &cobra.Command{}
		var out, errOut bytes.Buffer
		cmd.SetOut(&out)
		cmd.SetErr(&errOut)
		code := handleResolveError(cmd, &out, output.NewPrinter(&out), port, err, flags, false, nil)
		return code, out.String(), errOut.String()
	}

	for _, wsl := range []bool{true, false} {
		onWSL = func() bool { return wsl }
		code, _, errOut := run(appFlags{})
		if code != ExitNotFound || strings.Contains(errOut, "sudo") || !strings.Contains(errOut, "it belongs to root") || !strings.Contains(errOut, "No process") {
			t.Errorf("wsl=%v: exit %d, stderr %q", wsl, code, errOut)
		}
		// FreeBSD has no WSL, and its own hint: the kernel holds the socket.
		if (wsl && runtime.GOOS != "freebsd") != strings.Contains(errOut, "another distro") {
			t.Errorf("wsl=%v: stderr %q", wsl, errOut)
		}
	}
	code, out, _ := run(appFlags{json: true})
	var entry struct{ Error string }
	if code != ExitNotFound || json.Unmarshal([]byte(out), &entry) != nil ||
		entry.Error != "socket found but owning process not detected; it belongs to root (no process on this system holds it)" {
		t.Errorf("json: exit %d, stdout %q", code, out)
	}
}

// When macOS hides other users' sockets, a port none of this user's processes
// uses is a permission problem (exit 3), never "no process listening": the
// container check still comes first, and every output mode says to try sudo.
func TestHandleResolveErrorSocketsHidden(t *testing.T) {
	orig := containerByPort
	defer func() { containerByPort = orig }()
	lookups := 0
	containerByPort = func(int, string) (*model.ContainerMatch, error) { lookups++; return nil, nil }
	err := fmt.Errorf("no process of yours is listening on port 5353, and %w", target.ErrSocketsHidden)
	port := model.Target{Type: model.TargetPort, Value: "5353"}
	run := func(flags appFlags, multi bool) (int, string, string, []string) {
		cmd := &cobra.Command{}
		var out, errOut bytes.Buffer
		cmd.SetOut(&out)
		cmd.SetErr(&errOut)
		var jsonResults []string
		code := handleResolveError(cmd, &out, output.NewPrinter(&out), port, err, flags, multi, &jsonResults)
		return code, out.String(), errOut.String(), jsonResults
	}

	if code, _, errOut, _ := run(appFlags{}, false); code != ExitPermission || !strings.Contains(errOut, "other users' sockets are hidden from witr") || !strings.Contains(errOut, "Try running with sudo") {
		t.Errorf("text: exit %d, stderr %q", code, errOut)
	}
	code, out, _, _ := run(appFlags{json: true}, false)
	var entry struct{ Error string }
	if code != ExitPermission || json.Unmarshal([]byte(out), &entry) != nil ||
		entry.Error != "no process of yours is listening on port 5353, and other users' sockets are hidden from witr (try sudo)" {
		t.Errorf("json: exit %d, stdout %q", code, out)
	}
	// With several targets the section carries what one target prints on
	// stderr, hint included.
	if code, out, _, _ := run(appFlags{}, true); code != ExitPermission || !strings.HasPrefix(out, "Error: no process of yours") || !strings.Contains(out, "\nmacOS hides other users' sockets") || !strings.Contains(out, "Try running with sudo") {
		t.Errorf("multi-target: exit %d, output %q", code, out)
	}
	if lookups != 3 {
		t.Errorf("container lookups = %d, want one per failure", lookups)
	}

	// The Intel build under Rosetta is restricted however it's signed, so
	// the explanation names Rosetta, not re-signing. Only the explanation is
	// compared: the sudo line after it repeats the test's own arguments.
	explanation := func() string {
		_, _, errOut, _ := run(appFlags{}, false)
		text, _, _ := strings.Cut(errOut, "Try running with sudo")
		return text
	}
	origRosetta := runsUnderRosetta
	defer func() { runsUnderRosetta = origRosetta }()
	runsUnderRosetta = func() bool { return true }
	if text := explanation(); !strings.Contains(text, "Rosetta") || strings.Contains(text, "re-signed") {
		t.Errorf("under Rosetta, stderr %q", text)
	}
	runsUnderRosetta = func() bool { return false }
	if text := explanation(); strings.Contains(text, "Rosetta") || !strings.Contains(text, "re-signed") {
		t.Errorf("native, stderr %q", text)
	}
}

func TestSocketTableHiddenNoteNamesCause(t *testing.T) {
	orig := runsUnderRosetta
	defer func() { runsUnderRosetta = orig }()
	runsUnderRosetta = func() bool { return true }
	if n := socketTableHiddenNote(); !strings.Contains(n, "Rosetta") || strings.Contains(n, "re-signed") || !strings.Contains(n, "sudo") {
		t.Errorf("Rosetta note: %q", n)
	}
	runsUnderRosetta = func() bool { return false }
	if n := socketTableHiddenNote(); strings.Contains(n, "Rosetta") || !strings.Contains(n, "re-signed") {
		t.Errorf("native note: %q", n)
	}
}

// runTarget runs processTarget for one target, returning its exit code,
// stdout and stderr.
func runTarget(tgt model.Target, flags appFlags) (int, string, string) {
	cmd := &cobra.Command{}
	var out, errOut bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetErr(&errOut)
	var jsonResults []string
	code := processTarget(cmd, &out, output.NewPrinter(&out), tgt, flags, false, &jsonResults)
	return code, out.String(), errOut.String()
}

// --env looks a target up as the main command does, so a lookup the
// sentinel errors explain gets the same exit code and next step with --env
// as without: another user's file or socket is a permission problem with a
// sudo hint, never an internal error or "not found".
func TestEnvResolveErrorsMatchMainCommand(t *testing.T) {
	origResolve, origByPort, origHidden, origWSL := resolveTarget, containerByPort, ownersHidden, onWSL
	defer func() {
		resolveTarget, containerByPort, ownersHidden, onWSL = origResolve, origByPort, origHidden, origWSL
	}()
	containerByPort = func(int, string) (*model.ContainerMatch, error) { return nil, nil }
	onWSL = func() bool { return false }
	file := model.Target{Type: model.TargetFile, Value: "/etc/shells"}
	port := model.Target{Type: model.TargetPort, Value: "5353"}

	for _, tc := range []struct {
		name   string
		tgt    model.Target
		err    error
		hidden bool
		code   int
		hint   string
	}{
		{"another user's file", file, fmt.Errorf("%w: /etc/shells; it belongs to root", target.ErrFileHolderHidden), true, ExitPermission, "Try running with sudo"},
		{"sockets hidden", port, fmt.Errorf("no process of yours is listening on port 5353, and %w", target.ErrSocketsHidden), true, ExitPermission, "Try running with sudo"},
		{"socket owner hidden", port, target.ErrSocketOwnerUnknown, true, ExitPermission, "Try running with sudo"},
		{"socket held outside", port, target.ErrSocketOwnerUnknown, false, ExitNotFound, "No process on this system holds the socket"},
		{"nothing on the port", port, target.NotFound("no process listening on port 5353"), true, ExitNotFound, "No matching process"},
	} {
		resolveTarget = func(model.Target, bool) ([]int, error) { return nil, tc.err }
		ownersHidden = func() bool { return tc.hidden }
		for _, env := range []bool{false, true} {
			code, out, errOut := runTarget(tc.tgt, appFlags{env: env})
			if code != tc.code || out != "" || !strings.Contains(errOut, tc.hint) {
				t.Errorf("%s, env %v: exit %d, stdout %q, stderr %q; want exit %d and %q", tc.name, env, code, out, errOut, tc.code, tc.hint)
			}
			code, out, _ = runTarget(tc.tgt, appFlags{env: env, json: true})
			var entry struct{ Error string }
			if code != tc.code || json.Unmarshal([]byte(out), &entry) != nil || entry.Error == "" {
				// Not stdout itself: it could hold an environment.
				t.Errorf("%s, env %v, json: exit %d, error %q", tc.name, env, code, entry.Error)
			}
		}
	}
}

// As root without CAP_SYS_PTRACE (a container's root, by default), other
// users' open files and sockets are hidden as from any user: a file or port
// another user's process may hold is a permission problem, exit 3, and the
// next step is that capability, not sudo.
func TestResolveFailureRootWithoutPtrace(t *testing.T) {
	origLacks, origHidden, origWSL := rootLacksPtrace, ownersHidden, onWSL
	defer func() { rootLacksPtrace, ownersHidden, onWSL = origLacks, origHidden, origWSL }()
	rootLacksPtrace = func() bool { return true }
	ownersHidden = func() bool { return true }
	onWSL = func() bool { return false }
	file := model.Target{Type: model.TargetFile, Value: "/srv/app.log"}
	port := model.Target{Type: model.TargetPort, Value: "5432"}
	for _, tc := range []struct {
		name string
		tgt  model.Target
		err  error
	}{
		{"another user's file", file, fmt.Errorf("%w: /srv/app.log; it belongs to postgres", target.ErrFileHolderHidden)},
		{"another user's socket", port, target.ErrSocketOwnerUnknown},
	} {
		brief, full, code := resolveFailure(tc.tgt, tc.err)
		if code != ExitPermission || !strings.HasSuffix(brief, " (needs CAP_SYS_PTRACE)") || !strings.Contains(full, "--cap-add SYS_PTRACE") || strings.Contains(full, "sudo") {
			t.Errorf("%s: exit %d, brief %q, full %q; want exit 3 and the capability, not sudo", tc.name, code, brief, full)
		}
	}
}

// ownersHidden: root sees every socket's owner only with CAP_SYS_PTRACE.
func TestOwnersHiddenRoot(t *testing.T) {
	if runtime.GOOS != "linux" || os.Geteuid() != 0 {
		t.Skip("root on Linux only")
	}
	orig := rootLacksPtrace
	defer func() { rootLacksPtrace = orig }()
	for _, lacks := range []bool{false, true} {
		rootLacksPtrace = func() bool { return lacks }
		if got := ownersHidden(); got != lacks {
			t.Errorf("root, CAP_SYS_PTRACE lacking %v: ownersHidden = %v", lacks, got)
		}
	}
}

// witr --port --env on a port published for a container shows the
// environment of the container's main process, as witr --port explains that
// process, not the forwarder's (docker-proxy, gvproxy, rootlessport); when
// the main process isn't visible here, it fails as witr --container --env
// does.
func TestEnvPublishedPort(t *testing.T) {
	origResolve, origPublished, origMain, origByPort := resolveTarget, publishedContainer, containerMainPID, containerByPort
	defer func() {
		resolveTarget, publishedContainer, containerMainPID, containerByPort = origResolve, origPublished, origMain, origByPort
	}()
	forwarder, main := os.Getppid(), os.Getpid()
	match := &model.ContainerMatch{Runtime: "witr-test", ID: "5d9581a8eafb", Name: "web", Image: "nginx", State: "running", Health: "healthy"}
	port := model.Target{Type: model.TargetPort, Value: "18095"}
	containerByPort = func(int, string) (*model.ContainerMatch, error) { return match, nil }
	// envPID is the PID whose environment --env --json showed, or the error.
	envPID := func() (int, int, string) {
		code, out, errOut := runTarget(port, appFlags{env: true, json: true})
		var entry struct {
			PID   int
			Error string
		}
		if err := json.Unmarshal([]byte(out), &entry); err != nil {
			return code, 0, "stdout isn't JSON, stderr " + errOut
		}
		return code, entry.PID, entry.Error
	}

	for _, how := range []string{"forwarder", "no visible holder"} {
		if how == "forwarder" {
			resolveTarget = func(model.Target, bool) ([]int, error) { return []int{forwarder}, nil }
			publishedContainer = func(p int, pids []int) (*model.ContainerMatch, []string, error) {
				if p != 18095 || len(pids) != 1 || pids[0] != forwarder {
					t.Errorf("published container looked up for port %d, pids %v", p, pids)
				}
				return match, []string{"gvproxy"}, nil
			}
		} else {
			resolveTarget = func(model.Target, bool) ([]int, error) { return nil, target.ErrSocketOwnerUnknown }
			publishedContainer = func(int, []int) (*model.ContainerMatch, []string, error) { return nil, nil, nil }
		}

		containerMainPID = func(m *model.ContainerMatch) int {
			if m != match {
				t.Errorf("main process looked up for %+v", m)
			}
			return main
		}
		if code, pid, msg := envPID(); code != ExitOK || pid != main {
			t.Errorf("%s: exit %d, environment of pid %d (%s); want the container's main process, %d", how, code, pid, msg, main)
		}

		containerMainPID = func(*model.ContainerMatch) int { return 0 }
		if code, pid, msg := envPID(); code != ExitNotFound || pid != 0 || msg != "container web has no process visible from here" {
			t.Errorf("%s, main process not visible: exit %d, pid %d, error %q", how, code, pid, msg)
		}
		code, out, errOut := runTarget(port, appFlags{env: true})
		if code != ExitNotFound || out != "" || !strings.HasPrefix(errOut, "container web has no process visible from here\n") {
			// Not stdout itself: it could hold an environment.
			t.Errorf("%s, main process not visible, text: exit %d, %d bytes on stdout, stderr %q", how, code, len(out), errOut)
		}
		// Without --env the runtime's view of the container answers.
		if code, out, _ := runTarget(port, appFlags{short: true}); code != ExitOK || !strings.Contains(out, "web") {
			t.Errorf("%s, main process not visible, no --env: exit %d, stdout %q", how, code, out)
		}
	}
}

// The sudo hint's command can be pasted: each argument stays one word, and
// nothing in it runs.
func TestSudoCommand(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("no hint there names sudo")
	}
	for _, tc := range []struct {
		args []string
		want string
	}{
		{[]string{"witr", "--port", "5432"}, "sudo witr --port 5432"},
		{[]string{"/usr/local/bin/witr", "--file", "/tmp/MinGW Makefiles.rst"}, "sudo /usr/local/bin/witr --file '/tmp/MinGW Makefiles.rst'"},
		{[]string{"witr", "$(rm -rf ~)"}, `sudo witr '$(rm -rf ~)'`},
		{[]string{"witr", "it's"}, `sudo witr 'it'\''s'`},
	} {
		if got := sudoCommand(tc.args); got != tc.want {
			t.Errorf("sudoCommand(%q) = %q, want %q", tc.args, got, tc.want)
		}
	}
}
