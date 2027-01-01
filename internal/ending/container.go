package ending

import (
	"errors"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	procpkg "github.com/pranshuparmar/witr/internal/proc"
	"github.com/pranshuparmar/witr/pkg/model"
)

// endedContainers is procpkg.EndedContainers; a variable for tests.
var endedContainers = procpkg.EndedContainers

// runtimeWait is how long a lookup of a name or a port, which may have nothing
// to do with containers, waits for the runtimes to list theirs. One of a
// container gives them all the time they have, as witr down does.
const runtimeWait = 2 * time.Second

// besideWait is how long a lookup waits for them that has its answer already
// (Failed).
const besideWait = time.Second

// containersSoon is endedContainers within wait. late says which runtime took
// longer.
func containersSoon(name string, exact bool, wait time.Duration) (list []procpkg.EndedContainer, late string, missing error) {
	procpkg.ListingsWithin(wait, func() { list, missing = endedContainers(name, exact) })
	if slow, ok := errors.AsType[*procpkg.RuntimeTimeoutError](missing); ok {
		late = slow.Error()
	}
	return list, late, missing
}

// containerEndings searches the containers that aren't running.
func containerEndings(s search) results {
	if s.pid > 0 {
		return results{} // a runtime forgets the PIDs of what ended
	}
	if s.name != "" && wordless(s.name) {
		return results{}
	}
	var r results
	var list []procpkg.EndedContainer
	var missing error
	switch {
	case s.called:
		list, r.late, missing = containersSoon(s.name, s.exact, besideWait)
	case s.soon:
		list, r.late, missing = containersSoon(s.name, s.exact, runtimeWait)
	default:
		list, missing = endedContainers(s.name, s.exact)
	}
	r.addMissing(missing)
	findMemoryKills(list, s.since)
	for _, c := range list {
		e := containerEnding(c)
		at := endedAbout(c, e)
		if s.everything() && (!e.State.Bad() || at.Before(s.since)) {
			r.over = append(r.over, c.ID)
			continue
		}
		match := s.matches(c.Name, c.ComposeService)
		if !s.called {
			match = max(match, s.matches(c.ComposeProject, c.Image, imageName(c.Image)))
		}
		if s.name != "" && match == matchNone {
			if s.called {
				continue
			}
			match = matchPart // the runtime's own search found it, by its command or ID
			if strings.HasPrefix(c.ID, strings.ToLower(s.name)) && len(s.name) >= 4 {
				match = matchExact
			}
		}
		r.found = append(r.found, found{Ending: e, match: match, container: c.ID, other: at, more: func(e *model.Ending) { containerDetails(e, c) }})
	}
	return r
}

// endedAbout is when c, which ended as e, did so for witr down's list: about,
// where e has no time.
func endedAbout(c procpkg.EndedContainer, e model.Ending) time.Time {
	restarts := c.RestartPolicy != "" && c.RestartPolicy != "no"
	switch {
	case !e.EndedAt.IsZero():
		return e.EndedAt
	case e.State == model.EndRestarting || c.Error != "" && restarts:
		return time.Now() // its runtime keeps trying, or did when it started itself
	case c.Error != "":
		return later(c.FinishedAt, c.CreatedAt) // when its start failed isn't on record
	case !c.EndedAbout.IsZero():
		return c.EndedAbout
	}
	return c.CreatedAt // it never ran
}

func later(a, b time.Time) time.Time {
	if a.After(b) {
		return a
	}
	return b
}

// addMissing notes whose containers are missing, by the error of a listing.
func (r *results) addMissing(missing error) {
	if missing != nil {
		r.missing = missing.Error()
	}
	r.notes = append(r.notes, containerNotes(missing)...)
}

// containerNotes says which runtimes' containers are missing.
func containerNotes(missing error) []string {
	var denied *procpkg.RuntimeDeniedError
	switch {
	case missing == nil:
		return nil
	case errors.As(missing, &denied) && !procpkg.Elevated():
		return []string{"Some containers weren't read: " + missing.Error() + " (try sudo)"}
	}
	return []string{"Some containers weren't read: " + missing.Error()}
}

// findMemoryKills looks in the kernel's messages for the containers of list
// that SIGKILL ended after a time, if one is given: not every runtime notices
// that the kernel did it.
func findMemoryKills(list []procpkg.EndedContainer, after time.Time) {
	since := killsFrom(list, after)
	if since.IsZero() {
		return
	}
	kills := memoryKills(since)
	for i, c := range list {
		for _, k := range kills {
			if c.ExitCode == 137 && len(c.ID) >= 12 && strings.Contains(k.group, c.ID) && !k.at.Before(c.StartedAt) && !k.at.After(c.FinishedAt.Add(time.Second)) {
				list[i].OOMKilled = true
			}
		}
	}
}

// killsFrom is from when the kernel's messages, which can be many, have to be
// read for list; the zero time when they needn't be.
func killsFrom(list []procpkg.EndedContainer, after time.Time) (since time.Time) {
	for _, c := range list {
		// One whose runtime didn't say when it started can't be looked for.
		if c.ExitCode == 137 && !c.OOMKilled && !c.StartedAt.IsZero() && !c.FinishedAt.Before(after) && (since.IsZero() || c.StartedAt.Before(since)) {
			since = c.StartedAt
		}
	}
	return since
}

// containerPorts finds the containers that would publish port, if they ran.
func containerPorts(port int) results {
	var r results
	list, late, missing := containersSoon("", false, runtimeWait)
	r.late = late
	r.addMissing(missing)
	list = slices.DeleteFunc(list, func(c procpkg.EndedContainer) bool { return !slices.Contains(c.HostPorts, port) })
	findMemoryKills(list, time.Time{})
	for _, c := range list {
		e := containerEnding(c)
		e.Notes = append(e.Notes, "It publishes port "+itoa(port)+" when it runs")
		r.found = append(r.found, found{Ending: e, match: matchExact, more: func(e *model.Ending) { containerDetails(e, c) }})
	}
	return r
}

// composeFile is the first of a container's Compose files, in dir when its path
// starts from there. Compose can have run on the other side of WSL, so a path of
// either system is whole.
func composeFile(files, dir string) string {
	f, _, _ := strings.Cut(files, ",")
	switch {
	case f == "" || dir == "" || strings.HasPrefix(f, "/") || windowsPath(f):
		return f
	case windowsPath(dir):
		return strings.TrimRight(dir, `\/`) + `\` + f
	}
	return path.Join(dir, f)
}

// windowsPath is whether p is a whole path on Windows: C:\app or \\server\app.
func windowsPath(p string) bool {
	return strings.HasPrefix(p, `\\`) || len(p) > 2 && p[1] == ':' && (p[2] == '\\' || p[2] == '/')
}

// containerEnding explains a container by what its runtime says of it.
func containerEnding(c procpkg.EndedContainer) model.Ending {
	e := model.Ending{Type: model.SourceContainer, Manager: c.Runtime, Name: c.Name, Description: c.Image, State: model.EndStopped,
		Command: baseName(first(c.Command)), Cmdline: c.Command, StartedAt: c.StartedAt, EndedAt: c.FinishedAt,
		Restarts: c.RestartCount, RestartPolicy: c.RestartPolicy, Logs: c.LogsCommand()}
	if e.RestartPolicy == "no" {
		e.RestartPolicy = ""
	}
	e.File = composeFile(c.ComposeConfigFile, c.ComposeWorkingDir)
	if e.Name == "" {
		e.Name = c.ID[:min(len(c.ID), 12)]
	}
	switch {
	case !c.Inspected && c.Exited && c.ExitCode != 0:
		// Its listing is all there is. One that somebody stopped ends with
		// one of these codes, most of the time.
		if e.ExitCode = ptr(c.ExitCode); c.ExitCode != 128+9 && c.ExitCode != 128+15 {
			e.State = model.EndFailed
		}
		e.StartedAt = time.Time{}
		e.Chain = append(e.Chain, step(containerProgram(c), 0, exitText(c.ExitCode)))
	case !c.Inspected:
		status := c.Status
		if status == "" {
			status = c.State
		}
		e.Chain = append(e.Chain, step(c.Runtime, 0, "says it's "+strings.ToLower(status)))
	case c.Error != "" && !oldError(c):
		// The rest is about a run before that.
		e.State, e.StartedAt, e.EndedAt = model.EndFailed, time.Time{}, time.Time{}
		if !c.FinishedAt.IsZero() {
			e.Notes = append(e.Notes, c.Runtime+" doesn't say when that was; its last run ended "+agoText(c.FinishedAt))
		}
		e.Chain = append(e.Chain, step(c.Runtime, 0, "couldn't start it: "+shortIDs(c.Error)))
	case c.FinishedAt.IsZero():
		// Podman gives the time it was made as its start.
		e.State, e.StartedAt = model.EndNotStarted, time.Time{}
		e.Chain = append(e.Chain, happened("it was created, but nothing has started it"))
	case c.OOMKilled && c.ExitCode == 137:
		e.State, e.OutOfMemory, e.ExitCode = model.EndKilled, true, ptr(c.ExitCode)
		why := "it ran out of memory"
		if c.Memory > 0 {
			why = "it went over its memory limit of " + bytesText(c.Memory)
		}
		e.Chain = append(e.Chain, happened(why), step("the kernel", 0, "killed "+containerProgram(c)))
	default:
		e.ExitCode = ptr(c.ExitCode)
		e.State = model.EndFailed
		what := exitText(c.ExitCode)
		switch sig := signalOf(c.ExitCode - 128); {
		case c.ExitCode == 0:
			e.State, what = model.EndExited, "finished, with exit code 0"
		case ownFault(sig):
			e.State, e.Signal, what = model.EndCrashed, sig, "crashed with "+sig+" (exit code "+strconv.Itoa(c.ExitCode)+")"
		case sig == "SIGKILL" || sig == "SIGTERM":
			// Who sent it is for the runtime's events to say.
			e.State, e.Signal, what = model.EndKilled, sig, "was ended by "+sig+" (exit code "+strconv.Itoa(c.ExitCode)+")"
		}
		e.Chain = append(e.Chain, step(containerProgram(c), 0, what))
		if c.OOMKilled {
			e.Notes = append(e.Notes, "The kernel killed another process in it for lack of memory")
		}
	}
	if oldError(c) {
		e.Notes = append(e.Notes, c.Runtime+" has an error on record about it, which may be of a start since: "+shortIDs(c.Error))
	}
	if strings.EqualFold(c.State, "restarting") {
		e.State = model.EndRestarting
		e.Chain = append(e.Chain, step(c.Runtime, 0, "waits before it starts it again"))
	}
	return e
}

// oldError reports whether the error that the runtime has on record needn't be
// about a start of c that failed: Podman notes those of stopping a container and
// of attaching to it as well. The exit code of a failed start is one of its own.
func oldError(c procpkg.EndedContainer) bool {
	return c.Error != "" && c.Runtime == "podman" && !c.FinishedAt.IsZero() && (c.ExitCode < 125 || c.ExitCode > 128)
}

// containerDetails reads the container's last output, and what the runtime
// remembers of its end.
func containerDetails(e *model.Ending, c procpkg.EndedContainer) {
	if !c.Inspected {
		return
	}
	// Each is a command of the runtime's, so they run side by side.
	var wg sync.WaitGroup
	if c.Error == "" || oldError(c) {
		wg.Go(func() { e.LastOutput = c.LastOutput(outputRead) })
	}
	var events []procpkg.ContainerEvent
	ended := !e.EndedAt.IsZero() && !e.OutOfMemory
	if ended {
		wg.Go(func() { events = c.Events() })
	}
	wg.Wait()
	if e.State != model.EndRestarting && e.State != model.EndNotStarted {
		switch c.RestartPolicy {
		case "always":
			e.Starts = append(e.Starts, "when "+c.Runtime+" starts")
		case "", "no", "unless-stopped":
			e.Starts = append(e.Starts, "by hand: "+strings.ToLower(runtimeCLI(c.Runtime))+" start "+e.Name)
		}
	}
	if ended {
		stoppedBy(e, c, events)
	}
}

// stoppedBy changes the ending when the runtime's events tell that somebody
// asked it to stop the container: then its exit code is only how it took it.
func stoppedBy(e *model.Ending, c procpkg.EndedContainer, events []procpkg.ContainerEvent) {
	var kill, oom bool
	stop := c.Stopped
	signal := ""
	for _, ev := range events {
		switch ev.Action {
		case "stop":
			stop = true
		case "kill":
			// One that only asks for something else, as SIGHUP does of
			// most servers, isn't what ended it.
			name := signalName(ev.Signal)
			if endsProcess(name) || c.ExitCode > 128 && name == linuxSignal(c.ExitCode-128) {
				kill, signal = true, name
			}
		case "oom":
			oom = true
		}
	}
	program := containerProgram(c)
	switch {
	case oom && !stop && c.ExitCode != 0:
		if e.State = model.EndFailed; c.ExitCode == 137 {
			e.State = model.EndKilled
		}
		e.OutOfMemory = true
		e.Chain = []model.EndStep{happened("something in it ran out of memory"), step(program, 0, exitText(c.ExitCode))}
	case stop:
		e.State = model.EndStopped
		e.Chain = []model.EndStep{step(c.Runtime, 0, "was asked to stop it"), step(program, 0, exitText(c.ExitCode))}
		if c.ExitCode == 137 {
			e.Chain = []model.EndStep{e.Chain[0], step(program, 0, "didn't stop in time, and was killed")}
		}
	case kill:
		if e.State = model.EndStopped; signal == "SIGKILL" {
			e.State = model.EndKilled
		}
		what := "was asked to kill it"
		if signal != "" {
			what = "was asked to send it " + signal
		}
		e.Chain = []model.EndStep{step(c.Runtime, 0, what), step(program, 0, exitText(c.ExitCode))}
	}
}

var longID = regexp.MustCompile(`\b([0-9a-f]{12})[0-9a-f]{52}\b`)

// shortIDs cuts the IDs in a runtime's message to the length people use.
func shortIDs(s string) string { return longID.ReplaceAllString(s, "$1") }

func signalName(s string) string {
	if n := atoi(s); n > 0 {
		return linuxSignal(n)
	}
	return s
}

func containerProgram(c procpkg.EndedContainer) string {
	if p := baseName(first(c.Command)); p != "" {
		return p
	}
	return "its program"
}

func first(command string) string {
	if f := strings.Fields(command); len(f) > 0 {
		return f[0]
	}
	return ""
}

// imageName is an image's name without its registry, tag and digest:
// "docker.io/library/redis:7" is redis.
func imageName(image string) string {
	image, _, _ = strings.Cut(image, "@")
	image = image[strings.LastIndexByte(image, '/')+1:]
	image, _, _ = strings.Cut(image, ":")
	return image
}

// runtimeCLI is the command of a runtime by its name in witr's words.
func runtimeCLI(runtime string) string {
	if runtime == "containerd" {
		return "nerdctl"
	}
	return runtime
}
