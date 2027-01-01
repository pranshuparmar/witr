package proc

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"maps"
	"os/exec"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/pranshuparmar/witr/internal/batch"
	"github.com/pranshuparmar/witr/internal/sysbin"
	"github.com/pranshuparmar/witr/pkg/model"
)

// runtimeQueryTimeout is how long a container runtime gets to answer. A busy
// machine can take seconds over one listing (rootless Podman, Docker Desktop
// under load); a runtime that doesn't answer in time is reported as such
// (RuntimeTimeoutError), never read as having no containers.
var runtimeQueryTimeout = 10 * time.Second // a variable for tests

// runtimeWaitDelay is how long runtimeOutput still reads a runtime's output
// once it exited or ran out of time. A variable for tests.
var runtimeWaitDelay = time.Second

var (
	healthRe               = regexp.MustCompile(`\(([^)]+)\)\s*$`)
	dockerCreatedAtLayouts = []string{
		"2006-01-02 15:04:05 -0700 MST",
		"2006-01-02 15:04:05.999999999 -0700 MST",
		"2006-01-02 15:04:05 -0700 -0700",
		time.RFC3339Nano,
		time.RFC3339,
	}
)

// rootlessBins are runtime binaries whose container state is per-user
// (rootless). When witr runs under sudo, we drop privileges back to the
// original user for these so the user's containers stay visible.
var rootlessBins = map[string]bool{
	"podman":  true,
	"nerdctl": true,
}

// RuntimeTimeoutError names the container runtimes that didn't answer in
// time, so a lookup that found nothing can't say that nothing matches.
type RuntimeTimeoutError struct {
	Runtimes []string
	// Within is how long they had, zero for runtimeQueryTimeout.
	Within time.Duration
}

func (e *RuntimeTimeoutError) Error() string {
	return strings.Join(e.Runtimes, " and ") + " didn't answer within " + cmp.Or(e.Within, runtimeQueryTimeout).String()
}

// timeoutOf combines the runtimes of the errors that are RuntimeTimeoutErrors
// into one, or returns nil when none is.
func timeoutOf(errs ...error) error {
	var names []string
	var within time.Duration
	for _, err := range errs {
		var te *RuntimeTimeoutError
		if !errors.As(err, &te) {
			continue
		}
		within = te.Within
		for _, n := range te.Runtimes {
			if !slices.Contains(names, n) {
				names = append(names, n)
			}
		}
	}
	if len(names) == 0 {
		return nil
	}
	return &RuntimeTimeoutError{Runtimes: names, Within: within}
}

// RuntimeDeniedError names the container runtimes that don't let witr ask
// them, such as Docker for a user outside the docker group: a lookup that
// found nothing can't say that nothing matches.
type RuntimeDeniedError struct {
	Runtimes []string
}

func (e *RuntimeDeniedError) Error() string {
	return "no access to " + strings.Join(e.Runtimes, " and ")
}

// deniedOf is timeoutOf for RuntimeDeniedErrors.
func deniedOf(errs ...error) error {
	var names []string
	for _, err := range errs {
		if de, ok := errors.AsType[*RuntimeDeniedError](err); ok {
			for _, n := range de.Runtimes {
				if !slices.Contains(names, n) {
					names = append(names, n)
				}
			}
		}
	}
	if len(names) == 0 {
		return nil
	}
	return &RuntimeDeniedError{Runtimes: names}
}

// unanswered is what errs say of runtimes whose containers are missing: that
// some didn't answer in time, else that some refused, or nil.
func unanswered(errs ...error) error {
	if err := timeoutOf(errs...); err != nil {
		return err
	}
	return deniedOf(errs...)
}

// refused reports whether a runtime's command failed because witr's user may
// not use it, by what it printed: "permission denied while trying to connect
// to the Docker daemon socket", crictl's "connect: permission denied",
// Incus's "You don't have the needed permissions". Docker's warning about a
// config file it can't read isn't about the daemon.
func refused(err error) bool {
	ee, ok := errors.AsType[*exec.ExitError](err)
	if !ok {
		return false
	}
	for line := range strings.Lines(strings.ToLower(string(ee.Stderr))) {
		if strings.HasPrefix(line, "warning:") {
			continue
		}
		for _, words := range []string{"permission denied", "access is denied", "needed permissions"} {
			if strings.Contains(line, words) {
				return true
			}
		}
	}
	return false
}

var (
	errTimedOut  = errors.New("timed out")
	errNoCommand = errors.New("can't run it as that user")
)

// dockerLikeList lists containers via a docker-compatible CLI, narrowed by
// any extra `ps` arguments (e.g. "--filter", "id=<id>"). The error is a
// RuntimeTimeoutError when the runtime didn't answer in time, and a
// RuntimeDeniedError when it refused; the containers of the stores that did
// answer are still returned.
func dockerLikeList(bin, runtime string, filters ...string) ([]*model.ContainerMatch, error) {
	return dockerLikeListWithin(runtimeQueryTimeout, bin, runtime, filters...)
}

// listFormat is bin's `ps --format` template. nerdctl has no State, Networks
// or Mounts (its template fails on them), so those fields stay empty and the
// state comes from the status. Labels are asked for as JSON: Docker's are a
// "k=v,k=v" string, Podman's and nerdctl's a map, which a plain {{.Labels}}
// prints as "map[k:v …]" on some Podman releases.
func listFormat(bin string) string {
	fields := []string{
		"{{.ID}}",
		"{{.Names}}",
		"{{.Image}}",
		"{{.Command}}",
		"{{.State}}",
		"{{.Status}}",
		"{{.CreatedAt}}",
		"{{.Networks}}",
		"{{.Mounts}}",
		"{{.Ports}}",
		"{{json .Labels}}",
	}
	if bin == "nerdctl" {
		fields[4], fields[7], fields[8] = "", "", ""
	}
	return strings.Join(fields, listFieldSep)
}

// containerStore is one place a runtime keeps containers: the command that
// reaches it, and the user to run later commands about its containers as
// (-1 for the usual command, runtimeCommand).
type containerStore struct {
	command func(ctx context.Context, args ...string) *exec.Cmd
	owner   int
}

// containerStores is where bin keeps the containers witr can see: the usual
// command's; under sudo, root's own store too, for a rootless-typical runtime
// that otherwise runs only as the sudo user (rootful Podman); and for root
// without sudo, every user's rootless containers. A runtime that works only
// as root (rootOnlyBins) has just the one store, root's.
func containerStores(bin string) []containerStore {
	stores := []containerStore{{
		command: func(ctx context.Context, args ...string) *exec.Cmd { return runtimeCommand(ctx, bin, args...) },
		owner:   -1,
	}}
	if rootlessBins[bin] && !rootOnlyBins[bin] && rootStoreVisible(bin) {
		stores = append(stores, containerStore{
			command: func(ctx context.Context, args ...string) *exec.Cmd { return rootCommand(ctx, bin, args...) },
			owner:   0,
		})
	}
	for _, uid := range userStores(bin) {
		stores = append(stores, containerStore{
			command: func(ctx context.Context, args ...string) *exec.Cmd { return CommandAsUID(ctx, uid, bin, args...) },
			owner:   uid,
		})
	}
	return stores
}

// dockerLikeListWithin is dockerLikeList with its own time limit. Every store
// is listed at once, each within the limit.
func dockerLikeListWithin(limit time.Duration, bin, runtime string, filters ...string) ([]*model.ContainerMatch, error) {
	if err := cmp.Or(silentError(bin), failedBefore(bin)); err != nil {
		return nil, err
	}
	args := append([]string{"ps", "--no-trunc", "--format", listFormat(bin)}, filters...)
	if bin != "docker" && !slices.Contains(filters, "--all") {
		// Docker's ps has the paused containers among those that are up.
		// Podman's and nerdctl's leave them out, unless they're asked for them.
		args = append(args, "--filter", "status=running", "--filter", "status=paused")
	}
	stores := containerStores(bin)
	found := make([][]*model.ContainerMatch, len(stores))
	errs := make([]error, len(stores))
	var wg sync.WaitGroup
	for i, s := range stores {
		wg.Add(1)
		go func() {
			defer wg.Done()
			found[i], errs[i] = listStore(limit, s, args, runtime)
		}()
	}
	wg.Wait()

	var matches []*model.ContainerMatch
	answered, timedOut := false, false
	for i, s := range stores {
		if errs[i] != nil {
			timedOut = timedOut || errors.Is(errs[i], errTimedOut)
			continue
		}
		answered = true
		if s.owner >= 0 {
			for _, c := range found[i] {
				rememberOwner(bin, c.ID, s.owner)
			}
		}
		matches = append(matches, found[i]...)
	}
	switch {
	case timedOut:
		return matches, listingTimeout(bin)
	case slices.ContainsFunc(errs, refused) && !answered:
		return nil, failedNow(bin, &RuntimeDeniedError{Runtimes: []string{bin}}, errs...)
	case !answered:
		return nil, failedNow(bin, errs[0], errs...)
	}
	return matches, nil
}

// listStore runs one store's listing within limit.
func listStore(limit time.Duration, s containerStore, args []string, runtime string) ([]*model.ContainerMatch, error) {
	ctx, cancel := listingContext(limit)
	defer cancel()
	cmd := s.command(ctx, args...)
	if cmd == nil {
		return nil, errNoCommand
	}
	out, err := runtimeOutput(cmd)
	if err != nil {
		if errors.Is(ctx.Err(), context.DeadlineExceeded) {
			return nil, errTimedOut
		}
		return nil, err
	}
	return parseDockerLikeList(string(out), runtime), nil
}

// containerOwners records which store listed a container (keyed by bin|id):
// for root without sudo, the user whose rootless runtime it is; under sudo,
// root (0) for root's own. Commands about the container then run as that
// user. An owner no listing has named for ownersTTL is dropped: a container
// still there is looked for in each store again.
var (
	ownersMu        sync.Mutex
	containerOwners = map[string]storeOwner{}
)

const ownersTTL = 10 * time.Minute

type storeOwner struct {
	uid int
	at  time.Time // when the store last had it
}

func rememberOwner(bin, id string, uid int) {
	ownersMu.Lock()
	defer ownersMu.Unlock()
	maps.DeleteFunc(containerOwners, func(_ string, o storeOwner) bool { return time.Since(o.at) > ownersTTL })
	containerOwners[bin+"|"+id] = storeOwner{uid: uid, at: time.Now()}
}

func ownerOf(bin, id string) (int, bool) {
	ownersMu.Lock()
	defer ownersMu.Unlock()
	o, ok := containerOwners[bin+"|"+id]
	return o.uid, ok
}

// commandAsOwner runs bin as the owner of a container's store: root's own
// store as root, any other as that user.
func commandAsOwner(ctx context.Context, uid int, bin string, args ...string) *exec.Cmd {
	if uid == 0 {
		return rootCommand(ctx, bin, args...)
	}
	return CommandAsUID(ctx, uid, bin, args...)
}

// runtimeOutput runs a container runtime's command for its output. A runtime
// may be a wrapper whose program runs as its child (Rancher Desktop's
// nerdctl, a Lima or WSL shim): when the context's deadline kills the
// wrapper, the child keeps the output open, and without a WaitDelay the read
// would wait for the child however long it hangs. A runtime that succeeded has
// answered, even when something it started still holds the output open.
func runtimeOutput(cmd *exec.Cmd) ([]byte, error) {
	if cmd.WaitDelay == 0 {
		cmd.WaitDelay = runtimeWaitDelay
		if listingsBy.Load() != nil {
			cmd.WaitDelay = min(runtimeWaitDelay, 100*time.Millisecond)
		}
	}
	if stop := cmd.Cancel; stop != nil {
		cmd.Cancel = func() error {
			awaitScope(cmd.Process.Pid)
			return stop()
		}
	}
	out, err := cmd.Output()
	if errors.Is(err, exec.ErrWaitDelay) { // only after exit status 0
		err = nil
	}
	return out, err
}

// runtimeOutputForID runs bin with args about container id: as the owner of
// the store that listed it, else as runtimeCommand does; and failing that, in
// each of bin's other stores (containerStores: root's own under sudo, each
// user's for root without sudo) until one knows it.
func runtimeOutputForID(ctx context.Context, bin, id string, args ...string) ([]byte, error) {
	if uid, ok := ownerOf(bin, id); ok {
		if cmd := commandAsOwner(ctx, uid, bin, args...); cmd != nil {
			return runtimeOutput(cmd)
		}
	}
	out, err := runtimeOutput(runtimeCommand(ctx, bin, args...))
	if err == nil || ctx.Err() != nil {
		return out, err
	}
	for _, s := range containerStores(bin)[1:] {
		cmd := s.command(ctx, args...)
		if cmd == nil {
			continue
		}
		if storeOut, storeErr := runtimeOutput(cmd); storeErr == nil {
			rememberOwner(bin, id, s.owner)
			return storeOut, nil
		}
		if ctx.Err() != nil {
			break
		}
	}
	return out, err
}

// listFieldSep separates the fields of a `ps --format` line. A command can hold
// any printable character ("sh -c 'a | b'"), so the separator is the ASCII unit
// separator, which no field contains.
const listFieldSep = "\x1f"

// parseDockerLikeList parses the `ps --format` output of dockerLikeList.
func parseDockerLikeList(out, runtime string) []*model.ContainerMatch {
	var matches []*model.ContainerMatch
	for _, line := range listRows(out, 11) {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		parts := strings.SplitN(line, listFieldSep, 11)
		if len(parts) < 11 {
			continue
		}
		labels := parseLabels(parts[10])
		// nerdctl lists no state, and Podman 3 a sentence ("Up 3 minutes
		// ago") where later releases print one word.
		state := parts[4]
		if !stateWord(state) {
			if s := stateFromStatus(parts[5]); s != "" {
				state = s
			}
		}
		matches = append(matches, &model.ContainerMatch{
			Runtime:           runtime,
			ID:                parts[0],
			Name:              parts[1],
			Image:             parts[2],
			Command:           unquoteCommand(parts[3]),
			State:             state,
			Status:            parts[5],
			Health:            healthFromStatus(parts[5]),
			CreatedAt:         parseDockerTime(parts[6]),
			Networks:          parts[7],
			Mounts:            goList(parts[8]),
			Ports:             parts[9],
			ComposeProject:    labels["com.docker.compose.project"],
			ComposeService:    labels["com.docker.compose.service"],
			ComposeConfigFile: labels["com.docker.compose.project.config_files"],
			ComposeWorkingDir: labels["com.docker.compose.project.working_dir"],
		})
	}
	return matches
}

// goList is a field Podman prints as a Go list ("[/data /data2]", "[]" for
// none) written as Docker writes it, "/data,/data2"; other values are kept.
func goList(s string) string {
	if inner, ok := strings.CutPrefix(s, "["); ok {
		if inner, ok := strings.CutSuffix(inner, "]"); ok {
			return strings.Join(strings.Fields(inner), ",")
		}
	}
	return s
}

// listRows joins the lines of a `ps --format` listing back into one row per
// container. A field may hold a newline, which splits its row: Podman prints
// a command as it is (a compose file's multi-line `sh -c` script), where
// Docker and nerdctl quote it. A line continues the row before it while that
// row still lacks fields and has room for the line's separators (a row has
// fields-1); one that would overfill it starts the next row. The last field
// is JSON, which never holds a raw newline, so a line after a whole row
// isn't part of it.
func listRows(out string, fields int) []string {
	var rows []string
	for _, line := range strings.Split(out, "\n") {
		n, seps := len(rows), strings.Count(line, listFieldSep)
		var have int
		if n > 0 {
			have = strings.Count(rows[n-1], listFieldSep)
		}
		switch {
		case n > 0 && have < fields-1 && have+seps <= fields-1:
			rows[n-1] += "\n" + line
		case seps > 0:
			rows = append(rows, line)
		}
	}
	return rows
}

// unquoteCommand undoes Docker's quoting of the command (Go syntax, so inner
// quotes come escaped); Podman and nerdctl print it bare or merely wrapped.
func unquoteCommand(s string) string {
	if u, err := strconv.Unquote(s); err == nil {
		return u
	}
	return strings.Trim(s, "\"")
}

// stateWord reports whether s is a state as runtimes name it: one lowercase
// word (running, paused, exited).
func stateWord(s string) bool {
	return s != "" && strings.Trim(s, "abcdefghijklmnopqrstuvwxyz") == ""
}

// stateFromStatus reads a container's state from its status, for nerdctl,
// which lists no state, and Podman 3, which lists a sentence: "Up 2 minutes"
// is running, "Exited (0) 1 hour ago" exited, "Created" created.
func stateFromStatus(status string) string {
	s := strings.ToLower(strings.TrimSpace(status))
	switch {
	case s == "":
		return ""
	case strings.HasPrefix(s, "up"):
		if strings.Contains(s, "(paused)") {
			return "paused"
		}
		return "running"
	}
	word, _, _ := strings.Cut(s, " ")
	return word
}

// parseLabels reads a container's labels as listFormat asks for them: a JSON
// object (Podman, nerdctl), a JSON string of "k=v,k=v" pairs (Docker), or the
// plain forms a runtime prints without JSON.
func parseLabels(s string) map[string]string {
	s = strings.TrimSpace(s)
	if strings.HasPrefix(s, "{") {
		var m map[string]string
		if json.Unmarshal([]byte(s), &m) == nil {
			return m
		}
	}
	if strings.HasPrefix(s, `"`) {
		var str string
		if json.Unmarshal([]byte(s), &str) == nil {
			s = str
		}
	}
	if inner, ok := strings.CutPrefix(s, "map["); ok && strings.HasSuffix(inner, "]") {
		return parseGoMapLabels(strings.TrimSuffix(inner, "]"))
	}
	return parseLabelString(s)
}

// labelKeyRe matches the start of a pair in Go's map form: a label key and
// its colon.
var labelKeyRe = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._/-]*:`)

// parseGoMapLabels reads the inside of Go's "map[k1:v1 k2:v2]". Pairs are
// separated by spaces, which values may also hold (a Compose project path),
// so a word that doesn't start with "key:" continues the previous value.
func parseGoMapLabels(s string) map[string]string {
	out := map[string]string{}
	key := ""
	for _, word := range strings.Split(s, " ") {
		if loc := labelKeyRe.FindStringIndex(word); loc != nil {
			key = word[:loc[1]-1]
			out[key] = word[loc[1]:]
			continue
		}
		if key != "" {
			out[key] += " " + word
		}
	}
	return out
}

// parseLabelString turns "key1=val1,key2=val2" into a map. Values with embedded
// commas are uncommon for the labels we care about (paths, project names),
// so the simple split is acceptable for now.
func parseLabelString(s string) map[string]string {
	out := map[string]string{}
	if s == "" {
		return out
	}
	for _, kv := range strings.Split(s, ",") {
		kv = strings.TrimSpace(kv)
		if i := strings.Index(kv, "="); i > 0 {
			out[kv[:i]] = kv[i+1:]
		}
	}
	return out
}

// healthFromStatus pulls "healthy" / "unhealthy" / "starting" out of a status
// like "Up 4 minutes (healthy)". Returns "" when no health check is wired.
func healthFromStatus(status string) string {
	m := healthRe.FindStringSubmatch(status)
	if len(m) != 2 {
		return ""
	}
	v := strings.ToLower(strings.TrimSpace(m[1]))
	switch v {
	case "healthy", "unhealthy", "health: starting", "starting":
		return strings.TrimPrefix(v, "health: ")
	}
	return ""
}

func parseDockerTime(s string) time.Time {
	s = strings.TrimSpace(s)
	if s == "" {
		return time.Time{}
	}
	for _, layout := range dockerCreatedAtLayouts {
		if t, err := time.Parse(layout, s); err == nil {
			return t.Local()
		}
	}
	return time.Time{}
}

func dockerLikeHostPID(bin, id string) int {
	d, ok := inspectContainer(bin, id)
	if !ok {
		return 0
	}
	return d.State.Pid
}

// containerInspect is the part of a `<bin> inspect` document witr reads.
// Reading the whole document rather than a template keeps a field one runtime
// lacks from failing the rest.
type containerInspect struct {
	ID    string `json:"Id"`
	Name  string
	State struct {
		Pid       int
		StartedAt string
		// Set for a container with a healthcheck; Podman before 4 named it
		// Healthcheck.
		Health      *inspectHealth
		Healthcheck *inspectHealth
	}
	RestartCount int
	// Podman's: the pod's placeholder container, which holds its namespaces
	// and published ports for the containers in the pod.
	IsInfra    bool
	HostConfig struct {
		RestartPolicy struct {
			Name              string
			MaximumRetryCount int
		}
		LogConfig struct {
			Type string
		}
	}
	Config struct {
		Labels      map[string]string
		Healthcheck json.RawMessage
	}
}

// inspectHealth is a container's health in its inspect document.
type inspectHealth struct {
	Status string
}

const inspectCacheTTL = 2 * time.Second

var (
	inspectMu    sync.Mutex
	inspectCache = map[string]cachedInspect{}
)

type cachedInspect struct {
	doc containerInspect
	ok  bool
	at  time.Time
}

// inspectContainer returns a container's inspect document. One analysis asks
// for a container's main PID, name, start time, restarts and healthcheck, and
// each call to a rootless runtime costs most of a second, so documents are
// kept briefly.
func inspectContainer(bin, id string) (containerInspect, bool) {
	if batch.Active() {
		prefetchInspect(bin)
	}
	key := bin + "|" + id
	inspectMu.Lock()
	c, hit := inspectCache[key]
	inspectMu.Unlock()
	if hit && batch.Fresh(c.at, inspectCacheTTL) {
		return c.doc, c.ok
	}
	stalled := runtimeStalled(bin)
	if stalled.Load() {
		return containerInspect{}, false
	}
	ctx, cancel := context.WithTimeout(batch.Context(), runtimeQueryTimeout)
	defer cancel()
	c = cachedInspect{}
	if out, err := runtimeOutputForID(ctx, bin, id, "inspect", "--format", "{{json .}}", id); err == nil {
		c.doc, c.ok = parseContainerInspect(out)
	} else if ctx.Err() != nil {
		stalled.Store(true)
	}
	// Kept from when the answer came: a slow runtime's answer still serves
	// the calls that follow it.
	c.at = time.Now()
	inspectMu.Lock()
	maps.DeleteFunc(inspectCache, func(_ string, c cachedInspect) bool { return !batch.Fresh(c.at, inspectCacheTTL) })
	inspectCache[key] = c
	inspectMu.Unlock()
	return c.doc, c.ok
}

// A batch run lists each runtime's containers once and inspects them all in
// one call, instead of twice per container: a rootless runtime takes most of a
// second per call.
var (
	runtimeListings batch.Memo[string, listing]
	inspectedAll    batch.Memo[string, bool]
)

// listing is one runtime's containers and dockerLikeList's error.
type listing struct {
	matches []*model.ContainerMatch
	err     error
}

// listedContainers is bin's running containers, listed once per batch run.
// Every container of the run depends on this one listing, so a runtime that
// fails gets a second try, unless it refused, or didn't answer in time: then
// it counts as stalled for the run (runtimeStalled), and nothing more is
// asked of it.
func listedContainers(bin string) ([]*model.ContainerMatch, error) {
	if listingsBy.Load() != nil {
		return listedInTime(bin)
	}
	l := runtimeListings.Get(bin, func() listing {
		label, ok := dockerLikeRuntimeLabels[bin]
		if !ok {
			return listing{}
		}
		var l listing
		for range 2 {
			if l.matches, l.err = dockerLikeList(bin, label); l.err == nil {
				break
			}
			if _, timedOut := errors.AsType[*RuntimeTimeoutError](l.err); timedOut {
				runtimeStalled(bin).Store(true)
				break
			}
			if deniedOf(l.err) != nil {
				break
			}
		}
		return l
	})
	return l.matches, l.err
}

// listedInTime is listedContainers within ListingsWithin's time. A listing that
// wasn't done by then says nothing about the runtime, so the run doesn't keep
// it: the lookups that need it ask again, with the time they have.
func listedInTime(bin string) ([]*model.ContainerMatch, error) {
	if l, ok := runtimeListings.Kept(bin); ok {
		return l.matches, l.err
	}
	matches, err := dockerLikeList(bin, dockerLikeRuntimeLabels[bin])
	if err != nil {
		return matches, err
	}
	l := runtimeListings.Get(bin, func() listing { return listing{matches: matches} })
	return l.matches, l.err
}

// stalledRuntimes marks, for a batch run, each runtime that didn't answer in
// time. Each inspect of a stalled runtime would wait out its own timeout
// again, so a run of many containers would take minutes; once one has, the
// rest aren't asked.
var stalledRuntimes batch.Memo[string, *atomic.Bool]

// runtimeStalled is bin's mark for the current run; outside a run, a fresh
// one every time, so a single lookup always asks.
func runtimeStalled(bin string) *atomic.Bool {
	return stalledRuntimes.Get(bin, func() *atomic.Bool { return new(atomic.Bool) })
}

// runtimeContainers is bin's running containers. In a batch run every lookup
// shares the run's one listing (copied, so no caller changes another's);
// outside one each call lists afresh.
func runtimeContainers(bin string) ([]*model.ContainerMatch, error) {
	if listingsBy.Load() != nil {
		if up, ok := fullListings.running(bin); ok {
			return up, nil
		}
	}
	if !batch.Active() {
		return dockerLikeList(bin, dockerLikeRuntimeLabels[bin])
	}
	listed, err := listedContainers(bin)
	out := make([]*model.ContainerMatch, len(listed))
	for i, c := range listed {
		m := *c
		out[i] = &m
	}
	return out, err
}

// prefetchInspect inspects every listed container of bin in one call and
// keeps the documents for the rest of the run.
func prefetchInspect(bin string) {
	inspectedAll.Get(bin, func() bool {
		// Each store's containers are inspected as its owner (ownerOf);
		// -1 stands for the usual command.
		byOwner := map[int][]string{}
		var owners []int
		listed, _ := listedContainers(bin)
		for _, c := range listed {
			if !isValidContainerID(c.ID) {
				continue
			}
			uid, known := ownerOf(bin, c.ID)
			if !known {
				uid = -1
			}
			if _, seen := byOwner[uid]; !seen {
				owners = append(owners, uid)
			}
			byOwner[uid] = append(byOwner[uid], c.ID)
		}
		// Each store gets its own time: many users' stores that each answer
		// in a few seconds aren't a runtime that hangs. One that doesn't
		// answer in time is: the runtime counts as stalled for the run, and
		// nothing more is asked of it.
		for _, uid := range owners {
			if !prefetchOwner(bin, uid, byOwner[uid]) {
				runtimeStalled(bin).Store(true)
				break
			}
		}
		return true
	})
}

// prefetchOwner inspects the containers ids of bin, all in the store of the
// user uid (-1: the usual command's), and keeps their documents. It reports
// false when the runtime didn't answer in time.
func prefetchOwner(bin string, uid int, ids []string) bool {
	ctx, cancel := context.WithTimeout(batch.Context(), 2*runtimeQueryTimeout)
	defer cancel()
	args := append([]string{"inspect", "--format", "{{json .}}"}, ids...)
	cmd := runtimeCommand(ctx, bin, args...)
	if uid >= 0 {
		if cmd = commandAsOwner(ctx, uid, bin, args...); cmd == nil {
			return true
		}
	}
	// A container that stops meanwhile fails its part only; the rest still
	// print, one document per line.
	out, err := runtimeOutput(cmd)
	now := time.Now()
	inspectMu.Lock()
	for _, line := range strings.Split(string(out), "\n") {
		if doc, ok := parseContainerInspect([]byte(line)); ok && doc.ID != "" {
			inspectCache[bin+"|"+doc.ID] = cachedInspect{doc: doc, ok: true, at: now}
		}
	}
	inspectMu.Unlock()
	return err == nil || ctx.Err() == nil
}

func parseContainerInspect(doc []byte) (containerInspect, bool) {
	var c containerInspect
	return c, json.Unmarshal(doc, &c) == nil
}

// dockerLikeEnrich fills in what only `<bin> inspect` reports: the actual
// start time (the list scan only gives creation time, misleading for a
// container that was stopped and restarted later), the restart count, the
// restart policy, and the health of a container `ps` shows none for.
func dockerLikeEnrich(bin string, match *model.ContainerMatch) {
	if match == nil || match.ID == "" {
		return
	}
	if c, ok := inspectContainer(bin, match.ID); ok {
		applyDockerInspect(match, c)
	}
}

// applyDockerInspect copies the start time, restart count, restart policy and
// Compose labels from a container's inspect document. `ps` shows a health state only for a
// running container that isn't paused, so a paused or restarting one with a
// healthcheck takes its last state from here, not read as having none.
func applyDockerInspect(match *model.ContainerMatch, c containerInspect) {
	if match.Health == "" {
		for _, h := range []*inspectHealth{c.State.Health, c.State.Healthcheck} {
			if h != nil && h.Status != "" {
				match.Health = strings.ToLower(h.Status)
				break
			}
		}
	}
	if t := runtimeTime(c.State.StartedAt); !t.IsZero() {
		match.StartedAt = t
	}
	match.RestartCount = c.RestartCount
	match.LogDriver = c.HostConfig.LogConfig.Type
	// Docker lists labels as one "k=v,k=v" string, which can't be split
	// where a value holds a comma, as Compose's file list does with an
	// override file ("compose.yml,compose.override.yml"); here they're whole.
	if v, ok := c.Config.Labels["com.docker.compose.project.config_files"]; ok {
		match.ComposeConfigFile = v
	}
	if v, ok := c.Config.Labels["com.docker.compose.project.working_dir"]; ok {
		match.ComposeWorkingDir = v
	}
	policy := c.HostConfig.RestartPolicy
	match.RestartPolicy = policy.Name
	if policy.Name == "on-failure" && policy.MaximumRetryCount > 0 {
		match.RestartPolicy += ":" + strconv.Itoa(policy.MaximumRetryCount)
	}
}

// runtimeCommand runs a container runtime. One that works only as root here
// (rootOnlyBins: Podman on FreeBSD) runs as root itself, and not at all for
// anyone else. Under sudo, rootless-typical ones (podman, nerdctl) run as the
// original user. The rest run as sysbin.Tool runs them: daemon-based runtimes
// (docker) stay root when only root can change them, so users who rely on
// `sudo` for docker socket access still work. A variable for tests.
var runtimeCommand = func(ctx context.Context, bin string, args ...string) *exec.Cmd {
	if rootOnlyBins[bin] {
		return rootOnlyCommand(ctx, bin, args...)
	}
	if rootlessBins[bin] {
		return commandAsOriginalUser(ctx, bin, args...)
	}
	return sysbin.Tool(ctx, bin, args...)
}

// binAvailable reports whether witr can run the program name (sysbin.Available).
// A variable for tests.
var binAvailable = sysbin.Available
