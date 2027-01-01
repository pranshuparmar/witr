//go:build freebsd

package target

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/pranshuparmar/witr/internal/sysbin"
)

// ownPSListed returns the PID of the ps psNameRows ran, if its rows list it.
// The kernel's process table, which name lookups read first, runs no ps;
// psNameRows is the fallback. witr's ps is told apart from other programs'
// by its command line (argv[0] is ps's full path), and by having exited.
func ownPSListed(t *testing.T, _ int) int {
	t.Helper()
	rows, err := psNameRows()
	if err != nil {
		t.Skip(err)
	}
	for _, r := range rows {
		if strings.HasSuffix(r.args, "ps -axww -o pid -o comm -o args") && gone(r.pid) {
			return r.pid
		}
	}
	return 0
}

// --exact finds a long name by the 19 characters ps, top and pgrep show, as
// well as by the whole name; a shorter name only by itself.
func TestNameRowNamedExactly(t *testing.T) {
	long := nameRow{comm: "sleep-for-a-very-long-while", raw: "sleep-for-a-very-lo"}
	for name, want := range map[string]bool{
		"sleep-for-a-very-long-while": true,
		"sleep-for-a-very-lo":         true,
		"sleep-for-a-very-l":          false,
		"sleep":                       false,
	} {
		if got := long.namedExactly(name); got != want {
			t.Errorf("namedExactly(%q) = %v, want %v", name, got, want)
		}
	}
	short := nameRow{comm: "sshd", raw: "sshd"}
	if !short.namedExactly("sshd") || short.namedExactly("ssh") {
		t.Error("a short name matches only itself")
	}
}

// A service goes by the name its script gives itself, too: the base system's
// bgfsck calls itself background_fsck.
func TestServiceCalled(t *testing.T) {
	if _, err := os.Stat("/etc/rc.d/bgfsck"); err != nil {
		t.Skip(err)
	}
	if names, _ := serviceCalled("bgfsck"); !slices.Equal(names, []string{"bgfsck", "background_fsck"}) {
		t.Errorf("bgfsck is called %q", names)
	}
	if fit := serviceFit("bgfsck", "background_fsck"); fit != IsName {
		t.Errorf("background_fsck for bgfsck: %v", fit)
	}
	if names, _ := serviceCalled("witr-no-such-service"); !slices.Equal(names, []string{"witr-no-such-service"}) {
		t.Errorf("a service without a script is called %q", names)
	}
}

// An rc.d script whose status hangs doesn't hold up a lookup for good, and is
// ended with what it started. An answer counts, though something the script
// started still holds the output open.
func TestServiceStatusHangs(t *testing.T) {
	dir := t.TempDir()
	path, child := filepath.Join(dir, "service"), filepath.Join(dir, "child")
	fake := func(script string) {
		if err := os.WriteFile(path, []byte("#!/bin/sh\n"+script), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	oldWait := serviceStatusWait
	old, had := sysbin.Locations["service"]
	serviceStatusWait, sysbin.Locations["service"] = time.Second, path
	t.Cleanup(func() {
		serviceStatusWait = oldWait
		if had {
			sysbin.Locations["service"] = old
		} else {
			delete(sysbin.Locations, "service")
		}
	})
	fake("sleep 5 &\necho 'web is running as pid 42.'\n")
	if pid, err := resolveRcServicePID("witr-no-such-service"); err == nil {
		t.Errorf("service was asked about a name that no script has: %d", pid)
	}
	oldHas := hasRcScript
	t.Cleanup(func() { hasRcScript = oldHas })
	hasRcScript = func(string) bool { return true }
	if pid, err := resolveRcServicePID("witr-no-such-service"); pid != 42 {
		t.Errorf("found %d, %v; want 42", pid, err)
	}
	fake("sleep 60 &\necho $! >'" + child + "'\nwait\n")
	start := time.Now()
	if pid, err := resolveRcServicePID("witr-no-such-service"); err == nil {
		t.Errorf("found %d", pid)
	}
	if took := time.Since(start); took > 20*time.Second {
		t.Errorf("took %v", took)
	}
	text, err := os.ReadFile(child)
	if err != nil {
		t.Fatal(err)
	}
	pid, err := strconv.Atoi(strings.TrimSpace(string(text)))
	if err != nil {
		t.Fatal(err)
	}
	for range 50 {
		if syscall.Kill(pid, 0) != nil {
			return
		}
		time.Sleep(100 * time.Millisecond)
	}
	t.Errorf("the script's sleep (pid %d) still runs", pid)
}

// gone reports whether pid no longer exists.
func gone(pid int) bool {
	return errors.Is(syscall.Kill(pid, 0), syscall.ESRCH)
}
