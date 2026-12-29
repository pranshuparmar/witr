package ending

import (
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"
)

// outputLines is how many lines of a program's last output an ending has,
// and outputWidth how long each may be.
const (
	outputLines = 20
	outputWidth = 500
)

// lastOutput is the last of lines as an ending keeps them: blank ones left
// out, each cut to a readable length.
func lastOutput(lines []string) []string {
	var out []string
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
		out = append(out, l)
	}
	if len(out) > outputLines {
		out = out[len(out)-outputLines:]
	}
	return out
}

// complaint matches a line that says what went wrong, as programs write it.
var complaint = regexp.MustCompile(`(?i)\b(?:emerg|alert|crit(?:ical)?|err(?:or)?|errno|fatal|panic|exception|fail(?:ed|ure)?|cannot|can't|could ?n[o']t|unable|denied|refused|invalid|unknown|missing|no such|not found|in use|out of memory|abort(?:ed|ing)?|unexpected|undefined|segmentation)\b|[A-Za-z]Error\b|Exception\b|EADDRINUSE|EACCES|ENOENT`)

// gist matches the first line of an error that a dump of the program's state
// follows, so the lines after it say less: Go's panics, Node's and Java's
// exceptions.
var gist = regexp.MustCompile(`^(?:panic: |fatal error: |Exception in thread |Uncaught |[A-Za-z.]*Error: |thread '.*' panicked at )`)

// telling reports whether a line says the most of all: an error that a dump
// follows, or that the port is taken.
func telling(l string) bool { return gist.MatchString(l) || inUse.MatchString(l) }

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
	for _, l := range tail {
		if complaint.MatchString(l) {
			return tail, false
		}
	}
	for i := len(lines) - n - 1; i >= 0; i-- {
		if complaint.MatchString(lines[i]) {
			return append([]string{lines[i]}, tail[1:]...), i < len(lines)-n
		}
	}
	return tail, false
}

// inUse matches the ways a program says that its port is taken: the C
// library's EADDRINUSE on each system, Windows' WSAEADDRINUSE, and the own
// words of Docker, Java servers, certbot, Flask, PostgreSQL and MySQL.
var inUse = regexp.MustCompile(`(?i)address (?:is )?already in use|EADDRINUSE|port is already allocated|port \d+ (?:because it )?(?:was|is) (?:already )?in use|only one usage of each socket address|another postmaster already running on port|another mysqld server running on port`)

// goesOn matches a line about a taken port whose program tries another one.
var goesOn = regexp.MustCompile(`(?i)\btrying\b|\busing (?:available |another |port )|\binstead\b`)

var (
	clock     = regexp.MustCompile(`\d{1,2}:\d{2}:\d{2}(?:[.,]\d+)?`)
	namedPort = regexp.MustCompile(`(?i)\bport[ =:]+(\d{1,5})\b`)
	addrPort  = regexp.MustCompile(`(?:^|[\s\w.\]*:]):(\d{1,5})\b`)
)

// takenPort reports whether a line of the output says that a port was taken
// when the program tried to listen on it, and which port: 0 when it doesn't
// say.
func takenPort(lines []string) (port int, taken bool) {
	for i := len(lines) - 1; i >= 0; i-- {
		l := lines[i]
		if !inUse.MatchString(l) || goesOn.MatchString(l) {
			continue
		}
		taken = true
		l = clock.ReplaceAllString(l, "")
		for _, re := range []*regexp.Regexp{namedPort, addrPort} {
			if m := re.FindStringSubmatch(l); m != nil {
				if p, err := strconv.Atoi(m[1]); err == nil && p > 0 && p < 65536 {
					return p, true
				}
			}
		}
	}
	return 0, taken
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
