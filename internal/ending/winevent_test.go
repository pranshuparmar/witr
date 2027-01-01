package ending

import (
	"encoding/binary"
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
	"unicode/utf16"

	"github.com/pranshuparmar/witr/pkg/model"
)

// winEvent is an event as `wevtutil qe /f:xml` writes it.
func winEvent(provider string, id int, at, sid string, data ...string) string {
	var b strings.Builder
	fmt.Fprintf(&b, `<Event xmlns='http://schemas.microsoft.com/win/2004/08/events/event'><System><Provider Name='%s' Guid='{555908d1-a6d7-4695-8e1e-26931d2012f4}' EventSourceName='x'/><EventID Qualifiers='49152'>%d</EventID><TimeCreated SystemTime='%s'/><Computer>PC</Computer><Security`, provider, id, at)
	if sid != "" {
		fmt.Fprintf(&b, ` UserID='%s'`, sid)
	}
	b.WriteString(`/></System><EventData>`)
	for i, d := range data {
		fmt.Fprintf(&b, `<Data Name='param%d'>%s</Data>`, i+1, d)
	}
	b.WriteString(`<Binary>570065</Binary></EventData></Event>`)
	return b.String()
}

const scmProvider = "Service Control Manager"

func eventsOf(log string) []event {
	list, _ := parseEvents([]byte(log))
	return list
}

func TestWindowsServiceEndings(t *testing.T) {
	const at = "2026-12-24T10:00:05.1234567Z"
	base := winService{name: "WebSvc", display: "Web Service", start: 2, imagePath: `"C:\Program Files\Web\web.exe" -k run`,
		errorText: func(c uint32) string {
			return map[uint32]string{2: "The system cannot find the file specified.", 193: "%1 is not a valid Win32 application.", 1053: "The service did not respond to the start or control request in a timely fashion."}[c]
		},
		userName: func(sid string) string { return map[string]string{"S-1-5-21-1": `PC\alice`}[sid] }}
	code := func(n uint32) func(*winService) { return func(s *winService) { s.exitCode = n } }
	tests := []struct {
		name   string
		set    func(*winService)
		events string
		state  model.EndState
		want   string
	}{
		{"couldn't start", code(2), winEvent(scmProvider, 7000, at, "", "Web Service", "%%2"), model.EndFailed,
			"the Service Control Manager couldn't start it: The system cannot find the file specified (error 2)"},
		{"couldn't start, which leaves no exit code", code(0), winEvent(scmProvider, 7000, at, "", "Web Service", "%%2"), model.EndFailed,
			"the Service Control Manager couldn't start it: The system cannot find the file specified (error 2)"},
		{"couldn't start once, but its program is there now", func(s *winService) { s.programThere = true }, winEvent(scmProvider, 7000, at, "", "Web Service", "%%2"), model.EndStopped,
			"it stopped without an error"},
		{"no program", func(s *winService) { s.programThere = true }, winEvent(scmProvider, 7000, at, "", "Web Service", "%%193"), model.EndFailed,
			"the Service Control Manager couldn't start it: web.exe is not a valid Win32 application (error 193)"},
		{"no answer", func(s *winService) { s.programThere = true }, winEvent(scmProvider, 7000, at, "", "Web Service", "%%1053") + winEvent(scmProvider, 7009, at, "", "30000", "Web Service"), model.EndFailed,
			"the Service Control Manager couldn't start it: The service did not respond to the start or control request in a timely fashion (error 1053)"},
		{"needs another", code(1068), winEvent(scmProvider, 7001, at, "", "Web Service", "Database", "%%1053"), model.EndFailed,
			"Database, which it needs, didn't start: The service did not respond to the start or control request in a timely fashion (error 1053) → the Service Control Manager didn't start it"},
		{"too slow", code(1053), winEvent(scmProvider, 7009, at, "", "30000", "Web Service"), model.EndFailed, "it didn't answer in time → the Service Control Manager gave up on starting it"},
		{"error", code(5), winEvent(scmProvider, 7023, at, "", "Web Service", "%%5"), model.EndFailed, "web.exe stopped with an error: error 5"},
		{"own error", code(errServiceSpecific), winEvent(scmProvider, 7024, at, "", "Web Service", "%%42"), model.EndFailed, "web.exe stopped with an error of its own: 42"},
		{"unexpected", code(errProcessAborted), winEvent(scmProvider, 7034, at, "", "Web Service", "3"), model.EndFailed, "web.exe ended without being asked to"},
		{"crash", func(s *winService) {
			s.exitCode = errProcessAborted
			s.crashes = parseCrashes(eventsOf(winEvent("Application Error", 1000, "2026-12-24T10:00:04Z", "",
				"web.exe", "1.0.0.0", "657b1a2c", "db.dll", "2.0.0.0", "657b1a2d", "c0000005", "0000000000001a2b", "0x1f4c", "0x01dc74a1b2c3d4e5", `C:\Program Files\Web\web.exe`, `C:\db.dll`, "id")))
		}, winEvent(scmProvider, 7031, at, "", "Web Service", "1", "60000", "1", "Restart the service"), model.EndCrashed,
			"web.exe (pid 8012) crashed with an access violation (0xc0000005), in db.dll"},
		{"asked", nil, winEvent(scmProvider, 7042, at, "S-1-5-21-1", "Web Service", "stop", "0x40030011", "Operating System: Network Connectivity (Planned)", "None"), model.EndStopped,
			`PC\alice asked for it → the Service Control Manager stopped it`},
		{"asked, on a Windows in German", nil, winEvent(scmProvider, 7042, at, "S-1-5-21-1", "Web Service", "Beenden", "0x40030011", "Operating System: Network Connectivity (Planned)", "None"), model.EndStopped,
			`PC\alice asked for it → the Service Control Manager stopped it`},
		{"an error above 2^31", code(0x8063000f), winEvent(scmProvider, 7023, at, "", "Web Service", "%%-2140995569"), model.EndFailed,
			"web.exe stopped with an error: error 2153971727"},
		{"an error of its own above 2^31", func(s *winService) { s.exitCode = errServiceSpecific }, winEvent(scmProvider, 7024, at, "", "Web Service", "%%-2140995569"), model.EndFailed,
			"web.exe stopped with an error of its own: 2153971727"},
		{"the newest counts", code(5), winEvent(scmProvider, 7023, at, "", "Web Service", "%%5") + winEvent(scmProvider, 7034, "2026-12-24T09:00:00Z", "", "Web Service", "1"), model.EndFailed,
			"web.exe stopped with an error: error 5"},
		{"another's event", nil, winEvent(scmProvider, 7034, at, "", "Other Service", "1"), model.EndStopped, "it stopped without an error"},
		{"an earlier run's event", nil, winEvent(scmProvider, 7034, at, "", "Web Service", "1"), model.EndStopped, "it stopped without an error"},
		{"an earlier boot's event", code(errNeverStarted), winEvent(scmProvider, 7000, at, "", "Web Service", "%%2"), model.EndNotStarted, "nothing has started it since the system started"},
		{"another error's event", code(5), winEvent(scmProvider, 7023, at, "", "Web Service", "%%6"), model.EndFailed, "web.exe stopped with an error: error 5"},
		{"asked to pause", nil, winEvent(scmProvider, 7042, at, "S-1-5-21-1", "Web Service", "pause"), model.EndStopped, "it stopped without an error"},
		{"never started", func(s *winService) { s.exitCode = errNeverStarted }, "", model.EndNotStarted, "nothing has started it since the system started"},
		{"specific", func(s *winService) { s.exitCode, s.serviceCode = errServiceSpecific, 7 }, "", model.EndFailed, "web.exe stopped with an error of its own: 7"},
		{"disabled", func(s *winService) { s.start, s.exitCode = 4, errNeverStarted }, winEvent(scmProvider, 7040, at, "S-1-5-21-1", "Web Service", "auto start", "disabled", "WebSvc"), model.EndDisabled,
			`PC\alice disabled it`},
		{"disabled, on a Windows in German", func(s *winService) { s.start, s.exitCode = 4, errNeverStarted }, winEvent(scmProvider, 7040, at, "S-1-5-21-1", "Web Service", "Automatisch starten", "Deaktiviert", "WebSvc"), model.EndDisabled,
			`PC\alice disabled it`},
		{"set otherwise last", func(s *winService) { s.start, s.exitCode = 4, errNeverStarted }, winEvent(scmProvider, 7040, at, "S-1-5-21-1", "Web Service", "auto start", "demand start", "WebSvc"), model.EndDisabled,
			"it's disabled"},
	}
	for _, tt := range tests {
		s := base
		if tt.set != nil {
			tt.set(&s)
		}
		s.events = eventsOf(tt.events)
		e := s.ending()
		if got := chainText(e.Chain); got != tt.want || e.State != tt.state {
			t.Errorf("%s:\n got [%s] %s\nwant [%s] %s", tt.name, e.State, got, tt.state, tt.want)
		}
	}
}

func TestParseEventsUTF16(t *testing.T) {
	u := utf16.Encode([]rune(winEvent(scmProvider, 7034, "2026-12-24T10:00:05.1234567Z", "", "Überwachung", "1") + "\r\n"))
	raw := []byte{0xff, 0xfe}
	for _, c := range u {
		raw = binary.LittleEndian.AppendUint16(raw, c)
	}
	es, all := parseEvents(raw)
	if !all || len(es) != 1 || es[0].id != 7034 || es[0].provider != scmProvider || es[0].param(0) != "Überwachung" || es[0].at.Second() != 5 || es[0].param(9) != "" {
		t.Errorf("%+v", es)
	}
	if es[0].at.Location() != time.Local {
		t.Errorf("its time is in %v, not in the local time zone as every other time", es[0].at.Location())
	}
	if es, all := parseEvents([]byte("<Event><System><EventID>70")); all || len(es) != 0 {
		t.Errorf("cut off: %+v", es)
	}
	// Nothing matches: only UTF-16's mark, or nothing at all.
	for _, none := range []string{"\xff\xfe", ""} {
		if es, all := parseEvents([]byte(none)); !all || len(es) != 0 {
			t.Errorf("no event in %q: %+v, all %v", none, es, all)
		}
	}
}

// Programs log what they like: a character that XML can't have costs its event
// that character alone, and one that can't be read at all costs only itself.
func TestParseEventsWithForbiddenCharacters(t *testing.T) {
	const at = "2026-12-24T10:00:05Z"
	es, all := parseEvents([]byte(winEvent(scmProvider, 7034, at, "", "One\x01", "1") + "\n" + winEvent(scmProvider, 7034, at, "", "Two&#x2;&#1;&#x41;", "1") +
		winEvent(scmProvider, 7034, at, "", "Three", "1")))
	var names []string
	for _, e := range es {
		names = append(names, e.param(0))
	}
	if got := strings.Join(names, "|"); !all || got != "One\ufffd|Two\ufffd\ufffdA|Three" {
		t.Errorf("read %q (all: %v)", got, all)
	}
	es, all = parseEvents([]byte("<Event><System></Data></Event>" + winEvent(scmProvider, 7034, at, "", "Next", "1")))
	if all || len(es) != 1 || es[0].param(0) != "Next" {
		t.Errorf("after a broken one: %+v (all: %v)", es, all)
	}
}

// A service that failed to start and one that ran and was stopped since can
// have the same exit code.
func TestServiceThatRanSince(t *testing.T) {
	const at = "2026-12-24T10:00:05Z"
	failedAt, _ := time.Parse(time.RFC3339, at)
	for _, tc := range []struct {
		name       string
		boot       time.Time
		ran, known bool
		state      model.EndState
		note       bool
	}{
		{name: "nothing says that it ran", known: true, state: model.EndFailed},
		{name: "it ran", ran: true, known: true, state: model.EndStopped},
		{name: "the log doesn't tell", state: model.EndFailed, note: true},
		{name: "it failed before the system started", known: true, boot: failedAt.Add(time.Hour), state: model.EndStopped},
	} {
		s := winService{name: "WebSvc", display: "Web Service", start: 2, boot: tc.boot, events: eventsOf(winEvent(scmProvider, 7000, at, "", "Web Service", "%%1053")),
			ranSince: func(since time.Time) (bool, bool) { return tc.ran && since.Equal(failedAt), tc.known }}
		if e := s.ending(); e.State != tc.state || (len(e.Notes) > 0) != tc.note {
			t.Errorf("%s: %s, notes %q", tc.name, e.State, e.Notes)
		}
		// So can one that somebody stopped, and that ended by itself since.
		s.events = eventsOf(winEvent(scmProvider, 7042, at, "S-1-5-21-1", "Web Service", "stop"))
		if e := s.ending(); e.EndedAt.IsZero() != (tc.ran || !tc.boot.IsZero()) || len(e.Notes) > 0 {
			t.Errorf("%s, a stop: ended %v, notes %q", tc.name, e.EndedAt, e.Notes)
		}
	}
}

// hexOf is s as events have it in their binary data.
func hexOf(s string) string {
	var b []byte
	for _, c := range utf16.Encode([]rune(s)) {
		b = binary.LittleEndian.AppendUint16(b, c)
	}
	return fmt.Sprintf("%X", b)
}

// Whether a service has run since is the same by the events since then as by
// all since boot, however many of those are read.
func TestStartedServices(t *testing.T) {
	old := maxStarts
	t.Cleanup(func() { maxStarts = old })
	boot := time.Date(2026, 12, 24, 10, 0, 0, 0, time.UTC)
	sec := func(n int) time.Time { return boot.Add(time.Duration(n) * time.Second) }
	entry := func(n int, state string) event { return event{id: 7036, at: sec(n), binary: hexOf(state + "\x00")} }
	logs := map[string][]event{ // newest first
		"empty":        nil,
		"it ran":       {entry(9, "WebSvc/1"), entry(8, "WebSvc/4"), entry(5, "Spooler/4"), entry(2, "WebSvc/1"), entry(1, "WebSvc/4")},
		"others ran":   {entry(9, "Spooler/1"), entry(8, "Spooler/4"), entry(7, "W32Time/4"), entry(1, "WebSvc/4")},
		"only earlier": {entry(2, "WebSvc/1"), entry(1, "WebSvc/4")},
	}
	for name, log := range logs {
		for _, limit := range []int{1, 2, 3, 4, 5, 6, 5000} {
			for _, whole := range []bool{true, false} {
				maxStarts = limit
				var mu sync.Mutex
				reads := 0
				read := func(since time.Time, count int) ([]event, bool) {
					mu.Lock()
					defer mu.Unlock()
					reads++
					n := 0
					for n < len(log) && n < count && !log[n].at.Before(since) {
						n++
					}
					return log[:n], whole
				}
				some, one := startedServices(boot, false, read), startedServices(boot, true, read)
				for at := 10; at >= 0; at-- { // as winService.ending asks, the newest first
					wantRan, wantKnown := some("websvc", sec(at))
					if ran, known := one("websvc", sec(at)); ran != wantRan || known != wantKnown {
						t.Errorf("%s, %d read, all %v, since second %d: ran %v, known %v by the events since then, %v, %v by all", name, limit, whole, at, ran, known, wantRan, wantKnown)
					}
				}
				reads = 0
				for range 3 {
					some("websvc", sec(0))
				}
				if reads != 0 {
					t.Errorf("%s: the events since boot are read %d times more", name, reads)
				}
			}
		}
	}
	for _, tc := range []struct {
		log        string
		whole      bool
		ran, known bool
	}{{"it ran", true, true, true}, {"it ran", false, true, true}, {"others ran", true, false, true}, {"others ran", false, false, false}, {"empty", true, false, false}} {
		for _, one := range []bool{true, false} {
			started := startedServices(boot, one, func(time.Time, int) ([]event, bool) { return logs[tc.log], tc.whole })
			if ran, known := started("WebSvc", sec(5)); ran != tc.ran || known != tc.known {
				t.Errorf("%s, all read %v, for one service %v: ran %v, known %v; want %v, %v", tc.log, tc.whole, one, ran, known, tc.ran, tc.known)
			}
		}
	}

	// More of them than are read may not go back to the time asked about.
	maxStarts = 2
	some := startedServices(boot, false, func(time.Time, int) ([]event, bool) { return logs["others ran"][:2], true })
	if _, known := some("WebSvc", sec(1)); known {
		t.Error("known for a time before the first event read")
	}
	if _, known := some("WebSvc", sec(9)); !known {
		t.Error("not known for a time after it")
	}

	// Once it's known that the service ran, earlier times need no other read.
	maxStarts = 5000
	var reads atomic.Int32
	one := startedServices(boot, true, func(since time.Time, _ int) ([]event, bool) {
		reads.Add(1)
		return []event{entry(8, "WebSvc/4")}, true
	})
	for at := 7; at > 0; at-- {
		if ran, _ := one("WebSvc", sec(at)); !ran {
			t.Errorf("since second %d: didn't run", at)
		}
	}
	if n := reads.Load(); n != 2 {
		t.Errorf("%d reads, want 2 for all times", n)
	}
}

func TestEventRunning(t *testing.T) {
	for _, tc := range []struct {
		id           int
		binary, want string
	}{{7036, hexOf("WebSvc/4\x00"), "WebSvc"}, {7036, hexOf("WebSvc/1\x00"), ""}, {7036, "", ""}, {7036, "4", ""}, {7000, hexOf("WebSvc/4\x00"), ""}} {
		ev := eventsOf(strings.Replace(winEvent(scmProvider, tc.id, "2026-12-24T10:00:05Z", "", "Web Service", "wird ausgeführt"), "570065", tc.binary, 1))
		if len(ev) != 1 || ev[0].running() != tc.want {
			t.Errorf("%d %s: %+v, want %q", tc.id, tc.binary, ev, tc.want)
		}
	}
}

// The log is only asked about a name that a service can have.
func TestHostOfMany(t *testing.T) {
	displayName := func(service string) string {
		return map[string]string{"BFE": "Base Filtering Engine", "mpssvc": "Windows Defender Firewall", "Alerts, daily": "Daily alerts"}[service]
	}
	for source, want := range map[string]bool{"BFE": false, "BFE, mpssvc": true, "Alerts, daily": false, "Service Control Manager": false} {
		if got := hostOfMany(source, displayName); got != want {
			t.Errorf("%q: %v, want %v", source, got, want)
		}
	}
}

// Each crash of a program gets its own exception, and only that.
func TestExceptionsOfTwoCrashes(t *testing.T) {
	const crash = `C:\app.exe`
	event := func(id, second, pid int, text string) string {
		at := fmt.Sprintf("2026-12-24T10:00:%02d.5Z", second)
		if id == 1026 {
			x := winEvent(".NET Runtime", id, at, "", "Application: app.exe\nDescription: x\nException Info: "+text)
			return strings.Replace(x, "<Computer>", fmt.Sprintf("<Execution ProcessID='%d' ThreadID='0'/><Computer>", pid), 1)
		}
		return winEvent("Application Error", id, at, "", "app.exe", "1", "0", "KERNELBASE.dll", "1", "0", "e0434352", "0", fmt.Sprintf("%x", pid), "1dc74a1b2c3d4e5", crash, "x", "y")
	}
	for _, tc := range []struct{ name, log, want string }{
		{"by time", event(1000, 40, 2, "") + event(1026, 38, 0, "second") + event(1000, 11, 1, "") + event(1026, 9, 0, "first"), "second|first"},
		{"not one before it", event(1000, 12, 2, "") + event(1026, 11, 0, "second") + event(1000, 10, 1, ""), "second|"},
		{"only one before it", event(1026, 11, 0, "second") + event(1000, 10, 1, ""), ""},
		{"by the process", event(1000, 12, 2, "") + event(1000, 11, 1, "") + event(1026, 10, 2, "second") + event(1026, 9, 1, "first"), "second|first"},
		{"only one was .NET's", event(1000, 40, 2, "") + event(1026, 38, 2, "second") + event(1000, 11, 1, ""), "second|"},
	} {
		var got []string
		for _, c := range parseCrashes(eventsOf(tc.log)) {
			got = append(got, strings.Join(c.exception, "+"))
		}
		if strings.Join(got, "|") != tc.want {
			t.Errorf("%s: %q, want %q", tc.name, got, tc.want)
		}
	}
}

func TestWindowsCrashes(t *testing.T) {
	const at = "2026-12-24T10:00:04Z"
	cs := parseCrashes(eventsOf(
		winEvent("Application Error", 1000, at, "", "app.exe", "1", "0", "KERNELBASE.dll", "1", "0", "e0434352", "0", "1a0", "1dc74a1b2c3d4e5", `C:\app.exe`, "x", "y") +
			winEvent("Application Hang", 1002, at, "", "slow.exe", "1", "2b8", "1dc74a1b2c3d4e5", "4294967295", `C:\slow.exe`) +
			winEvent(".NET Runtime", 1026, at, "", "Application: app.exe\nCoreCLR Version: 8\nDescription: The process was terminated due to an unhandled exception.\nException Info: System.IO.IOException: no\n   at App.Main()")))
	if len(cs) != 2 {
		t.Fatalf("%+v", cs)
	}
	if e := cs[0].ending(); chainText(e.Chain) != "app.exe (pid 416) crashed with an unhandled .NET exception (0xe0434352), in KERNELBASE.dll" ||
		strings.Join(e.LastOutput, "|") != "System.IO.IOException: no|   at App.Main()" || e.StartedAt.Year() != 2025 {
		t.Errorf("%+v", e)
	}
	if e := cs[1].ending(); chainText(e.Chain) != "slow.exe (pid 696) stopped responding, and was closed" {
		t.Errorf("%+v", e)
	}
	if !filetime(0).IsZero() || filetime(116444736000000000+10_000_000).Unix() != 1 {
		t.Error("filetime")
	}
}

// A number too large for what it stands for is none, not the part that fits.
func TestWindowsNumbers(t *testing.T) {
	for in, want := range map[string]uint32{"%%1053": 1053, "%%-2140995569": 0x8063000f, "%%2153971727": 0x8063000f, "%%4294967295": 1<<32 - 1,
		"%%4294967301": 0, "%%-2147483649": 0, "%%99999999999999999999": 0, "1053": 0} {
		if got, ok := errorOf(in); got != want || ok != (want != 0) {
			t.Errorf("errorOf(%q) = %d, %v, want %d", in, got, ok, want)
		}
	}
	if hexCode("c0000005") != 0xc0000005 || hexCode("0xC0000005") != 0xc0000005 || hexCode("1c0000005") != 0 || hexCode("x") != 0 {
		t.Error("hexCode")
	}
	if hexPID("0x1f4c") != 8012 || hexPID("1a0") != 416 || hexPID("1000001a0") != 0 || hexPID("") != 0 {
		t.Error("hexPID")
	}
}

// The .NET exception that ended a service is told as that of a program is.
func TestServiceException(t *testing.T) {
	const at = "2026-12-24T10:00:04Z"
	crashes := parseCrashes(eventsOf(
		winEvent("Application Error", 1000, at, "", "web.exe", "1", "0", "KERNELBASE.dll", "1", "0", "e0434352", "0", "1a0", "1dc74a1b2c3d4e5", `C:\web.exe`, "x", "y") +
			winEvent(".NET Runtime", 1026, at, "", "Application: web.exe\nException Info: System.IO.IOException: no\n   at Web.Main()")))
	s := winService{name: "WebSvc", display: "Web Service", start: 2, imagePath: `C:\web.exe`, exitCode: errProcessAborted, crashes: crashes,
		events: eventsOf(winEvent(scmProvider, 7034, "2026-12-24T10:00:05Z", "", "Web Service", "1"))}
	if e := s.ending(); e.State != model.EndCrashed || strings.Join(e.LastOutput, "|") != "System.IO.IOException: no|   at Web.Main()" || e.StartedAt.IsZero() {
		t.Errorf("%+v", e)
	}
}

func TestImageProgram(t *testing.T) {
	for in, want := range map[string]string{
		`C:\Ⱥ\x.EXE -k`:                                `C:\Ⱥ\x.EXE`, // whose lower case is longer
		`"C:\Program Files\a b\x.exe" -k`:              `C:\Program Files\a b\x.exe`,
		`C:\Program Files\a b\x.exe -k`:                `C:\Program Files\a b\x.exe`,
		`%SystemRoot%\system32\svchost.exe -k netsvcs`: `%SystemRoot%\system32\svchost.exe`,
		`\SystemRoot\drivers\x.sys arg`:                `\SystemRoot\drivers\x.sys`,
		``:                                             ``,
	} {
		if got := imageProgram(in); got != want {
			t.Errorf("imageProgram(%q) = %q, want %q", in, got, want)
		}
	}
}

// A service hides only the crashes of its own program that its end is about, or
// that were before that.
func TestServiceCoversCrash(t *testing.T) {
	boot := time.Date(2026, 12, 24, 8, 0, 0, 0, time.UTC)
	crash := winCrash{name: "web.exe", path: `C:\Web\web.exe`, at: boot.Add(time.Hour)}
	for _, tc := range []struct {
		name    string
		service winService
		ended   time.Time
		crash   winCrash
		want    bool
	}{
		{"its program", winService{imagePath: `"c:\web\Web.exe" run`}, time.Time{}, crash, true},
		{"before it ended", winService{imagePath: `C:\Web\web.exe`}, boot.Add(2 * time.Hour), crash, true},
		{"after it ended", winService{imagePath: `C:\Web\web.exe`}, boot.Add(30 * time.Minute), crash, false},
		{"never started, so somebody ran it", winService{imagePath: `C:\Web\web.exe`, exitCode: errNeverStarted}, time.Time{}, crash, false},
		{"another program of that name", winService{imagePath: `D:\old\web.exe`}, time.Time{}, crash, false},
		{"a short name of a folder", winService{imagePath: `C:\PROGRA~1\web.exe`}, time.Time{}, crash, true},
		{"another program", winService{imagePath: `C:\Web\worker.exe`}, time.Time{}, crash, false},
		{"what runs anything", winService{imagePath: `C:\node\node.exe app.js`}, time.Time{}, winCrash{name: "node.exe", path: `C:\node\node.exe`, at: crash.at}, false},
	} {
		tc.service.boot = boot
		if got := tc.service.covers(model.Ending{EndedAt: tc.ended}, tc.crash); got != tc.want {
			t.Errorf("%s: %v, want %v", tc.name, got, tc.want)
		}
	}
}
