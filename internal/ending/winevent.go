package ending

import (
	"bytes"
	"encoding/binary"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf16"

	"github.com/pranshuparmar/witr/pkg/model"
)

// event is an entry of Windows' event log, as `wevtutil qe /f:xml` writes it.
type event struct {
	provider string
	id       int
	at       time.Time
	user     string // the SID of who caused it, "" when it doesn't say
	data     []string
}

func (e event) param(i int) string {
	if i < len(e.data) {
		return strings.TrimSpace(e.data[i])
	}
	return ""
}

// parseEvents reads events, which follow each other without a root element,
// newest first.
func parseEvents(raw []byte) []event {
	d := xml.NewDecoder(bytes.NewReader(fromUTF16(raw)))
	d.Strict = false
	d.CharsetReader = func(_ string, r io.Reader) (io.Reader, error) { return r, nil }
	var out []event
	for {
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
			}
			EventData struct {
				Data []string
			}
		}
		if err := d.Decode(&x); err != nil {
			if errors.Is(err, io.EOF) {
				return out
			}
			if _, ok := errors.AsType[*xml.SyntaxError](err); ok {
				return out
			}
			continue
		}
		if x.XMLName.Local != "Event" {
			continue
		}
		e := event{provider: x.System.Provider.Name, id: x.System.EventID, user: x.System.Security.UserID, data: x.EventData.Data}
		if at, err := time.Parse(time.RFC3339Nano, x.System.TimeCreated.SystemTime); err == nil {
			e.at = at.Local()
		}
		out = append(out, e)
	}
}

// fromUTF16 decodes wevtutil's output, which is UTF-16 with /uni:true.
func fromUTF16(b []byte) []byte {
	if len(b) < 4 || b[1] != 0 && !(b[0] == 0xff && b[1] == 0xfe) {
		return b
	}
	b = bytes.TrimPrefix(b, []byte{0xff, 0xfe})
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
	programThere               bool    // its program's file exists now
	events                     []event // the Service Control Manager's, newest first
	crashes                    []winCrash
	errorText                  func(code uint32) string // Windows' words for an error
	userName                   func(sid string) string
}

// Windows errors that a stopped service's exit code may be.
const (
	errNeverStarted    = 1077 // no attempt to start it since the system started
	errServiceSpecific = 1066
	errProcessAborted  = 1067
	errDisabled        = 1058
)

var errorNumber = regexp.MustCompile(`^%%(\d+)$`)

// names reports whether an event's first parameter, or another given, is
// this service: the events name services as the Services console does.
func (s winService) named(p string) bool {
	return p != "" && (strings.EqualFold(p, s.display) || strings.EqualFold(p, s.name))
}

// text is an event's error parameter in words: "%%1053" stands for an error.
func (s winService) text(p string) string {
	if m := errorNumber.FindStringSubmatch(p); m != nil {
		n, _ := strconv.ParseUint(m[1], 10, 32)
		return s.say(uint32(n))
	}
	return p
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
		if !s.named(p) || ended || !s.fits(ev) {
			continue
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
			e.Chain = append(e.Chain, step(cmpOr(e.Command, s.name), 0, "stopped with an error of its own: "+strings.TrimPrefix(ev.param(1), "%%")))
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
				if who := s.user(ev.user); who != "" && strings.EqualFold(ev.param(2), "disabled") {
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
		m := errorNumber.FindStringSubmatch(ev.param(1))
		return m != nil && m[1] == strconv.FormatUint(uint64(s.exitCode), 10)
	case 7024:
		return s.exitCode == errServiceSpecific
	case 7000: // which mostly leaves the exit code at 0
		// If the program that was missing is there now, it has likely run since.
		since := s.exitCode == 0 && s.programThere && (ev.param(1) == "%%2" || ev.param(1) == "%%3")
		return s.exitCode != errNeverStarted && !since
	case 7001, 7009, 7038, 7041:
		return s.exitCode != errNeverStarted
	case 7042: // it was sent a control, of which only this one ends it
		return s.exitCode == 0 && strings.EqualFold(ev.param(1), "stop")
	}
	return false
}

// restartedBy reports whether the run that started at a time is the one that a
// 7031 event says Windows would start, so many milliseconds after it.
func restartedBy(ev event, started time.Time) bool {
	d := started.Sub(ev.at) - time.Duration(atoi(ev.param(2)))*time.Millisecond
	return -2*time.Second < d && d < 30*time.Second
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
	if i := strings.Index(strings.ToLower(cmd), ".exe"); i >= 0 {
		return cmd[:i+4]
	}
	return first(cmd)
}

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
			c.code = uint32(hexNumber(ev.param(6)))
			c.pid = int(hexNumber(ev.param(8)))
			c.started = filetime(hexNumber(ev.param(9)))
			out = append(out, c)
		case ev.provider == "Application Hang" && ev.id == 1002 && len(ev.data) >= 6:
			out = append(out, winCrash{name: ev.param(0), pid: int(hexNumber(ev.param(2))), started: filetime(hexNumber(ev.param(3))), path: ev.param(5), at: ev.at, hung: true})
		}
	}
	// .NET logs the exception on its own, a moment before.
	for _, ev := range events {
		if ev.provider != ".NET Runtime" || ev.id != 1026 {
			continue
		}
		lines := strings.Split(strings.ReplaceAll(ev.param(0), "\r\n", "\n"), "\n")
		_, app, _ := strings.Cut(lines[0], "Application: ")
		for i := range out {
			if d := out[i].at.Sub(ev.at); strings.EqualFold(out[i].name, strings.TrimSpace(app)) && -time.Minute < d && d < time.Minute {
				for _, l := range lines {
					if t, ok := strings.CutPrefix(l, "Exception Info: "); ok {
						out[i].exception = append(out[i].exception, t)
					} else if len(out[i].exception) > 0 {
						out[i].exception = append(out[i].exception, l)
					}
				}
			}
		}
	}
	return out
}

func hexNumber(s string) uint64 {
	n, _ := strconv.ParseUint(strings.TrimPrefix(strings.ToLower(s), "0x"), 16, 64)
	return n
}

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
