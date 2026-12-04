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

	"github.com/pranshuparmar/witr/internal/batch"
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
// lists root's and other users' stores. A runtime that works only as root
// (Podman on FreeBSD) runs as any other does.
func asUser(t *testing.T) {
	t.Helper()
	rootOnly := rootOnlyBins
	rootOnlyBins = map[string]bool{}
	t.Cleanup(func() { rootOnlyBins = rootOnly })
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

// In a run over many containers, a runtime that doesn't answer in time is
// asked once: no second listing, and no inspect per container, each of
// which would wait out its own timeout.
func TestStalledRuntimeAskedOnce(t *testing.T) {
	calls := filepath.Join(t.TempDir(), "calls")
	fakeRuntime(t, "podman", "echo \"$1\" >> '"+calls+"'\nexec sleep 5\n")
	defer func(d time.Duration) { runtimeQueryTimeout = d }(runtimeQueryTimeout)
	runtimeQueryTimeout = time.Second
	end := batch.Begin()
	defer end()
	start := time.Now()
	if _, err := listedContainers("podman"); err == nil {
		t.Fatal("a stalled runtime listed containers")
	}
	for range 3 {
		if _, ok := inspectContainer("podman", strings.Repeat("ab", 32)); ok {
			t.Fatal("a stalled runtime inspected a container")
		}
	}
	if took := time.Since(start); took > 4*time.Second {
		t.Errorf("took %v", took)
	}
	// The one listing may be cut off before it logs itself, on a busy host.
	data, _ := os.ReadFile(calls)
	if got := strings.Fields(string(data)); len(got) > 1 || len(got) == 1 && got[0] != "ps" {
		t.Errorf("the runtime was asked %q, want one ps at most", got)
	}
}

// In a run, each store's inspect gets its own time: stores that each answer
// in time, though not all within one store's time, are not a stalled runtime.
// One that doesn't answer is.
func TestPrefetchOwnerOwnDeadline(t *testing.T) {
	id := strings.Repeat("f1", 32)
	fakeRuntime(t, "podman", "sleep 1.2\necho '{\"Id\":\""+id+"\",\"State\":{\"Pid\":4242}}'\n")
	defer func(d time.Duration) { runtimeQueryTimeout = d }(runtimeQueryTimeout)
	runtimeQueryTimeout = time.Second // each store: 2 s
	for i := range 2 {
		if !prefetchOwner("podman", -1, []string{id}) {
			t.Fatalf("store %d answered in its time but counted as stalled", i)
		}
	}
	inspectMu.Lock()
	c, ok := inspectCache["podman|"+id]
	delete(inspectCache, "podman|"+id)
	inspectMu.Unlock()
	if !ok || !c.ok || c.doc.State.Pid != 4242 {
		t.Errorf("kept document = %+v, %v", c, ok)
	}
	fakeRuntime(t, "podman", "exec sleep 6\n")
	if prefetchOwner("podman", -1, []string{id}) {
		t.Error("a store that didn't answer didn't count as stalled")
	}
}

// A runtime that is a wrapper whose program outlives it (holding the output
// open) is still bounded by the timeout.
func TestRuntimeOutputWrapperBounded(t *testing.T) {
	fakeRuntime(t, "podman", "sleep 4 &\nexec sleep 4\n")
	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel()
	start := time.Now()
	if _, err := runtimeOutputForID(ctx, "podman", "x", "inspect", "x"); err == nil {
		t.Fatal("a hung runtime answered")
	}
	if took := time.Since(start); took > 3*time.Second {
		t.Errorf("a wrapper's child kept the read waiting %v", took)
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
