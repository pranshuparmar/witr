package ending

import (
	"encoding/binary"
	"fmt"
	"strings"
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
			s.crashes = parseCrashes(parseEvents([]byte(winEvent("Application Error", 1000, "2026-12-24T10:00:04Z", "",
				"web.exe", "1.0.0.0", "657b1a2c", "db.dll", "2.0.0.0", "657b1a2d", "c0000005", "0000000000001a2b", "0x1f4c", "0x01dc74a1b2c3d4e5", `C:\Program Files\Web\web.exe`, `C:\db.dll`, "id"))))
		}, winEvent(scmProvider, 7031, at, "", "Web Service", "1", "60000", "1", "Restart the service"), model.EndCrashed,
			"web.exe (pid 8012) crashed with an access violation (0xc0000005), in db.dll"},
		{"asked", nil, winEvent(scmProvider, 7042, at, "S-1-5-21-1", "Web Service", "stop", "0x40030011", "Operating System: Network Connectivity (Planned)", "None"), model.EndStopped,
			`PC\alice asked for it → the Service Control Manager stopped it`},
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
		{"set otherwise last", func(s *winService) { s.start, s.exitCode = 4, errNeverStarted }, winEvent(scmProvider, 7040, at, "S-1-5-21-1", "Web Service", "auto start", "demand start", "WebSvc"), model.EndDisabled,
			"it's disabled"},
	}
	for _, tt := range tests {
		s := base
		if tt.set != nil {
			tt.set(&s)
		}
		s.events = parseEvents([]byte(tt.events))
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
	es := parseEvents(raw)
	if len(es) != 1 || es[0].id != 7034 || es[0].provider != scmProvider || es[0].param(0) != "Überwachung" || es[0].at.Second() != 5 || es[0].param(9) != "" {
		t.Errorf("%+v", es)
	}
	if es[0].at.Location() != time.Local {
		t.Errorf("its time is in %v, not in the local time zone as every other time", es[0].at.Location())
	}
	if es := parseEvents([]byte("<Event><System><EventID>70")); len(es) != 0 {
		t.Errorf("cut off: %+v", es)
	}
}

func TestWindowsCrashes(t *testing.T) {
	const at = "2026-12-24T10:00:04Z"
	cs := parseCrashes(parseEvents([]byte(
		winEvent("Application Error", 1000, at, "", "app.exe", "1", "0", "KERNELBASE.dll", "1", "0", "e0434352", "0", "1a0", "1dc74a1b2c3d4e5", `C:\app.exe`, "x", "y") +
			winEvent("Application Hang", 1002, at, "", "slow.exe", "1", "2b8", "1dc74a1b2c3d4e5", "4294967295", `C:\slow.exe`) +
			winEvent(".NET Runtime", 1026, at, "", "Application: app.exe\nCoreCLR Version: 8\nDescription: The process was terminated due to an unhandled exception.\nException Info: System.IO.IOException: no\n   at App.Main()"))))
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

// The .NET exception that ended a service is told as that of a program is.
func TestServiceException(t *testing.T) {
	const at = "2026-12-24T10:00:04Z"
	crashes := parseCrashes(parseEvents([]byte(
		winEvent("Application Error", 1000, at, "", "web.exe", "1", "0", "KERNELBASE.dll", "1", "0", "e0434352", "0", "1a0", "1dc74a1b2c3d4e5", `C:\web.exe`, "x", "y") +
			winEvent(".NET Runtime", 1026, at, "", "Application: web.exe\nException Info: System.IO.IOException: no\n   at Web.Main()"))))
	s := winService{name: "WebSvc", display: "Web Service", start: 2, imagePath: `C:\web.exe`, exitCode: errProcessAborted, crashes: crashes,
		events: parseEvents([]byte(winEvent(scmProvider, 7034, "2026-12-24T10:00:05Z", "", "Web Service", "1")))}
	if e := s.ending(); e.State != model.EndCrashed || strings.Join(e.LastOutput, "|") != "System.IO.IOException: no|   at Web.Main()" || e.StartedAt.IsZero() {
		t.Errorf("%+v", e)
	}
}

func TestImageProgram(t *testing.T) {
	for in, want := range map[string]string{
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
