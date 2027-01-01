package ending

import (
	"bytes"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"syscall"
	"time"

	procpkg "github.com/pranshuparmar/witr/internal/proc"
	"github.com/pranshuparmar/witr/internal/safefile"
	"github.com/pranshuparmar/witr/pkg/model"
)

// logLine is a line of a syslog file.
type logLine struct {
	at      time.Time
	program string // its tag: "kernel", "sudo", "nginx"
	pid     int
	message string
}

// mergeLogs are the lines of two log files, in the order of their times. syslog
// writes most lines to several files: one that both have counts once.
func mergeLogs(a, b []logLine) []logLine {
	have := map[logLine]int{}
	for _, l := range a {
		have[l]++
	}
	all := slices.Clone(a)
	for _, l := range b {
		if have[l] > 0 {
			have[l]--
			continue
		}
		all = append(all, l)
	}
	slices.SortStableFunc(all, func(a, b logLine) int { return a.at.Compare(b.at) })
	return all
}

// logsAs reports whether syslog's lines of tag can be the program's: smtpd logs
// as postfix/smtpd, sshd-session as sshd, and a program that runs others as
// anything. The kernel, which may be where the program's name is from, cuts it.
func logsAs(program, tag string) bool {
	if procpkg.RunsAnything(program) {
		return true
	}
	short, long := strings.ToLower(program), strings.ToLower(tag[strings.LastIndexByte(tag, '/')+1:])
	cut := len(short) >= 19 && strings.HasPrefix(long, short)
	if len(short) > len(long) {
		short, long = long, short
	}
	rest, ok := strings.CutPrefix(long, short)
	return cut || ok && short != "" && (rest == "" || strings.IndexByte("-_.:", rest[0]) >= 0)
}

// lastLogged sets the last output of e to what its program logged. Without its
// PID, which goes by the name alone, only the last line is this run's for sure.
func lastLogged(e *model.Ending, lines []logLine) {
	e.LastOutput = loggedBy(e, lines)
	e.OutputMixed = e.PID == 0 && len(e.LastOutput) > 1
}

// loggedBy is what the program of e logged. When it started isn't always known:
// only as many of the last lines count then as an ending keeps, since more
// would be those of earlier runs, whose errors aren't this one's. Nor is it known
// then whether another program had the PID before it.
func loggedBy(e *model.Ending, lines []logLine) []string {
	var out []string
	for _, l := range lines {
		if !e.StartedAt.IsZero() && l.at.Before(e.StartedAt.Add(-time.Second)) || !e.EndedAt.IsZero() && l.at.After(e.EndedAt.Add(2*time.Second)) {
			continue // another run's, or another process's with the same PID
		}
		if l.pid == e.PID && l.pid > 0 && (!e.StartedAt.IsZero() || logsAs(e.Command, l.program)) || e.PID == 0 && l.program == e.Command && l.program != "" {
			out = append(out, l.message)
		}
	}
	out = slices.Compact(out)
	if e.StartedAt.IsZero() && len(out) > outputLines {
		out = out[len(out)-outputLines:]
	}
	return out
}

var (
	syslogLine = regexp.MustCompile(`^(?:<[\w.]+>\s*)?([A-Z][a-z]{2} [ \d]\d \d\d:\d\d:\d\d) \S+ (?:<[\w.]+> )?([^\s\[:]+)(?:\[(\d+)\])?: (.*)$`)
	kernelTime = regexp.MustCompile(`^\[\d+(?:\.\d+)?\] `)
)

// parseSyslog reads a syslog file's lines, oldest first. They don't say the
// year: each is the last one that isn't in the future.
func parseSyslog(data []byte, now time.Time) []logLine {
	var out []logLine
	for line := range bytes.Lines(data) {
		m := syslogLine.FindSubmatch(bytes.TrimRight(line, "\r\n"))
		if m == nil {
			continue
		}
		at, err := time.ParseInLocation("2006 Jan _2 15:04:05", itoa(now.Year())+" "+string(m[1]), now.Location())
		if err != nil {
			continue // 29 February, read in another year
		}
		if at.After(now.Add(24 * time.Hour)) {
			at = at.AddDate(-1, 0, 0)
		}
		out = append(out, logLine{at: at.Local(), program: string(m[2]), pid: atoi(string(m[3])), message: string(m[4])})
	}
	return out
}

// kernelEnd is a process whose end FreeBSD's kernel logged: by a fault of its
// own, or killed for lack of memory.
type kernelEnd struct {
	pid      int
	name     string
	jail     int
	uid      string
	at       time.Time
	signal   string
	dumped   bool
	noMemory string // why the kernel killed it
}

var kernelEnded = regexp.MustCompile(`^pid (\d+) \((.*?)\)(?:, jid (\d+))?, uid (\d+)(?:: exited on signal (\d+)( \(core dumped\))?|,? was killed: (.*))`)

func parseKernelEnds(lines []logLine) []kernelEnd {
	var out []kernelEnd
	for _, l := range lines {
		if l.program != "kernel" || l.pid > 0 {
			continue // the kernel has no PID: `logger -t kernel` adds one
		}
		m := kernelEnded.FindStringSubmatch(kernelTime.ReplaceAllString(l.message, ""))
		if m == nil {
			continue
		}
		k := kernelEnd{pid: atoi(m[1]), name: m[2], jail: atoi(m[3]), uid: m[4], at: l.at, dumped: m[6] != "", noMemory: m[7]}
		if m[5] != "" {
			k.signal = bsdSignal(atoi(m[5]))
		}
		out = append(out, k)
	}
	return out
}

// kernelStart is the first line of the kernel's message buffer after a start
// of the system.
const kernelStart = "---<<BOOT>>---"

// confirmed drops the ends since the system started that the kernel's own
// message buffer doesn't have: any user can send syslog a line that reads
// like one of the kernel's. One from before the oldest the buffer still has
// can't be told, and counts.
func confirmed(ends []kernelEnd, buffer string, booted time.Time) []kernelEnd {
	if buffer == "" {
		return ends // witr may not read it (unconfirmed)
	}
	_, now, whole := cutLast(buffer, kernelStart)
	if !whole {
		now = buffer
	}
	var said []logLine
	for line := range strings.Lines(now) {
		// "<6>pid 812 (nginx), …": 0 to 7 are the kernel's own, and what
		// is written to the console has more.
		if len(line) > 3 && line[0] == '<' && line[1] <= '7' && line[2] == '>' {
			said = append(said, logLine{program: "kernel", message: strings.TrimRight(line[3:], "\r\n")})
		}
	}
	own := parseKernelEnds(said)
	real := func(k kernelEnd) bool {
		k.at = time.Time{}
		return slices.Contains(own, k)
	}
	oldest := slices.IndexFunc(ends, real)
	var out []kernelEnd
	for i, k := range ends {
		if k.at.Before(booted) || real(k) || !whole && (oldest < 0 || i < oldest) {
			out = append(out, k)
		}
	}
	return out
}

// unconfirmed is the note for ends that witr tells of, when it may not read the
// kernel's own messages, which would confirm those since the system started. ""
// when it may, or when there are none.
func unconfirmed(ends []kernelEnd, buffer string, booted time.Time) string {
	if buffer != "" || !slices.ContainsFunc(ends, func(k kernelEnd) bool { return !k.at.Before(booted) }) {
		return ""
	}
	return "Only /var/log/messages tells what crashed or was killed, and any user can add lines there: the kernel's own messages weren't read (try sudo)"
}

func cutLast(s, sep string) (before, after string, ok bool) {
	i := strings.LastIndex(s, sep)
	if i < 0 {
		return s, "", false
	}
	return s[:i], s[i+len(sep):], true
}

// bsdSignal names a signal by its number on FreeBSD.
func bsdSignal(n int) string {
	switch n {
	case 7:
		return "SIGEMT"
	case 10:
		return "SIGBUS"
	case 12:
		return "SIGSYS"
	case 24:
		return "SIGXCPU"
	case 25:
		return "SIGXFSZ"
	}
	if s := signalOf(n); s != "" {
		return s
	}
	return "signal " + itoa(n)
}

// brief is how the process ended, in a few words.
func (k kernelEnd) brief() string {
	if k.noMemory != "" {
		return "was killed for lack of memory"
	}
	return "crashed with " + k.signal
}

// put puts what the kernel logged into e.
func (k kernelEnd) put(e *model.Ending) {
	e.PID, e.Command, e.EndedAt = k.pid, k.name, k.at
	if k.jail > 0 {
		e.Under = "jail " + itoa(k.jail)
	}
	if k.noMemory != "" {
		e.State, e.Signal, e.OutOfMemory = model.EndKilled, "SIGKILL", true
		why := "the system ran out of memory"
		if strings.Contains(k.noMemory, "swap") {
			why = "the system ran out of swap space"
		}
		e.Chain = append(e.Chain, happened(why), step("the kernel", 0, "killed "+withPID(k.name, k.pid)+" ("+k.noMemory+")"))
		return
	}
	e.State, e.Signal = model.EndCrashed, k.signal
	what := "crashed with " + k.signal
	if k.dumped {
		what += ", and left a core dump"
	}
	e.Chain = append(e.Chain, step(k.name, k.pid, what))
}

// rcService is a service of an rc.d script, with what tells whether it runs.
type rcService struct {
	name, program, script string
	description           string
	enabled               bool
	variable              string // the rc.conf setting that enables it
	pidfile               string
	daemon                bool      // daemon(8) runs it, and removes the pidfile when it ends
	stale                 int       // the PID its pidfile names, of no process that runs now
	staleSince            time.Time // when that was written
	ends                  []kernelEnd
	requests              []request // to stop or start it, by sudo's and doas's log
	booted                time.Time
	user, uid             string   // the user it runs as, when that's known
	args                  []string // what daemon(8) runs the program with, as far as its script says
	unread                bool     // witr may not read its pidfile
	removed               bool     // its pidfile isn't there
	hidden                bool     // its process may run where witr can't see it
	ownJail               bool     // rc.conf gives it a jail of its own
	// jailed reports whether a process isn't in the service's jail; nil for
	// a system without jails.
	jailed func(pid int) bool
}

// ended is the kernel's end of the process that the service's pidfile still
// names, nil for none.
func (s rcService) ended() *kernelEnd {
	for i, k := range s.ends {
		if s.stale > 0 && k.pid == s.stale && !k.at.Before(s.staleSince.Add(-time.Second)) {
			return &s.ends[i]
		}
	}
	return nil
}

// startTime is how long after somebody started a service a crash of its
// program is that start's.
const startTime = 10 * time.Second

// ending explains why the service isn't running. of is the end in the kernel's
// messages that it tells of, nil for none.
func (s rcService) ending() (e model.Ending, of *kernelEnd) {
	e = model.Ending{Type: model.SourceBsdRc, Name: s.name, Description: s.description, File: s.script, Command: baseName(s.program),
		State: model.EndNotStarted, PID: s.stale, StartedAt: s.staleSince}
	if s.enabled {
		e.Starts = []string{"at boot"}
	} else {
		e.Disabled = true
	}
	name := cmpOr(e.Command, s.name)
	// The last request on record. root's own commands aren't logged, so what
	// came after it may not be on record at all.
	var asked *request
	for i, q := range s.requests {
		if s.stale > 0 && q.at.Before(s.staleSince) {
			continue // it was started again after that
		}
		if asked == nil || !q.at.Before(asked.at) {
			asked = &s.requests[i]
		}
	}
	// Its pidfile names the process that was the service. Another of the same
	// name was a helper, or somebody's own.
	end := s.ended()
	starting := func(k kernelEnd) bool { // somebody had just started it then
		return asked != nil && startVerbs[asked.verb] && !k.at.Before(asked.at) && k.at.Sub(asked.at) < startTime
	}
	var maybe *kernelEnd
	why := "the kernel doesn't say what it ran"
	for i, k := range s.ends {
		switch {
		case s.stale > 0 || k.jail > 0:
		case (k.name == name || len(k.name) >= 15 && strings.HasPrefix(name, k.name)) && (s.uid == "" || k.uid == s.uid):
			// The kernel cuts names short, and never says what a program
			// that runs others was running.
			switch {
			case procpkg.RunsAnything(name):
				maybe = &s.ends[i]
			case !s.removed || s.daemon || starting(k):
				end = &s.ends[i]
			default:
				// A service that crashes leaves its pidfile, and one that ends
				// in order removes it.
				maybe, why = &s.ends[i], "it has no pidfile, so that was before it wrote one, or it has run again since"
			}
		}
	}
	switch {
	case end != nil && (asked == nil || asked.at.Before(end.at) || starting(*end) || end.pid == s.stale):
		if end.pid != s.stale {
			e.StartedAt = time.Time{}
		}
		end.put(&e)
		of = end
		if s.stale == 0 {
			e.Notes = append(e.Notes, "FreeBSD keeps no record of when a service is started, so it may have run again since")
		} else if asked != nil && !asked.at.Before(end.at) {
			e.Notes = append(e.Notes, "auth.log says "+asked.user+" ran \""+asked.command+"\" "+agoText(asked.at)+", after that")
		}
	case asked != nil:
		e.State = model.EndStopped
		then := "nothing on record has started it since"
		if startVerbs[asked.verb] {
			e.State, then = model.EndEnded, "nothing on record says how it ended"
		}
		e.Chain = append(e.Chain, happened("auth.log says "+asked.user+" ran \""+asked.command+"\" "+agoText(asked.at)), happened(then))
		if of = end; of != nil {
			e.Notes = append(e.Notes, withPID(end.name, end.pid)+" "+end.brief()+" "+agoText(end.at)+", before that")
		}
	case s.stale > 0:
		// A service that is stopped has its pidfile removed.
		e.State = model.EndEnded
		e.Chain = append(e.Chain, happened(s.pidfile+" still names pid "+itoa(s.stale)+", which is gone"), happened("nothing on record says how it ended"))
	case s.enabled:
		e.State = model.EndEnded
		e.Chain = append(e.Chain, happened("it's set to start at boot, but isn't running"), happened("nothing on record says why"))
		if maybe == nil {
			e.Notes = append(e.Notes, "FreeBSD records a stop only when it was asked for through sudo or doas, so it may have been stopped on purpose")
		}
	default:
		what := "it isn't enabled in rc.conf"
		if s.variable != "" {
			what += " (" + s.variable + ")"
		}
		e.Chain = append(e.Chain, happened(what))
		if s.variable == "" {
			e.Chain = []model.EndStep{happened("nothing on record has started it")}
		}
	}
	if maybe != nil && (e.State == model.EndEnded || e.State == model.EndNotStarted) && (asked == nil || asked.at.Before(maybe.at)) {
		of = maybe
		it := "it"
		if e.State == model.EndNotStarted {
			it = "it, if somebody started it by hand"
		}
		e.Notes = append(e.Notes, withPID(maybe.name, maybe.pid)+" "+maybe.brief()+" "+agoText(maybe.at)+", and may have been "+it+": "+why)
	}
	if !s.enabled && s.variable != "" && len(e.Chain) > 0 && (end != nil || asked != nil || s.stale > 0) {
		e.Notes = append(e.Notes, "It isn't enabled in rc.conf ("+s.variable+")")
	}
	return e, of
}

// among reports whether one of the running processes is the service, by its
// program. For a program that runs others (daemon(8), node), one of the name
// says nothing unless its command line has what the service runs. When none
// does, the pidfile decides: one that's gone says that the service is too, one
// that witr may not read leaves it open. That goes for a script too, which can
// have become another program (exec). One in another jail or of another user
// isn't the service, nor, once the pidfile names a process that's gone, one of a
// user of whom nothing says that the service runs as them.
func (s rcService) among(running []model.Process) (up, known bool) {
	program := baseName(s.program)
	if program == "" {
		return false, s.stale > 0
	}
	var told []string // what tells the service from others of its program
	runsOthers := program == "daemon" || procpkg.RunsAnything(program)
	switch {
	case program == "daemon":
		told = []string{s.name}
	case runsOthers:
		for _, a := range s.args {
			if !strings.HasPrefix(a, "-") {
				told = append(told, a)
			}
		}
	}
	refused := false
	own := func(p model.Process) bool {
		if s.jailed != nil && s.jailed(p.PID) {
			return false
		}
		ok := s.user == "" && s.stale == 0 || s.user != "" && (p.User == s.user || p.User == s.uid) ||
			p.Command == "daemon" && p.User == "root" // daemon -u stays root itself
		refused = refused || !ok
		return ok
	}
	for _, p := range running {
		// daemon(8) names what it runs in its title: "daemon: /srv/app[812]".
		if title, ok := strings.CutPrefix(p.Cmdline, "daemon: "); ok && strings.HasPrefix(title, s.program+"[") && own(p) {
			return true, true
		}
		words := strings.Fields(p.Cmdline)
		named := p.Command == program || len(p.Command) >= 15 && strings.HasPrefix(program, p.Command) ||
			slices.Contains(words[:min(len(words), 3)], s.program)
		if named && (!runsOthers || slices.ContainsFunc(told, func(t string) bool { return strings.Contains(p.Cmdline, t) })) && own(p) {
			return true, true
		}
	}
	if refused && (s.unread || s.uid == "0" && s.pidfile == "") {
		return false, false // it may have changed its user itself
	}
	if !runsOthers {
		return false, !s.unread || !mayBeScript(s.program)
	}
	return false, !s.unread && (s.pidfile != "" || len(told) > 0)
}

// mayBeScript reports whether the program is a script, or witr may not look. Its
// folder may be the service user's, who could put a FIFO in its place: one
// isn't waited for.
func mayBeScript(program string) bool {
	f, err := os.OpenFile(program, os.O_RDONLY|syscall.O_NONBLOCK, 0)
	if err != nil {
		return !errors.Is(err, fs.ErrNotExist)
	}
	defer func() { _ = f.Close() }()
	if fi, err := f.Stat(); err != nil || !fi.Mode().IsRegular() {
		return true
	}
	start := make([]byte, 2)
	_, err = io.ReadFull(f, start)
	return err != nil || string(start) == "#!"
}

func cmpOr(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

var doasRan = regexp.MustCompile(`^(\S+) ran command (.*) as \S+ from `)

// parseRequests finds the commands on record, run with sudo or doas, that
// acted on x, oldest first.
func parseRequests(lines []logLine, x subject) []request {
	var out []request
	for _, l := range lines {
		user, command, how := "", "", ""
		switch l.program {
		case "sudo":
			user, command, _ = parseSudo(l.message)
			how = "sudo "
		case "doas":
			if m := doasRan.FindStringSubmatch(l.message); m != nil {
				user, command, how = m[1], m[2], "doas "
			}
		}
		if user == "" {
			continue
		}
		if cmd, verb, ok := parseRequest(command, x); ok {
			out = append(out, request{at: l.at, user: user, command: how + cmd, verb: verb})
		}
	}
	return out
}

var rcSetting = regexp.MustCompile(`(?m)^[ \t]*([A-Za-z_][A-Za-z0-9_]*)=["']?([^"'\s#;]*)`)

// rcSettings adds the settings of an rc.conf file to set, a later one of a
// name in place of an earlier. The file is a shell script, but nearly always
// written as plain settings.
func rcSettings(set map[string]string, data []byte) {
	for _, m := range rcSetting.FindAllSubmatch(data, -1) {
		set[string(m[1])] = string(m[2])
	}
}

// rcConfDirs are where a service can have settings of its own.
var rcConfDirs = []string{"/etc/rc.conf.d", "/usr/local/etc/rc.conf.d"}

// rcConfOf reads the settings that one service has to itself, by the name that
// its script goes by (mysql, of mysql-server): in a file, or in all the files of
// a folder, as rc.subr's load_rc_config does.
func rcConfOf(name string) map[string]string {
	set := map[string]string{}
	for _, dir := range rcConfDirs {
		files := []string{filepath.Join(dir, name)}
		if entries, err := os.ReadDir(files[0]); err == nil {
			files = files[:0]
			for _, e := range entries {
				if !strings.HasPrefix(e.Name(), ".") { // rc.subr takes the folder's *
					files = append(files, filepath.Join(dir, name, e.Name()))
				}
			}
		}
		for _, p := range files {
			if data, err := safefile.Read(p, 1<<20); err == nil {
				rcSettings(set, data)
			}
		}
	}
	return set
}

// rcYes reports whether a setting turns something on, as rc.subr reads it.
func rcYes(v string) bool {
	switch strings.ToLower(v) {
	case "yes", "true", "on", "1":
		return true
	}
	return false
}
