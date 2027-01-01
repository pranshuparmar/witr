package launchd

import (
	"bytes"
	"strconv"
	"strings"
	"time"

	"github.com/pranshuparmar/witr/internal/systemzone"
)

// launchd keeps a log of its own, /var/log/com.apple.xpc.launchd/launchd.log,
// that every user may read. It says when and why each job started, how it
// ended, who sent the signal that ended it, and who asked launchd to stop,
// unload or disable it, with that program's own parents:
//
//	2026-12-24 23:10:27.504281 (gui/501/com.example.job [60913]) <Notice>: exited due to SIGKILL | sent by zsh[60905], ran for 2031ms
//	2026-12-24 23:10:41.444213 (gui/501/com.example.job) <Notice>: bootout initiated by: launchctl[60957]<-zsh[60954]

// LogKind is what a log entry witr reads is about.
type LogKind int

const (
	LogSpawned   LogKind = iota + 1 // the job started
	LogExited                       // its process ended
	LogReason                       // the system's own reason for ending it, often all that's logged of the end
	LogStopped                      // somebody asked launchd to signal, stop or unload it
	LogDisabled                     // somebody disabled it
	LogEnabled                      // somebody enabled it
	LogThrottled                    // launchd holds its next start back
	LogRemoved                      // it's no longer loaded
)

// LogEntry is one entry of launchd's log about a job.
type LogEntry struct {
	At     time.Time
	Kind   LogKind
	Domain string // system, gui/501, user/501, pid/893, …
	Label  string
	PID    int

	Program string        // LogSpawned: the program's name
	Because string        // LogSpawned: launchd's reason; LogReason: the system's
	Code    int           // LogExited: the exit code, when Signal is ""; LogReason: the reason's
	Signal  string        // LogExited: SIGKILL, …; LogStopped: the signal asked for
	RanFor  time.Duration // LogExited, LogReason
	By      []LogCaller   // who did it, the program itself first, then its parents
	Unloads bool          // LogStopped: it was unloaded, not only stopped
	Wait    time.Duration // LogThrottled
}

// LogCaller is a process launchd's log names.
type LogCaller struct {
	Name string
	PID  int
}

const logTime = "2006-01-02 15:04:05.000000"

// ParseLog reads the entries witr uses out of launchd's log, in order. Times
// are in the system's time zone.
func ParseLog(data []byte) []LogEntry {
	var out []LogEntry
	for len(data) > 0 {
		line := data
		if i := bytes.IndexByte(data, '\n'); i >= 0 {
			line, data = data[:i], data[i+1:]
		} else {
			data = nil
		}
		if e, ok := parseLogLine(line); ok {
			out = append(out, e)
		}
	}
	return out
}

// logMarks are the words that tell the lines worth parsing, of which there is
// about one in fifteen.
var logMarks = [][]byte{
	[]byte("Successfully spawned "), []byte("exited "), []byte("caller = "), []byte("initiated by"),
	[]byte("deferred by "), []byte("removing service: "),
}

func parseLogLine(line []byte) (LogEntry, bool) {
	if len(line) < len(logTime)+4 || line[len(logTime)] != ' ' {
		return LogEntry{}, false
	}
	marked := false
	for _, m := range logMarks {
		if bytes.Contains(line, m) {
			marked = true
			break
		}
	}
	if !marked {
		return LogEntry{}, false
	}
	at, err := systemzone.Parse(logTime, string(line[:len(logTime)]))
	if err != nil {
		return LogEntry{}, false
	}
	rest, ok := strings.CutPrefix(string(line[len(logTime)+1:]), "(")
	if !ok {
		return LogEntry{}, false
	}
	subject, text, ok := strings.Cut(rest, ") <")
	if !ok {
		return LogEntry{}, false
	}
	if _, text, ok = strings.Cut(text, ">: "); !ok {
		return LogEntry{}, false
	}
	e := LogEntry{At: at}
	if name, pid, ok := cutBracketed(subject); ok {
		subject, e.PID = strings.TrimSuffix(name, " "), pid
	}
	e.Domain, e.Label = splitSubject(subject)
	return e, e.read(text)
}

// read takes an entry's text, and reports whether witr uses it.
func (e *LogEntry) read(text string) bool {
	switch {
	case e.Label == "":
		return e.readDomain(text)
	case strings.HasPrefix(text, "Successfully spawned "):
		prog, because, ok := strings.Cut(strings.TrimPrefix(text, "Successfully spawned "), " because ")
		name, pid, named := cutBracketed(prog)
		if !ok || !named {
			return false
		}
		e.Kind, e.Program, e.PID, e.Because = LogSpawned, name, pid, because
	case strings.HasPrefix(text, "exited due to "):
		how, ran, ok := cutLast(strings.TrimPrefix(text, "exited due to "), ", ran for ")
		if !ok {
			return false
		}
		if ms, err := strconv.Atoi(strings.TrimSuffix(ran, "ms")); err == nil {
			e.RanFor = time.Duration(ms) * time.Millisecond
		}
		e.Kind = LogExited
		if code, ok := strings.CutPrefix(how, "exit("); ok {
			n, err := strconv.Atoi(strings.TrimSuffix(code, ")"))
			e.Code = n
			return err == nil
		}
		sig, by, _ := strings.Cut(how, " | sent by ")
		if e.Signal = signalName(sig); e.Signal == "" {
			return false
		}
		// "launchd[1] during teardown of process-scoped services after host exited"
		by, why, _ := strings.Cut(by, " during ")
		e.Because = why
		e.By = callers(by)
	case strings.HasPrefix(text, "exited with exit reason "):
		what, why, ok := strings.Cut(text, ") - ")
		if !ok {
			return false
		}
		if w, ran, ok := cutLast(why, ", ran for "); ok { // not when the reason has several lines
			if ms, err := strconv.Atoi(strings.TrimSuffix(ran, "ms")); err == nil {
				why, e.RanFor = w, time.Duration(ms)*time.Millisecond
			}
		}
		if _, code, ok := strings.Cut(what, " code: 0x"); ok { // "(namespace: 1 code: 0x7"
			n, _ := strconv.ParseUint(code, 16, 31)
			e.Code = int(n)
		}
		e.Kind, e.Because = LogReason, why
	case strings.HasPrefix(text, "service spawn deferred by "):
		n, _, _ := strings.Cut(strings.TrimPrefix(text, "service spawn deferred by "), " ")
		secs, err := strconv.Atoi(n)
		e.Kind, e.Wait = LogThrottled, time.Duration(secs)*time.Second
		return err == nil
	default:
		return e.readRequest(text)
	}
	return true
}

// readRequest takes the entry of a request to stop the job:
//
//	signal service: caller = launchctl[1]<-zsh[2], value = 0xf
//	legacy-stop service: caller = …, value = 0x0
//	booting out service: caller = …, value = 0x0
//	caller removing service: caller = launchctl[1]
//	bootout initiated by: launchctl[1]<-zsh[2]
func (e *LogEntry) readRequest(text string) bool {
	what, by, ok := strings.Cut(text, "caller = ")
	if !ok {
		what, by, ok = strings.Cut(text, "initiated by: ")
	}
	if !ok {
		return false
	}
	by, value, _ := cutLast(by, ", value = ")
	switch what {
	case "signal service: ":
		n, err := strconv.ParseUint(strings.TrimPrefix(value, "0x"), 16, 8)
		if err != nil {
			return false
		}
		e.Signal = signalNumber(int(n))
	case "legacy-stop service: ":
	case "booting out service: ", "caller removing service: ", "bootout ":
		e.Unloads = true
	default:
		return false
	}
	e.Kind, e.By = LogStopped, callers(by)
	return len(e.By) > 0
}

// readDomain takes an entry about a domain that names one of its jobs:
//
//	removing service: com.example.job
//	Setting service com.example.job to disabled (initiated by launchctl[1]<-zsh[2])
func (e *LogEntry) readDomain(text string) bool {
	if label, ok := strings.CutPrefix(text, "removing service: "); ok {
		e.Kind, e.Label, e.PID = LogRemoved, label, 0
		return label != ""
	}
	rest, ok := strings.CutPrefix(text, "Setting service ")
	if !ok {
		return false
	}
	rest, by, ok := cutLast(rest, " (initiated by ")
	if !ok {
		return false
	}
	label, state, ok := cutLast(rest, " to ")
	switch {
	case !ok:
		return false
	case state == "disabled":
		e.Kind = LogDisabled
	case state == "enabled":
		e.Kind = LogEnabled
	default:
		return false
	}
	e.Label, e.PID, e.By = label, 0, callers(strings.TrimSuffix(by, ")"))
	return true
}

// exit is the end that e, a LogReason, tells of: launchd has no other entry of
// it. Its Because is only the kind of the reason, OS_REASON_DYLD.
func (e *LogEntry) exit() *LogEntry {
	x := *e
	x.Because, _, _ = strings.Cut(e.Because, " ")
	x.Code, x.Signal = 0, reasonSignal(x.Because)
	return &x
}

// reasonSignal is the signal with which the system ends a process for a kind
// of reason: what the process's own libraries give up over is an abort.
func reasonSignal(kind string) string {
	switch kind {
	case "OS_REASON_DYLD", "OS_REASON_LIBXPC", "OS_REASON_OBJC", "OS_REASON_FOUNDATION":
		return "SIGABRT"
	}
	return "SIGKILL"
}

// callers reads "launchctl[60956]<-zsh[60954]", a process and its parents.
func callers(s string) []LogCaller {
	var out []LogCaller
	for part := range strings.SplitSeq(s, "<-") {
		name, pid, ok := cutBracketed(strings.TrimSpace(part))
		if !ok {
			break
		}
		out = append(out, LogCaller{Name: name, PID: pid})
	}
	return out
}

// cutBracketed splits "zsh[60905]" into the name and the PID.
func cutBracketed(s string) (name string, pid int, ok bool) {
	i := strings.LastIndexByte(s, '[')
	if i < 0 || !strings.HasSuffix(s, "]") {
		return "", 0, false
	}
	pid, err := strconv.Atoi(s[i+1 : len(s)-1])
	return s[:i], pid, err == nil
}

func cutLast(s, sep string) (before, after string, ok bool) {
	i := strings.LastIndex(s, sep)
	if i < 0 {
		return s, "", false
	}
	return s[:i], s[i+len(sep):], true
}

// splitSubject splits a log entry's subject into its domain and the job's
// label, "" for an entry about the domain itself.
func splitSubject(s string) (domain, label string) {
	first, rest, ok := strings.Cut(s, "/")
	if !ok {
		return first, ""
	}
	switch first {
	case "system":
		return first, rest
	case "gui", "user", "login", "session", "pid":
		id, label, _ := strings.Cut(rest, "/")
		return first + "/" + id, label
	}
	return s, ""
}

// signalName is the signal a log entry names: "SIGKILL", or by number for
// one without a name.
func signalName(s string) string {
	if strings.HasPrefix(s, "SIG") && !strings.ContainsAny(s, " |") {
		return s
	}
	return ""
}

// darwinSignals are macOS's (and FreeBSD's) signals by number.
var darwinSignals = [...]string{1: "HUP", 2: "INT", 3: "QUIT", 4: "ILL", 5: "TRAP", 6: "ABRT", 7: "EMT", 8: "FPE",
	9: "KILL", 10: "BUS", 11: "SEGV", 12: "SYS", 13: "PIPE", 14: "ALRM", 15: "TERM", 16: "URG", 17: "STOP",
	18: "TSTP", 19: "CONT", 20: "CHLD", 21: "TTIN", 22: "TTOU", 23: "IO", 24: "XCPU", 25: "XFSZ", 26: "VTALRM",
	27: "PROF", 28: "WINCH", 29: "INFO", 30: "USR1", 31: "USR2"}

func signalNumber(n int) string {
	if n > 0 && n < len(darwinSignals) {
		return "SIG" + darwinSignals[n]
	}
	return "signal " + strconv.Itoa(n)
}
