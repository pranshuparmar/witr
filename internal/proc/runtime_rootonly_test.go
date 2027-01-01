//go:build linux || darwin || freebsd

package proc

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// rootOnlyPodman makes podman a runtime that works only as root, with witr
// running as root or not, under sudo, root's store visible and a user with
// rootless containers: everything that would otherwise add stores.
func rootOnlyPodman(t *testing.T, root bool) {
	t.Helper()
	bins, isRoot, available, visible, owners, rootCmd := rootOnlyBins, asRoot, binAvailable, rootStoreVisible, rootlessOwners, rootCommand
	t.Cleanup(func() {
		rootOnlyBins, asRoot, binAvailable, rootStoreVisible, rootlessOwners, rootCommand = bins, isRoot, available, visible, owners, rootCmd
	})
	rootOnlyBins = map[string]bool{"podman": true}
	asRoot = func() bool { return root }
	binAvailable = func(string) bool { return true }
	rootStoreVisible = func(string) bool { return true }
	rootlessOwners = func(string) []int { return []int{1001} }
}

// stubPodman writes a podman that notes each run in a file and lists one
// container, and returns both paths.
func stubPodman(t *testing.T, id string) (bin, ran string) {
	t.Helper()
	dir := t.TempDir()
	bin, ran = filepath.Join(dir, "podman"), filepath.Join(dir, "ran")
	script := "#!/bin/sh\necho \"$1\" >> " + ran + "\nprintf '%s\\n' '" + listRow(id, "rootful") + "'\n"
	if err := os.WriteFile(bin, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	return bin, ran
}

func TestRootOnlyRuntimesByOS(t *testing.T) {
	if got, want := rootOnlyBins["podman"], runtime.GOOS == "freebsd"; got != want {
		t.Errorf("podman root-only = %v on %s, want %v", got, runtime.GOOS, want)
	}
	if rootOnlyBins["docker"] || rootOnlyBins["nerdctl"] {
		t.Error("only Podman works only as root")
	}
}

// Without root, a runtime that works only as root isn't asked at all: it
// would fail, and leave its folders in the user's home.
func TestRootOnlyRuntimeNotRunWithoutRoot(t *testing.T) {
	bin, ran := stubPodman(t, strings.Repeat("a", 64))
	t.Setenv("PATH", filepath.Dir(bin)+string(os.PathListSeparator)+os.Getenv("PATH"))
	rootOnlyPodman(t, false)
	rootCommand = func(context.Context, string, ...string) *exec.Cmd {
		t.Error("root's command asked for without root")
		return nil
	}

	if runtimeAvailable("podman") || (podmanRuntime{}).Available() {
		t.Error("podman counts as available without root")
	}
	if ms, err := listRuntimeContainers("podman"); ms != nil || deniedOf(err) == nil {
		t.Errorf("listing = %v, %v; want a refusal", ms, err)
	}
	if ms, err := listWithStopped("podman"); ms != nil || deniedOf(err) == nil {
		t.Errorf("listing with stopped = %v, %v; want a refusal", ms, err)
	}
	if _, err := dockerLikeList("podman", "podman"); !errors.Is(err, errRootOnly) {
		t.Errorf("direct listing error = %v, want %v", err, errRootOnly)
	}
	if _, err := runtimeOutputForID(context.Background(), "podman", strings.Repeat("a", 64), "inspect"); !errors.Is(err, errRootOnly) {
		t.Errorf("inspect error = %v, want %v", err, errRootOnly)
	}
	if _, err := os.Stat(ran); !os.IsNotExist(err) {
		t.Errorf("podman ran without root (%v)", err)
	}
	if !runtimeAvailable("docker") {
		t.Error("docker stays available")
	}
}

// As root, under sudo, it runs as root itself, not as the sudo user, and its
// one store is root's: no second root store, no users' stores.
func TestRootOnlyRuntimeRunsAsRoot(t *testing.T) {
	id := strings.Repeat("b", 64)
	bin, ran := stubPodman(t, id)
	rootOnlyPodman(t, true)
	rootCommand = func(ctx context.Context, _ string, args ...string) *exec.Cmd {
		return exec.CommandContext(ctx, bin, args...)
	}

	if !runtimeAvailable("podman") {
		t.Error("podman should be available to root")
	}
	if stores := containerStores("podman"); len(stores) != 1 || stores[0].owner != -1 {
		t.Errorf("stores = %+v; want only the usual command's", stores)
	}
	got, err := dockerLikeList("podman", "podman")
	if err != nil || len(got) != 1 || got[0].ID != id {
		t.Fatalf("listing = %+v, %v; want root's container", got, err)
	}
	if _, known := ownerOf("podman", id); known {
		t.Error("root's container shouldn't be tied to another user")
	}
	if b, err := os.ReadFile(ran); err != nil || string(b) != "ps\n" {
		t.Errorf("runs = %q, %v; want one ps", b, err)
	}
}

// As root, a copy someone other than root could have changed isn't run
// either, not even as the sudo user.
func TestRootOnlyRuntimeUntrustedCopy(t *testing.T) {
	bin, ran := stubPodman(t, strings.Repeat("c", 64))
	t.Setenv("PATH", filepath.Dir(bin)+string(os.PathListSeparator)+os.Getenv("PATH"))
	rootOnlyPodman(t, true)
	rootCommand = func(context.Context, string, ...string) *exec.Cmd { return nil }

	cmd := runtimeCommand(context.Background(), "podman", "ps")
	if _, err := cmd.Output(); !errors.Is(err, errRootOnly) {
		t.Errorf("error = %v, want %v", err, errRootOnly)
	}
	if cmd.SysProcAttr != nil {
		t.Error("the command shouldn't be set up to run as another user")
	}
	if _, err := os.Stat(ran); !os.IsNotExist(err) {
		t.Errorf("podman ran (%v)", err)
	}
}
