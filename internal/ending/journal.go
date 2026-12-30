package ending

import (
	"bytes"
	"encoding/json"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/pranshuparmar/witr/internal/systemzone"
)

// entry is a journal entry, as `journalctl -o json` writes it. The fields
// that start with an underscore are the journal's own, which the program that
// logged can't set.
type entry struct {
	at      time.Time
	message string
	id      string // MESSAGE_ID, what kind of message it is
	fields  map[string]string
}

func (e entry) get(field string) string { return e.fields[field] }

func (e entry) pid() int { return atoi(e.get("_PID")) }

func atoi(s string) int {
	n, _ := strconv.Atoi(s)
	return n
}

// The kinds of messages systemd logs about a unit (its message catalog).
const (
	msgStarted  = "39f53479d3a045ac8e11786248231fbf"
	msgNoStart  = "be02cf6855d2428ba40df7e9d022f03d"
	msgStopping = "de5b426a63be47a7b6ac3eaac82e2f6f"
	msgStopped  = "9d1aaa27d60140bd96365438aad20286"
	msgExit     = "98e322203f7a4ed290d09fe03c09fe15"
	msgFailure  = "d9b373ed55a64feb8242e02dbe79a49c"
	msgSuccess  = "7ad2d189f7e94e70a38c781354912448"
	msgRestart  = "5eb03494b6584870a536b337290809b3"
	msgSkipped  = "0e4284a0caca4bfc81c0bb6786972673"
	msgOOM      = "fe6faa94e7774663a0da52717891d8ef"
	msgCoredump = "fc2e22bc6ee647b6b90729ab34a250b1"
	msgOOMD     = "d989611b15e44c9dbf31e3c81256e4ed"
)

// journalFields are the fields witr reads.
var journalFields = []string{
	"MESSAGE", "MESSAGE_ID", "PRIORITY", "_PID", "_UID", "_COMM", "_EXE", "_CMDLINE", "_TRANSPORT", "_BOOT_ID",
	"_AUDIT_LOGINUID", "_SYSTEMD_UNIT", "_SYSTEMD_USER_UNIT", "_SYSTEMD_INVOCATION_ID", "INVOCATION_ID", "USER_INVOCATION_ID",
	"UNIT", "USER_UNIT", "JOB_TYPE", "JOB_RESULT", "EXIT_CODE", "EXIT_STATUS", "UNIT_RESULT", "N_RESTARTS", "COMMAND",
	"COREDUMP_PID", "COREDUMP_COMM", "COREDUMP_EXE", "COREDUMP_CMDLINE", "COREDUMP_SIGNAL", "COREDUMP_SIGNAL_NAME",
	"COREDUMP_UNIT", "COREDUMP_USER_UNIT", "COREDUMP_UID", "COREDUMP_TIMESTAMP",
}

// parseJournal reads entries, one JSON object a line, oldest first.
func parseJournal(data []byte) []entry {
	var out []entry
	for line := range bytes.Lines(data) {
		var raw map[string]any
		if json.Unmarshal(line, &raw) != nil {
			continue
		}
		e := entry{fields: make(map[string]string, len(raw))}
		for k, v := range raw {
			e.fields[k] = journalText(v)
		}
		e.message, e.id = e.fields["MESSAGE"], e.fields["MESSAGE_ID"]
		// When it was logged, which a program can't choose.
		if usec, err := strconv.ParseInt(e.fields["__REALTIME_TIMESTAMP"], 10, 64); err == nil {
			e.at = time.UnixMicro(usec)
		}
		out = append(out, e)
	}
	return out
}

// journalText is a field's value: text, or for one that isn't UTF-8 or holds
// control characters a list of bytes. One that was logged several times is a
// list of values, of which the first counts.
func journalText(v any) string {
	switch v := v.(type) {
	case string:
		return v
	case []any:
		b := make([]byte, 0, len(v))
		for _, x := range v {
			switch x := x.(type) {
			case float64:
				b = append(b, byte(x))
			default:
				return journalText(x)
			}
		}
		return string(b)
	}
	return ""
}

// oomKill is a process the kernel killed for lack of memory.
type oomKill struct {
	pid   int
	name  string
	rss   int64  // the memory it had, in bytes
	limit string // the cgroup whose limit was reached, "" when the machine ran out
	group string // the cgroup it was in
	uid   string
	at    time.Time
}

var (
	oomKilled = regexp.MustCompile(`(?i)out of memory(?: \(oom_kill_allocating_task\))?: Killed process (\d+) \((.*?)\)(?:,? (?:total-vm:|UID)|$)`)
	oomRSS    = regexp.MustCompile(`anon-rss:(\d+)kB`)
	oomUID    = regexp.MustCompile(`UID:(\d+)`)
	oomTask   = regexp.MustCompile(`^oom-kill:constraint=(\w+),.*?(?:oom_memcg=(.*?),)?task_memcg=(.*?),task=(.*),pid=(\d+),uid=(\d+)$`)
)

// parseOOMKills finds the processes the kernel's messages say it killed for
// lack of memory. A line before each names the cgroup the process was in.
func parseOOMKills(entries []entry) []oomKill {
	var out []oomKill
	var limit, group string
	about := 0
	for _, e := range entries {
		if m := oomTask.FindStringSubmatch(e.message); m != nil {
			about, group, limit = atoi(m[5]), m[3], ""
			if m[1] == "CONSTRAINT_MEMCG" {
				limit = m[2]
			}
			continue
		}
		m := oomKilled.FindStringSubmatch(e.message)
		if m == nil {
			continue
		}
		k := oomKill{pid: atoi(m[1]), name: m[2], at: e.at}
		if r := oomRSS.FindStringSubmatch(e.message); r != nil {
			kb, _ := strconv.ParseInt(r[1], 10, 64)
			k.rss = kb << 10
		}
		if u := oomUID.FindStringSubmatch(e.message); u != nil {
			k.uid = u[1]
		}
		if about == k.pid {
			k.limit, k.group = limit, group
		}
		out = append(out, k)
	}
	return out
}

// fault is a process that a fault of its own ended.
type fault struct {
	pid             int
	name, exe       string
	cmdline         string
	signal          string
	unit, uid       string
	group           string // the cgroup it was in, where that is on record
	started, at     time.Time
	detail, report  string
	fromCoredumpctl bool // `coredumpctl` has it
}

var (
	segfault = regexp.MustCompile(`^(.+)\[(\d+)\]: segfault at ([0-9a-f]+) ip .*? error \d+(?: in (\S+?)\[)?`)
	trap     = regexp.MustCompile(`^traps: (.+)\[(\d+)\] (trap )?([a-z ]+?)(?: ip:|,)`)
)

// parseFaults finds the crashes the kernel's messages tell of (x86 kernels
// log each; ARM ones need a setting).
func parseFaults(entries []entry) []fault {
	var out []fault
	for _, e := range entries {
		if m := segfault.FindStringSubmatch(e.message); m != nil {
			f := fault{name: m[1], pid: atoi(m[2]), signal: "SIGSEGV", at: e.at}
			if strings.Trim(m[3], "0") == "" {
				f.detail = "it used a null pointer"
			} else {
				f.detail = "it used memory it may not, at 0x" + m[3]
			}
			if m[4] != "" {
				f.detail += ", in " + m[4]
			}
			out = append(out, f)
			continue
		}
		if m := trap.FindStringSubmatch(e.message); m != nil {
			f := fault{name: m[1], pid: atoi(m[2]), at: e.at, detail: m[4]}
			switch m[4] {
			case "invalid opcode":
				f.signal, f.detail = "SIGILL", "it ran an instruction this processor doesn't have"
			case "divide error":
				f.signal, f.detail = "SIGFPE", "it divided by zero"
			case "general protection fault", "general protection":
				f.signal = "SIGSEGV"
			case "int3":
				f.signal, f.detail = "SIGTRAP", ""
			}
			out = append(out, f)
		}
	}
	return out
}

// parseCoredumps reads what systemd-coredump logs of each crash it handles.
// Only its own entries count: anyone may log one with its message ID.
func parseCoredumps(entries []entry) []fault {
	var out []fault
	for _, e := range entries {
		if e.id != msgCoredump || !strings.HasPrefix(e.get("_SYSTEMD_UNIT"), "systemd-coredump") {
			continue
		}
		f := fault{pid: atoi(e.get("COREDUMP_PID")), name: e.get("COREDUMP_COMM"), exe: e.get("COREDUMP_EXE"),
			cmdline: e.get("COREDUMP_CMDLINE"), signal: e.get("COREDUMP_SIGNAL_NAME"), uid: e.get("COREDUMP_UID"),
			unit: e.get("COREDUMP_UNIT"), group: e.get("COREDUMP_CGROUP"), at: e.at, fromCoredumpctl: true}
		if f.signal == "" {
			f.signal = signalOf(atoi(e.get("COREDUMP_SIGNAL")))
		}
		if u := e.get("COREDUMP_USER_UNIT"); u != "" {
			f.unit = u
		}
		if usec, err := strconv.ParseInt(e.get("COREDUMP_TIMESTAMP"), 10, 64); err == nil {
			f.at = time.UnixMicro(usec)
		}
		if f.pid > 0 {
			out = append(out, f)
		}
	}
	return out
}

// parseApport reads one of Ubuntu's crash reports, /var/crash/*.crash. Its
// long values (the core dump) come later, and aren't needed.
func parseApport(data []byte) (fault, bool) {
	f := fault{}
	kind := ""
	for line := range bytes.Lines(data) {
		k, v, ok := strings.Cut(strings.TrimRight(string(line), "\n"), ": ")
		if !ok || k == "" || k[0] == ' ' {
			continue
		}
		switch k {
		case "ProblemType":
			kind = v
		case "Date":
			f.at, _ = systemzone.Parse("Mon Jan _2 15:04:05 2006", v)
		case "ExecutablePath":
			f.exe, f.name = v, baseName(v)
		case "ProcCmdline":
			f.cmdline = v
		case "Signal":
			f.signal = signalOf(atoi(v))
		}
	}
	return f, kind == "Crash" && f.exe != "" && f.signal != ""
}

var apportLine = regexp.MustCompile(`\(pid \d+\) (\d{4}-\d\d-\d\d \d\d:\d\d:\d\d),\d+: called for (?:global )?pid (\d+), signal (\d+)`)

// parseApportLog reads the crashes Apport logs, with their PIDs, which its
// reports leave out: a line for the call, then one with the program.
func parseApportLog(data []byte) []fault {
	var out []fault
	for line := range bytes.Lines(data) {
		l := string(line)
		if m := apportLine.FindStringSubmatch(l); m != nil {
			at, _ := systemzone.Parse("2006-01-02 15:04:05", m[1])
			out = append(out, fault{at: at, pid: atoi(m[2]), signal: signalOf(atoi(m[3]))})
			continue
		}
		if _, rest, ok := strings.Cut(l, ": executable: "); ok && len(out) > 0 && out[len(out)-1].exe == "" {
			exe, cmd, _ := strings.Cut(strings.TrimSpace(rest), ` (command line "`)
			f := &out[len(out)-1]
			f.exe, f.name = exe, baseName(exe)
			f.cmdline = strings.ReplaceAll(strings.TrimSuffix(cmd, `")`), `\ `, " ")
		}
	}
	return out
}

// request is somebody's command that acted on a service, from sudo's log or
// polkit's.
type request struct {
	at      time.Time
	user    string
	command string // the program and what it did, without its other arguments
	verb    string // stop, restart, disable, mask, kill, …
}

// serviceVerbs are the commands that end a service or keep it from starting.
var serviceVerbs = map[string]bool{
	"stop": true, "restart": true, "try-restart": true, "disable": true, "mask": true, "kill": true,
	"onestop": true, "forcestop": true, "onerestart": true, "forcerestart": true, "isolate": true, "down": true,
}

// startVerbs are the commands that start a service, whether or not they stop
// it first.
var startVerbs = map[string]bool{
	"start": true, "onestart": true, "forcestart": true, "faststart": true, "quietstart": true,
	"restart": true, "try-restart": true, "onerestart": true, "forcerestart": true,
}

// parseRequest reads the command a user ran as root, when it is one that acts
// on the service, or the process of it, that x names: `systemctl stop nginx`,
// `service nginx stop`, `kill -9 812`. Its other arguments are left out, as
// they may be anything.
func parseRequest(command string, x subject) (cmd, verb string, ok bool) {
	words := strings.Fields(command)
	if len(words) < 2 {
		return "", "", false
	}
	prog, args := baseName(words[0]), words[1:]
	bare := strings.TrimSuffix(x.service, ".service")
	acts := func(verb string) bool { return serviceVerbs[verb] || x.starts && startVerbs[verb] }
	named := func(w string) bool {
		return x.service != "" && (w == x.service || strings.TrimSuffix(w, ".service") == bare)
	}
	switch prog {
	case "systemctl":
		name := ""
		for _, w := range args {
			switch {
			case strings.HasPrefix(w, "-"):
			case verb == "":
				verb = w
			case named(w):
				name = w
			}
		}
		if name == "" || !acts(verb) {
			return "", "", false
		}
		return prog + " " + verb + " " + name, verb, true
	case "service", "rc-service", "invoke-rc.d":
		if len(args) < 2 || !named(args[0]) || !acts(args[1]) {
			return "", "", false
		}
		return prog + " " + args[0] + " " + args[1], args[1], true
	case "kill", "pkill", "killall":
		signal := ""
		for i, w := range args {
			switch {
			case strings.HasPrefix(w, "-"):
				name := w
				if (w == "-s" || w == "--signal") && i+1 < len(args) {
					name = "-" + args[i+1]
				}
				if killSignal.MatchString(name) {
					signal = name + " "
				}
				if !endsProcess(name[1:]) {
					return "", "", false
				}
			case prog == "kill" && w == itoa(x.pid) && x.pid > 0,
				prog != "kill" && x.program != "" && w == x.program:
				return prog + " " + signal + w, "kill", true
			}
		}
	}
	return "", "", false
}

var killSignal = regexp.MustCompile(`^-(?:\d{1,2}|(?:SIG)?[A-Z][A-Z0-9]{1,6})$`)

// endsProcess reports whether an option of kill leaves it a signal that ends a
// program, by its name or number: "HUP" and "USR1" ask most services only to
// read their settings again, and "0" and "CONT" do nothing of the kind.
func endsProcess(signal string) bool {
	switch strings.TrimPrefix(signal, "SIG") {
	case "0", "1", "HUP", "USR1", "USR2", "CONT", "STOP", "TSTP", "WINCH", "CHLD", "URG", "INFO", "l", "L":
		return false
	}
	return true
}

// subject is what a request may name.
type subject struct {
	service, program string
	pid              int
	// starts asks for the requests to start it too.
	starts bool
}

// parseSudo reads a line of sudo's log: "alice : TTY=pts/0 ; PWD=/home/alice ;
// USER=root ; COMMAND=/usr/bin/systemctl stop nginx".
func parseSudo(message string) (user, command string, ok bool) {
	user, rest, ok := strings.Cut(strings.TrimSpace(message), " : ")
	if !ok || strings.ContainsAny(user, " \t") || !sudoField.MatchString(rest) {
		return "", "", false
	}
	_, command, ok = strings.Cut(rest, "COMMAND=")
	return user, command, ok
}

// sudoField is how a line about a command that sudo ran goes on. One it
// refused gives the reason first: "user NOT in sudoers ; TTY=…".
var sudoField = regexp.MustCompile(`^[A-Z]+=`)

var polkitGrant = regexp.MustCompile(`successfully authenticated as .* authorization for action org\.freedesktop\.systemd1\.manage-units? .*\[(.*)\] \(owned by unix-user:([^)]+)\)$`)

// parsePolkit reads polkit's line about a user it let manage a unit.
func parsePolkit(message string) (user, command string, ok bool) {
	m := polkitGrant.FindStringSubmatch(message)
	if m == nil {
		return "", "", false
	}
	return m[2], m[1], true
}

// lastRequest finds the request about x made last, within a few seconds
// before at.
func lastRequest(entries []entry, x subject, at time.Time) *request {
	var last *request
	for _, e := range entries {
		if d := at.Sub(e.at); d < -time.Second || d > 10*time.Second {
			continue
		}
		user, command, ok := "", "", false
		how := ""
		switch {
		case e.get("_COMM") == "sudo" && systemProgram(e.get("_EXE"), "sudo"):
			user, command, ok = parseSudo(e.message)
			how = "sudo "
		case e.get("_SYSTEMD_UNIT") == "polkit.service":
			user, command, ok = parsePolkit(e.message)
		}
		if !ok {
			continue
		}
		if cmd, verb, ok := parseRequest(command, x); ok {
			last = &request{at: e.at, user: user, command: how + cmd, verb: verb}
		}
	}
	return last
}

// systemProgram reports whether exe is the system's own copy of name, not a
// user's program that calls itself the same.
func systemProgram(exe, name string) bool {
	switch exe {
	case "", "/usr/bin/" + name, "/bin/" + name, "/usr/bin/" + name + "-rs", "/usr/lib/cargo/bin/" + name:
		return exe != ""
	}
	return strings.HasPrefix(exe, "/nix/store/") && strings.HasSuffix(exe, "/bin/"+name)
}

// parseKmsg reads a record of the kernel's message buffer: "6,339,5140900,-;
// NET: Registered …", the time in microseconds after started.
func parseKmsg(record string, started time.Time) (entry, bool) {
	head, message, ok := strings.Cut(record, ";")
	f := strings.Split(head, ",")
	if !ok || len(f) < 3 {
		return entry{}, false
	}
	usec, err := strconv.ParseInt(f[2], 10, 64)
	prio := atoi(f[0])
	if err != nil || prio>>3 != 0 {
		return entry{}, false // not the kernel's own: programs can write here too
	}
	message, _, _ = strings.Cut(message, "\n")
	return entry{at: started.Add(time.Duration(usec) * time.Microsecond), message: message, fields: map[string]string{}}, true
}

// mergeFaults puts what several places have on the same crashes together,
// oldest first: the later lists know more of a crash than the earlier.
func mergeFaults(lists ...[]fault) []fault {
	var out []fault
	known := map[int][]int{} // by PID, where in out
	for _, l := range lists {
		for _, f := range l {
			i := -1
			for _, j := range known[f.pid] {
				if d := out[j].at.Sub(f.at); f.pid > 0 && -time.Minute < d && d < time.Minute {
					i = j
				}
			}
			if i < 0 {
				if f.pid > 0 {
					known[f.pid] = append(known[f.pid], len(out))
				}
				out = append(out, f)
				continue
			}
			if f.detail == "" {
				f.detail = out[i].detail
			}
			if f.report == "" {
				f.report = out[i].report
			}
			out[i] = f
		}
	}
	slices.SortStableFunc(out, func(a, b fault) int { return a.at.Compare(b.at) })
	return out
}
