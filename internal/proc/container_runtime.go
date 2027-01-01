package proc

import (
	"cmp"
	"context"
	"errors"
	"os/exec"
	"regexp"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/pranshuparmar/witr/internal/batch"
	"github.com/pranshuparmar/witr/internal/sysbin"
	"github.com/pranshuparmar/witr/pkg/model"
)

// ContainerRuntime is a backend (docker, podman, …) that can list containers
// and resolve a container's main host PID.
type ContainerRuntime interface {
	Name() string
	Available() bool
	List() []*model.ContainerMatch
	HostPID(id string) int
}

var registeredRuntimes []ContainerRuntime

func registerRuntime(rt ContainerRuntime) {
	registeredRuntimes = append(registeredRuntimes, rt)
}

// checkedLister is a runtime whose listing can tell "no containers" from "no
// answer in time" and "no access".
type checkedLister interface {
	listChecked() ([]*model.ContainerMatch, error)
}

// stoppedLister is a runtime that can also list its instances that exist but
// aren't running, which StoppedContainers names when nothing running matches.
// Its error is as listChecked's.
type stoppedLister interface {
	listStopped() ([]*model.ContainerMatch, error)
}

// runtimeTime is a time as a container runtime gives it, mostly in UTC, in
// the local time zone as every other time in witr. It's zero for none, and
// for the year 1 or 1970 that stands for never.
func runtimeTime(s string) time.Time {
	t, err := time.Parse(time.RFC3339Nano, s)
	if err != nil || t.Year() <= 1970 {
		return time.Time{}
	}
	return t.Local()
}

// listingsBy is when every listing has to be done, nil for no such time.
var listingsBy atomic.Pointer[listingLimit]

type listingLimit struct {
	by     time.Time
	within time.Duration
}

// ListingsWithin runs f, in which the listings of all container runtimes have
// limit together: a command that hasn't answered by then is stopped, and its
// runtime didn't answer in time.
func ListingsWithin(limit time.Duration, f func()) {
	listingsBy.Store(&listingLimit{time.Now().Add(limit), limit})
	defer listingsBy.Store(nil)
	f()
}

// listingContext is the context of a runtime's listing, which gets limit, or
// what is left for all of them (ListingsWithin).
func listingContext(limit time.Duration) (context.Context, context.CancelFunc) {
	if l := listingsBy.Load(); l != nil {
		limit = min(limit, time.Until(l.by))
	}
	return context.WithTimeout(batch.Context(), limit)
}

// listingTimeout is the error of a runtime whose listing took too long.
func listingTimeout(runtime string) error {
	e := &RuntimeTimeoutError{Runtimes: []string{runtime}}
	if l := listingsBy.Load(); l != nil {
		e.Within = l.within
	}
	return e
}

// silent is what WithoutAsking leaves out, nil for nothing.
var silent atomic.Pointer[RuntimeTimeoutError]

// WithoutAsking runs f, in which the runtimes that err, the error of a listing
// just made, says didn't answer in time aren't asked to list their containers:
// each would take all its time once more. Their listings have that error at
// once, so what f finds still says whose containers are missing.
func WithoutAsking(err error, f func()) {
	if te, ok := errors.AsType[*RuntimeTimeoutError](err); ok {
		silent.Store(te)
		defer silent.Store(nil)
	}
	f()
}

// silentError is the error of a runtime that WithoutAsking leaves out, else nil.
func silentError(runtime string) error {
	if te := silent.Load(); te != nil && slices.Contains(te.Runtimes, runtime) {
		return &RuntimeTimeoutError{Runtimes: []string{runtime}, Within: te.Within}
	}
	return nil
}

// unreachable is why the listings of the question being answered failed, by
// runtime; nil when no question goes on (Question).
var unreachable atomic.Pointer[sync.Map]

// Question marks that witr begins to answer one question, and returns the
// function that ends it. A lookup that finds nothing lists the containers
// several times over, each time with other arguments: a runtime that refuses
// witr, or whose daemon isn't running, isn't started again for the same
// question. Without one, as in the TUI, every listing asks.
func Question() (end func()) {
	q := new(sync.Map)
	if !unreachable.CompareAndSwap(nil, q) {
		return func() {} // part of the one that goes on
	}
	return func() { unreachable.CompareAndSwap(q, nil) }
}

// failedBefore is the error that name's listing had for this question.
func failedBefore(name string) error {
	if q := unreachable.Load(); q != nil {
		if err, ok := q.Load(name); ok {
			return err.(error)
		}
	}
	return nil
}

// failedNow is err, the error of name's listing, whose commands had errs. When
// each would fail the same way again, the next listing gets it at once.
func failedNow(name string, err error, errs ...error) error {
	if q := unreachable.Load(); q != nil && !slices.ContainsFunc(errs, func(e error) bool { return !refused(e) && !notRunning(e) }) {
		q.Store(name, err)
	}
	return err
}

// notRunning reports whether a runtime's command failed because it couldn't
// reach its daemon, by what it printed: Docker's "Cannot connect to the Docker
// daemon" and "failed to connect to the docker API", Podman's "unable to
// connect to Podman socket", nerdctl's "cannot access containerd socket". Any
// other failure, such as over a container removed meanwhile, may not come again.
func notRunning(err error) bool {
	ee, ok := errors.AsType[*exec.ExitError](err)
	if !ok {
		return false
	}
	said := strings.ToLower(string(ee.Stderr))
	return strings.Contains(said, "connect") || strings.Contains(said, "containerd socket")
}

// listingCommand starts toolListing's command. A variable for tests.
var listingCommand = sysbin.Tool

// toolListing runs a runtime's listing command (sysbin.Tool) within
// runtimeQueryTimeout. A runtime that doesn't answer in time is a
// RuntimeTimeoutError naming it as name (LXD's command is lxc, which reads
// as classic LXC), so its containers read as missing, not as none, and one
// that refuses witr is a RuntimeDeniedError; any other failure is its own
// error, which listChecked callers drop (unanswered): a runtime that fails
// at once, as one that isn't running does, has no containers to show.
func toolListing(name, bin string, args ...string) ([]byte, error) {
	if err := cmp.Or(silentError(name), failedBefore(name)); err != nil {
		return nil, err
	}
	ctx, cancel := listingContext(runtimeQueryTimeout)
	defer cancel()
	out, err := runtimeOutput(listingCommand(ctx, bin, args...))
	if err != nil && errors.Is(ctx.Err(), context.DeadlineExceeded) {
		return nil, listingTimeout(name)
	}
	if refused(err) {
		return nil, failedNow(name, &RuntimeDeniedError{Runtimes: []string{name}}, err)
	}
	if err != nil {
		return nil, failedNow(name, err, err)
	}
	return out, nil
}

// ResolveContainer queries every available container runtime and returns the
// merged set of matches against the query. Match predicate is substring
// (case-insensitive) across name, image, and command, unless exact is true in
// which case any of those fields must equal the query. A container that the
// query is the whole name of is the one that's meant, also when it isn't
// running: then nothing matches, and StoppedContainers has it. The error names
// the runtimes whose containers are missing from the matches: a
// RuntimeTimeoutError for those that didn't answer in time, else a
// RuntimeDeniedError for those that refused.
func ResolveContainer(query string, exact bool) ([]*model.ContainerMatch, error) {
	q := strings.ToLower(query)
	all, err := listContainers()
	if jail := byJID(all, q); jail != nil {
		return []*model.ContainerMatch{jail}, err
	}
	var out []*model.ContainerMatch
	for _, c := range withoutEngineJails(all) {
		if matchContainer(c, q, exact) {
			out = append(out, c)
		}
	}
	if named := called(out, q); len(named) > 0 {
		return dedupeContainers(named), err
	}
	// Asking again takes as long as the first time, so only for what can be the
	// name of another.
	byID := func(c *model.ContainerMatch) bool { return matchContainerID(strings.ToLower(c.ID), q, exact) }
	if len(out) > 0 && containerName.MatchString(q) && !slices.ContainsFunc(out, byID) {
		stopped := false
		WithoutAsking(err, func() { stopped = len(called(StoppedContainers(query, true), q)) > 0 })
		if stopped {
			return nil, err
		}
	}
	return dedupeContainers(out), err
}

// containerName is what a container can be called, in lower case.
var containerName = regexp.MustCompile(`^[a-z0-9][a-z0-9_.-]*$`)

// called are those of list whose whole name, or ID, query is, in lower case.
func called(list []*model.ContainerMatch, query string) []*model.ContainerMatch {
	return slices.DeleteFunc(slices.Clone(list), func(c *model.ContainerMatch) bool {
		return query == "" || strings.ToLower(c.Name) != query && strings.ToLower(c.ID) != query
	})
}

// eachRuntime runs list for every runtime at once, since each can take all its
// time, and returns what they list in the runtimes' order.
func eachRuntime(list func(rt ContainerRuntime) ([]*model.ContainerMatch, error)) (found [][]*model.ContainerMatch, errs []error) {
	found, errs = make([][]*model.ContainerMatch, len(registeredRuntimes)), make([]error, len(registeredRuntimes))
	var wg sync.WaitGroup
	for i, rt := range registeredRuntimes {
		wg.Go(func() { found[i], errs[i] = list(rt) })
	}
	wg.Wait()
	return found, errs
}

// listContainers is every available runtime's containers, as each runtime
// lists them, with ResolveContainer's error.
func listContainers() ([]*model.ContainerMatch, error) {
	found, errs := eachRuntime(func(rt ContainerRuntime) ([]*model.ContainerMatch, error) {
		if !rt.Available() {
			if needsRoot(rt.Name()) {
				return nil, &RuntimeDeniedError{Runtimes: []string{rt.Name()}}
			}
			return nil, nil
		}
		if cl, ok := rt.(checkedLister); ok {
			return cl.listChecked()
		}
		return rt.List(), nil
	})
	var out []*model.ContainerMatch
	seen := make(map[string]bool)
	for i, rt := range registeredRuntimes {
		for _, c := range found[i] {
			key := rt.Name() + "|" + c.ID
			if seen[key] {
				continue
			}
			seen[key] = true
			out = append(out, c)
		}
	}
	return out, unanswered(errs...)
}

// byJID is the jail whose JID is query, or nil: a JID names one jail, where
// other jails' names may merely contain the digits.
func byJID(list []*model.ContainerMatch, query string) *model.ContainerMatch {
	for _, c := range list {
		if c.Runtime == "jail" && c.ID == query {
			return c
		}
	}
	return nil
}

// withoutEngineJails leaves out the jails that an engine in list runs its
// containers in, as Podman does on FreeBSD: such a jail is named after the
// container's ID, and the engine's own entry says more.
func withoutEngineJails(list []*model.ContainerMatch) []*model.ContainerMatch {
	engines := make(map[string]bool, len(list))
	for _, c := range list {
		if _, ranked := runtimeRank[c.Runtime]; ranked && c.ID != "" {
			engines[strings.ToLower(c.ID)] = true
		}
	}
	return slices.DeleteFunc(slices.Clone(list), func(c *model.ContainerMatch) bool {
		return c.Runtime == "jail" && engines[strings.ToLower(c.Name)]
	})
}

// runtimeRank orders the runtimes that can list one engine's containers under
// the same IDs, by the runtime their containers are reported under, the
// engine's own view first: docker's command pointed at Podman's socket lists
// Podman's containers, and nerdctl ("containerd") lists Docker's in the moby
// namespace and Kubernetes' (crictl's "k8s") in k8s.io.
var runtimeRank = map[string]int{"podman": 0, "docker": 1, "k8s": 2, "containerd": 3}

func rankOf(runtime string) int {
	if r, ok := runtimeRank[runtime]; ok {
		return r
	}
	return len(runtimeRank)
}

// dedupeContainers keeps one entry per container ID, from the best-ranked
// runtime that lists it, in the order the IDs were first seen. Only the
// ranked runtimes' IDs name one container: LXC, LXD, Incus and Apple's
// container use the container's name, and jails a small number, which
// different containers of different runtimes can share.
func dedupeContainers(list []*model.ContainerMatch) []*model.ContainerMatch {
	at := make(map[string]int, len(list))
	var out []*model.ContainerMatch
	for _, c := range list {
		id := strings.ToLower(c.ID)
		if _, ranked := runtimeRank[c.Runtime]; !ranked {
			id = ""
		}
		i, dup := at[id]
		switch {
		case id == "" || !dup:
			if id != "" {
				at[id] = len(out)
			}
			out = append(out, c)
		case rankOf(c.Runtime) < rankOf(out[i].Runtime):
			out[i] = c
		}
	}
	return out
}

func matchContainer(c *model.ContainerMatch, query string, exact bool) bool {
	if matchContainerID(strings.ToLower(c.ID), query, exact) {
		return true
	}
	// A jail's ID is its JID, a small number, matched whole.
	if c.Runtime == "jail" && c.ID == query {
		return true
	}
	fields := []string{
		strings.ToLower(c.Name),
		strings.ToLower(c.Image),
		strings.ToLower(c.Command),
		strings.ToLower(c.ComposeProject),
		strings.ToLower(c.ComposeService),
	}
	for _, f := range fields {
		if f == "" {
			continue
		}
		if exact {
			if f == query {
				return true
			}
		} else if strings.Contains(f, query) {
			return true
		}
	}
	return false
}

// matchContainerID matches the way docker accepts an ID: in exact mode the
// full or short (12-char) ID, otherwise any prefix. Queries shorter than 4
// characters or not hex are left to the name fields, so a name like "db"
// can't collide with an ID that starts the same way.
func matchContainerID(id, query string, exact bool) bool {
	if len(query) < 4 || strings.Trim(query, "0123456789abcdef") != "" {
		return false
	}
	if exact {
		return id == query || (len(id) > 12 && id[:12] == query)
	}
	return strings.HasPrefix(id, query)
}

// ListAllContainers returns every container reported by every available
// runtime, one entry per container, with ResolveContainer's error for the
// runtimes whose containers are missing. Used by the TUI's Containers tab.
func ListAllContainers() ([]*model.ContainerMatch, error) {
	all, err := listContainers()
	return dedupeContainers(withoutEngineJails(all)), err
}

// ResolveContainerHostPID returns the PID of the container's main process on
// the host. Returns 0 if the runtime can't be reached or the PID isn't
// available (container not running, namespaced PID, etc.).
func ResolveContainerHostPID(runtime, id string) int {
	for _, rt := range registeredRuntimes {
		if rt.Name() == runtime && rt.Available() {
			return rt.HostPID(id)
		}
	}
	return 0
}

// enrichingRuntime is implemented by runtimes that can supply additional
// per-container details via a follow-up call, used when a single match is
// resolved and the caller wants richer metadata than the initial list scan
// produced.
type enrichingRuntime interface {
	Enrich(*model.ContainerMatch)
}

// EnrichContainer asks the originating runtime to fill in any extra fields
// available via a per-container query (e.g. crictl inspect). No-op when the
// runtime doesn't expose extra detail.
func EnrichContainer(match *model.ContainerMatch) {
	if match == nil {
		return
	}
	for _, rt := range registeredRuntimes {
		if rt.Name() != match.Runtime || !rt.Available() {
			continue
		}
		if e, ok := rt.(enrichingRuntime); ok {
			e.Enrich(match)
		}
		return
	}
}
