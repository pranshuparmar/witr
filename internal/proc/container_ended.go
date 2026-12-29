package proc

import (
	"bytes"
	"context"
	"encoding/json"
	"os/exec"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/pranshuparmar/witr/pkg/model"
)

// EndedContainer is a container that exists but isn't up, with what its
// runtime knows of its last run.
type EndedContainer struct {
	*model.ContainerMatch
	// Inspected says that the runtime told the fields below: only the
	// docker-compatible ones do.
	Inspected  bool
	ExitCode   int
	OOMKilled  bool
	Stopped    bool      // somebody asked the runtime to stop it, which only Podman notes
	Error      string    // why it couldn't be started
	FinishedAt time.Time // zero for one that never ran
	Memory     int64     // its memory limit in bytes, 0 for none
	HostPorts  []int     // the host's ports it publishes when it runs

	bin string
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

// EndedContainers lists the containers that query names (all of them for ""),
// as ResolveContainer matches them, that exist but aren't up: stopped,
// exited, never started, or between two restarts. The error is a
// RuntimeTimeoutError or a RuntimeDeniedError when some runtime's are missing.
func EndedContainers(query string, exact bool) ([]EndedContainer, error) {
	q := strings.ToLower(query)
	bins := []string{"podman", "docker", "nerdctl"}
	found, errs := make([][]*model.ContainerMatch, len(bins)), make([]error, len(bins))
	var wg sync.WaitGroup
	for i, bin := range bins {
		wg.Add(1)
		go func() { defer wg.Done(); found[i], errs[i] = listWithStopped(bin) }()
	}
	wg.Wait()
	var out []EndedContainer
	var matches []*model.ContainerMatch
	for _, list := range found {
		for _, c := range list {
			if (!runningState(c.State) || strings.EqualFold(c.State, "restarting")) && (q == "" || matchContainer(c, q, exact)) {
				matches = append(matches, c)
			}
		}
	}
	matches = append(matches, stoppedInstances(q, exact)...)
	for _, c := range dedupeContainers(matches) {
		out = append(out, EndedContainer{ContainerMatch: c, bin: binOf(c.Runtime)})
	}
	inspectEnded(out)
	return out, unanswered(errs...)
}

// inspectEnded fills in what the runtimes' inspect tells, with one call for
// the containers of each store.
func inspectEnded(list []EndedContainer) {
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
	for _, s := range stores {
		ctx, cancel := context.WithTimeout(context.Background(), runtimeQueryTimeout)
		args := append([]string{"inspect", "--type", "container", "--format", "{{json .}}"}, ids[s]...)
		cmd := runtimeCommand(ctx, s.bin, args...)
		if s.uid >= 0 {
			cmd = commandAsOwner(ctx, s.uid, s.bin, args...)
		}
		if cmd != nil {
			// One that is removed meanwhile fails its part only.
			data, _ := runtimeOutput(cmd)
			for line := range bytes.Lines(data) {
				var d endedInspect
				if json.Unmarshal(line, &d) == nil && json.Unmarshal(line, &d.containerInspect) == nil && d.ID != "" {
					docs[d.ID] = d
				}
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
	}
}

func (e *EndedContainer) apply(d endedInspect) {
	applyDockerInspect(e.ContainerMatch, d.containerInspect)
	e.Inspected = true
	e.ExitCode, e.OOMKilled, e.Error, e.Memory = d.State.ExitCode, d.State.OOMKilled, d.State.Error, d.HostConfig.Memory
	e.Stopped = d.State.StoppedByUser
	e.StartedAt = runTime(d.State.StartedAt)
	e.FinishedAt = runTime(d.State.FinishedAt)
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

// runTime is a time of an inspect document, zero for the year 1 that stands
// for never.
func runTime(s string) time.Time {
	t, err := time.Parse(time.RFC3339Nano, s)
	if err != nil || t.Year() <= 1970 {
		return time.Time{}
	}
	return t
}

// LastOutput is the last n lines the container wrote, stdout and stderr as
// they came.
func (e EndedContainer) LastOutput(n int) []string {
	return e.logs("--tail", strconv.Itoa(n))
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
	if e.bin == "" || e.LogsCommand() == "" {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), runtimeQueryTimeout)
	defer cancel()
	cmd := e.command(ctx, append(append([]string{"logs"}, args...), e.ID)...)
	if cmd == nil {
		return nil
	}
	var out bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &out
	cmd.WaitDelay = time.Second
	if cmd.Run() != nil {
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
				ev.At, _ = time.Parse(time.RFC3339Nano, when)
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
