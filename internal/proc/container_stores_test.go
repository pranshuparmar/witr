//go:build linux || darwin || freebsd

package proc

import (
	"context"
	"errors"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/pranshuparmar/witr/internal/batch"
	"github.com/pranshuparmar/witr/pkg/model"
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

// patient gives runtimes a minute, for tests whose stand-ins answer: on a busy
// machine a program can stand still for seconds.
func patient(t *testing.T) {
	t.Helper()
	timeout, delay := runtimeQueryTimeout, runtimeWaitDelay
	t.Cleanup(func() { runtimeQueryTimeout, runtimeWaitDelay = timeout, delay })
	runtimeQueryTimeout, runtimeWaitDelay = time.Minute, time.Minute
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
	command, listing, available, visible, owners := runtimeCommand, listingCommand, binAvailable, rootStoreVisible, rootlessOwners
	t.Cleanup(func() {
		runtimeCommand, listingCommand, binAvailable, rootStoreVisible, rootlessOwners = command, listing, available, visible, owners
	})
	runtimeCommand = func(ctx context.Context, bin string, args ...string) *exec.Cmd {
		return exec.CommandContext(ctx, bin, args...)
	}
	listingCommand = runtimeCommand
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

// A paused container is up. Docker's ps lists it with those that run, and
// Podman's and nerdctl's only when they're asked to.
func TestPausedContainersListed(t *testing.T) {
	patient(t)
	paused := strings.ReplaceAll(strings.ReplaceAll(listRow(strings.Repeat("a", 64), "web"), "running", "paused"), "Up", "Paused")
	for bin, row := range map[string]string{"podman": paused, "nerdctl": strings.Replace(paused, "paused", "", 1)} { // nerdctl has no State
		fakeRuntime(t, bin, `case "$*" in
*--all*status=*) ;;
*--all*|*status=running*status=paused*) printf '%s\n' '`+row+`' ;;
esac
`)
		for _, filters := range [][]string{nil, {"--filter", "id=aaaa"}, {"--all"}} {
			got, err := dockerLikeList(bin, bin, filters...)
			if err != nil || len(got) != 1 || got[0].State != "paused" {
				t.Errorf("%s ps %v: %v, %v; want the paused container", bin, filters, got, err)
			}
		}
	}
	// Docker needs no filter, and one would drop those that restart.
	fakeRuntime(t, "docker", `case "$*" in *status=*) ;; *) printf '%s\n' '`+paused+`' ;; esac`)
	if got, err := dockerLikeList("docker", "docker"); err != nil || len(got) != 1 {
		t.Errorf("docker ps: %v, %v; want no status filter", got, err)
	}
}

// Under sudo, Podman runs as the sudo user, so root's own (rootful)
// containers are listed by root too, and later commands about them run as
// root.
func TestRootStoreListedUnderSudo(t *testing.T) {
	patient(t)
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

// Under sudo, a rootful container that no listing has named yet (witr --pid
// reads the process before it lists containers) is inspected in root's own
// store once the sudo user's runtime doesn't know it, and is then root's.
func TestRootStoreInspectedUnderSudo(t *testing.T) {
	patient(t)
	root := strings.Repeat("c7", 32)
	fakeRuntime(t, "podman", "echo 'Error: no such container' >&2\nexit 125\n")
	rootDir := t.TempDir()
	rootPodman := filepath.Join(rootDir, "podman")
	script := "#!/bin/sh\ncase \"$1\" in\ninspect) echo '{\"Id\":\"" + root + "\",\"Name\":\"/web\",\"State\":{\"Pid\":4343,\"StartedAt\":\"2026-12-04T10:00:00Z\"},\"RestartCount\":7}' ;;\nesac\n"
	if err := os.WriteFile(rootPodman, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	origVisible, origRoot := rootStoreVisible, rootCommand
	defer func() { rootStoreVisible, rootCommand = origVisible, origRoot }()
	rootStoreVisible = func(bin string) bool { return bin == "podman" }
	rootCommand = func(ctx context.Context, bin string, args ...string) *exec.Cmd {
		return exec.CommandContext(ctx, rootPodman, args...)
	}

	info, ok := inspectContainer("podman", root)
	if !ok || info.Name != "/web" || info.RestartCount != 7 {
		t.Fatalf("inspect = %+v, %v; want root's answer", info, ok)
	}
	if uid, ok := ownerOf("podman", root); !ok || uid != 0 {
		t.Errorf("owner = %d, %v; want root", uid, ok)
	}

	// Without a root store the user's failure stands.
	other := strings.Repeat("c8", 32)
	rootStoreVisible = func(string) bool { return false }
	if _, ok := inspectContainer("podman", other); ok {
		t.Error("inspected a container no store knows")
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
	fakeRuntime(t, "podman", "sleep 0.5\necho '{\"Id\":\""+id+"\",\"State\":{\"Pid\":4242}}'\n")
	defer func(d time.Duration) { runtimeQueryTimeout = d }(runtimeQueryTimeout)
	// Each store has 4 s for its half second, so a busy machine still makes
	// it; all nine together need more than that.
	runtimeQueryTimeout = 2 * time.Second
	for i := range 9 {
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
	runtimeQueryTimeout = time.Second / 2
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

// A runtime that answered and succeeded isn't taken for one that failed
// because something it started still holds its output open.
func TestRuntimeOutputChildHoldsOutput(t *testing.T) {
	id := strings.Repeat("ce", 32)
	fakeRuntime(t, "podman", "sleep 4 &\necho '{\"Id\":\""+id+"\",\"Name\":\"/web\"}'\n")
	if got := resolveContainerName(id, "podman"); got != "podman: web" {
		t.Errorf("name = %q, want podman: web", got)
	}
	fakeRuntime(t, "podman", "sleep 4 &\necho half\nexit 1\n")
	if out, err := runtimeOutputForID(context.Background(), "podman", id, "inspect", id); err == nil {
		t.Errorf("a runtime that failed counts as answering: %q", out)
	}
}

// crictl, classic LXC, LXD and Incus name themselves when they don't answer
// in time, as Docker, Podman and nerdctl do, instead of reading as no
// containers; one that fails at once still has none. LXD's command is lxc,
// but it's named as LXD, not to read as classic LXC.
func TestOtherRuntimesListingTimeout(t *testing.T) {
	defer func(d time.Duration) { runtimeQueryTimeout = d }(runtimeQueryTimeout)
	for _, c := range []struct {
		bin, name string
		rt        checkedLister
	}{
		{"crictl", "crictl", crictlRuntime{}},
		{"lxc-ls", "lxc-ls", lxcRuntime{}},
		{"lxc", "lxd", lxdRuntime{}},
		{"incus", "incus", incusRuntime{}},
	} {
		runtimeQueryTimeout = time.Second
		fakeRuntime(t, c.bin, "exec sleep 30\n")
		start := time.Now()
		got, err := c.rt.listChecked()
		var te *RuntimeTimeoutError
		if !errors.As(err, &te) || len(got) != 0 || strings.Join(te.Runtimes, ",") != c.name {
			t.Errorf("%s hanging: %v, %v; want a %s timeout", c.bin, got, err, c.name)
		}
		if took := time.Since(start); took > 10*time.Second {
			t.Errorf("%s: the listing took %v, waiting for the runtime past its limit", c.bin, took)
		}
		// Long enough for a first run of a new script (macOS checks it), on
		// a busy machine too.
		runtimeQueryTimeout = time.Minute
		fakeRuntime(t, c.bin, "echo 'not running' >&2; exit 1\n")
		if got, err := c.rt.listChecked(); err != nil || len(got) != 0 {
			t.Errorf("%s failing at once: %v, %v; want no containers and no error", c.bin, got, err)
		}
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
	patient(t)
	fakeRuntime(t, "podman", "echo 'Cannot connect to Podman' >&2; exit 125\n")
	if _, err := dockerLikeList("podman", "podman"); err == nil || errors.As(err, &te) {
		t.Errorf("failing runtime: %v, want a plain error", err)
	}
}

// Ubuntu's lxd-installer puts stand-ins for lxc and lxd on PATH, which install
// the LXD snap when root runs one: LXD counts only once its daemon has made
// its socket.
func TestLXDNeedsItsDaemonSocket(t *testing.T) {
	origAvailable, origSockets := binAvailable, lxdSockets
	t.Cleanup(func() { binAvailable, lxdSockets = origAvailable, origSockets })
	binAvailable = func(name string) bool { return name == "lxc" || name == "lxd" }
	dir := t.TempDir()
	t.Chdir(dir) // a socket's name must be short; the path is checked whole
	lxdSockets = []string{filepath.Join(dir, "snap.socket"), filepath.Join(dir, "deb.socket")}

	if (lxdRuntime{}).Available() {
		t.Error("LXD available with lxc and lxd but no daemon socket")
	}
	if err := os.WriteFile(lxdSockets[0], nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if (lxdRuntime{}).Available() {
		t.Error("LXD available with a plain file where its socket goes")
	}
	l, err := net.Listen("unix", "deb.socket")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	if !(lxdRuntime{}).Available() {
		t.Error("LXD unavailable with its daemon's socket")
	}
}

// LXC, LXD and Incus list stopped instances too: those aren't matches, as
// Docker's ps lists only running containers, but what StoppedContainers
// names. A frozen, starting or stopping instance is up, as a paused or
// restarting container is: its processes still run.
func TestInstanceRuntimesListStoppedApart(t *testing.T) {
	patient(t)
	fakeRuntime(t, "incus", `echo '[{"name":"web","status":"Running"},{"name":"cache","status":"Frozen"},{"name":"old","status":"Stopped"},{"name":"broken","status":"Error"}]'`+"\n")
	fakeRuntime(t, "lxc-ls", `printf '%s\n' 'NAME  STATE   IPV4 IPV6 ' 'bb    RUNNING -    -    ' 'gone  STOPPED -    -    ' 'boot  STARTING -   -    ' 'halt  STOPPING -   -    '`+"\n")
	names := func(ms []*model.ContainerMatch) string {
		var n []string
		for _, m := range ms {
			n = append(n, m.Name)
		}
		return strings.Join(n, ",")
	}
	for _, c := range []struct {
		rt interface {
			checkedLister
			stoppedLister
		}
		up, stopped string
	}{
		{incusRuntime{}, "web,cache", "old,broken"},
		{lxcRuntime{}, "bb,boot,halt", "gone"},
	} {
		up, err := c.rt.listChecked()
		if err != nil || names(up) != c.up {
			t.Errorf("%T up: %s, %v; want %s", c.rt, names(up), err, c.up)
		}
		if down, err := c.rt.listStopped(); err != nil || names(down) != c.stopped {
			t.Errorf("%T stopped: %s, %v; want %s", c.rt, names(down), err, c.stopped)
		}
	}
}

// lxc-ls has no JSON output: witr asks for its table, which it accepts.
func TestLXCListingRunsLxcLs(t *testing.T) {
	patient(t)
	fakeRuntime(t, "lxc-ls", `for a in "$@"; do
case "$a" in
-f|--fancy|-F|--fancy-format|NAME,*) ;;
*) echo "lxc-ls: unrecognized option '$a'" >&2; exit 1 ;;
esac
done
printf '%s\n' 'NAME       STATE   IPV4       IPV6 ' 'witre2e-bb RUNNING 10.0.3.229 -    '
`)
	got, err := lxcRuntime{}.listChecked()
	if err != nil || len(got) != 1 || got[0].Name != "witre2e-bb" || got[0].State != "running" || got[0].Networks != "10.0.3.229" {
		t.Fatalf("listing = %v, %v; want witre2e-bb running on 10.0.3.229", got, err)
	}
}

// crictl gives its times in UTC, the listing's and inspect's.
func TestCrictlTimesAreLocal(t *testing.T) {
	patient(t)
	inIndia(t)
	fakeRuntime(t, "crictl", `case "$1" in
ps) echo '{"containers":[{"id":"ab12","metadata":{"name":"web"},"state":"CONTAINER_RUNNING","createdAt":"2026-12-24T18:06:15Z"}]}' ;;
inspect) echo '{"status":{"startedAt":"2026-12-24T18:06:16Z"}}' ;;
esac
`)
	list, err := crictlList()
	if err != nil || len(list) != 1 || list[0].StartedAt.Format(time.RFC3339) != "2026-12-24T23:36:15+05:30" {
		t.Fatalf("listed: %v, %v", list, err)
	}
	crictlRuntime{}.Enrich(list[0])
	if got := list[0].StartedAt.Format(time.RFC3339); got != "2026-12-24T23:36:16+05:30" {
		t.Errorf("inspected: started %s", got)
	}
}

// crictl's name lookup has the time limit every runtime query has, and a
// wrapper's child can't keep it waiting past it.
func TestCrictlNameBounded(t *testing.T) {
	defer func(d time.Duration) { runtimeQueryTimeout = d }(runtimeQueryTimeout)
	id := strings.Repeat("ab", 32)
	runtimeQueryTimeout = time.Minute
	fakeRuntime(t, "crictl", "echo web\n")
	if got := resolveContainerName(id, "crictl"); got != "web" {
		t.Errorf("name = %q, want web", got)
	}
	runtimeQueryTimeout = time.Second
	fakeRuntime(t, "crictl", "sleep 5 &\nexec sleep 5\n")
	start := time.Now()
	if got := resolveContainerName(id, "crictl"); got != "" {
		t.Errorf("a hung crictl named the container %q", got)
	}
	if took := time.Since(start); took > 4*time.Second {
		t.Errorf("the lookup took %v, past its limit", took)
	}
}

// In a batch run, a crictl that didn't answer in time isn't asked again: each
// pod's processes would otherwise wait out the limit once more.
func TestCrictlStalledForTheRun(t *testing.T) {
	defer func(d time.Duration) { runtimeQueryTimeout = d }(runtimeQueryTimeout)
	runtimeQueryTimeout = time.Second
	fakeRuntime(t, "crictl", "exec sleep 5\n")
	end := batch.Begin()
	defer end()
	if got := resolveContainerName(strings.Repeat("ab", 32), "crictl"); got != "" {
		t.Fatalf("a hung crictl named the container %q", got)
	}
	start := time.Now()
	if got := resolveContainerName(strings.Repeat("cd", 32), "crictl"); got != "" {
		t.Errorf("a stalled crictl named the container %q", got)
	}
	if _, ok := crictlInspect(strings.Repeat("ef", 32)); ok {
		t.Error("a stalled crictl was inspected")
	}
	if took := time.Since(start); took > 500*time.Millisecond {
		t.Errorf("a stalled crictl was asked again: %v", took)
	}
}

// A Docker-like runtime's name comes with its runtime's label already, so the
// Container line uses it as it is: nerdctl's reads "containerd: web".
func TestContainerNameCarriesRuntimeLabel(t *testing.T) {
	patient(t)
	id := strings.Repeat("cd", 32)
	for bin, want := range map[string]string{"nerdctl": "containerd: web", "podman": "podman: web", "docker": "docker: web"} {
		fakeRuntime(t, bin, `echo '{"Id":"`+id+`","Name":"/web"}'`+"\n")
		if got := resolveContainerName(id, bin); got != want {
			t.Errorf("%s name = %q, want %q", bin, got, want)
		}
	}
}

// A listing cut short for a hint isn't what the run keeps: a lookup after it
// asks again, with the time it has, and one that was done in time is shared.
func TestListingsWithinInARun(t *testing.T) {
	dir := t.TempDir()
	stuck, asked := filepath.Join(dir, "stuck"), filepath.Join(dir, "asked")
	fakeRuntime(t, "podman", "[ -e "+stuck+" ] && exec sleep 5\necho x >> "+asked+"\n")
	if err := os.WriteFile(stuck, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	end := batch.Begin()
	defer end()
	var short, inTime, full error
	ListingsWithin(300*time.Millisecond, func() { _, short = listedContainers("podman") })
	var timeout *RuntimeTimeoutError
	if !errors.As(short, &timeout) {
		t.Fatalf("a listing within 0.3s = %v, want a timeout", short)
	}
	if runtimeStalled("podman").Load() {
		t.Error("a listing cut short marks the runtime as stalled")
	}
	if err := os.Remove(stuck); err != nil {
		t.Fatal(err)
	}
	ListingsWithin(5*time.Second, func() { _, inTime = listedContainers("podman") })
	_, full = listedContainers("podman")
	if inTime != nil || full != nil {
		t.Errorf("the listings after it: %v, %v", inTime, full)
	}
	if b, err := os.ReadFile(asked); err != nil || strings.Count(string(b), "x") != 1 {
		t.Errorf("podman answered %d times, want once for both: %v", strings.Count(string(b), "x"), err)
	}
}

// Listings that have a time together are stopped when it's over, each
// runtime's as one that didn't answer.
func TestListingsWithin(t *testing.T) {
	fakeRuntime(t, "podman", "exec sleep 5\n")
	start := time.Now()
	var errs [2]error
	ListingsWithin(300*time.Millisecond, func() {
		for i := range errs {
			_, errs[i] = dockerLikeList("podman", "podman")
		}
	})
	var timeout *RuntimeTimeoutError
	if took := time.Since(start); !errors.As(errs[0], &timeout) || !errors.As(errs[1], &timeout) || took > 3*time.Second {
		t.Errorf("listings within 0.3s: %v, after %v", errs, took)
	}
	ctx, cancel := listingContext(time.Minute)
	defer cancel()
	if by, _ := ctx.Deadline(); time.Until(by) < 50*time.Second {
		t.Errorf("a later listing still has only %v", time.Until(by))
	}
}

// A runtime that a listing just waited for in vain isn't asked again by what
// follows, which still says that its containers are missing.
func TestWithoutAsking(t *testing.T) {
	calls := filepath.Join(t.TempDir(), "calls")
	fakeRuntime(t, "podman", "echo podman >> '"+calls+"'\nexit 1\n")
	oldRuntimes := registeredRuntimes
	t.Cleanup(func() { registeredRuntimes = oldRuntimes })
	registeredRuntimes = nil
	asked := func() int {
		data, _ := os.ReadFile(calls)
		return strings.Count(string(data), "podman")
	}

	slow := &RuntimeTimeoutError{Runtimes: []string{"lxd", "podman"}}
	WithoutAsking(slow, func() {
		if StoppedContainers("web", false); asked() != 0 {
			t.Error("podman was asked for its stopped containers")
		}
		_, err := EndedContainers("web", false)
		if err == nil || err.Error() != "podman and lxd didn't answer within 10s" || asked() != 0 {
			t.Errorf("EndedContainers: %v, podman asked %d times", err, asked())
		}
		if _, err := toolListing("lxd", "podman", "list"); timeoutOf(err) == nil || asked() != 0 {
			t.Errorf("lxd: %v, asked %d times", err, asked())
		}
	})
	// One that refused, or failed, is asked, and so is any once f is done.
	for i, err := range []error{&RuntimeDeniedError{Runtimes: []string{"podman"}}, nil} {
		WithoutAsking(err, func() { StoppedContainers("web", false) })
		if asked() != i+1 {
			t.Errorf("after %v: podman asked %d times, want %d", err, asked(), i+1)
		}
	}
}

// Of a runtime that lists its containers but takes too long to tell more, the
// listing says how they ended, and it's named; it isn't asked again right after.
func TestEndedContainersNotInspected(t *testing.T) {
	old, oldRuntimes, oldTimeout, oldDelay := listWithStopped, registeredRuntimes, runtimeQueryTimeout, runtimeWaitDelay
	forget := func() { askedInVain.Lock(); askedInVain.at = nil; askedInVain.Unlock(); batch.Expire() }
	t.Cleanup(func() {
		listWithStopped, registeredRuntimes, runtimeQueryTimeout, runtimeWaitDelay = old, oldRuntimes, oldTimeout, oldDelay
		forget()
	})
	forget()
	dir := fakeRuntime(t, "docker", `echo "$1" >> "$0.asked"; exec sleep 60`)
	registeredRuntimes, runtimeQueryTimeout, runtimeWaitDelay = nil, 2*time.Second, 100*time.Millisecond
	id := strings.Repeat("ab", 32)
	listWithStopped = func(bin string) ([]*model.ContainerMatch, error) {
		if bin != "docker" {
			return nil, nil
		}
		return []*model.ContainerMatch{{ID: id, Runtime: "docker", Name: "web", State: "exited", Status: "Exited (3) 5 minutes ago"}}, nil
	}
	for range 2 {
		list, err := EndedContainers("web", false)
		if len(list) != 1 || list[0].Inspected || !list[0].Exited || list[0].ExitCode != 3 || time.Since(list[0].EndedAbout).Round(time.Minute) != 5*time.Minute {
			t.Fatalf("%+v", list)
		}
		if _, slow := errors.AsType[*RuntimeTimeoutError](err); !slow || !strings.HasPrefix(err.Error(), "docker didn't answer within ") {
			t.Errorf("error: %v", err)
		}
	}
	if asked, _ := os.ReadFile(filepath.Join(dir, "docker.asked")); string(asked) != "inspect\n" {
		t.Errorf("asked for %q, want one inspect", asked)
	}
}

// A container that was removed since it was listed isn't one that ended.
func TestEndedContainersRemoved(t *testing.T) {
	patient(t)
	old, oldRuntimes := listWithStopped, registeredRuntimes
	t.Cleanup(func() { listWithStopped, registeredRuntimes = old, oldRuntimes; batch.Expire() })
	batch.Expire()
	gone, there := strings.Repeat("ab", 32), strings.Repeat("cd", 32)
	fakeRuntime(t, "docker", `echo '{"Id":"`+there+`","State":{"ExitCode":3}}'; echo "Error response from daemon: No such container: `+gone+`" >&2; exit 1`)
	registeredRuntimes = nil
	listWithStopped = func(bin string) ([]*model.ContainerMatch, error) {
		if bin != "docker" {
			return nil, nil
		}
		return []*model.ContainerMatch{{ID: gone, Runtime: "docker", Name: "old", State: "exited", Status: "Exited (1) 5 minutes ago"},
			{ID: there, Runtime: "docker", Name: "web", State: "exited", Status: "Exited (3) 5 minutes ago"}}, nil
	}
	if list, err := EndedContainers("", false); err != nil || len(list) != 1 || list[0].Name != "web" || !list[0].Inspected {
		t.Errorf("%+v, %v", list, err)
	}
}

// A container's last output is that of its last run: its runtime keeps what the
// runs before wrote in the same log.
func TestLastOutputOfTheLastRun(t *testing.T) {
	patient(t)
	batch.Expire()
	dir := fakeRuntime(t, "docker", `echo "$*" >> "$0.asked"
case "$*" in
*--timestamps*) printf '%s\n' "2026-12-24T09:00:00Z before" "2026-12-24T10:00:01.5Z one" "2026-12-24T10:00:02Z two" "2026-12-24T10:00:03Z three" "2026-12-24T11:00:00Z after" ;;
*) echo all ;;
esac`)
	c := EndedContainer{bin: "docker", ContainerMatch: &model.ContainerMatch{LogDriver: "json-file", ID: strings.Repeat("ab", 32), Name: "web", Runtime: "docker",
		StartedAt: time.Date(2026, 12, 24, 10, 0, 1, 0, time.UTC)}, FinishedAt: time.Date(2026, 12, 24, 10, 0, 3, 0, time.UTC)}
	if got := strings.Join(c.LastOutput(2), "|"); got != "two|three" {
		asked, _ := os.ReadFile(filepath.Join(dir, "docker.asked"))
		t.Errorf("last output %q; asked for %s", got, asked)
	}
	c.StartedAt = time.Time{} // its runtime doesn't say when it ran
	if got := c.LastOutput(2); len(got) == 0 || got[0] != "all" {
		t.Errorf("without times: %q", got)
	}
}

// What a container wrote counts though something its runtime's command started
// still holds the output open.
func TestLogsOfAWrapper(t *testing.T) {
	fakeRuntime(t, "docker", "sleep 5 &\necho out of memory\n")
	c := EndedContainer{bin: "docker", limit: time.Minute, ContainerMatch: &model.ContainerMatch{LogDriver: "json-file", ID: strings.Repeat("ab", 32), Name: "web", Runtime: "docker"}}
	if got := c.logs("--tail", "5"); !slices.Contains(got, "out of memory") {
		t.Errorf("the container's last lines are %q", got)
	}
}

// Owners of containers no listing has any more don't pile up in a witr mcp
// that runs for days.
func TestOldOwnersAreDropped(t *testing.T) {
	ownersMu.Lock()
	old := containerOwners
	containerOwners = map[string]storeOwner{
		"podman|gone": {uid: 1000, at: time.Now().Add(-ownersTTL - time.Minute)},
		"podman|here": {uid: 1000, at: time.Now().Add(-ownersTTL / 2)},
	}
	ownersMu.Unlock()
	t.Cleanup(func() { ownersMu.Lock(); containerOwners = old; ownersMu.Unlock() })
	rememberOwner("podman", "new", 0)
	if _, ok := ownerOf("podman", "gone"); ok || len(containerOwners) != 2 {
		t.Errorf("got %v", containerOwners)
	}
	if uid, ok := ownerOf("podman", "here"); !ok || uid != 1000 {
		t.Errorf("a recent owner is lost: %d, %v", uid, ok)
	}
}

// For one question a runtime that refuses witr or isn't running is asked once,
// however many listings the answer takes. Any other failure may have passed, and
// so may each by the next question.
func TestQuestionAsksUnreachableRuntimeOnce(t *testing.T) {
	patient(t)
	for _, tt := range []struct {
		name, says string
		calls      int // of six listings
		denied     bool
	}{
		{"not running", "Cannot connect to the Docker daemon at unix:///var/run/docker.sock. Is the docker daemon running?", 1, false},
		{"refuses", "permission denied while trying to connect to the Docker daemon socket", 1, true},
		{"nerdctl's words", `level=fatal msg="cannot access containerd socket \"/run/containerd/containerd.sock\": no such file or directory"`, 1, false},
		{"another failure", "Error response from daemon: No such container: 123", 6, false},
	} {
		log := filepath.Join(t.TempDir(), "calls")
		fakeRuntime(t, "docker", "echo x >> "+log+"\ncat >&2 <<'EOF'\n"+tt.says+"\nEOF\nexit 1\n")
		calls := func() int { b, _ := os.ReadFile(log); return strings.Count(string(b), "x") }
		ask := func() {
			t.Helper()
			for _, filters := range [][]string{nil, {"--all"}} {
				if got, err := dockerLikeList("docker", "docker", filters...); len(got) != 0 || err == nil || (deniedOf(err) != nil) != tt.denied || timeoutOf(err) != nil {
					t.Errorf("%s: %v, %v", tt.name, got, err)
				}
			}
			if _, err := toolListing("docker", "docker", "ps"); err == nil || (deniedOf(err) != nil) != tt.denied {
				t.Errorf("%s: toolListing: %v", tt.name, err)
			}
		}
		for i := range 2 {
			end := Question()
			ask()
			Question()() // a part of the same one
			ask()
			end()
			if calls() != (i+1)*tt.calls {
				t.Errorf("%s: docker ran %d times after question %d", tt.name, calls(), i+1)
			}
		}
		before := calls()
		if ask(); calls() != before+3 {
			t.Errorf("%s: outside a question docker ran %d times, want 3", tt.name, calls()-before)
		}
	}
}
