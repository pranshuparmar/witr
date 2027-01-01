package ending

import (
	"slices"
	"time"

	procpkg "github.com/pranshuparmar/witr/internal/proc"
	"github.com/pranshuparmar/witr/pkg/model"
)

// Previous explains how the run before this one of res's service, job or
// container ended, when its manager started it again after that. nil when it
// didn't, or nothing on record says how. note is what the answer has to add
// when that record wasn't read, "" for nothing.
func Previous(res model.Result) (e *model.Ending, note string) {
	p := res.Process
	if p.PID <= 1 || p.StartedAt.IsZero() {
		return nil, ""
	}
	if res.Source.Type == model.SourceContainer {
		if res.Container != nil && res.RestartCount > 0 {
			e = previousContainer(res.Container, p.StartedAt)
		}
	} else {
		e, note = previousRun(res)
	}
	if e == nil || len(e.Chain) == 0 || e.EndedAt.After(p.StartedAt.Add(time.Second)) {
		return nil, note
	}
	e.LastOutput, e.OutputGap = lastOutput(e.LastOutput)
	return e, note
}

// runStarted is when a container's last run began, by the events since a time
// and up to its end: after the end before it, or else about when the runtime
// started it. A run that began before that time began at least then.
func runStarted(events []procpkg.ContainerEvent, since time.Time) time.Time {
	for _, ev := range slices.Backward(events) {
		if ev.Action == "die" {
			return ev.At
		}
	}
	for _, ev := range slices.Backward(events) {
		if ev.Action == "start" {
			return ev.At.Add(-time.Second)
		}
	}
	return since
}

// previousContainer reads how a container's last run ended from what its
// runtime remembers of it: its inspect tells only of the run it's on.
func previousContainer(c *model.ContainerMatch, started time.Time) *model.Ending {
	if !c.StartedAt.IsZero() {
		started = c.StartedAt
	}
	events := procpkg.EventsBefore(c, started)
	for i, ev := range slices.Backward(events) {
		if ev.Action != "die" || ev.ExitCode == nil {
			continue
		}
		ended := procpkg.EndedContainer{ContainerMatch: c, Inspected: true, ExitCode: *ev.ExitCode, FinishedAt: ev.At}
		e := containerEnding(ended)
		e.StartedAt = time.Time{} // the run it's on
		from := runStarted(events[:i], started.Add(-procpkg.EventsWindow))
		e.LastOutput = procpkg.RunningContainer(c).OutputBetween(from, started)
		return &e
	}
	return nil
}
