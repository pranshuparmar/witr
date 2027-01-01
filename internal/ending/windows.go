//go:build windows

package ending

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/pranshuparmar/witr/internal/batch"
	procpkg "github.com/pranshuparmar/witr/internal/proc"
	"github.com/pranshuparmar/witr/internal/sysbin"
	"github.com/pranshuparmar/witr/pkg/model"
	"golang.org/x/sys/windows"
)

// events queries a log, newest first.
func events(log, query string, count int) (list []event, ok bool) {
	ctx, cancel := context.WithTimeout(batch.Context(), 5*time.Second)
	defer cancel()
	cmd := sysbin.CommandContext(ctx, "wevtutil", "qe", log, "/q:"+query, "/f:xml", "/rd:true", "/uni:true", "/c:"+itoa(count))
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	out, err := cmd.Output()
	if err != nil {
		if _, exited := errors.AsType[*exec.ExitError](err); !exited || len(out) == 0 {
			return nil, false
		}
	}
	list, all := parseEvents(out)
	return list, all && err == nil
}

// startedServices reads when services started, for winService.ranSince. Many
// versions of Windows don't log it.
func startedServices(boot time.Time) func(name string, at time.Time) (ran, known bool) {
	read := sync.OnceValues(func() ([]event, bool) {
		return events("System", "*[System[Provider[@Name='Service Control Manager'] and EventID=7036 and "+after(boot)+"]]", 5000)
	})
	return func(name string, at time.Time) (ran, known bool) {
		list, all := read()
		for _, ev := range list {
			if ev.at.After(at) && strings.EqualFold(ev.running(), name) {
				return true, true
			}
		}
		// The log can be too short to go back to then.
		return false, all && len(list) > 0 && (len(list) < 5000 || list[len(list)-1].at.Before(at))
	}
}

func after(t time.Time) string {
	return "TimeCreated[@SystemTime>='" + t.UTC().Format("2006-01-02T15:04:05.000Z") + "']"
}

// systemEndings searches the Windows services and the event log.
func systemEndings(s search) results {
	since := procpkg.BootTime()
	if !s.since.IsZero() {
		since = s.since
	} else if s.name != "" {
		since = since.Add(-30 * 24 * time.Hour) // the last crash of a program may be from before
	}
	var scm, app []event
	var scmRead, appRead bool
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		scm, scmRead = events("System", "*[System[Provider[@Name='Service Control Manager'] and (EventID=7000 or EventID=7001 or EventID=7009 or "+
			"EventID=7023 or EventID=7024 or EventID=7031 or EventID=7034 or EventID=7038 or EventID=7040 or EventID=7041 or EventID=7042) and "+after(since)+"]]", 1000)
	}()
	go func() {
		defer wg.Done()
		app, appRead = events("Application", "*[System[(Provider[@Name='Application Error'] or Provider[@Name='Application Hang'] or Provider[@Name='.NET Runtime']) and "+
			"(EventID=1000 or EventID=1002 or EventID=1026) and "+after(since)+"]]", 300)
	}()
	wg.Wait()
	crashes := parseCrashes(app)

	var r results
	for _, l := range []struct {
		name string
		read bool
	}{{"System", scmRead}, {"Application", appRead}} {
		if !l.read {
			r.notes = append(r.notes, "Windows' "+l.name+" event log wasn't read, or not all of it")
		}
	}
	// A crash is told once, as its service's if it was one. Windows gives a PID
	// to another process soon after.
	type process struct {
		pid     int
		started int64
	}
	told := map[process]bool{}
	var covered []func(winCrash) bool
	boot := procpkg.BootTime()
	started := startedServices(boot)
	if s.pid == 0 {
		for _, svc := range procpkg.StoppedServices() {
			w := winService{name: svc.Name, display: svc.Display, description: svc.Description, exitCode: svc.ExitCode, serviceCode: svc.ServiceCode,
				start: svc.Start, delayed: svc.Delayed, triggered: svc.Triggered, imagePath: svc.ImagePath, account: svc.Account,
				programThere: exists(imageProgram(svc.ImagePath)), events: scm, crashes: crashes, errorText: errorText, userName: sidName,
				boot: boot, ranSince: func(at time.Time) (bool, bool) { return started(svc.Name, at) }}
			program := baseName(imageProgram(svc.ImagePath))
			names := []string{svc.Name, svc.Display}
			if !strings.EqualFold(program, "svchost.exe") {
				names = append(names, program, strings.TrimSuffix(strings.ToLower(program), ".exe"))
			}
			match := s.matches(names...)
			if s.name != "" && match == matchNone {
				continue
			}
			e := w.ending()
			if s.everything() && (!e.State.Bad() || svc.Start != 2 && e.EndedAt.IsZero()) {
				continue
			}
			if e.PID > 0 {
				told[process{e.PID, e.StartedAt.UnixNano()}] = true
			}
			e.Logs = "Event Viewer → Windows Logs → System (Service Control Manager)"
			covered = append(covered, func(c winCrash) bool { return w.covers(e, c) })
			r.found = append(r.found, found{Ending: e, match: match})
		}
	}
	list, _ := procpkg.SharedProcessSnapshot()
	now := runningNow(list)
	for _, c := range crashes { // newest first
		bare := strings.TrimSuffix(strings.ToLower(c.name), ".exe")
		match := s.matches(c.name, bare)
		one := process{c.pid, c.started.UnixNano()}
		if told[one] || s.pid > 0 && c.pid != s.pid || s.name != "" && match == matchNone ||
			slices.ContainsFunc(covered, func(covers func(winCrash) bool) bool { return covers(c) }) {
			continue
		}
		again, unsure := now.again(c.name, "", c.at)
		if again && s.pid == 0 {
			continue
		}
		told[one] = true
		e := c.ending()
		if unsure && s.pid == 0 {
			e.Notes = append(e.Notes, mayRunAgain(c.name))
		}
		e.Logs = "Event Viewer → Windows Logs → Application"
		r.found = append(r.found, found{Ending: e, match: match})
	}
	return r
}

// idleServices are the installed services that aren't running, by their own
// names and the ones the Services console shows.
func idleServices(string) []idleService {
	var out []idleService
	for _, s := range procpkg.IdleServices() {
		failed := s.ExitCode != 0 && s.ExitCode != uint32(windows.ERROR_SERVICE_NEVER_STARTED)
		out = append(out, idleService{name: s.Name, failed: failed})
		if s.Display != "" && !strings.EqualFold(s.Display, s.Name) {
			out = append(out, idleService{name: s.Display, failed: failed})
		}
	}
	return out
}

// exists reports whether a service's program is there, as far as witr can see.
func exists(program string) bool {
	_, err := os.Stat(program)
	return filepath.IsAbs(program) && err == nil
}

// errorText is Windows' own words for an error.
func errorText(code uint32) string { return windows.Errno(code).Error() }

// sidName is the account of a SID, "" for the system's own.
func sidName(sid string) string {
	id, err := windows.StringToSid(sid)
	if err != nil || sid == "S-1-5-18" {
		return ""
	}
	name, domain, _, err := id.LookupAccount("")
	if err != nil {
		return ""
	}
	if domain != "" {
		return domain + `\` + name
	}
	return name
}

// portEndings: a port nothing listens on is no service's that witr knows of.
func portEndings(port int) results { return containerPorts(port) }

// previousRun explains why a service ended unexpectedly before the run it's
// on, from the event that says so, and that Windows starts it again.
func previousRun(res model.Result) *model.Ending {
	if res.Source.Type != model.SourceWindowsService || res.Source.Name == "" {
		return nil
	}
	started := res.Process.StartedAt
	scm, _ := events("System", "*[System[Provider[@Name='Service Control Manager'] and EventID=7031 and "+after(procpkg.BootTime())+"]]", 200)
	svc := procpkg.ConfiguredService(res.Source.Name)
	w := winService{name: svc.Name, display: procpkg.ServiceDisplayName(svc.Name), imagePath: res.Process.Exe, exitCode: errProcessAborted,
		start: svc.Start, delayed: svc.Delayed, triggered: svc.Triggered}
	for _, ev := range scm {
		if w.named(ev.param(0)) && restartedBy(ev, started) {
			app, _ := events("Application", "*[System[Provider[@Name='Application Error'] and EventID=1000 and "+after(ev.at.Add(-time.Minute))+"]]", 100)
			w.crashes = parseCrashes(app)
			w.events = []event{ev}
			e := w.ending()
			return &e
		}
	}
	return nil
}
