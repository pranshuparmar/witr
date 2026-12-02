package proc

import (
	"context"
	"encoding/json"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/pranshuparmar/witr/internal/batch"
	"github.com/pranshuparmar/witr/internal/sysbin"
	"github.com/pranshuparmar/witr/pkg/model"
)

const runtimeQueryTimeout = 3 * time.Second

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

// dockerLikeList lists running containers via a docker-compatible CLI,
// narrowed by any extra `ps` arguments (e.g. "--filter", "id=<id>").
func dockerLikeList(bin, runtime string, filters ...string) []*model.ContainerMatch {
	matches, _ := dockerLikeListWithin(runtimeQueryTimeout, bin, runtime, filters...)
	return matches
}

// dockerLikeListWithin is dockerLikeList with its own time limit, reporting
// whether the runtime answered.
func dockerLikeListWithin(limit time.Duration, bin, runtime string, filters ...string) ([]*model.ContainerMatch, error) {
	ctx, cancel := context.WithTimeout(context.Background(), limit)
	defer cancel()

	// {{.Labels}} returns the full label map as comma-separated key=value
	// pairs. The {{.Label "key"}} form is Docker-specific and fails the
	// template parser on Podman, so we read all labels and pick out the
	// compose ones ourselves.
	format := strings.Join([]string{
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
		"{{.Labels}}",
	}, listFieldSep)
	args := append([]string{"ps", "--no-trunc", "--format", format}, filters...)
	out, err := runtimeCommand(ctx, bin, args...).Output()
	var matches []*model.ContainerMatch
	if err == nil {
		matches = parseDockerLikeList(string(out), runtime)
	}
	// Root without sudo also lists every user's rootless containers, as
	// that user.
	for _, uid := range rootlessOwners(bin) {
		cmd := commandAsUID(ctx, uid, bin, args...)
		if cmd == nil {
			continue
		}
		userOut, userErr := cmd.Output()
		if userErr != nil {
			continue
		}
		found := parseDockerLikeList(string(userOut), runtime)
		for _, c := range found {
			rememberOwner(bin, c.ID, uid)
		}
		matches, err = append(matches, found...), nil
	}
	if err != nil {
		return nil, err
	}
	return matches, nil
}

// containerOwners records, for root without sudo, which user's rootless
// runtime listed a container (keyed by bin|id), so commands about it run as
// that user.
var (
	ownersMu        sync.Mutex
	containerOwners = map[string]int{}
)

func rememberOwner(bin, id string, uid int) {
	ownersMu.Lock()
	containerOwners[bin+"|"+id] = uid
	ownersMu.Unlock()
}

func ownerOf(bin, id string) (int, bool) {
	ownersMu.Lock()
	defer ownersMu.Unlock()
	uid, ok := containerOwners[bin+"|"+id]
	return uid, ok
}

// runtimeOutputForID runs bin with args about container id: as the user whose
// rootless runtime listed it, else as runtimeCommand does; and for root
// without sudo, as each user with rootless containers until one knows it.
func runtimeOutputForID(ctx context.Context, bin, id string, args ...string) ([]byte, error) {
	if uid, ok := ownerOf(bin, id); ok {
		if cmd := commandAsUID(ctx, uid, bin, args...); cmd != nil {
			return cmd.Output()
		}
	}
	out, err := runtimeCommand(ctx, bin, args...).Output()
	if err == nil {
		return out, nil
	}
	for _, uid := range rootlessOwners(bin) {
		cmd := commandAsUID(ctx, uid, bin, args...)
		if cmd == nil {
			continue
		}
		if userOut, userErr := cmd.Output(); userErr == nil {
			rememberOwner(bin, id, uid)
			return userOut, nil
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
	for _, line := range strings.Split(strings.TrimSpace(out), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		parts := strings.SplitN(line, listFieldSep, 11)
		if len(parts) < 11 {
			continue
		}
		labels := parseLabelString(parts[10])
		matches = append(matches, &model.ContainerMatch{
			Runtime:           runtime,
			ID:                parts[0],
			Name:              parts[1],
			Image:             parts[2],
			Command:           unquoteCommand(parts[3]),
			State:             parts[4],
			Status:            parts[5],
			Health:            healthFromStatus(parts[5]),
			CreatedAt:         parseDockerTime(parts[6]),
			Networks:          parts[7],
			Mounts:            parts[8],
			Ports:             parts[9],
			ComposeProject:    labels["com.docker.compose.project"],
			ComposeService:    labels["com.docker.compose.service"],
			ComposeConfigFile: labels["com.docker.compose.project.config_files"],
			ComposeWorkingDir: labels["com.docker.compose.project.working_dir"],
		})
	}
	return matches
}

// unquoteCommand undoes Docker's quoting of the command (Go syntax, so inner
// quotes come escaped); Podman and nerdctl print it bare or merely wrapped.
func unquoteCommand(s string) string {
	if u, err := strconv.Unquote(s); err == nil {
		return u
	}
	return strings.Trim(s, "\"")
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
			return t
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
	}
	RestartCount int
	HostConfig   struct {
		RestartPolicy struct {
			Name              string
			MaximumRetryCount int
		}
	}
	Config struct {
		Labels      map[string]string
		Healthcheck json.RawMessage
	}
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
	if hit && batch.Fresh(time.Since(c.at), inspectCacheTTL) {
		return c.doc, c.ok
	}
	ctx, cancel := context.WithTimeout(context.Background(), runtimeQueryTimeout)
	defer cancel()
	c = cachedInspect{at: time.Now()}
	if out, err := runtimeOutputForID(ctx, bin, id, "inspect", "--format", "{{json .}}", id); err == nil {
		c.doc, c.ok = parseContainerInspect(out)
	}
	inspectMu.Lock()
	inspectCache[key] = c
	inspectMu.Unlock()
	return c.doc, c.ok
}

// A batch run lists each runtime's containers once and inspects them all in
// one call, instead of twice per container: a rootless runtime takes most of a
// second per call.
var (
	runtimeListings batch.Memo[string, []*model.ContainerMatch]
	inspectedAll    batch.Memo[string, bool]
)

// listedContainers is bin's running containers, listed once per batch run.
// Every container of the run depends on this one listing, so a slow runtime
// gets a longer limit and a second try.
func listedContainers(bin string) []*model.ContainerMatch {
	return runtimeListings.Get(bin, func() []*model.ContainerMatch {
		label, ok := dockerLikeRuntimeLabels[bin]
		if !ok {
			return nil
		}
		for range 2 {
			if matches, err := dockerLikeListWithin(2*runtimeQueryTimeout, bin, label); err == nil {
				return matches
			}
		}
		return nil
	})
}

// runtimeContainers is bin's running containers. In a batch run every lookup
// shares the run's one listing (copied, so no caller changes another's);
// outside one each call lists afresh.
func runtimeContainers(bin string) []*model.ContainerMatch {
	if !batch.Active() {
		return dockerLikeList(bin, dockerLikeRuntimeLabels[bin])
	}
	listed := listedContainers(bin)
	out := make([]*model.ContainerMatch, len(listed))
	for i, c := range listed {
		m := *c
		out[i] = &m
	}
	return out
}

// prefetchInspect inspects every listed container of bin in one call and
// keeps the documents for the rest of the run.
func prefetchInspect(bin string) {
	inspectedAll.Get(bin, func() bool {
		// Each user's rootless containers (root without sudo) are inspected
		// as that user; 0 stands for the usual command.
		byOwner := map[int][]string{}
		var owners []int
		for _, c := range listedContainers(bin) {
			if !isValidContainerID(c.ID) {
				continue
			}
			uid, _ := ownerOf(bin, c.ID)
			if _, seen := byOwner[uid]; !seen {
				owners = append(owners, uid)
			}
			byOwner[uid] = append(byOwner[uid], c.ID)
		}
		ctx, cancel := context.WithTimeout(context.Background(), 2*runtimeQueryTimeout)
		defer cancel()
		for _, uid := range owners {
			args := append([]string{"inspect", "--format", "{{json .}}"}, byOwner[uid]...)
			cmd := runtimeCommand(ctx, bin, args...)
			if uid != 0 {
				if cmd = commandAsUID(ctx, uid, bin, args...); cmd == nil {
					continue
				}
			}
			// A container that stops meanwhile fails its part only; the
			// rest still print, one document per line.
			out, _ := cmd.Output()
			now := time.Now()
			inspectMu.Lock()
			for _, line := range strings.Split(string(out), "\n") {
				if doc, ok := parseContainerInspect([]byte(line)); ok && doc.ID != "" {
					inspectCache[bin+"|"+doc.ID] = cachedInspect{doc: doc, ok: true, at: now}
				}
			}
			inspectMu.Unlock()
		}
		return true
	})
}

func parseContainerInspect(doc []byte) (containerInspect, bool) {
	var c containerInspect
	return c, json.Unmarshal(doc, &c) == nil
}

// dockerLikeEnrich fills in what only `<bin> inspect` reports: the actual
// start time (the list scan only gives creation time, misleading for a
// container that was stopped and restarted later), the restart count and the
// restart policy.
func dockerLikeEnrich(bin string, match *model.ContainerMatch) {
	if match == nil || match.ID == "" {
		return
	}
	if c, ok := inspectContainer(bin, match.ID); ok {
		applyDockerInspect(match, c)
	}
}

// applyDockerInspect copies the start time, restart count and restart policy
// from a container's inspect document.
func applyDockerInspect(match *model.ContainerMatch, c containerInspect) {
	if t, err := time.Parse(time.RFC3339Nano, c.State.StartedAt); err == nil && !t.IsZero() {
		match.StartedAt = t
	}
	match.RestartCount = c.RestartCount
	policy := c.HostConfig.RestartPolicy
	match.RestartPolicy = policy.Name
	if policy.Name == "on-failure" && policy.MaximumRetryCount > 0 {
		match.RestartPolicy += ":" + strconv.Itoa(policy.MaximumRetryCount)
	}
}

// runtimeCommand runs a container runtime. Under sudo, rootless-typical ones
// (podman, nerdctl) run as the original user. The rest run as sysbin.Tool
// runs them: daemon-based runtimes (docker) stay root when only root can
// change them, so users who rely on `sudo` for docker socket access still
// work.
func runtimeCommand(ctx context.Context, bin string, args ...string) *exec.Cmd {
	if rootlessBins[bin] {
		return commandAsOriginalUser(ctx, bin, args...)
	}
	return sysbin.Tool(ctx, bin, args...)
}

// binAvailable reports whether witr can run the program name (sysbin.Available).
func binAvailable(name string) bool {
	return sysbin.Available(name)
}
