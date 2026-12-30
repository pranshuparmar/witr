//go:build linux

package source

import (
	"encoding/json"
	"fmt"
	"maps"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/pranshuparmar/witr/internal/batch"
	"github.com/pranshuparmar/witr/pkg/model"
	"golang.org/x/sys/unix"
)

// LoginLogFast is whether reading sshd's log takes no noticeable time.
const LoginLogFast = true

// authLogFiles are where the system's logger puts sshd's messages: Debian's
// place, Red Hat's, and that of a system without either.
var authLogFiles = []string{"/var/log/auth.log", "/var/log/secure", "/var/log/messages"}

// readLoginLog finds the login sshd's process pid let in: in the journal,
// whose record of who wrote a message no program can choose, or else, where
// there is none, in the system's log files. Reading either takes root, or a
// group such as adm.
func readLoginLog(pid int, started time.Time, fits func(*loginRecord) bool) *loginRecord {
	all := journalMessages.Get(struct{}{}, func() map[int][]journalMessage { return nil })
	msgs, asked := all[pid]
	if !asked && journalReadable() {
		msgs, asked = queryJournal([]int{pid}, started)[pid]
	}
	if !asked {
		return fileLoginRecord(pid, started, fits)
	}
	for _, m := range msgs {
		if m.at.Before(started.Add(-2*time.Second)) || m.at.After(started.Add(loginWindow)) {
			continue
		}
		if r := parseAccepted(m.text); r != nil && fits(r) {
			return r
		}
	}
	return nil
}

// PrefetchLogins asks the journal once about every SSH login among procs, for
// a run that explains them all. startedAt gives a process's start time, zero
// when it can't be read.
func PrefetchLogins(procs []model.Process, startedAt func(pid int) time.Time) {
	sshd := map[int]bool{}
	for _, p := range procs {
		if isSSHDaemon(p.Command) {
			sshd[p.PID] = true
		}
	}
	var pids []int
	var since time.Time
	for _, p := range procs {
		if !sshd[p.PID] || !sshd[p.PPID] {
			continue
		}
		at := startedAt(p.PID)
		if at.IsZero() {
			continue // it has exited since
		}
		pids = append(pids, p.PID)
		if since.IsZero() || at.Before(since) {
			since = at
		}
	}
	if len(pids) < 2 || !journalReadable() {
		return
	}
	journalMessages.Get(struct{}{}, func() map[int][]journalMessage {
		found := map[int][]journalMessage{}
		for some := range slices.Chunk(pids, maxJournalPIDs) {
			part := queryJournal(some, since)
			if part == nil {
				break // what was found so far still counts
			}
			maps.Copy(found, part)
		}
		return found
	})
}

// journalMessages holds what PrefetchLogins found, by PID: every PID it asked
// about and got an answer for has an entry.
var journalMessages batch.Memo[struct{}, map[int][]journalMessage]

type journalMessage struct {
	at   time.Time
	text string
}

// maxJournalPIDs is how many processes one question to the journal names.
const maxJournalPIDs = 500

// queryJournal returns what root's processes with these PIDs have logged
// since shortly before since, by PID, or nil when the journal didn't answer.
func queryJournal(pids []int, since time.Time) map[int][]journalMessage {
	args := []string{"--system", "--quiet", "--no-pager", "--output=json", "--output-fields=MESSAGE,_PID", fmt.Sprintf("--since=@%d", since.Unix()-2)}
	if len(pids) == 1 {
		args = append(args, fmt.Sprintf("--until=@%d", since.Add(loginWindow).Unix()))
	}
	found := map[int][]journalMessage{}
	for i, pid := range pids {
		if i > 0 {
			args = append(args, "+")
		}
		args = append(args, "_PID="+strconv.Itoa(pid), "_UID=0")
		found[pid] = nil
	}
	out, err := logOutput("journalctl", args...)
	if err != nil {
		return nil
	}
	for line := range strings.Lines(string(out)) {
		var entry struct {
			MESSAGE any
			PID     string `json:"_PID"`
			At      string `json:"__REALTIME_TIMESTAMP"`
		}
		if json.Unmarshal([]byte(line), &entry) != nil {
			continue
		}
		pid, err1 := strconv.Atoi(entry.PID)
		at, err2 := strconv.ParseInt(entry.At, 10, 64)
		// A message with bytes that aren't text is a list of numbers.
		text, ok := entry.MESSAGE.(string)
		if err1 != nil || err2 != nil || !ok {
			continue
		}
		if _, asked := found[pid]; asked && strings.HasPrefix(text, "Accepted ") {
			found[pid] = append(found[pid], journalMessage{time.UnixMicro(at), text})
		}
	}
	return found
}

// journalFiles are where the journal keeps the system's messages. A variable
// for tests.
var journalFiles = []string{"/var/log/journal/*/system.journal", "/run/log/journal/*/system.journal"}

var journalAccess batch.Memo[struct{}, bool]

// journalReadable reports whether the system's journal is there and open to
// this user, so that journalctl isn't run for nothing.
func journalReadable() bool {
	return journalAccess.Get(struct{}{}, func() bool {
		for _, pattern := range journalFiles {
			files, _ := filepath.Glob(pattern)
			for _, f := range files {
				if unix.Access(f, unix.R_OK) == nil {
					return true
				}
			}
		}
		return false
	})
}
