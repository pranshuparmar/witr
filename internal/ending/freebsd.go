//go:build freebsd

package ending

import (
	"cmp"
	"compress/bzip2"
	"compress/gzip"
	"errors"
	"io"
	"io/fs"
	"os"
	"os/user"
	"slices"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	procpkg "github.com/pranshuparmar/witr/internal/proc"
	"github.com/pranshuparmar/witr/internal/safefile"
	"github.com/pranshuparmar/witr/internal/sysbin"
	"github.com/pranshuparmar/witr/internal/systemzone"
	"github.com/pranshuparmar/witr/pkg/model"
	"golang.org/x/sys/unix"
)

// maxLog is how much of the end of a log file is read.
const maxLog = 4 << 20

// readLog reads a syslog file since a time, and the one it was rotated from
// where that one still counts. ok is false for one witr may not read.
func readLog(path string, since time.Time) (lines []logLine, ok bool) {
	data, err := safefile.Tail(path, maxLog)
	if err != nil {
		return nil, !errors.Is(err, fs.ErrPermission)
	}
	now := time.Now().In(systemzone.Location())
	lines = parseSyslog(data, now)
	if len(lines) == 0 || lines[0].at.After(since) {
		old, at := rotatedLog(path)
		lines = append(parseSyslog(old, at.In(systemzone.Location())), lines...)
	}
	return slices.DeleteFunc(lines, func(l logLine) bool { return l.at.Before(since) }), true
}

// rotatedLog reads the newest of the log files that newsyslog has put aside,
// as it compresses them, and when that was: its last lines are from then. One
// in a format Go doesn't read is left out.
func rotatedLog(path string) (data []byte, at time.Time) {
	for _, ext := range []string{".0", ".0.bz2", ".0.gz"} {
		f, err := os.Open(path + ext)
		if err != nil {
			continue
		}
		var r io.Reader = f
		switch ext {
		case ".0.bz2":
			r = bzip2.NewReader(f)
		case ".0.gz":
			if r, err = gzip.NewReader(f); err != nil {
				r = strings.NewReader("")
			}
		}
		if fi, err := f.Stat(); err == nil {
			at = fi.ModTime()
		}
		// The last of it counts, and there's no reading it from the end.
		data, _ = io.ReadAll(io.LimitReader(r, 16*maxLog))
		_ = f.Close()
		if len(data) > maxLog {
			data = data[len(data)-maxLog:]
		}
		return data, at
	}
	return nil, time.Now()
}

// systemEndings searches the rc.d services, the kernel's messages and
// syslog's files.
func systemEndings(s search) results {
	booted := procpkg.BootTime()
	since := booted.Add(-time.Second)
	if !s.since.IsZero() {
		since = s.since
	}
	var r results
	messages, _ := readLog("/var/log/messages", since)
	daemon, _ := readLog("/var/log/daemon.log", since)
	auth, readable := readLog("/var/log/auth.log", since)
	if !readable {
		r.notes = append(r.notes, "/var/log/auth.log wasn't read: it says who stopped a service with sudo (try sudo)")
	}
	buffer, _ := unix.Sysctl("kern.msgbuf")
	ends := confirmed(parseKernelEnds(messages), buffer, booted)
	wrote := func(e *model.Ending) {
		for _, l := range slices.Concat(messages, daemon) {
			if !e.StartedAt.IsZero() && l.at.Before(e.StartedAt.Add(-time.Second)) || !e.EndedAt.IsZero() && l.at.After(e.EndedAt.Add(2*time.Second)) {
				continue // another run's, or another process's with the same PID
			}
			if l.pid == e.PID && l.pid > 0 || e.PID == 0 && l.program == e.Command && l.program != "" {
				e.LastOutput = append(e.LastOutput, l.message)
			}
		}
		e.LastOutput = slices.Compact(e.LastOutput)
	}

	told := map[int]bool{}
	explained := map[string]bool{} // the programs of the services found
	var unread []string            // the services whose pidfiles witr may not read
	conf := rcConf()
	list, _ := procpkg.ListProcesses()
	for _, script := range procpkg.RcScripts() {
		names := []string{script.Name, script.RcName}
		if script.Args == nil || !procpkg.RunsAnything(script.Program) {
			names = append(names, baseName(script.Program))
		}
		match := s.matches(names...)
		if s.name != "" && match == matchNone {
			continue
		}
		svc := serviceOf(script, conf, booted)
		if s.everything() && !(svc.enabled && staysUp(script)) {
			continue // it isn't one that should run
		}
		up, known := serviceUp(&svc, list)
		if !up && !known && svc.unread {
			unread = append(unread, script.Name)
			continue
		}
		if up || !known && s.everything() {
			continue
		}
		if s.pid > 0 {
			if svc.stale != s.pid {
				continue
			}
			match = matchExact
		}
		svc.ends = slices.DeleteFunc(slices.Clone(ends), func(k kernelEnd) bool { return k.jail > 0 })
		x := subject{service: script.Name, program: baseName(script.Program), pid: svc.stale, starts: true}
		svc.requests = parseRequests(auth, x)
		if script.RcName != "" && script.RcName != script.Name {
			x.service = script.RcName
			svc.requests = append(svc.requests, parseRequests(auth, x)...)
		}
		e := svc.ending()
		if e.PID > 0 {
			told[e.PID] = true
		} else if !known && e.State == model.EndEnded {
			// Many scripts have no program that stays (netif, cleanvar): that
			// none is running says nothing.
			continue
		}
		if s.name != "" && match < matchExact && e.State == model.EndNotStarted && script.Program == "" {
			continue // "net" isn't asking about netif
		}
		if !procpkg.RunsAnything(script.Program) {
			explained[strings.ToLower(baseName(script.Program))] = true
		}
		r.found = append(r.found, found{Ending: e, match: match, more: wrote})
	}

	if len(unread) > 0 {
		r.notes = append(r.notes, "Whether "+strings.Join(unread, ", ")+" runs isn't known: only its pidfile says, which wasn't read (try sudo)")
	}

	now := runningNow(list)
	for _, k := range slices.Backward(ends) {
		match := s.matches(k.name)
		again, unsure := now.again(k.name, "", k.at)
		if told[k.pid] || s.pid > 0 && k.pid != s.pid || s.name != "" && match == matchNone || s.pid == 0 && (again || explained[strings.ToLower(k.name)]) {
			continue
		}
		told[k.pid] = true
		e := model.Ending{Type: model.SourceUnknown, Name: k.name}
		if unsure && s.pid == 0 {
			e.Notes = append(e.Notes, mayRunAgain(k.name))
		}
		if u, err := sysbin.LookupUserID(k.uid); err == nil {
			e.User = u.Username
		}
		k.put(&e)
		r.found = append(r.found, found{Ending: e, match: match, more: wrote})
	}

	// Of the rest, syslog may have the last words.
	if len(r.found) == 0 && !s.everything() {
		var last *logLine
		all := slices.Concat(messages, daemon, auth)
		slices.SortStableFunc(all, func(a, b logLine) int { return a.at.Compare(b.at) })
		for i, l := range all {
			if l.pid > 0 && l.program != "kernel" && (l.pid == s.pid || s.name != "" && strings.EqualFold(l.program, s.name)) {
				last = &all[i]
			}
		}
		if last != nil && syscall.Kill(last.pid, 0) == syscall.ESRCH {
			e := model.Ending{Type: model.SourceUnknown, Name: last.program, Command: last.program, PID: last.pid, State: model.EndEnded,
				Chain: []model.EndStep{step(last.program, last.pid, "last logged something "+agoText(last.at)), happened("nothing on record says how it ended")}}
			for _, l := range all {
				if l.pid == last.pid && l.program == last.program {
					e.LastOutput = append(e.LastOutput, l.message)
				}
			}
			r.found = append(r.found, found{Ending: e, match: matchExact})
		}
	}
	return r
}

// idleServices are the services with a program that stays, by whether it runs.
// One of which that can't be told isn't among them.
func idleServices(string) []idleService {
	booted, conf := procpkg.BootTime(), rcConf()
	running := sync.OnceValue(func() []model.Process { list, _ := procpkg.ListProcesses(); return list })
	var out []idleService
	for _, script := range procpkg.RcScripts() {
		if !staysUp(script) {
			continue
		}
		svc := serviceOf(script, conf, booted)
		s := idleService{name: script.Name, failed: svc.enabled, idle: func() bool {
			up, known := serviceUp(&svc, running())
			return known && !up
		}}
		if script.RcName != "" {
			s.also = []string{script.RcName}
			s.short = s.also // mysql, of the script mysql-server
		}
		out = append(out, s)
	}
	return out
}

// staysUp reports whether the script starts a program that is there as long
// as its service runs.
func staysUp(script procpkg.RcScript) bool {
	return script.Var != "" && script.Pidfile != "" && script.Program != ""
}

// serviceOf is the service of a script, with what rc.conf's settings, conf,
// say of it.
func serviceOf(script procpkg.RcScript, conf map[string]string, booted time.Time) rcService {
	svc := rcService{name: script.Name, program: script.Program, script: script.Path, pidfile: script.Pidfile, variable: script.Var, booted: booted, args: script.Args}
	svc.enabled = script.Var == "" || rcYes(conf[script.Var]) || rcYes(rcConfOf(script.Name)[script.Var])
	svc.daemon = script.Daemon
	if name := cmp.Or(conf[serviceVar(script)+"_user"], script.User); name != "" {
		if u, err := user.Lookup(name); err == nil {
			svc.uid = u.Uid
		}
	}
	return svc
}

// serviceVar is how the rc.conf settings of a script's service begin.
func serviceVar(s procpkg.RcScript) string {
	name, _ := strings.CutSuffix(s.Var, "_enable")
	return name
}

// serviceUp reports whether the service runs, by its pidfile and by its
// program among the running processes; known is false when neither can tell.
func serviceUp(svc *rcService, running []model.Process) (up, known bool) {
	if procpkg.RcServicePID(svc.name) > 0 {
		return true, true
	}
	if svc.pidfile != "" {
		if data, err := safefile.Read(svc.pidfile, 64); err == nil {
			if f := strings.Fields(string(data)); len(f) > 0 {
				if pid, err := strconv.Atoi(f[0]); err == nil && pid > 0 {
					fi, err := os.Stat(svc.pidfile)
					if err != nil {
						return false, false
					}
					i := slices.IndexFunc(running, func(p model.Process) bool { return p.PID == pid })
					// A process started after the pidfile was written isn't
					// the service, only has its PID.
					reused := i >= 0 && running[i].StartedAt.After(fi.ModTime().Add(2*time.Second))
					if !reused && syscall.Kill(pid, 0) != syscall.ESRCH {
						return true, true
					}
					// One written before the system started says nothing.
					if fi.ModTime().After(svc.booted) {
						svc.stale, svc.staleSince = pid, fi.ModTime()
					}
				}
			}
		} else {
			svc.unread = !errors.Is(err, fs.ErrNotExist)
		}
	}
	return svc.among(running)
}

// rcConf reads rc.conf's settings, the system's defaults first.
func rcConf() map[string]string {
	set := map[string]string{}
	for _, p := range []string{"/etc/defaults/rc.conf", "/etc/defaults/vendor.conf", "/etc/rc.conf", "/etc/rc.conf.local"} {
		if data, err := safefile.Read(p, 1<<20); err == nil {
			rcSettings(set, data)
		}
	}
	return set
}

// rcConfOf reads the settings that one service has in a file of its own.
func rcConfOf(name string) map[string]string {
	set := map[string]string{}
	for _, dir := range []string{"/etc/rc.conf.d/", "/usr/local/etc/rc.conf.d/"} {
		if data, err := safefile.Read(dir+name, 1<<20); err == nil {
			rcSettings(set, data)
		}
	}
	return set
}

// portEndings: a port nothing listens on is no service's that witr knows of.
func portEndings(port int) results { return containerPorts(port) }

// previousRun: rc.d services aren't started again by themselves.
func previousRun(model.Result) *model.Ending { return nil }
