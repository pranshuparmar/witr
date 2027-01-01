package ending

import (
	"net"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"
)

// outputLines is how many lines of a program's last output an ending has,
// and outputWidth how long each may be.
const (
	outputLines = 20
	outputWidth = 500
)

// outputRead is how many of a program's last lines are read, to find what it
// said went wrong above a long trace.
const outputRead = 200

// lastOutput is the last of lines as an ending keeps them: blank ones left
// out, each cut to a readable length. Where none of them says what went wrong
// and an earlier one does, above a long trace, that one comes first, and gap
// reports that lines between them were left out.
func lastOutput(lines []string) (kept []string, gap bool) {
	for _, l := range lines {
		l = strings.TrimRight(l, " \t\r\n")
		if strings.TrimSpace(l) == "" {
			continue
		}
		if len(l) > outputWidth {
			cut := outputWidth
			for cut > 0 && !utf8.RuneStart(l[cut]) {
				cut--
			}
			l = l[:cut] + "…"
		}
		kept = append(kept, l)
	}
	if len(kept) <= outputLines {
		return kept, false
	}
	above, tail := kept[:len(kept)-outputLines], kept[len(kept)-outputLines:]
	if slices.ContainsFunc(tail, complains) {
		return tail, false
	}
	for _, says := range []func(string) bool{telling, complains} {
		for _, l := range slices.Backward(above) {
			if says(l) {
				return append([]string{l}, tail[1:]...), true
			}
		}
	}
	return tail, false
}

// trouble is a pattern for lines that say that something went wrong. Most lines
// of most output don't, and a quick look at their words tells so in a small part
// of the pattern's time.
type trouble struct{ *regexp.Regexp }

// MatchString reports whether the pattern matches l.
func (t trouble) MatchString(l string) bool { return mayComplain(l) && t.Regexp.MatchString(l) }

// troubles are in every line that a trouble pattern matches, in small letters: a
// new word in one of those needs its own here, unless one of these is part of it.
var troubles = []string{
	"emerg", "alert", "crit", "err", "fatal", "panic", "exception", "fail", "cannot", "can't", "could", "unable",
	"denied", "refused", "invalid", "unknown", "missing", "no such", "not found", "in use", "out of memory", "abort",
	"unexpected", "undefined", "segmentation", "eaddrinuse", "eacces", "enoent", "uncaught",
	"already allocated", "only one usage", "running on port",
}

// mayComplain reports whether l has a word of troubles.
func mayComplain(l string) bool {
	for i := range len(l) {
		if l[i] >= utf8.RuneSelf {
			return true // a pattern takes some other letters for its own, such as ſ for s
		}
	}
	l = strings.ToLower(l)
	return slices.ContainsFunc(troubles, func(t string) bool { return strings.Contains(l, t) })
}

// complaint matches a line that says what went wrong, as programs write it.
var complaint = trouble{regexp.MustCompile(`(?i)\b(?:emerg|alert|crit(?:ical)?|err(?:or)?|errno|fatal|panic|exception|fail(?:ed|ure)?|cannot|can't|could ?n[o']t|unable|denied|refused|invalid|unknown|missing|no such|not found|in use|out of memory|abort(?:ed|ing)?|unexpected|undefined|segmentation)\b|[A-Za-z]Error\b|Exception\b|EADDRINUSE|EACCES|ENOENT`)}

// gist matches the first line of an error that a dump of the program's state
// follows, so the lines after it say less: Go's panics, Node's and Java's
// exceptions.
var gist = trouble{regexp.MustCompile(`^(?:panic: |fatal error: |Exception in thread |Uncaught |[A-Za-z.]*Error: |thread '.*' panicked at )`)}

// telling reports whether a line says the most of all: an error that a dump
// follows, or that the port is taken.
func telling(l string) bool { return gist.MatchString(l) || inUse.MatchString(l) }

// traced matches a line of a trace or a dump, which is indented in most
// languages; Go's and Node's have others. A word such as "error" in it is part
// of a name.
var traced = regexp.MustCompile(`^(?:\s|goroutine \d+ |created by |Emitted '|[\w./*()\[\]·-]+\(.*\)$)`)

// complains reports whether a line says what went wrong.
func complains(l string) bool {
	return telling(l) || complaint.MatchString(l) && !traced.MatchString(l)
}

// isTrace reports whether lines are a trace, for the most part.
func isTrace(lines []string) bool {
	n := 0
	for _, l := range lines {
		if traced.MatchString(l) {
			n++
		}
	}
	return n > 0 && 2*n >= len(lines)
}

// KeyLines picks the lines of a program's last output to show when there's
// room for only n: the last ones, unless none of them says what went wrong
// and an earlier one does. That one comes first then, and skipped reports
// that lines between them were left out.
func KeyLines(lines []string, n int) (key []string, skipped bool) {
	if len(lines) <= n {
		return lines, false
	}
	tail := lines[len(lines)-n:]
	for i := len(lines) - 1; i >= 0; i-- {
		if telling(lines[i]) {
			if i >= len(lines)-n {
				return tail, false
			}
			return append([]string{lines[i]}, tail[1:]...), true
		}
	}
	for _, says := range []func(string) bool{complains, complaint.MatchString} {
		if slices.ContainsFunc(tail, says) {
			return tail, false
		}
		for i := len(lines) - n - 1; i >= 0; i-- {
			if says(lines[i]) {
				return append([]string{lines[i]}, tail[1:]...), true
			}
		}
	}
	return tail, false
}

// inUse matches the ways a program says that its port is taken: the C
// library's EADDRINUSE on each system, Windows' WSAEADDRINUSE, and the own
// words of Docker, Java servers, certbot, Flask, PostgreSQL and MySQL.
var inUse = trouble{regexp.MustCompile(`(?i)address (?:is )?already in use|EADDRINUSE|port is already allocated|port \d+ (?:because it )?(?:was|is) (?:already )?in use|only one usage of each socket address|another postmaster already running on port|another mysqld server running on port`)}

// goesOn matches a line about a taken port whose program tries another one.
var goesOn = regexp.MustCompile(`(?i)\btrying\b|\busing (?:available |another |port )|\binstead\b`)

var (
	clock  = regexp.MustCompile(`\d{1,2}:\d{2}:\d{2}(?:[.,]\d+)?(?:Z|[+-]\d{2}:?\d{2})?`)
	colors = regexp.MustCompile(`\x1b\[[0-9;]*m`)
	// places are what can have a port in a line: "port 3000", Python's
	// ('127.0.0.1', 8000), [::1]:8080, and words that end in a colon and a number.
	places = regexp.MustCompile(`(?i)\bport["']?[ =:]+["']?(\d{1,5})\b|\(['"][^'"]*['"], ?(\d{1,5})\b|\[[0-9a-f:.]*(?:%\w+)?\]:(\d{1,5})\b|([\w.*:-]*):(\d{1,5})\b`)
	// addressed is what comes before an address, so that a word there is a host,
	// and a file's name isn't one.
	addressed = regexp.MustCompile(`(?i)(?:\b(?:tcp|udp|https?)[46]?[ :]|\b(?:listen|listening|bind|binding|address|addr|host|on|to)["']?[ =:]+["']?|//)$`)
	scheme    = regexp.MustCompile(`(?i)^(?:tcp|udp|https?)[46]?:`)
)

// codeFiles are the endings of source files' names: main.go:23 and app.py:45 are
// where in its source a program says that it logs a line, or that an error is
// from.
var codeFiles = map[string]bool{
	"go": true, "py": true, "js": true, "mjs": true, "cjs": true, "ts": true, "mts": true, "cts": true, "jsx": true, "tsx": true, "rb": true, "rs": true,
	"java": true, "kt": true, "scala": true, "c": true, "cc": true, "cpp": true, "cxx": true, "h": true, "hpp": true, "cs": true, "fs": true, "vb": true,
	"php": true, "pl": true, "pm": true, "lua": true, "sh": true, "ex": true, "exs": true, "erl": true, "hs": true, "swift": true, "m": true, "mm": true, "zig": true, "nim": true, "cr": true, "dart": true, "clj": true,
}

// isHost reports whether host, what a line has before a colon and a number, is
// something that listens on a port, by what comes before it.
func isHost(host, before string) bool {
	known := addressed.MatchString(before)
	if m := scheme.FindString(host); m != "" {
		host, known = host[len(m):], true
	}
	switch {
	case host == "":
		// ":8080", but not what follows a name: "level":50.
		end := len(before) - 1
		return end < 0 || !strings.ContainsRune(`"')]}`, rune(before[end])) || end > 0 && strings.ContainsRune(` =:([{`, rune(before[end-1])) || end == 0
	case host == "*" || net.ParseIP(host) != nil:
		return true
	case strings.Contains(host, ":") || strings.Trim(host, "0123456789") == "":
		return false
	case codeFiles[strings.ToLower(host[strings.LastIndexByte(host, '.')+1:])] && strings.Contains(host, "."):
		return known
	}
	return known || strings.Contains(host, ".") || strings.EqualFold(host, "localhost")
}

// portIn is the port that a line says is taken: the closest one before the words
// that say so, else the first after them; 0 when it names none.
func portIn(l string) int {
	l = clock.ReplaceAllString(colors.ReplaceAllString(l, ""), "")
	said := inUse.FindStringIndex(l)
	if said == nil {
		return 0
	}
	port := 0
	for _, m := range places.FindAllStringSubmatchIndex(l, -1) {
		if m[8] >= 0 && !isHost(l[m[8]:m[9]], l[:m[0]]) {
			continue
		}
		n := 0
		for _, i := range []int{2, 4, 6, 10} {
			if m[i] >= 0 {
				n = atoi(l[m[i]:m[i+1]])
			}
		}
		if n <= 0 || n > 65535 {
			continue
		}
		if m[0] >= said[1] && port > 0 {
			break
		}
		port = n
	}
	return port
}

// takenPort reports whether a line of the output says that a port was taken
// when the program tried to listen on it, and which port: 0 when it doesn't
// say.
func takenPort(lines []string) (port int, taken bool) {
	for _, l := range slices.Backward(lines) {
		if !inUse.MatchString(l) || goesOn.MatchString(l) {
			continue
		}
		if taken = true; port == 0 {
			port = portIn(l)
		}
	}
	return port, taken
}

// Complaint is the index of the last of lines that says what went wrong, or
// -1 when none does.
func Complaint(lines []string) int {
	for i := len(lines) - 1; i >= 0; i-- {
		if telling(lines[i]) {
			return i
		}
	}
	for i := len(lines) - 1; i >= 0; i-- {
		if complaint.MatchString(lines[i]) {
			return i
		}
	}
	return -1
}
