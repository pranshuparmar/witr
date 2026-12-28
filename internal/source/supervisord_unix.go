//go:build unix

package source

import (
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/pranshuparmar/witr/internal/batch"
	procpkg "github.com/pranshuparmar/witr/internal/proc"
	"github.com/pranshuparmar/witr/pkg/model"
)

const (
	// supervisordTimeout is how long supervisord may take to answer.
	supervisordTimeout = time.Second
	// supervisordTTL is how long its answer is kept outside a batch run,
	// where one lookup can need it more than once.
	supervisordTTL = 2 * time.Second
	// supervisordMaxReply is the most of its answer witr reads: about 1.5 KB
	// a program.
	supervisordMaxReply = 8 << 20
)

// programLogs says which of a program's streams supervisord keeps a log of.
type programLogs struct{ stdout, stderr bool }

// supervisordAnswers is what the supervisord on each socket last said about
// its programs, nil when it didn't answer.
var (
	supervisordMu      sync.Mutex
	supervisordAnswers = map[string]supervisordAnswer{}
)

type supervisordAnswer struct {
	programs map[string]programLogs
	at       time.Time
}

// keptLogs asks daemon, the supervisord at url, which logs it keeps for the
// program name (group:name in a group): stdout_logfile and stderr_logfile
// can be NONE, and nothing in the program itself shows it. ok is false when
// it can't be asked: over TCP, which the program's environment could point
// anywhere, at a socket that isn't the daemon's user's, or where the socket
// refuses witr's user or wants a password.
var keptLogs = func(daemon model.Process, url, name string) (logs programLogs, ok bool) {
	path, isUnix := strings.CutPrefix(url, "unix://")
	if !isUnix || !ownedBy(path, daemon.User) {
		return programLogs{}, false
	}
	logs, ok = supervisordPrograms(path)[name]
	return logs, ok
}

// supervisordPrograms is what the supervisord listening on the socket at
// path says about its programs, asked once for a whole batch run.
func supervisordPrograms(path string) map[string]programLogs {
	supervisordMu.Lock()
	defer supervisordMu.Unlock()
	if a, ok := supervisordAnswers[path]; ok && batch.Fresh(time.Since(a.at), supervisordTTL) {
		return a.programs
	}
	var a supervisordAnswer
	if reply, err := askSupervisord(path); err == nil {
		a.programs = parseSupervisordPrograms(reply)
	}
	a.at = time.Now()
	supervisordAnswers[path] = a
	return a.programs
}

// ownedBy reports whether path is a socket, not a link to one, that user
// owns.
func ownedBy(path, user string) bool {
	if !mayLook(path) {
		return false
	}
	st, err := os.Lstat(path)
	if err != nil || st.Mode().Type() != os.ModeSocket {
		return false
	}
	sys, ok := st.Sys().(*syscall.Stat_t)
	return ok && procpkg.UserName(sys.Uid) == user
}

// askSupervisord asks the supervisord listening on the socket at path about
// all its programs, over the XML-RPC interface supervisorctl uses.
func askSupervisord(path string) ([]byte, error) {
	conn, err := net.DialTimeout("unix", path, supervisordTimeout)
	if err != nil {
		return nil, err
	}
	defer func() { _ = conn.Close() }()
	if err := conn.SetDeadline(time.Now().Add(supervisordTimeout)); err != nil {
		return nil, err
	}
	const call = `<?xml version="1.0"?><methodCall><methodName>supervisor.getAllProcessInfo</methodName><params></params></methodCall>`
	// HTTP/1.0, so the answer comes whole and ends with the connection.
	if _, err := fmt.Fprintf(conn, "POST /RPC2 HTTP/1.0\r\nContent-Type: text/xml\r\nContent-Length: %d\r\n\r\n%s", len(call), call); err != nil {
		return nil, err
	}
	reply, err := io.ReadAll(io.LimitReader(conn, supervisordMaxReply))
	if err != nil {
		return nil, err
	}
	head, body, ok := strings.Cut(string(reply), "\r\n\r\n")
	status := strings.Fields(head)
	if !ok || len(status) < 2 || status[1] != "200" {
		return nil, errors.New("supervisord didn't answer")
	}
	return []byte(body), nil
}

// parseSupervisordPrograms reads getAllProcessInfo's answer, a struct for
// each program, into the logs kept for each, by the name supervisorctl
// takes. A program whose struct doesn't say (an older supervisord) is left
// out.
func parseSupervisordPrograms(reply []byte) map[string]programLogs {
	var doc struct {
		Programs []struct {
			Members []struct {
				Name  string `xml:"name"`
				Value struct {
					String *string `xml:"string"`
				} `xml:"value"`
			} `xml:"member"`
		} `xml:"params>param>value>array>data>value>struct"`
	}
	if err := xml.Unmarshal(reply, &doc); err != nil {
		return nil
	}
	programs := map[string]programLogs{}
	for _, p := range doc.Programs {
		fields := map[string]string{}
		for _, m := range p.Members {
			if m.Value.String != nil {
				fields[m.Name] = *m.Value.String
			}
		}
		stdout, hasStdout := fields["stdout_logfile"]
		stderr, hasStderr := fields["stderr_logfile"]
		if !hasStdout || !hasStderr {
			continue
		}
		programs[supervisordName(fields["group"], fields["name"])] = programLogs{stdout: stdout != "", stderr: stderr != ""}
	}
	return programs
}
