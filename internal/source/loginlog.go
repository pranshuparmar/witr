package source

import (
	"bytes"
	"context"
	"errors"
	"io/fs"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/pranshuparmar/witr/internal/batch"
	"github.com/pranshuparmar/witr/internal/safefile"
	"github.com/pranshuparmar/witr/internal/sysbin"
	"github.com/pranshuparmar/witr/internal/systemzone"
	"github.com/pranshuparmar/witr/pkg/model"
)

// loginRecord is what sshd logs when it lets a user in.
type loginRecord struct {
	method, user, address string
	port                  int
	keyType, fingerprint  string
	certID, authority     string
}

// acceptedLine matches sshd's "Accepted" message (auth_log in OpenSSH's
// auth.c). The user may hold blanks where the system's users can.
var acceptedLine = regexp.MustCompile(`^Accepted (\S+) for (.+?) from (\S+) port (\d{1,5}) ssh2(?:: (.*))?$`)

// certificateInfo matches what follows for a certificate: its type and, on
// newer versions, its key, then the ID its authority chose, which can hold
// anything, and the authority's key.
var certificateInfo = regexp.MustCompile(`^(\S+)(?: ((?:SHA256|MD5):\S+))? ID (.*) \(serial \d+\) CA (\S+) ((?:SHA256|MD5):[^\s,]+)`)

var keyInfo = regexp.MustCompile(`^([A-Z0-9-]+) ((?:SHA256|MD5):[^\s,]+)`)

// parseAccepted reads sshd's message about a login, nil for any other.
func parseAccepted(msg string) *loginRecord {
	m := acceptedLine.FindStringSubmatch(strings.TrimRight(msg, "\r\n"))
	if m == nil {
		return nil
	}
	port, err := strconv.ParseUint(m[4], 10, 16)
	if err != nil {
		return nil
	}
	r := &loginRecord{method: m[1], user: m[2], address: m[3], port: int(port)}
	if c := certificateInfo.FindStringSubmatch(m[5]); c != nil {
		r.keyType, r.fingerprint, r.certID, r.authority = c[1], c[2], c[3], c[4]+" "+c[5]
	} else if k := keyInfo.FindStringSubmatch(m[5]); k != nil {
		r.keyType, r.fingerprint = k[1], k[2]
	}
	return r
}

// fits reports whether r is about the login l: the same user, from the same
// end of the connection, as far as l knows them.
func (r *loginRecord) fits(l *model.SSHLogin) bool {
	if l.User != "" && l.User != r.user {
		return false
	}
	return l.Address == "" || l.Port == r.port && sameAddress(l.Address, r.address)
}

// addTo adds what r says to l.
func (r *loginRecord) addTo(l *model.SSHLogin) {
	if l.Address == "" {
		l.Address, l.Port, l.Evidence = plainAddress(r.address), r.port, model.LoginLog
	}
	if l.User == "" {
		l.User = r.user
	}
	l.Method, l.KeyType, l.Fingerprint = r.method, r.keyType, r.fingerprint
	l.CertificateID, l.Authority = clip(r.certID), r.authority
}

// The time witr gives a log query, and how much of a log it reads.
const (
	logQueryTimeout = 5 * time.Second
	logQueryMax     = 4 << 20
	logTailMax      = 8 << 20
	// loginWindow is how long after its process starts sshd may let the user
	// in: by default it waits two minutes.
	loginWindow = 10 * time.Minute
)

// logOutput runs a system tool that prints from the system's log. A variable
// for tests.
var logOutput = func(name string, args ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), logQueryTimeout)
	defer cancel()
	var out limited
	cmd := sysbin.CommandContext(ctx, name, args...)
	cmd.Stdout = &out
	cmd.WaitDelay = time.Second
	err := cmd.Run()
	return out.kept.Bytes(), err
}

// limited keeps up to logQueryMax bytes; a program that prints more is cut
// off, and exec returns the error.
type limited struct{ kept bytes.Buffer }

func (l *limited) Write(p []byte) (int, error) {
	if l.kept.Len()+len(p) > logQueryMax {
		return 0, errors.New("too much output")
	}
	return l.kept.Write(p)
}

// authLogs are the files the system's logger writes sshd's messages to. A
// variable for tests.
var authLogs = authLogFiles

var logTails batch.Memo[string, []byte]

// fileLoginRecord finds the login of sshd's process pid, started at started,
// in the first of authLogs that the system has: where that is, no other holds
// sshd's messages. Any user can have a line of their own written to these, so
// the log must reach back to before the connection, where sshd's own line
// then is too, and must say one thing only.
func fileLoginRecord(pid int, started time.Time, fits func(*loginRecord) bool) *loginRecord {
	for _, path := range authLogs {
		if _, err := os.Stat(path); errors.Is(err, fs.ErrNotExist) {
			continue
		}
		data := logTails.Get(path, func() []byte {
			data, _ := safefile.Tail(path, logTailMax)
			return data
		})
		return findAccepted(data, pid, started, fits)
	}
	return nil
}

// findAccepted looks for sshd's message about a login that fits in a log's
// text: nil without one, or with several that differ.
func findAccepted(data []byte, pid int, started time.Time, fits func(*loginRecord) bool) (rec *loginRecord) {
	tag := []byte("[" + strconv.Itoa(pid) + "]: Accepted ")
	if !bytes.Contains(data, tag) {
		return nil
	}
	now, zone := time.Now(), systemzone.Location()
	reaches := false
	for line := range bytes.Lines(data) {
		if !reaches {
			at, ok := logLineTime(string(line[:min(len(line), 40)]), now, zone)
			if !ok {
				continue
			}
			if at.After(started) {
				return nil
			}
			reaches = true
		}
		i := bytes.Index(line, tag)
		// Before the program's name come only the time and the computer's: a
		// message may quote text that looks like another line.
		if i < 0 || len(line) > 4096 || bytes.Contains(line[:i], []byte(": ")) {
			continue
		}
		head := strings.Fields(string(line[:i]))
		if len(head) == 0 || !isSSHDaemon(head[len(head)-1]) {
			continue
		}
		at, ok := logLineTime(string(line), now, zone)
		// The log's times are whole seconds on some systems.
		if !ok || at.Before(started.Add(-2*time.Second)) || at.After(started.Add(loginWindow)) {
			continue
		}
		r := parseAccepted(string(line[i+len(tag)-len("Accepted "):]))
		if r == nil || !fits(r) {
			continue
		}
		if rec != nil && *rec != *r {
			return nil
		}
		rec = r
	}
	return rec
}

// logLineTime reads the time a syslog line begins with: "Dec 25 10:43:01" in
// the system's zone, which leaves out the year, or RFC 3339.
func logLineTime(line string, now time.Time, zone *time.Location) (time.Time, bool) {
	if len(line) >= 15 {
		if t, err := time.ParseInLocation("2006 Jan _2 15:04:05", strconv.Itoa(now.Year())+" "+line[:15], zone); err == nil {
			if t.After(now.Add(24 * time.Hour)) {
				t = t.AddDate(-1, 0, 0)
			}
			return t, true
		}
	}
	first, _, _ := strings.Cut(line, " ")
	t, err := time.Parse(time.RFC3339, first)
	return t, err == nil
}
