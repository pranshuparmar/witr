package proc

import (
	"bytes"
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
	"time"

	"github.com/pranshuparmar/witr/internal/batch"
	"github.com/pranshuparmar/witr/pkg/model"
)

// EndedContainer is a container that exists but isn't up, with what its
// runtime knows of its last run.
type EndedContainer struct {
	*model.ContainerMatch
	// Inspected says that the runtime told the fields below: only the
	// docker-compatible ones do.
	Inspected bool
	// Exited says that at least the listing gave ExitCode, and EndedAbout when
	// it ended by its rough word.
	Exited     bool
	EndedAbout time.Time
	ExitCode   int
	OOMKilled  bool
	Stopped    bool      // somebody asked the runtime to stop it, which only Podman notes
	Error      string    // why the last start of it failed; what else there is, is of a run before that
	FinishedAt time.Time // zero for one that never ran
	Memory     int64     // its memory limit in bytes, 0 for none
	HostPorts  []int     // the host's ports it publishes when it runs

	bin   string
	limit time.Duration // how long its logs may take, zero for runtimeQueryTimeout
}

// endedInspect is the part of an inspect document that EndedContainer needs
// beyond containerInspect.
type endedInspect struct {
	containerInspect
	Path  string
	Args  []string
	State struct {
		ExitCode      int
		OOMKilled     bool
		StoppedByUser bool
		Error         string
		StartedAt     string
		FinishedAt    string
	}
	HostConfig struct {
		Memory       int64
		PortBindings map[string][]struct{ HostPort string }
	}
}

// fullListings are the last listings of every container, stopped ones
// included, by runtime. What a failed lookup suggests goes by the ones that the
// lookup itself just made.
var fullListings recentListings

type recentListings struct {
	mu sync.Mutex
	by map[string]recentListing
}

type recentListing struct {
	matches []*model.ContainerMatch
	at      time.Time
}

// keep keeps a list of its own, as the caller may take containers out of matches.
func (r *recentListings) keep(bin string, matches []*model.ContainerMatch) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.by == nil {
		r.by = map[string]recentListing{}
	}
	r.by[bin] = recentListing{slices.Clone(matches), time.Now()}
}

// all are the containers of a listing of the last seconds; false without one.
func (r *recentListings) all(bin string) ([]*model.ContainerMatch, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	l, ok := r.by[bin]
	if !ok || !batch.Fresh(l.at, 5*time.Second) {
		return nil, false
	}
	return l.matches, true
}

// lately are the containers of every listing that the search still going on can
// have made, by the runtimes' names in order: one that hangs has taken all of
// runtimeQueryTimeout since.
func (r *recentListings) lately() []*model.ContainerMatch {
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []*model.ContainerMatch
	for _, name := range slices.Sorted(maps.Keys(r.by)) {
		if l := r.by[name]; batch.Fresh(l.at, 2*runtimeQueryTimeout) {
			out = append(out, l.matches...)
		}
	}
	return out
}

// running are those of all that are up.
func (r *recentListings) running(bin string) ([]*model.ContainerMatch, bool) {
	all, ok := r.all(bin)
	if !ok {
		return nil, false
	}
	var up []*model.ContainerMatch
	for _, c := range all {
		if runningState(c.State) {
			up = append(up, c)
		}
	}
	return up, true
}

// keptListing is listWithStopped, whose answer the rest of the search can use.
func keptListing(bin string) ([]*model.ContainerMatch, error) {
	all, err := listWithStopped(bin)
	if err == nil {
		fullListings.keep(bin, all)
	}
	return all, err
}

// endedListing is every container that isn't up, as the runtimes list them,
// with EndedContainers' error.
type endedListing struct {
	matches []*model.ContainerMatch
	err     error
}

// endedInTime is the last listing that ListingsWithin's time allowed. A command
// line can have several names that nothing goes by, and they have that time
// together: a runtime that took too long for one isn't asked for the next.
var endedInTime batch.Cached[endedListing]

// EndedContainers lists the containers that query names (all of them for ""),
// as ResolveContainer matches them, that exist but aren't up: stopped,
// exited, never started, or between two restarts. The error is a
// RuntimeTimeoutError or a RuntimeDeniedError when some runtime's are missing.
func EndedContainers(query string, exact bool) ([]EndedContainer, error) {
	var l endedListing
	if listingsBy.Load() != nil {
		l = endedInTime.Get(time.Minute, listEnded)
	} else {
		l = listEnded()
	}
	q := strings.ToLower(query)
	var out []EndedContainer
	for _, c := range l.matches {
		if q == "" || matchContainer(c, q, exact) {
			own := *c // inspectEnded changes it
			out = append(out, EndedContainer{ContainerMatch: &own, bin: binOf(c.Runtime), limit: detailLimit()})
		}
	}
	out, err := inspectEnded(out)
	return out, unanswered(l.err, err)
}

// KnownContainers lists the containers that are up, as ListAllContainers does,
// and those that aren't, as far as the runtimes answer. What a lookup has just
// listed isn't asked for again.
func KnownContainers() (up, ended []*model.ContainerMatch) {
	ended = endedInTime.Get(time.Minute, listEnded).matches // first, as its listings have the others too
	up, _ = ListAllContainers()
	return up, slices.DeleteFunc(slices.Clone(ended), func(c *model.ContainerMatch) bool { return runningState(c.State) })
}

// ListedContainers is KnownContainers without asking a runtime: what the
// listings of the last seconds have.
func ListedContainers() (up, ended []*model.ContainerMatch) {
	for _, c := range dedupeContainers(withoutEngineJails(fullListings.lately())) {
		if isUp(c) {
			up = append(up, c)
		} else {
			ended = append(ended, c)
		}
	}
	return up, ended
}

// ListedContainer is the container with id, or for LXC, LXD and Incus the
// name, that the listings of the last seconds have; nil when none does.
func ListedContainer(id string) *model.ContainerMatch {
	up, ended := ListedContainers()
	for _, c := range slices.Concat(up, ended) {
		if strings.EqualFold(c.ID, id) {
			return c
		}
	}
	return nil
}

func listEnded() endedListing {
	bins := []string{"podman", "docker", "nerdctl"}
	found, errs := make([][]*model.ContainerMatch, len(bins)), make([]error, len(bins))
	var wg sync.WaitGroup
	for i, bin := range bins {
		wg.Add(1)
		go func() {
			defer wg.Done()
			// A lookup of a container has just listed them all, and a busy runtime
			// may not answer a second time.
			if all, ok := fullListings.all(bin); ok {
				found[i] = all
				return
			}
			found[i], errs[i] = keptListing(bin)
		}()
	}
	var others []*model.ContainerMatch
	var otherErrs []error
	wg.Go(func() { others, otherErrs = stoppedInstances("", false) })
	wg.Wait()
	var matches []*model.ContainerMatch
	for _, list := range found {
		for _, c := range list {
			if !runningState(c.State) || strings.EqualFold(c.State, "restarting") {
				matches = append(matches, c)
			}
		}
	}
	errs = append(errs, otherErrs...)
	if te := silent.Load(); te != nil {
		errs = append(errs, te) // one that can't list what isn't running, such as crictl, doesn't say so
	}
	return endedListing{dedupeContainers(append(matches, others...)), unanswered(errs...)}
}

// askedInVain is when a command about containers that aren't up last took more
// time than it had, by runtime. That one isn't asked again right after, for the
// next name or container.
var askedInVain struct {
	sync.Mutex
	at map[string]time.Time
}

// inVain reports whether bin has just taken too long, and with now that it has.
func inVain(bin string, now bool) bool {
	askedInVain.Lock()
	defer askedInVain.Unlock()
	if now {
		if askedInVain.at == nil {
			askedInVain.at = map[string]time.Time{}
		}
		askedInVain.at[bin] = time.Now()
	}
	at, ok := askedInVain.at[bin]
	return ok && batch.Fresh(at, 2*runtimeQueryTimeout)
}

// detailLimit is how long a runtime may take to tell more of what it listed:
// in a lookup that doesn't wait for slow ones (ListingsWithin) about as long as
// for the listing, which has used up its own time.
func detailLimit() time.Duration {
	if l := listingsBy.Load(); l != nil {
		return min(runtimeQueryTimeout, max(l.within, 2*time.Second))
	}
	return runtimeQueryTimeout
}

// inspectEnded fills in what the runtimes' inspect tells, with one call for
// the containers of each store. The error is a RuntimeTimeoutError when some
// runtime took too long: then its listing's few words are all there is. One that
// was removed since it was listed is left out.
func inspectEnded(list []EndedContainer) ([]EndedContainer, error) {
	type store struct {
		bin string
		uid int
	}
	ids := map[store][]string{}
	var stores []store
	for _, e := range list {
		if e.bin == "" || !isValidContainerID(e.ID) {
			continue
		}
		s := store{e.bin, -1}
		if uid, ok := ownerOf(e.bin, e.ID); ok {
			s.uid = uid
		}
		if ids[s] == nil {
			stores = append(stores, s)
		}
		ids[s] = append(ids[s], e.ID)
	}
	docs := map[string]endedInspect{}
	removed := map[string]bool{}
	limit := detailLimit()
	var errs []error
	for _, s := range stores {
		if inVain(s.bin, false) {
			errs = append(errs, &RuntimeTimeoutError{Runtimes: []string{dockerLikeRuntimeLabels[s.bin]}, Within: limit})
			continue
		}
		ctx, cancel := context.WithTimeout(context.Background(), limit)
		args := append([]string{"inspect", "--type", "container", "--format", "{{json .}}"}, ids[s]...)
		cmd := runtimeCommand(ctx, s.bin, args...)
		if s.uid >= 0 {
			cmd = commandAsOwner(ctx, s.uid, s.bin, args...)
		}
		if cmd != nil {
			// One that is removed meanwhile fails its part only.
			data, err := runtimeOutput(cmd)
			if failed, ok := errors.AsType[*exec.ExitError](err); ok {
				for line := range strings.Lines(strings.ToLower(string(failed.Stderr))) {
					for _, id := range ids[s] {
						removed[id] = removed[id] || strings.Contains(line, "no such") && strings.Contains(line, strings.ToLower(id))
					}
				}
			}
			for line := range bytes.Lines(data) {
				var d endedInspect
				if json.Unmarshal(line, &d) == nil && json.Unmarshal(line, &d.containerInspect) == nil && d.ID != "" {
					docs[d.ID] = d
				}
			}
			if ctx.Err() != nil {
				inVain(s.bin, true)
				errs = append(errs, &RuntimeTimeoutError{Runtimes: []string{dockerLikeRuntimeLabels[s.bin]}, Within: limit})
			}
		}
		cancel()
	}
	for i := range list {
		if d, ok := docs[list[i].ID]; ok {
			list[i].apply(d)
			continue
		}
		for id, d := range docs { // listed by a short ID
			if len(list[i].ID) >= 12 && strings.HasPrefix(id, list[i].ID) {
				list[i].apply(d)
			}
		}
		if !list[i].Inspected {
			list[i].applyStatus(time.Now())
		}
	}
	list = slices.DeleteFunc(list, func(e EndedContainer) bool { return !e.Inspected && removed[e.ID] })
	return list, unanswered(errs...)
}

// exitedStatus is the listing's word on a container that ran: "Exited (1) 5
// minutes ago".
var exitedStatus = regexp.MustCompile(`^Exited \((\d+)\)(?: (.+) ago)?`)

// applyStatus takes from the listing what it has of how the container ended.
func (e *EndedContainer) applyStatus(now time.Time) {
	m := exitedStatus.FindStringSubmatch(e.Status)
	if m == nil {
		return
	}
	code, err := strconv.Atoi(m[1])
	if err != nil {
		return
	}
	e.Exited, e.ExitCode = true, code
	if ago, ok := spokenTime(m[2]); ok {
		e.EndedAbout = now.Add(-ago)
	}
}

// spokenTime is a time in the runtimes' words: "5 minutes", "About an hour",
// "Less than a second". It is the least that they can mean: hours are rounded to
// the nearest, the others down.
func spokenTime(s string) (time.Duration, bool) {
	units := map[string]time.Duration{"second": time.Second, "minute": time.Minute, "hour": time.Hour, "day": 24 * time.Hour,
		"week": 7 * 24 * time.Hour, "month": 30 * 24 * time.Hour, "year": 365 * 24 * time.Hour}
	f := strings.Fields(s)
	if len(f) < 2 {
		return 0, false
	}
	unit, ok := units[strings.TrimSuffix(f[len(f)-1], "s")]
	n := 1
	if v, err := strconv.Atoi(f[len(f)-2]); err == nil {
		n = v
	}
	d := time.Duration(n) * unit
	if unit == time.Hour && n > 1 {
		d -= unit / 2
	}
	return d, ok
}

func (e *EndedContainer) apply(d endedInspect) {
	applyDockerInspect(e.ContainerMatch, d.containerInspect)
	e.Inspected = true
	e.ExitCode, e.OOMKilled, e.Error, e.Memory = d.State.ExitCode, d.State.OOMKilled, d.State.Error, d.HostConfig.Memory
	e.Stopped = d.State.StoppedByUser
	e.StartedAt = runtimeTime(d.State.StartedAt)
	e.FinishedAt = runtimeTime(d.State.FinishedAt)
	if d.Path != "" {
		e.Command = strings.Join(append([]string{d.Path}, d.Args...), " ")
	}
	for _, bindings := range d.HostConfig.PortBindings {
		for _, b := range bindings {
			if p, err := strconv.Atoi(b.HostPort); err == nil && p > 0 && !slices.Contains(e.HostPorts, p) {
				e.HostPorts = append(e.HostPorts, p)
			}
		}
	}
	slices.Sort(e.HostPorts)
}

// LastOutput is the last n lines the container wrote in its last run, stdout
// and stderr as they came.
func (e EndedContainer) LastOutput(n int) []string {
	if e.StartedAt.IsZero() || !e.FinishedAt.After(e.StartedAt) {
		return e.logs("--tail", strconv.Itoa(n))
	}
	lines := e.OutputBetween(e.StartedAt.Add(-time.Second), e.FinishedAt.Add(5*time.Second))
	return lines[max(len(lines)-n, 0):]
}

// OutputBetween is what the container wrote between two times, as far as its
// last lines go back.
func (e EndedContainer) OutputBetween(from, to time.Time) []string {
	return linesBetween(e.logs("--timestamps", "--since", from.UTC().Format(time.RFC3339Nano), "--tail", "400"), from, to)
}

// linesBetween are the lines, each after its own time, that were written
// between two times, without that time.
func linesBetween(lines []string, from, to time.Time) []string {
	var out []string
	for _, l := range lines {
		stamp, text, _ := strings.Cut(l, " ")
		if at, err := time.Parse(time.RFC3339Nano, stamp); err == nil && !at.Before(from) && at.Before(to) {
			out = append(out, text)
		}
	}
	return out
}

// logs runs the runtime's logs command and splits what it prints into lines.
func (e EndedContainer) logs(args ...string) []string {
	if e.bin == "" || e.LogsCommand() == "" || inVain(e.bin, false) {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), cmp.Or(e.limit, runtimeQueryTimeout))
	defer cancel()
	cmd := e.command(ctx, append(append([]string{"logs"}, args...), e.ID)...)
	if cmd == nil {
		return nil
	}
	var out bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &out
	cmd.WaitDelay = time.Second
	if err := cmd.Run(); err != nil && !errors.Is(err, exec.ErrWaitDelay) { // that one only after exit status 0
		if ctx.Err() != nil {
			inVain(e.bin, true)
		}
		return nil
	}
	return strings.Split(out.String(), "\n")
}

// command runs the container's runtime, as the owner of the store it is in.
func (e EndedContainer) command(ctx context.Context, args ...string) *exec.Cmd {
	if uid, ok := ownerOf(e.bin, e.ID); ok {
		return commandAsOwner(ctx, uid, e.bin, args...)
	}
	return runtimeCommand(ctx, e.bin, args...)
}

// ContainerEvent is something a runtime did to a container, or saw of it.
type ContainerEvent struct {
	At     time.Time
	Action string // kill, stop, die, oom, …, in docker's words
	Signal string // a kill's: its number, or name
	// ExitCode is a die's.
	ExitCode *int
}

// Events are what the runtime remembers of the container around the end of
// its last run. Docker keeps the last 256 events since it started.
func (e EndedContainer) Events() []ContainerEvent {
	if e.FinishedAt.IsZero() {
		return nil
	}
	return e.eventsBetween(e.FinishedAt.Add(-15*time.Second), e.FinishedAt.Add(2*time.Second))
}

// EventsWindow is how far back EventsBefore looks: a runtime that starts a
// container again waits a minute at most.
const EventsWindow = 3 * time.Minute

// EventsBefore are what the runtime remembers of the running container c
// from just before it was started again.
func EventsBefore(c *model.ContainerMatch, started time.Time) []ContainerEvent {
	e := RunningContainer(c)
	return slices.DeleteFunc(e.eventsBetween(started.Add(-EventsWindow), started.Add(time.Second)), func(ev ContainerEvent) bool { return ev.At.After(started) })
}

// RunningContainer is c as what its runtime has on its earlier runs is read.
func RunningContainer(c *model.ContainerMatch) EndedContainer {
	return EndedContainer{ContainerMatch: c, bin: binOf(c.Runtime)}
}

// binOf is the program of a docker-compatible runtime, "" for another.
func binOf(runtime string) string {
	for bin, label := range dockerLikeRuntimeLabels {
		if label == runtime {
			return bin
		}
	}
	return ""
}

func (e EndedContainer) eventsBetween(from, to time.Time) []ContainerEvent {
	if e.bin != "docker" && e.bin != "podman" {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	at := func(t time.Time) string { return strconv.FormatInt(t.Unix(), 10) }
	cmd := e.command(ctx, "events", "--since", at(from), "--until", at(to), "--filter", "container="+e.ID, "--format", "{{json .}}")
	if cmd == nil {
		return nil
	}
	data, _ := runtimeOutput(cmd)
	return parseContainerEvents(data)
}

// parseContainerEvents reads events, one JSON object a line, as docker and
// podman each write them.
func parseContainerEvents(data []byte) []ContainerEvent {
	var out []ContainerEvent
	for line := range bytes.Lines(data) {
		var d struct {
			Action   string
			Actor    struct{ Attributes map[string]string }
			TimeNano int64 `json:"timeNano"`
			Status   string
			Time     json.RawMessage
			// Podman's of a "died".
			ContainerExitCode *int
		}
		if json.Unmarshal(line, &d) != nil {
			continue
		}
		ev := ContainerEvent{Action: d.Action, Signal: d.Actor.Attributes["signal"], ExitCode: d.ContainerExitCode}
		if code, err := strconv.Atoi(d.Actor.Attributes["exitCode"]); err == nil {
			ev.ExitCode = &code
		}
		if d.TimeNano > 0 {
			ev.At = time.Unix(0, d.TimeNano)
		}
		if ev.Action == "" {
			ev.Action = d.Status
			var when string
			if json.Unmarshal(d.Time, &when) == nil {
				ev.At = runtimeTime(when)
			}
		}
		if ev.Action == "died" { // podman's word
			ev.Action = "die"
		}
		if ev.Action != "" {
			out = append(out, ev)
		}
	}
	return out
}
