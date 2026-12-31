package proc

import (
	"context"
	"os/exec"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"unicode"

	"github.com/pranshuparmar/witr/internal/batch"
	"github.com/pranshuparmar/witr/pkg/model"
)

// ResolveContainerByPort returns the container publishing host port over
// proto ("tcp", "udp", or "" for either) from Docker, Podman or nerdctl,
// whichever are installed, or nil. It matches the published ports itself,
// since Podman has no publish filter, and lists the runtimes at once, since a
// rootless runtime takes most of a second to answer.
//
// When none does and a runtime didn't answer in time or refused, the error is
// a RuntimeTimeoutError or RuntimeDeniedError: the port may be that runtime's.
func ResolveContainerByPort(port int, proto string) (*model.ContainerMatch, error) {
	// In runtimeRank's order: the first that publishes the port is the
	// engine's own view of the container.
	bins := []string{"podman", "docker", "nerdctl"}
	found := make([]*model.ContainerMatch, len(bins))
	errs := make([]error, len(bins))
	var wg sync.WaitGroup
	for i, bin := range bins {
		wg.Add(1)
		go func() {
			defer wg.Done()
			ms, err := listRuntimeContainers(bin)
			var publishers []*model.ContainerMatch
			for _, m := range ms {
				if publishesPort(m.Ports, port, proto) {
					publishers = append(publishers, m)
				}
			}
			if len(publishers) > 0 {
				found[i] = podMember(bin, publishers)
				return
			}
			errs[i] = err
		}()
	}
	wg.Wait()
	for _, m := range found {
		if m != nil {
			return m, nil
		}
	}
	return nil, unanswered(errs...)
}

// podMember is the container that answers for a port several containers
// publish: a Podman pod's members all list its ports, and the first listed is
// the pod's placeholder (infra) container, so the first that isn't one.
func podMember(bin string, publishers []*model.ContainerMatch) *model.ContainerMatch {
	if len(publishers) > 1 && bin == "podman" {
		for _, m := range publishers {
			if !isInfra(bin, m) {
				return m
			}
		}
	}
	return publishers[0]
}

// isInfra reports whether a container is a Podman pod's placeholder: from its
// inspect document, or when that can't be had, by the name Podman gives one,
// <pod's short ID>-infra. A variable for tests.
var isInfra = func(bin string, m *model.ContainerMatch) bool {
	if doc, ok := inspectContainer(bin, m.ID); ok {
		return doc.IsInfra
	}
	return infraName.MatchString(m.Name)
}

var infraName = regexp.MustCompile(`^[0-9a-f]{12}-infra$`)

// listRuntimeContainers lists the running containers of a docker-compatible
// runtime, or nothing when it isn't installed, or needs root witr doesn't have
// (a RuntimeDeniedError). A variable for tests.
var listRuntimeContainers = func(bin string) ([]*model.ContainerMatch, error) {
	if !runtimeAvailable(bin) {
		if needsRoot(bin) {
			return nil, &RuntimeDeniedError{Runtimes: []string{bin}}
		}
		return nil, nil
	}
	return runtimeContainers(bin)
}

// StoppedContainers returns the containers matching query, as ResolveContainer
// matches them, that exist but aren't running: from Podman, Docker and
// nerdctl, and from the other runtimes that can list them (stoppedLister). When
// query is the whole name of some, only those are meant. That's what a lookup
// that found nothing running can point to.
func StoppedContainers(query string, exact bool) []*model.ContainerMatch {
	q := strings.ToLower(query)
	bins := []string{"podman", "docker", "nerdctl"}
	found := make([][]*model.ContainerMatch, len(bins))
	var wg sync.WaitGroup
	for i, bin := range bins {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for _, c := range listAllRuntimeContainers(bin) {
				if !runningState(c.State) && matchContainer(c, q, exact) {
					found[i] = append(found[i], c)
				}
			}
		}()
	}
	wg.Wait()
	var out []*model.ContainerMatch
	for _, list := range found {
		out = append(out, list...)
	}
	others, _ := stoppedInstances(q, exact)
	out = append(out, others...)
	if named := called(out, q); len(named) > 0 {
		out = named
	}
	return dedupeContainers(out)
}

// stoppedInstances lists what q matches (everything for "") among the
// instances that aren't running of the runtimes that aren't
// docker-compatible, with the errors of their listings.
func stoppedInstances(q string, exact bool) ([]*model.ContainerMatch, []error) {
	found, errs := eachRuntime(func(rt ContainerRuntime) ([]*model.ContainerMatch, error) {
		if sl, ok := rt.(stoppedLister); ok && rt.Available() {
			return sl.listStopped()
		}
		return nil, nil
	})
	return slices.DeleteFunc(slices.Concat(found...), func(c *model.ContainerMatch) bool {
		return q != "" && !matchContainer(c, q, exact)
	}), errs
}

// instancesByState splits LXC, LXD or Incus instances into those that are up,
// as Docker's ps lists containers, and those with nothing running, which
// StoppedContainers names. Only stopped, aborting (LXC's way to stopped) and
// error (LXD's and Incus's) are down: an instance starting, stopping or
// frozen still has its processes.
func instancesByState(all []*model.ContainerMatch) (up, stopped []*model.ContainerMatch) {
	for _, c := range all {
		if instanceUp(c.State) {
			up = append(up, c)
		} else {
			stopped = append(stopped, c)
		}
	}
	return up, stopped
}

func instanceUp(state string) bool {
	switch strings.ToLower(state) {
	case "stopped", "aborting", "error":
		return false
	}
	return true
}

// isUp reports whether a listed container is up, by its runtime's words.
func isUp(c *model.ContainerMatch) bool {
	switch c.Runtime {
	case "lxc", "lxd", "incus":
		return instanceUp(c.State)
	case "jail":
		return true // jls lists no others
	case "container": // Apple's: one being stopped is still up
		return runningState(c.State) || strings.EqualFold(c.State, "stopping")
	}
	return runningState(c.State)
}

// runningState reports whether a container in state is still up: running,
// paused or being restarted.
func runningState(state string) bool {
	switch strings.ToLower(state) {
	case "running", "paused", "restarting":
		return true
	}
	return false
}

// listAllRuntimeContainers lists every container of a docker-compatible
// runtime, stopped ones included, or nothing when witr can't ask it
// (runtimeAvailable). A variable for tests.
var listAllRuntimeContainers = func(bin string) []*model.ContainerMatch {
	ms, _ := keptListing(bin)
	return ms
}

// listWithStopped is listAllRuntimeContainers with dockerLikeList's error, for
// a runtime that refused or didn't answer. A variable for tests.
var listWithStopped = func(bin string) ([]*model.ContainerMatch, error) {
	if !runtimeAvailable(bin) {
		if needsRoot(bin) {
			return nil, &RuntimeDeniedError{Runtimes: []string{bin}}
		}
		return nil, nil
	}
	return dockerLikeList(bin, dockerLikeRuntimeLabels[bin], "--all")
}

// publishesPort reports whether a container's published ports, as `ps` lists
// them ("0.0.0.0:8080->80/tcp, [::]:8000-8002->80-82/udp"), include host port
// over proto ("" for either).
func publishesPort(ports string, port int, proto string) bool {
	for _, e := range strings.Split(ports, ",") {
		host, target, ok := strings.Cut(strings.TrimSpace(e), "->")
		if !ok {
			continue // exposed, not published
		}
		p := "tcp"
		if _, s, ok := strings.Cut(target, "/"); ok {
			p = s
		}
		if proto != "" && p != proto {
			continue
		}
		first, last, isRange := strings.Cut(host[strings.LastIndex(host, ":")+1:], "-")
		lo, err := strconv.Atoi(first)
		if err != nil {
			continue
		}
		hi := lo
		if isRange {
			if hi, err = strconv.Atoi(last); err != nil {
				continue
			}
		}
		if port >= lo && port <= hi {
			return true
		}
	}
	return false
}

// ContainerByID returns the Docker, Podman or nerdctl container with the given
// ID, or nil when the runtime can't be queried or doesn't know it.
func ContainerByID(id, runtime string) *model.ContainerMatch {
	label, ok := dockerLikeRuntimeLabels[runtime]
	if !ok || !isValidContainerID(id) {
		return nil
	}
	if batch.Active() {
		listed, _ := listedContainers(runtime)
		for _, c := range listed {
			if strings.HasPrefix(c.ID, id) {
				m := *c
				return &m
			}
		}
		return nil
	}
	if ms, _ := dockerLikeList(runtime, label, "--filter", "id="+id); len(ms) == 1 {
		return ms[0]
	}
	return nil
}

// dockerLikeRuntimeLabels maps each docker-compatible CLI to the runtime name
// its containers are reported under.
var dockerLikeRuntimeLabels = map[string]string{
	"docker":  "docker",
	"podman":  "podman",
	"nerdctl": "containerd",
}

// ContainerDetails returns the container a process runs in and whether it has
// a healthcheck: "present", "absent", or "" when that can't be told. known, if
// set, is the container already looked up, sparing another runtime query.
func ContainerDetails(id, runtime string, known *model.ContainerMatch) (*model.ContainerMatch, string) {
	if known != nil {
		return containerDetails(id, runtime, known)
	}
	// A batch run asks once per container, not once per process in it.
	d := detailsMemo.Get(runtime+"|"+id, func() containerDetail {
		c, hc := containerDetails(id, runtime, nil)
		return containerDetail{c, hc}
	})
	return d.match, d.healthcheck
}

type containerDetail struct {
	match       *model.ContainerMatch
	healthcheck string
}

var detailsMemo batch.Memo[string, containerDetail]

func containerDetails(id, runtime string, known *model.ContainerMatch) (*model.ContainerMatch, string) {
	c := known
	if c == nil {
		// The list scan has no restart count, policy or start time.
		if c = ContainerByID(id, runtime); c != nil {
			EnrichContainer(c)
		}
	}
	switch {
	case c == nil:
		return nil, ContainerHealthcheckStatus(id, runtime)
	case runtime != "docker" && runtime != "podman":
		return c, ""
	case c.Health != "":
		// `ps` reports a health state exactly when a healthcheck is set.
		return c, "present"
	}
	return c, "absent"
}

// isValidContainerID reports whether id is a safe container identifier to hand
// to a runtime CLI: a non-empty token of [A-Za-z0-9_.-] that begins with an
// alphanumeric. Rejecting a leading dash (and any other metacharacter) keeps a
// malformed, cgroup-derived id from being parsed as a CLI option.
func isValidContainerID(id string) bool {
	if id == "" {
		return false
	}
	for i := 0; i < len(id); i++ {
		c := id[i]
		switch {
		case c >= 'a' && c <= 'z', c >= 'A' && c <= 'Z', c >= '0' && c <= '9':
		case (c == '_' || c == '.' || c == '-') && i > 0:
		default:
			return false
		}
	}
	return true
}

// resolveContainerName attempts to resolve a container ID to a name using the specified runtime CLI.
func resolveContainerName(id, runtime string) string {
	if !isValidContainerID(id) {
		return ""
	}
	var cmd *exec.Cmd
	var prefix string

	ctx, cancel := context.WithTimeout(context.Background(), runtimeQueryTimeout)
	defer cancel()
	switch runtime {
	case "docker", "podman", "nerdctl":
		return dockerLikeContainerName(id, runtime)
	case "crictl":
		if !binAvailable("crictl") || runtimeStalled("crictl").Load() {
			return ""
		}
		cmd = runtimeCommand(ctx, "crictl", "inspect", id, "-o", "go-template", "--template", "{{.status.metadata.name}}")
		prefix = "" // crictl names are usually clean
	default:
		return ""
	}

	out, err := runtimeOutput(cmd)
	if err != nil {
		if ctx.Err() != nil {
			runtimeStalled(runtime).Store(true)
		}
		return ""
	}
	output := strings.TrimSpace(string(out))

	name := strings.TrimPrefix(output, "/")
	if name != "" {
		if prefix != "" {
			return prefix + name
		}
		return name
	}
	return ""
}

// dockerLikeContainerName labels a Docker, Podman or nerdctl container for
// the Container line: "docker: project/service (name)" for a Compose
// service, otherwise "<runtime>: name".
func dockerLikeContainerName(id, runtime string) string {
	d, ok := inspectContainer(runtime, id)
	name := strings.TrimPrefix(d.Name, "/")
	if !ok || name == "" {
		return ""
	}
	if runtime == "docker" {
		project, service := d.Config.Labels["com.docker.compose.project"], d.Config.Labels["com.docker.compose.service"]
		if project != "" && service != "" {
			return "docker: " + project + "/" + service + " (" + name + ")"
		}
	}
	return map[string]string{"docker": "docker: ", "podman": "podman: ", "nerdctl": "containerd: "}[runtime] + name
}

// ContainerHealthcheckStatus reports whether the container runtime has a
// healthcheck configured: "present", "absent", or "" when undeterminable
// (runtime unavailable, inspect error, or unsupported runtime).
func ContainerHealthcheckStatus(id, runtime string) string {
	if !isValidContainerID(id) || (runtime != "docker" && runtime != "podman") {
		return ""
	}
	d, ok := inspectContainer(runtime, id)
	switch {
	case !ok:
		return ""
	case len(d.Config.Healthcheck) > 0 && string(d.Config.Healthcheck) != "null":
		return "present"
	}
	return "absent"
}

// findLongHexID searches for a 64-character hexadecimal string in the input.
func findLongHexID(s string) string {
	for i := 0; i <= len(s)-64; i++ {
		if s[i] < '0' || (s[i] > '9' && s[i] < 'a') {
			continue
		}
		sub := s[i : i+64]
		isHex := true
		for j := 0; j < 64; j++ {
			c := sub[j]
			if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')) {
				isHex = false
				break
			}
		}
		if isHex {
			return sub
		}
	}
	return ""
}

// extractFlagValue extracts the value of a specific flag from a command line string.
func extractFlagValue(cmdline string, flags ...string) string {
	args := splitCmdline(cmdline)
	for i, arg := range args {
		for _, flag := range flags {
			// Both "--name value" and "--name=value" are accepted by the
			// runtimes whose command lines we inspect.
			if arg == flag && i+1 < len(args) {
				return args[i+1]
			}
			if val, ok := strings.CutPrefix(arg, flag+"="); ok {
				return val
			}
		}
	}
	return ""
}

// splitCmdline splits a command line string into arguments, handling quotes and escapes.
func splitCmdline(cmdline string) []string {
	var args []string
	var current strings.Builder
	var quote rune
	escaped := false
	for _, r := range cmdline {
		switch {
		case escaped:
			current.WriteRune(r)
			escaped = false
		case r == '\\':
			escaped = true
		case r == '"' || r == '\'':
			if quote == 0 {
				quote = r
				continue
			}
			if quote == r {
				quote = 0
				continue
			}
			current.WriteRune(r)
		case unicode.IsSpace(r) && quote == 0:
			if current.Len() > 0 {
				args = append(args, current.String())
				current.Reset()
			}
		default:
			current.WriteRune(r)
		}
	}
	if current.Len() > 0 {
		args = append(args, current.String())
	}
	return args
}
