//go:build linux || darwin || freebsd

package proc

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// fakeRuntime writes a stand-in for bin that runs script, first on PATH.
func fakeRuntime(t *testing.T, bin, script string) string {
	t.Helper()
	asUser(t)
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, bin), []byte("#!/bin/sh\n"+script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	return dir
}

// asUser has runtimes run as they do for an ordinary user, so a test's
// stand-ins answer when the tests run as root too: root runs a runtime only
// from folders only root can change (a temporary folder isn't one), and also
// lists root's and other users' stores.
func asUser(t *testing.T) {
	t.Helper()
	if os.Geteuid() != 0 {
		return
	}
	command, available, visible, owners := runtimeCommand, binAvailable, rootStoreVisible, rootlessOwners
	t.Cleanup(func() {
		runtimeCommand, binAvailable, rootStoreVisible, rootlessOwners = command, available, visible, owners
	})
	runtimeCommand = func(ctx context.Context, bin string, args ...string) *exec.Cmd {
		return exec.CommandContext(ctx, bin, args...)
	}
	binAvailable = func(name string) bool {
		_, err := exec.LookPath(name)
		return err == nil
	}
	rootStoreVisible = func(string) bool { return false }
	rootlessOwners = func(string) []int { return nil }
}

func listRow(id, name string) string {
	return strings.Join([]string{id, name, "alpine", "sleep", "running", "Up", "", "", "", "", "null"}, listFieldSep)
}

// Under sudo, Podman runs as the sudo user, so root's own (rootful)
// containers are listed by root too, and later commands about them run as
// root.
func TestRootStoreListedUnderSudo(t *testing.T) {
	user, root := strings.Repeat("d", 64), strings.Repeat("e", 64)
	fakeRuntime(t, "podman", "printf '%s\\n' '"+listRow(user, "mine")+"'\n")
	rootDir := t.TempDir()
	rootPodman := filepath.Join(rootDir, "podman")
	log := filepath.Join(rootDir, "calls")
	script := "#!/bin/sh\necho \"$1\" >> " + log + "\ncase \"$1\" in\nps) printf '%s\\n' '" + listRow(root, "rootful") + "' ;;\ninspect) echo '{\"Id\":\"" + root + "\",\"State\":{\"Pid\":4242}}' ;;\nesac\n"
	if err := os.WriteFile(rootPodman, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	origVisible, origRoot := rootStoreVisible, rootCommand
	defer func() { rootStoreVisible, rootCommand = origVisible, origRoot }()
	rootStoreVisible = func(bin string) bool { return bin == "podman" }
	rootCommand = func(ctx context.Context, bin string, args ...string) *exec.Cmd {
		return exec.CommandContext(ctx, rootPodman, args...)
	}

	got, err := dockerLikeList("podman", "podman")
	if err != nil || len(got) != 2 {
		t.Fatalf("listing = %d containers, %v; want the user's and root's", len(got), err)
	}
	if _, ok := ownerOf("podman", user); ok {
		t.Error("the user's container should keep the usual command")
	}
	if uid, ok := ownerOf("podman", root); !ok || uid != 0 {
		t.Errorf("root's container owner = %d, %v; want root", uid, ok)
	}
	if pid := dockerLikeHostPID("podman", root); pid != 4242 {
		t.Errorf("root's container's PID = %d, want 4242 from root's inspect", pid)
	}
	if data, _ := os.ReadFile(log); strings.Join(strings.Fields(string(data)), " ") != "ps inspect" {
		t.Errorf("root's runtime calls = %q", data)
	}

	// Without sudo (or with no rootful store) only the usual command lists.
	rootStoreVisible = func(string) bool { return false }
	if got, _ := dockerLikeList("podman", "podman"); len(got) != 1 {
		t.Errorf("without a root store: %d containers, want 1", len(got))
	}
}

// A runtime that doesn't answer in time is a RuntimeTimeoutError, never an
// empty listing.
func TestListingTimeout(t *testing.T) {
	fakeRuntime(t, "podman", "exec sleep 5\n")
	start := time.Now()
	got, err := dockerLikeListWithin(300*time.Millisecond, "podman", "podman")
	var te *RuntimeTimeoutError
	if !errors.As(err, &te) || len(got) != 0 || strings.Join(te.Runtimes, ",") != "podman" {
		t.Fatalf("got %v, %v; want a podman timeout", got, err)
	}
	if took := time.Since(start); took > 3*time.Second {
		t.Errorf("the listing took %v after its limit", took)
	}
	if !strings.Contains(err.Error(), "podman didn't answer within") {
		t.Errorf("message %q", err)
	}

	// A runtime that fails at once (its daemon isn't running) isn't a timeout.
	fakeRuntime(t, "podman", "echo 'Cannot connect to Podman' >&2; exit 125\n")
	if _, err := dockerLikeList("podman", "podman"); err == nil || errors.As(err, &te) {
		t.Errorf("failing runtime: %v, want a plain error", err)
	}
}
