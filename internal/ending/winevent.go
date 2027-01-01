package ending

import (
	"bytes"
	"encoding/binary"
	"encoding/hex"
	"encoding/xml"
	"fmt"
	"io"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf16"

	procpkg "github.com/pranshuparmar/witr/internal/proc"
	"github.com/pranshuparmar/witr/pkg/model"
)

// event is an entry of Windows' event log, as `wevtutil qe /f:xml` writes it.
type event struct {
	provider string
	id       int
	at       time.Time
	user     string // the SID of who caused it, "" when it doesn't say
	pid      int    // the process that logged it, 0 when it doesn't say
	data     []string
	binary   string // more data, in hexadecimal
}

func (e event) param(i int) string {
	if i < len(e.data) {
		return strings.TrimSpace(e.data[i])
	}
	return ""
}

// parseEvents reads events, which follow each other without a root element,
// newest first. all is false when one of them couldn't be read.
func parseEvents(raw []byte) (out []event, all bool) {
	all = true
	for _, one := range strings.SplitAfter(string(fromUTF16(raw)), "</Event>") {
		if one = strings.TrimSpace(one); one == "" {
			continue
		}
		var x struct {
			XMLName xml.Name
			System  struct {
				Provider struct {
					Name string `xml:"Name,attr"`
				}
				EventID     int
				TimeCreated struct {
					SystemTime string `xml:"SystemTime,attr"`
				}
				Security struct {
					UserID string `xml:"UserID,attr"`
				}
				Execution struct {
					ProcessID int `xml:"ProcessID,attr"`
				}
			}
			EventData struct {
				Data   []string
				Binary string
			}
		}
		d := xml.NewDecoder(strings.NewReader(legalXML(one)))
		d.Strict = false
		d.CharsetReader = func(_ string, r io.Reader) (io.Reader, error) { return r, nil }
		if err := d.Decode(&x); err != nil || x.XMLName.Local != "Event" || x.System.EventID == 0 {
			all = false
			continue
		}
		e := event{provider: x.System.Provider.Name, id: x.System.EventID, user: x.System.Security.UserID, pid: x.System.Execution.ProcessID,
			data: x.EventData.Data, binary: x.EventData.Binary}
		if at, err := time.Parse(time.RFC3339Nano, x.System.TimeCreated.SystemTime); err == nil {
			e.at = at.Local()
		}
		out = append(out, e)
	}
	return out, all
}

var charReference = regexp.MustCompile(`&#(x[0-9a-fA-F]+|[0-9]+);`)

// legalXML is s with a mark in place of each character that XML can't have.
// Programs log what they like, and one would make its whole event unreadable.
func legalXML(s string) string {
	legal := func(r rune) bool {
		return r == '\t' || r == '\n' || r == '\r' || r >= 0x20 && r <= 0xd7ff || r >= 0xe000 && r <= 0xfffd || r >= 0x10000 && r <= 0x10ffff
	}
	s = strings.Map(func(r rune) rune {
		if legal(r) {
			return r
		}
		return '\ufffd'
	}, s)
	return charReference.ReplaceAllStringFunc(s, func(ref string) string {
		digits, base := ref[2:len(ref)-1], 10
		if digits[0] == 'x' {
			digits, base = digits[1:], 16
		}
		if n, err := strconv.ParseInt(digits, base, 32); err != nil || !legal(rune(n)) {
			return "\ufffd"
		}
		return ref
	})
}

// running is the service that a 7036 event says is running now, by its own
// name, or "". The state in words is in the system's language, so it goes by
// the event's other data: "WebSvc/4".
func (e event) running() string {
	raw, err := hex.DecodeString(e.binary)
	if e.id != 7036 || err != nil {
		return ""
	}
	u := make([]uint16, len(raw)/2)
	for i := range u {
		u[i] = binary.LittleEndian.Uint16(raw[2*i:])
	}
	name, ok := strings.CutSuffix(strings.TrimRight(string(utf16.Decode(u)), "\x00"), "/4")
	if !ok {
		return ""
	}
	return name
}

// maxStarts is how many events about services' starts are read at most. A
// variable for tests.
var maxStarts = 5000

// startedServices looks up whether services started, for winService.ranSince,
// in the events that read gives (readStarts). For several services it reads
// those since boot, once. For one it reads only those since the time asked
// about: there can be thousands from before.
func startedServices(boot time.Time, one bool, read func(since time.Time, count int) ([]event, bool)) func(name string, at time.Time) (ran, known bool) {
	var list []event           // what was read last, newest first
	var done, all, logged bool // all: nothing is missing from it; logged: this Windows logs starts
	return func(name string, at time.Time) (ran, known bool) {
		started := func(ev event) bool { return ev.at.After(at) && strings.EqualFold(ev.running(), name) }
		switch {
		case one && !slices.ContainsFunc(list, started):
			var wg sync.WaitGroup
			wg.Go(func() {
				last, _ := read(boot, 1)
				logged = len(last) > 0
			})
			list, all = read(at, maxStarts)
			wg.Wait()
		case !one && !done:
			list, all = read(boot, maxStarts)
			logged, done = len(list) > 0, true
		}
		if slices.ContainsFunc(list, started) {
			return true, true
		}
		// The log can be too short to go back to then.
		return false, all && logged && (len(list) < maxStarts || list[len(list)-1].at.Before(at))
	}
}

// fromUTF16 decodes wevtutil's output, which is UTF-16 with /uni:true.
func fromUTF16(b []byte) []byte {
	b, marked := bytes.CutPrefix(b, []byte{0xff, 0xfe}) // all there is when no event matches
	if !marked && (len(b) < 4 || b[1] != 0) {
		return b
	}
	u := make([]uint16, len(b)/2)
	for i := range u {
		u[i] = binary.LittleEndian.Uint16(b[2*i:])
	}
	return []byte(string(utf16.Decode(u)))
}

// winService is a Windows service that isn't running.
type winService struct {
	name, display, description string
	exitCode, serviceCode      uint32
	start                      int // 2 automatic, 3 on demand, 4 disabled
	delayed, triggered         bool
	imagePath, account         string
	programThere               bool // its program's file exists now
	boot                       time.Time
	// ranSince reports whether the log says that the service has run since a
	// time; known is false when the log doesn't tell such things.
	ranSince  func(at time.Time) (ran, known bool)
	events    []event // the Service Control Manager's, newest first
	crashes   []winCrash
	errorText func(code uint32) string // Windows' words for an error
	userName  func(sid string) string
}

// Windows errors that a stopped service's exit code may be.
const (
	errNeverStarted    = 1077 // no attempt to start it since the system started
	errServiceSpecific = 1066
	errProcessAborted  = 1067
	errDisabled        = 1058
)

var errorNumber = regexp.MustCompile(`^%%(-?\d+)$`)

// errorOf is the error that an event's parameter stands for: "%%1053". One
// above 2^31 can be written as a negative number.
func errorOf(p string) (code uint32, ok bool) {
	m := errorNumber.FindStringSubmatch(p)
	if m == nil {
		return 0, false
	}
	n, err := strconv.ParseInt(m[1], 10, 64)
	if err != nil || n < math.MinInt32 || n > math.MaxUint32 {
		return 0, false
	}
	return uint32(n), true
}

// named reports whether an event's first parameter, or another given, is
// this service: the events name services as the Services console does.
func (s winService) named(p string) bool {
	return p != "" && (strings.EqualFold(p, s.display) || strings.EqualFold(p, s.name))
}

// text is an event's error parameter in words: "%%1053" stands for an error.
func (s winService) text(p string) string {
	if code, ok := errorOf(p); ok {
		return s.say(code)
	}
	return p
}

// ownError is an error that only the service knows the meaning of.
func ownError(p string) string {
	if code, ok := errorOf(p); ok {
		return strconv.FormatUint(uint64(code), 10)
	}
	return strings.TrimPrefix(p, "%%")
}

func (s winService) say(code uint32) string {
	if s.errorText != nil {
		if t := strings.ReplaceAll(s.errorText(code), "%1", cmpOr(baseName(imageProgram(s.imagePath)), "its program")); t != "" {
			return strings.TrimSuffix(strings.TrimSpace(t), ".") + " (error " + strconv.FormatUint(uint64(code), 10) + ")"
		}
	}
	return "error " + strconv.FormatUint(uint64(code), 10)
}

func (s winService) ending() model.Ending {
	e := model.Ending{Type: model.SourceWindowsService, Name: s.name, Description: cmpOr(s.display, s.description), User: s.account,
		Cmdline: s.imagePath, Command: baseName(imageProgram(s.imagePath)), State: model.EndStopped, Disabled: s.start == 4,
		File: `HKLM\SYSTEM\CurrentControlSet\Services\` + s.name}
	if e.Description == e.Name {
		e.Description = s.description
	}
	switch {
	case s.start == 2 && s.delayed:
		e.Starts = append(e.Starts, "at boot, delayed")
	case s.start == 2:
		e.Starts = append(e.Starts, "at boot")
	case s.start == 3 && !s.triggered:
		e.Starts = append(e.Starts, "on demand")
	}
	if s.triggered {
		e.Starts = append(e.Starts, "on a trigger (sc qtriggerinfo "+s.name+")")
	}

	scm := func(what string) model.EndStep { return step("the Service Control Manager", 0, what) }
	ended := false
	for _, ev := range s.events { // the newest that says how it ended counts
		p := ev.param(0)
		if ev.id == 7009 {
			p = ev.param(1)
		}
		if !s.named(p) || ended || ev.at.Before(s.boot) || !s.fits(ev) { // its exit code is from after the start of the system
			continue
		}
		if s.exitCode == 0 { // it was stopped, or failed to start, which leaves the exit code of a run that ended well
			ran, known := false, false
			if s.ranSince != nil {
				ran, known = s.ranSince(ev.at)
			}
			if ran {
				continue
			}
			if !known && ev.id != 7042 {
				e.Notes = append(e.Notes, "Windows keeps no record here of whether it has run since")
			}
		}
		ended = true
		e.EndedAt = ev.at
		switch ev.id {
		case 7031, 7034: // it terminated unexpectedly; 7031 adds what is done about it
			e.State = model.EndFailed
			e.Chain = append(e.Chain, s.crashOr(&e, "ended without being asked to"))
			if n := atoi(ev.param(1)); n > 1 {
				e.Restarts = n - 1
			}
		case 7000: // it failed to start
			e.State = model.EndFailed
			e.Chain = append(e.Chain, scm("couldn't start it: "+s.text(ev.param(1))))
		case 7001: // it depends on one that failed
			e.State = model.EndFailed
			e.Chain = append(e.Chain, happened(ev.param(1)+", which it needs, didn't start: "+s.text(ev.param(2))), scm("didn't start it"))
		case 7009:
			e.State = model.EndFailed
			e.Chain = append(e.Chain, happened("it didn't answer in time"), scm("gave up on starting it"))
		case 7023: // it terminated with an error
			e.State = model.EndFailed
			e.Chain = append(e.Chain, step(cmpOr(e.Command, s.name), 0, "stopped with an error: "+s.text(ev.param(1))))
		case 7024:
			e.State = model.EndFailed
			e.Chain = append(e.Chain, step(cmpOr(e.Command, s.name), 0, "stopped with an error of its own: "+ownError(ev.param(1))))
		case 7038, 7041:
			e.State = model.EndFailed
			e.Chain = append(e.Chain, scm("couldn't log on as "+ev.param(1)))
		case 7042: // somebody sent it a control
			if who := s.user(ev.user); who != "" {
				e.Chain = append(e.Chain, happened(who+" asked for it"))
			}
			e.Chain = append(e.Chain, scm("stopped it"))
		}
	}
	if !ended {
		switch s.exitCode {
		case 0:
			e.Chain = append(e.Chain, happened("it stopped without an error"))
		case errNeverStarted:
			e.State = model.EndNotStarted
			if s.start != 4 {
				e.Chain = append(e.Chain, happened("nothing has started it since the system started"))
			}
		case errServiceSpecific:
			e.State, e.ExitCode = model.EndFailed, ptr(int(s.serviceCode))
			e.Chain = append(e.Chain, step(cmpOr(e.Command, s.name), 0, "stopped with an error of its own: "+strconv.FormatUint(uint64(s.serviceCode), 10)))
		case errProcessAborted:
			e.State = model.EndFailed
			e.Chain = append(e.Chain, s.crashOr(&e, "ended without being asked to"))
		case errDisabled:
		default:
			e.State = model.EndFailed
			e.Chain = append(e.Chain, step(cmpOr(e.Command, s.name), 0, "stopped with an error: "+s.say(s.exitCode)))
		}
	}
	if s.start == 4 {
		e.State = model.EndDisabled
		what := happened("it's disabled")
		for _, ev := range s.events {
			if ev.id == 7040 && s.named(ev.param(0)) {
				// The words for how it starts are in Windows' language, so only
				// the English ones for another change are known.
				if who := s.user(ev.user); who != "" && !slices.Contains([]string{"auto start", "demand start", "boot start", "system start"}, strings.ToLower(ev.param(2))) {
					what = happened(who + " disabled it")
				}
				break
			}
		}
		e.Chain = append(e.Chain, what)
	}
	return e
}

// fits reports whether an event can be about the end that the service's exit
// code is of: it may have run again since, and ended otherwise.
func (s winService) fits(ev event) bool {
	switch ev.id {
	case 7031, 7034:
		return s.exitCode == errProcessAborted
	case 7023:
		code, ok := errorOf(ev.param(1))
		return ok && code == s.exitCode
	case 7024:
		return s.exitCode == errServiceSpecific
	case 7000: // which mostly leaves the exit code at 0
		// If the program that was missing is there now, it has likely run since.
		since := s.exitCode == 0 && s.programThere && (ev.param(1) == "%%2" || ev.param(1) == "%%3")
		return s.exitCode != errNeverStarted && !since
	case 7001, 7009, 7038, 7041:
		return s.exitCode != errNeverStarted
	case 7042: // it was sent a control, in Windows' language: these two don't end it
		return s.exitCode == 0 && !strings.EqualFold(ev.param(1), "pause") && !strings.EqualFold(ev.param(1), "continue")
	}
	return false
}

// restartedBy reports whether the run that started at a time is the one that a
// 7031 event says Windows would start, so many milliseconds after it.
func restartedBy(ev event, started time.Time) bool {
	d := started.Sub(ev.at) - time.Duration(atoi(ev.param(2)))*time.Millisecond
	return -2*time.Second < d && d < 30*time.Second
}

// hostOfMany reports whether a source's name is that of a process that runs
// several services ("BFE, mpssvc"). The log names each of them by itself, so
// it has nothing on that name. displayName is "" for a name no service has.
func hostOfMany(source string, displayName func(service string) string) bool {
	return strings.Contains(source, ", ") && displayName(source) == ""
}

func (s winService) user(sid string) string {
	if sid == "" || s.userName == nil {
		return ""
	}
	return s.userName(sid)
}

// crashOr is the step of a service that ended by itself: the crash Windows
// logged of its program about then, or else what.
func (s winService) crashOr(e *model.Ending, what string) model.EndStep {
	program := baseName(imageProgram(s.imagePath))
	for _, c := range s.crashes {
		if d := e.EndedAt.Sub(c.at); strings.EqualFold(c.name, program) && (e.EndedAt.IsZero() || -time.Minute < d && d < time.Minute) {
			e.State, e.PID, e.StartedAt, e.LastOutput = model.EndCrashed, c.pid, c.started, c.exception
			return step(c.name, c.pid, c.what())
		}
	}
	return step(cmpOr(program, s.name), 0, what)
}

// imageProgram is the program of a service's command line, which quotes a
// path with spaces, or should.
func imageProgram(cmd string) string {
	cmd = strings.TrimSpace(cmd)
	if rest, ok := strings.CutPrefix(cmd, `"`); ok {
		p, _, _ := strings.Cut(rest, `"`)
		return p
	}
	if at := exeEnding.FindStringIndex(cmd); at != nil {
		return cmd[:at[1]]
	}
	return first(cmd)
}

var exeEnding = regexp.MustCompile(`(?i)\.exe`)

// covers reports whether what witr says of this service, e, tells of the crash
// c too: one of its program, in the run it tells of or one before that.
func (s winService) covers(e model.Ending, c winCrash) bool {
	program := imageProgram(s.imagePath)
	switch {
	case !strings.EqualFold(baseName(program), c.name) || procpkg.RunsAnything(c.name):
		return false
	case onDrive.MatchString(program) && onDrive.MatchString(c.path) && !strings.EqualFold(program, c.path):
		return false // another program of that name
	case s.exitCode == errNeverStarted && !c.at.Before(s.boot):
		return false // somebody else ran it
	}
	return e.EndedAt.IsZero() || !c.at.After(e.EndedAt.Add(time.Minute))
}

// onDrive is a whole path, without the short names of folders (PROGRA~1).
var onDrive = regexp.MustCompile(`(?i)^[a-z]:\\[^~]+$`)

// winCrash is a program that Windows logged the crash, or the hang, of.
type winCrash struct {
	name, path string
	pid        int
	at         time.Time
	started    time.Time
	code       uint32
	module     string
	hung       bool
	exception  []string // .NET's words
}

// parseCrashes reads the crashes in the Application log.
func parseCrashes(events []event) []winCrash {
	var out []winCrash
	for _, ev := range events {
		switch {
		case ev.provider == "Application Error" && ev.id == 1000 && len(ev.data) >= 11:
			c := winCrash{name: ev.param(0), module: ev.param(3), at: ev.at, path: ev.param(10)}
			c.code = hexCode(ev.param(6))
			c.pid = hexPID(ev.param(8))
			c.started = filetime(hexNumber(ev.param(9)))
			out = append(out, c)
		case ev.provider == "Application Hang" && ev.id == 1002 && len(ev.data) >= 6:
			out = append(out, winCrash{name: ev.param(0), pid: hexPID(ev.param(2)), started: filetime(hexNumber(ev.param(3))), path: ev.param(5), at: ev.at, hung: true})
		}
	}
	// .NET logs the exception on its own, a moment before.
	for _, ev := range events {
		if ev.provider != ".NET Runtime" || ev.id != 1026 {
			continue
		}
		lines := strings.Split(strings.ReplaceAll(ev.param(0), "\r\n", "\n"), "\n")
		_, app, _ := strings.Cut(lines[0], "Application: ")
		c := crashOf(out, strings.TrimSpace(app), ev)
		if c == nil {
			continue
		}
		for _, l := range lines {
			if t, ok := strings.CutPrefix(l, "Exception Info: "); ok {
				c.exception = append(c.exception, t)
			} else if len(c.exception) > 0 {
				c.exception = append(c.exception, l)
			}
		}
	}
	return out
}

// crashOf is the crash of app that ev tells the exception of: that of the
// process that logged it, or where it doesn't say, the first one after it that
// has none yet: Windows logs the crash when the exception has been.
func crashOf(crashes []winCrash, app string, ev event) *winCrash {
	var closest *winCrash
	for i := range crashes {
		c := &crashes[i]
		if !strings.EqualFold(c.name, app) || c.exception != nil || ev.pid > 0 && c.pid != ev.pid || ev.pid == 0 && c.at.Before(ev.at) {
			continue
		}
		away := c.at.Sub(ev.at).Abs()
		if away < time.Minute && (closest == nil || away < closest.at.Sub(ev.at).Abs()) {
			closest = c
		}
	}
	return closest
}

func hexNumber(s string) uint64 {
	n, _ := strconv.ParseUint(hexDigits(s), 16, 64)
	return n
}

// hexCode is an exception code, 0 when it is none.
func hexCode(s string) uint32 {
	n, err := strconv.ParseUint(hexDigits(s), 16, 32)
	if err != nil {
		return 0
	}
	return uint32(n)
}

// hexPID is a process ID, 0 when it is none.
func hexPID(s string) int {
	n, err := strconv.ParseInt(hexDigits(s), 16, 32)
	if err != nil {
		return 0
	}
	return int(n)
}

func hexDigits(s string) string { return strings.TrimPrefix(strings.ToLower(s), "0x") }

// filetime is a FILETIME: 100 ns since 1601.
func filetime(n uint64) time.Time {
	const epoch = 116444736000000000
	if n <= epoch {
		return time.Time{}
	}
	return time.Unix(0, int64(n-epoch)*100)
}

// what says how it crashed.
func (c winCrash) what() string {
	if c.hung {
		return "stopped responding, and was closed"
	}
	s := "crashed with " + exceptionName(c.code)
	if c.module != "" && !strings.EqualFold(c.module, c.name) && !strings.EqualFold(c.module, "unknown") {
		s += ", in " + c.module
	}
	return s
}

func exceptionName(code uint32) string {
	name := ""
	switch code {
	case 0xc0000005:
		name = "an access violation"
	case 0xc00000fd:
		name = "a stack overflow"
	case 0xc0000094:
		name = "a division by zero"
	case 0xc000001d:
		name = "an illegal instruction"
	case 0xc0000374:
		name = "a corrupted heap"
	case 0xc0000409:
		name = "a failed check of its own"
	case 0xe0434352:
		name = "an unhandled .NET exception"
	case 0xc0000135:
		name = "a missing DLL"
	case 0x80000003:
		name = "a breakpoint"
	case 0xe06d7363:
		name = "an unhandled C++ exception"
	}
	if name == "" {
		return fmt.Sprintf("exception 0x%08x", code)
	}
	return fmt.Sprintf("%s (0x%08x)", name, code)
}

func (c winCrash) ending() model.Ending {
	return model.Ending{Type: model.SourceUnknown, Name: c.name, Command: c.name, Cmdline: c.path, PID: c.pid, State: model.EndCrashed,
		StartedAt: c.started, EndedAt: c.at, LastOutput: c.exception, Chain: []model.EndStep{step(c.name, c.pid, c.what())}}
}
