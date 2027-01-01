// Package ending explains what isn't running: how the last run of a service,
// job, container or process ended, who or what ended it, and what keeps it
// from running now. It keeps no records of its own. All of it is what the
// system already has: launchd's log and crash reports, systemd and its
// journal, the kernel's messages, the service manager's and event log's
// entries, and what the container runtimes say.
package ending

import (
	"cmp"
	"maps"
	"path"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"

	"github.com/pranshuparmar/witr/internal/launchd"
	procpkg "github.com/pranshuparmar/witr/internal/proc"
	"github.com/pranshuparmar/witr/internal/target"
	"github.com/pranshuparmar/witr/pkg/model"
)

// Report is what a search found.
type Report struct {
	// Endings are what matches and isn't running, the best match first.
	Endings []model.Ending
	// Named is whether the first of them is what was asked for: the PID, the
	// port, or something called exactly that, not only partly.
	Named bool
	// Notes say what couldn't be read, and might hold more.
	Notes []string
	// Unsure are those of the notes that a lookup which finds nothing has to
	// give: witr can't tell whether what was asked for runs.
	Unsure []string
	// Unlisted are the jobs that Down's last note names (NotListed).
	Unlisted []string
	// Late says which container runtime took longer than a lookup that isn't
	// about a container waits for, "" for none.
	Late string
	// Missing says which container runtimes' containers weren't read, and why,
	// "" for none. One of the notes has it too.
	Missing string
}

// found is one thing that matches a search and isn't running.
type found struct {
	model.Ending
	// match is how well it matches: matchNone, …, matchExact.
	match int
	// container is its ID, for a container.
	container string
	// inside is the container that a process was in: its ID, or for LXC, LXD
	// and Incus its name.
	inside string
	// loaded is whether its manager has it and may start it: a job that
	// launchd has loaded, rather than one that was unloaded.
	loaded bool
	// domain is launchd's that has the job: system, gui/501.
	domain string
	// other is when the manager's log has another end of it than the one the
	// manager remembers, whose own time isn't on record.
	other time.Time
	// more reads the details that take longer, for the ones that are shown
	// in full.
	more func(*model.Ending)
}

// How well a name matches what was asked for.
const (
	matchNone = iota
	matchPart // a word of the name starts with it
	matchWord // it's a whole word of the name
	matchExact
)

// search is what to look for: a name or a PID; or with neither, everything
// that ended badly since a time.
type search struct {
	name  string
	exact bool
	pid   int
	since time.Time
	soon  bool // whether slow container runtimes are left out
	// called leaves out a container that only its project, image, command or ID
	// names, and what witr down doesn't list of Apple's own jobs.
	called bool
	// beside is whether something else of the name may run, so that what ended
	// has to be told from it.
	beside bool
	// only are the services to look at, by their own names; nil for all.
	only []string
}

func (s search) everything() bool { return s.name == "" && s.pid == 0 }

// matches is how well the best of names matches the name searched for.
func (s search) matches(names ...string) int {
	best := matchNone
	for _, n := range names {
		best = max(best, matchName(s.name, n, s.exact))
	}
	return best
}

// wordless reports whether a name searched for is only signs, such as "/",
// which is in every path and image.
func wordless(name string) bool {
	return !strings.ContainsFunc(name, func(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) })
}

// matchName is how well name matches, as witr ranks the names of what runs
// (target.NameFit). What only has the query inside a word isn't meant: "node"
// isn't com.apple.ionodecache.
func matchName(query, name string, exact bool) int {
	q := strings.TrimSpace(query)
	switch {
	case q == "" || name == "":
		return matchNone
	case strings.EqualFold(q, name):
		return matchExact
	}
	// A Homebrew service is called by its formula: neither "brew" nor "sh" asks
	// for what is labelled sh.brew.redis.
	name = cmp.Or(launchd.BrewFormula(name), name)
	switch {
	case exact, wordless(q), strings.Trim(q, "0123456789") == "": // 1000 isn't user@1000.service
		return matchNone
	}
	switch target.NameFit(name, q) {
	case target.IsName:
		return matchExact
	case target.NameWord:
		return matchWord
	case target.NameStart:
		return matchPart
	}
	return matchNone
}

// Find explains why nothing that t names is running. With nothing on record,
// the report is empty.
func Find(t model.Target, exact bool) Report {
	switch t.Type {
	case model.TargetName:
		return allEndings(search{name: strings.TrimSpace(t.Value), exact: exact, soon: true}).report(maxFull, BootTime())
	case model.TargetPID:
		pid, err := strconv.Atoi(t.Value)
		if err != nil || pid <= 0 {
			return Report{}
		}
		r := systemEndings(search{pid: pid})
		if slices.ContainsFunc(r.found, func(f found) bool { return f.inside != "" }) {
			_, _, _ = containersSoon("", false, runtimeWait) // lists them, for the container's name
			r = r.nameContainers()
		}
		return r.report(1, BootTime()).named()
	case model.TargetPort:
		port, err := strconv.Atoi(t.Value)
		if err != nil {
			return Report{}
		}
		return portEndings(port).report(maxFull, BootTime()).named()
	case model.TargetContainer:
		return containerEndings(search{name: strings.TrimSpace(t.Value), exact: exact}).report(maxFull, BootTime())
	}
	return Report{}
}

// allEndings searches the system and the container runtimes, both at once,
// since either can take a second to answer.
func allEndings(s search) results {
	containers := make(chan results, 1)
	go func() { containers <- containerEndings(s) }()
	r := searchSystem(s)
	return r.with(<-containers).nameContainers()
}

// nameContainers calls the containers that processes were in by their names,
// as far as the runtimes have just listed them: the system knows only IDs.
func (r results) nameContainers() results {
	for i := range r.found {
		f := &r.found[i]
		if f.inside == "" {
			continue
		}
		c := listedContainer(f.inside)
		if c == nil || c.Name == "" {
			continue
		}
		id, name := containerText(f.inside), "container "+c.Name+" ("+c.Runtime+")"
		f.Under = strings.Replace(f.Under, id, name, 1)
		f.Chain = slices.Clone(f.Chain)
		for j := range f.Chain {
			f.Chain[j].What = strings.Replace(f.Chain[j].What, id, name, 1)
		}
	}
	return r
}

// listedContainer is procpkg.ListedContainer; a variable for tests.
var listedContainer = procpkg.ListedContainer

// containerText is a container that only its ID is known of, or its name.
func containerText(id string) string { return "container " + model.ShortContainerID(id) }

// Down explains everything that ended since a time without anyone asking for
// it, and isn't running now: services that failed, programs that crashed or
// were killed, containers that exited with an error.
func Down(since time.Time) Report {
	booted := BootTime()
	if since.IsZero() {
		since = booted
	}
	s := search{since: since}
	r := allEndings(s)
	r.found = slices.DeleteFunc(r.found, func(f found) bool {
		return !f.State.Bad() || !endedSince(f.Ending, since, booted) && !f.other.After(since)
	})
	slices.SortStableFunc(r.found, func(a, b found) int { return b.EndedAt.Compare(a.EndedAt) })
	r.found = onePerProgram(r.found)
	details(r.found)
	var full []model.Ending
	for _, f := range r.found {
		if f.State.Bad() { // the details may show that somebody asked for it after all
			full = append(full, f.Ending)
		}
	}
	if len(r.unlisted) > 0 {
		r.notes = append(r.notes, NotListed(r.unlisted, len(r.unlisted)))
	}
	return Report{Endings: full, Notes: r.notes, Unlisted: r.unlisted}
}

// MaxFull is how many of the things that DownNamed finds have all their details.
const MaxFull = 10

// FirstInFull is DownNamed's note when it found more than that.
var FirstInFull = "Only the first " + itoa(MaxFull) + " are explained in full (--verbose: all of them)"

// DownNamed explains everything that one of names fits and that isn't running,
// whatever the reason, also when something else of that name runs: what ended
// badly first, then what fits best. With a time, what ended before it is left
// out. Of more than MaxFull the first have all their details, unless all is set.
// known says of each name whether anything that isn't running has it.
func DownNamed(names []string, exact, all bool, since time.Time) (report Report, known []bool) {
	booted := BootTime()
	known = make([]bool, len(names))
	var r results
	at := map[string]int{} // in r.found, of the names before: several can fit one thing
	for i, name := range names {
		s := search{name: strings.TrimSpace(name), exact: exact, beside: true}
		if since.Before(booted) {
			s.since = since // else the records of this start of the system say more
		}
		one := allEndings(s)
		known[i] = len(one.found) > 0
		before := maps.Clone(at)
		for _, f := range one.found {
			key := f.key()
			if j, twice := before[key]; twice {
				r.found[j].match = max(r.found[j].match, f.match)
				continue
			}
			at[key] = len(r.found)
			r.found = append(r.found, f)
		}
		for _, n := range one.notes {
			if !slices.Contains(r.notes, n) {
				r.notes = append(r.notes, n)
			}
		}
	}
	if !since.IsZero() {
		r.found = slices.DeleteFunc(r.found, func(f found) bool { return !endedSince(f.Ending, since, booted) && !f.other.After(since) })
	}
	slices.SortStableFunc(r.found, func(a, b found) int { return b.EndedAt.Compare(a.EndedAt) })
	r.found = onePerProgram(r.found)
	bad := func(f found) int {
		if f.State.Bad() {
			return 1
		}
		return 0
	}
	rank := func() {
		slices.SortStableFunc(r.found, func(a, b found) int {
			return cmp.Or(bad(b)-bad(a), b.match-a.match, b.weight(booted)-a.weight(booted), b.EndedAt.Compare(a.EndedAt), cmp.Compare(a.Name, b.Name))
		})
	}
	rank()
	full := r.found
	if !all && len(full) > MaxFull {
		full = full[:MaxFull]
		r.notes = append(r.notes, FirstInFull)
	}
	details(full)
	rank() // the details may show that somebody asked for it after all
	for _, f := range r.found {
		report.Endings = append(report.Endings, f.Ending)
	}
	report.Notes = r.notes
	return report, known
}

// key is what tells f from everything else that isn't running: for what nothing
// manages, which run it was.
func (f found) key() string {
	parts := []string{string(f.Type), f.Manager, f.Name, f.File, f.User, f.container, f.domain}
	if f.Type == model.SourceUnknown {
		parts = append(parts, itoa(f.PID), f.EndedAt.String())
	}
	return strings.Join(parts, "\x00")
}

// details completes each of list, several at a time.
func details(list []found) {
	var wg sync.WaitGroup
	slots := make(chan struct{}, 6)
	for i := range list {
		wg.Add(1)
		go func() {
			defer wg.Done()
			slots <- struct{}{}
			defer func() { <-slots }()
			list[i].Ending = list[i].full()
		}()
	}
	wg.Wait()
}

// maxAlike is how many crashes of node, python and the like are listed by
// themselves when nothing on record says what each of them ran.
const maxAlike = 3

// onePerProgram keeps the last of a program's crashes, the newest first in
// ends: one that crashes again and again is one thing that's down. For one that
// runs others (node), that takes its command line. Without it, two may have
// been different programs, so that a few are kept, the last with a note that
// names the rest.
func onePerProgram(ends []found) []found {
	kept := map[string][]int{} // where a program's crashes are in out
	rest := map[string][]string{}
	var out []found
	for _, f := range ends {
		if f.Type != model.SourceUnknown {
			out = append(out, f)
			continue
		}
		program, most := programOf(f.Ending), 1
		if procpkg.RunsAnything(f.Name) && (f.Cmdline == "" || strings.EqualFold(baseName(f.Cmdline), f.Command)) { // Windows has its path
			most = maxAlike
		}
		if len(kept[program]) < most {
			kept[program] = append(kept[program], len(out))
			out = append(out, f)
		} else if most > 1 {
			rest[program] = append(rest[program], "pid "+itoa(f.PID)+", "+agoText(f.EndedAt))
		}
	}
	for program, others := range rest {
		e := &out[kept[program][maxAlike-1]].Ending
		note := itoa(len(others)) + " more " + e.Name + " ended badly before it (" + strings.Join(others[:min(len(others), maxAlike)], "; ")
		if len(others) > maxAlike {
			note += "; …"
		}
		e.Notes = append(slices.Clone(e.Notes), note+"); nothing on record says what each of them ran")
	}
	return out
}

// endedSince reports whether e ended since a time. One whose end isn't on
// record counts as long as that covers the whole time the system has been up,
// and one that's between two runs always does.
func endedSince(e model.Ending, since, booted time.Time) bool {
	switch {
	case e.State == model.EndRestarting:
		return true
	case e.EndedAt.IsZero():
		return !since.After(booted.Add(time.Second))
	}
	return !e.EndedAt.Before(since.Add(-time.Second))
}

// maxFull is how many of a search's findings get all their details.
const maxFull = 3

// NotListed is Down's note about jobs that ended badly and aren't in its list,
// since launchd's log says that somebody asked for it. It names the first few
// of them, and says how many more there are.
func NotListed(jobs []string, few int) string {
	named := strings.Join(jobs[:few], ", ")
	switch rest := len(jobs) - few; {
	case few == 0:
		named = itoa(rest) + " jobs"
		if rest == 1 {
			named = "a job"
		}
	case rest > 0:
		named += " and " + itoa(rest) + " more"
	}
	return "Not listed: " + named + ". Only launchd's log tells whether somebody asked for that, and any user can add lines there"
}

// results is what one part of the system has on a search.
type results struct {
	found  []found
	notes  []string
	unsure []string // Report.Unsure
	// unlisted are the jobs that may be down too (job.doubt).
	unlisted []string
	late     string // Report.Late
	missing  string // Report.Missing
	// over are the containers that aren't up with nothing wrong about it, as
	// when somebody stopped them: nor is there with what was killed in one.
	over []string
}

// cantTell adds a note that says it isn't known whether something runs.
func (r *results) cantTell(note string) {
	r.notes = append(r.notes, note)
	r.unsure = append(r.unsure, note)
}

// engineID is a container's ID where it isn't a name, as LXC's is: a name can
// be part of a service's.
var engineID = regexp.MustCompile(`^[0-9a-f]{12,64}$`)

// with adds what the container runtimes have: a process the kernel killed in
// one of those containers is that container's to explain.
func (r results) with(o results) results {
	r.found = slices.DeleteFunc(r.found, func(f found) bool { return f.inside != "" && slices.Contains(o.over, f.inside) })
	for _, c := range o.found {
		if c.container != "" {
			r.found = slices.DeleteFunc(r.found, func(f found) bool {
				d := f.EndedAt.Sub(c.EndedAt)
				return f.inside == c.container || engineID.MatchString(c.container) && strings.Contains(f.Under, c.container) ||
					f.Type == model.SourceUnknown && f.State == model.EndCrashed && c.State == model.EndCrashed && f.Signal == c.Signal && -2*time.Second < d && d < 2*time.Second
			})
		}
	}
	return results{found: append(r.found, o.found...), notes: append(r.notes, o.notes...), unsure: append(r.unsure, o.unsure...), unlisted: append(r.unlisted, o.unlisted...),
		late: cmp.Or(r.late, o.late), missing: cmp.Or(r.missing, o.missing)}
}

// report ranks what was found, and completes the first full of them. booted is
// when the system started.
func (r results) report(full int, booted time.Time) Report {
	slices.SortStableFunc(r.found, func(a, b found) int {
		return cmp.Or(
			-cmp.Compare(a.match, b.match),
			-cmp.Compare(a.weight(booted), b.weight(booted)),
			b.EndedAt.Compare(a.EndedAt),
			cmp.Compare(a.Name, b.Name),
		)
	})
	out := Report{Notes: r.notes, Unsure: r.unsure, Late: r.late, Missing: r.missing, Named: len(r.found) > 0 && r.found[0].match == matchExact}
	for i, f := range r.found {
		if i < full {
			out.Endings = append(out.Endings, f.full())
		} else {
			out.Endings = append(out.Endings, f.Ending)
		}
	}
	return out
}

// named is r for a search by number, which finds nothing by half.
func (r Report) named() Report {
	r.Named = len(r.Endings) > 0
	return r
}

// weight ranks things that match a name equally well: one that ended badly
// since the system started is more likely the one meant than one that waits to
// be started, and that more than one its manager no longer has, or that ended
// before.
func (f found) weight(booted time.Time) int {
	switch s := f.State; {
	case s.Bad() && (f.EndedAt.IsZero() || !f.EndedAt.Before(booted)):
		return 4
	case f.loaded:
		return 3
	case s.Bad(), s == model.EndStopped, s == model.EndExited:
		return 2
	case s == model.EndDisabled:
		return 1
	}
	return 0
}

// full is the finding with all its details.
func (f found) full() model.Ending {
	e := f.Ending
	if f.more != nil {
		f.more(&e)
	}
	e.LastOutput, e.OutputGap = lastOutput(e.LastOutput)
	addObstacle(&e)
	return e
}

// step is a program that did something.
func step(program string, pid int, what string) model.EndStep {
	return model.EndStep{Program: program, PID: pid, What: what}
}

// happened is a step with no program to name.
func happened(what string) model.EndStep { return model.EndStep{What: what} }

// exitText says how a program that exited with code ended. Shells and
// container runtimes report a signal as 128 and its number.
func exitText(code int) string {
	s := "exited with code " + strconv.Itoa(code)
	if sig := signalOf(code - 128); sig != "" {
		s += ", as after " + sig
	}
	return s
}

// signalOf names the signals that end programs, whose numbers are the same
// everywhere; "" for any other.
func signalOf(n int) string {
	switch n {
	case 1:
		return "SIGHUP"
	case 2:
		return "SIGINT"
	case 3:
		return "SIGQUIT"
	case 4:
		return "SIGILL"
	case 5:
		return "SIGTRAP"
	case 6:
		return "SIGABRT"
	case 8:
		return "SIGFPE"
	case 9:
		return "SIGKILL"
	case 11:
		return "SIGSEGV"
	case 13:
		return "SIGPIPE"
	case 14:
		return "SIGALRM"
	case 15:
		return "SIGTERM"
	}
	return ""
}

// ownFault reports whether sig is one that a program brings on itself.
func ownFault(sig string) bool {
	switch sig {
	case "SIGILL", "SIGTRAP", "SIGABRT", "SIGFPE", "SIGBUS", "SIGSEGV", "SIGSYS", "SIGEMT", "SIGXCPU", "SIGXFSZ":
		return true
	}
	return false
}

// baseName is the last part of a program's path.
func baseName(p string) string {
	if p == "" {
		return ""
	}
	return path.Base(strings.ReplaceAll(p, `\`, "/"))
}

func ptr[T any](v T) *T { return &v }

func itoa(n int) string { return strconv.Itoa(n) }

// running are the processes that run now, by name (plainName).
type running map[string][]model.Process

// plainName is a program's name in lower case, that of an interpreter without
// its version: what one record calls python3.12 is python3 in another.
func plainName(name string) string {
	if runner, ok := procpkg.RunnerName(name); ok {
		return runner
	}
	return strings.ToLower(name)
}

func runningNow(list []model.Process) running {
	r := running{}
	for _, p := range list {
		name := plainName(p.Command)
		r[name] = append(r[name], p)
	}
	return r
}

// nameCut is how many characters of a program's name the kernel keeps for its
// messages, where it cuts them; 0 elsewhere.
var nameCut = map[string]int{"linux": 15, "freebsd": 19}[runtime.GOOS]

// cutName reports whether name, one of the kernel's, can be only the beginning
// of whole.
func cutName(name, whole string) bool {
	return nameCut > 0 && len(name) == nameCut && len(whole) > nameCut && strings.EqualFold(whole[:nameCut], name)
}

// called are the processes of the program called name.
func (r running) called(name string) []model.Process {
	list := r[plainName(name)]
	if len(name) != nameCut {
		return list
	}
	for whole, more := range r {
		if cutName(name, whole) {
			list = append(slices.Clone(list), more...)
		}
	}
	return list
}

// only are those of the program called name that keep wants.
func (r running) only(name string, keep func(model.Process) bool) running {
	return running{plainName(name): slices.DeleteFunc(slices.Clone(r.called(name)), func(p model.Process) bool { return !keep(p) })}
}

// again reports whether the program called name, which ended at a time, runs
// again: one of its name has started since. One that ran before that is
// another. So is, for a program that runs whatever it's told to (node, java, a
// shell), one with another command line; unsure says that this can't be
// compared, as only some systems record what the one that ended was told.
func (r running) again(name, cmdline string, ended time.Time) (again, unsure bool) {
	for _, p := range r.called(name) {
		switch {
		case !p.StartedAt.IsZero() && p.StartedAt.Before(ended.Add(-clockSteps)):
		case !procpkg.RunsAnything(name):
			return true, false
		case cmdline == "" || p.Cmdline == "":
			unsure = true
		case plainCommand(cmdline) == plainCommand(p.Cmdline):
			return true, false
		}
	}
	return false, unsure
}

// clockSteps is how far a start and an end that are told in whole seconds can
// be off.
const clockSteps = 2 * time.Second

// plainCommand is a command line without its quotes, which each source of
// them writes in its own way.
func plainCommand(cmdline string) string {
	return strings.Join(strings.Fields(strings.NewReplacer(`"`, "", `'`, "", `\`, "", "$", "").Replace(cmdline)), " ")
}

// programOf tells the programs that ended apart: by name, and by command line
// where the name is that of what runs them.
func programOf(e model.Ending) string {
	if procpkg.RunsAnything(e.Name) {
		return e.Name + " " + plainCommand(e.Cmdline)
	}
	return e.Name
}

// mayRunAgain is the note for an ending of which running.again isn't sure.
func mayRunAgain(name string) string {
	return "Another " + name + " has started since; nothing on record says what this one ran"
}

// agoText is how long ago t was: "5 min ago".
func agoText(t time.Time) string {
	d := time.Since(t)
	switch {
	case d < time.Minute:
		return "just now"
	case d < 48*time.Hour:
		return spell(d) + " ago"
	}
	return count(int(d.Hours())/24, "day") + " ago"
}
