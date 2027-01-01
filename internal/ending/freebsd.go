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
	messages, readable := readLog("/var/log/messages", since)
	if !readable {
		r.notes = append(r.notes, "/var/log/messages wasn't read: it says what crashed, and what was killed for lack of memory (try sudo)")
	}
	daemon, _ := readLog("/var/log/daemon.log", since)
	auth, readable := readLog("/var/log/auth.log", since)
	if !readable {
		r.notes = append(r.notes, "/var/log/auth.log wasn't read: it says who stopped a service with sudo (try sudo)")
	}
	buffer, _ := unix.Sysctl("kern.msgbuf")
	ends := confirmed(parseKernelEnds(messages), buffer, booted)
	logged := mergeLogs(messages, daemon)
	wrote := func(e *model.Ending) { lastLogged(e, logged) }

	told := map[int]bool{}
	var used []kernelEnd // those that something found goes by
	type program struct{ name, uid string }
	explained := map[program]bool{} // what crashed as one of the services found
	var unread []string             // the services whose pidfiles witr may not read
	var hidden, shared []string     // and those whose processes it may not see
	var asked []string              // those that somebody stopped after a crash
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
		// A jail's processes aren't the host's service, but for one that has a
		// jail to itself.
		svc.ends = slices.DeleteFunc(slices.Clone(ends), func(k kernelEnd) bool { return k.jail > 0 && k.pid != svc.stale })
		if svc.hidden && svc.ended() != nil {
			known = true // the kernel saw it end
		}
		if !up && !known && (svc.unread || svc.hidden) {
			switch {
			case !svc.hidden:
				unread = append(unread, script.Name)
			case s.pid > 0 && svc.stale != s.pid: // its pidfile doesn't have the PID asked about
			case othersHidden() != "":
				hidden = append(hidden, script.Name)
			default:
				shared = append(shared, script.Name)
			}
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
		x := subject{service: script.Name, program: baseName(script.Program), pid: svc.stale, starts: true}
		svc.requests = parseRequests(auth, x)
		if script.RcName != "" && script.RcName != script.Name {
			x.service = script.RcName
			svc.requests = append(svc.requests, parseRequests(auth, x)...)
		}
		e, of := svc.ending()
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
		if of != nil {
			told[of.pid] = true
			used = append(used, *of)
			if of.jail == 0 && !procpkg.RunsAnything(of.name) {
				explained[program{of.name, of.uid}] = true
			}
			if s.everything() && e.State == model.EndStopped {
				asked = append(asked, script.Name+" ("+of.brief()+")")
			}
		}
		r.found = append(r.found, found{Ending: e, match: match, more: wrote})
	}

	if len(unread) > 0 {
		try := " (try sudo)"
		if os.Geteuid() == 0 {
			try = "" // a link, or not a file
		}
		r.cantTell("Whether " + strings.Join(unread, ", ") + " runs isn't known: only its pidfile says, which wasn't read" + try)
	}
	if len(hidden) > 0 {
		// The lookup's own message says the same (target.NameNotFound).
		r.notes = append(r.notes, "Whether these run isn't known, as "+othersHidden()+"=0 hides other users' processes: "+strings.Join(hidden, ", ")+" (try sudo)")
	}
	if len(shared) > 0 {
		r.cantTell("Whether these run isn't known, as their pidfiles may be the host's or another jail's: " + strings.Join(shared, ", "))
	}
	if len(asked) > 0 {
		r.notes = append(r.notes, "Not listed: "+strings.Join(asked, ", ")+". Only auth.log tells that somebody stopped it after that, and any user can add lines there")
	}

	now := runningNow(list)
	for _, k := range slices.Backward(ends) {
		match := s.matches(k.name)
		user := k.uid
		if u, err := sysbin.LookupUserID(k.uid); err == nil {
			user = u.Username
		}
		// Another user's program, or one in another jail, is another.
		same := now.only(k.name, func(p model.Process) bool {
			return (p.User == user || p.User == k.uid) && procpkg.InJail(p.PID, k.jail)
		})
		again, unsure := same.again(k.name, "", k.at)
		if told[k.pid] || s.pid > 0 && k.pid != s.pid || s.name != "" && match == matchNone || s.pid == 0 && (again || k.jail == 0 && explained[program{k.name, k.uid}]) {
			continue
		}
		told[k.pid] = true
		used = append(used, k)
		e := model.Ending{Type: model.SourceUnknown, Name: k.name}
		if unsure && s.pid == 0 {
			e.Notes = append(e.Notes, mayRunAgain(k.name))
		}
		if user != k.uid {
			e.User = user
		}
		k.put(&e)
		r.found = append(r.found, found{Ending: e, match: match, more: wrote})
	}

	if note := unconfirmed(used, buffer, booted); note != "" {
		r.notes = append(r.notes, note)
	}

	// Of the rest, syslog may have the last words, unless something of the name
	// runs: a server's processes end all the time.
	if len(r.found) == 0 && !s.everything() && !(s.beside && len(now.called(s.name)) > 0) {
		var last *logLine
		all := mergeLogs(logged, auth)
		for i, l := range all {
			if l.pid > 0 && l.program != "kernel" && (l.pid == s.pid || s.name != "" && strings.EqualFold(l.program, s.name)) {
				last = &all[i]
			}
		}
		if last != nil && procpkg.Gone(last.pid) && othersHidden() == "" {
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
	own := rcConfOf(cmp.Or(script.RcName, script.Name))
	set := func(name string) string { // its own settings are read last
		if v, ok := own[name]; ok {
			return v
		}
		return conf[name]
	}
	svc.enabled = script.Var == "" || rcYes(set(script.Var))
	svc.daemon = script.Daemon
	if name := cmp.Or(set(serviceVar(script)+"_user"), script.User); name != "" {
		if u, err := user.Lookup(name); err == nil {
			svc.user, svc.uid = u.Username, u.Uid
		}
	}
	svc.ownJail = rcYes(set(serviceVar(script) + "_svcj"))
	svc.jailed = func(pid int) bool { return !procpkg.InServiceJail(pid, script.Name) }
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
		pid, err := procpkg.PidfileOwner(svc.pidfile)
		switch {
		case errors.Is(err, fs.ErrNotExist):
			svc.removed = true
		case err != nil:
			svc.unread = true
		case pid > 0:
			fi, err := os.Stat(svc.pidfile)
			if err != nil {
				return false, false
			}
			i := slices.IndexFunc(running, func(p model.Process) bool { return p.PID == pid })
			// A process started after the pidfile was written isn't the
			// service, only has its PID.
			reused := i >= 0 && running[i].StartedAt.After(fi.ModTime().Add(2*time.Second))
			if !reused && !procpkg.Gone(pid) {
				return true, true
			}
			svc.hidden = !reused && sharedFile(svc.pidfile)
			// One written before the system started says nothing.
			if fi.ModTime().After(svc.booted) {
				svc.stale, svc.staleSince = pid, fi.ModTime()
			}
		}
	}
	if up, known = svc.among(running); !up {
		svc.hidden = svc.hidden || hides(svc)
		known = known && !svc.hidden
	}
	return up, known
}

// hides reports whether the system keeps the service's process from witr's
// user: kill(2) says then that there's none (procpkg.Gone).
func hides(svc *rcService) bool {
	switch othersHidden() {
	case "":
		return false
	case "security.bsd.see_jail_proc":
		return svc.ownJail
	}
	return svc.uid != strconv.Itoa(os.Getuid())
}

// Variables for tests.
var (
	othersHidden = procpkg.OthersHiddenSetting
	jailed       = func() bool {
		v, err := unix.SysctlUint32("security.jail.jailed")
		return err == nil && v != 0
	}
	fsType = func(path string) string {
		var mount unix.Statfs_t
		if unix.Statfs(path, &mount) != nil {
			return ""
		}
		return unix.ByteSliceToString(mount.Fstypename[:])
	}
)

// sharedFile reports whether path may be the host's or another jail's, whose
// processes a jail doesn't see: it's on a file system that shows another's
// files, or on a network's.
func sharedFile(path string) bool {
	if !jailed() {
		return false
	}
	switch fsType(path) {
	case "ufs", "zfs", "tmpfs":
		return false
	}
	return true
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

// portEndings: a port nothing listens on is no service's that witr knows of.
func portEndings(port int) results { return containerPorts(port) }

// previousRun: rc.d services aren't started again by themselves.
func previousRun(model.Result) (*model.Ending, string) { return nil, "" }
