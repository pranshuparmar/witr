//go:build linux

package source

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/pranshuparmar/witr/internal/batch"
	"github.com/pranshuparmar/witr/pkg/model"
)

// fakeJournal answers for journalctl, and records what it was asked.
func fakeJournal(t *testing.T, readable bool, entries string, err error) *[][]string {
	t.Helper()
	oldOut, oldFiles, oldLogs := logOutput, journalFiles, authLogs
	t.Cleanup(func() { logOutput, journalFiles, authLogs = oldOut, oldFiles, oldLogs })
	journalFiles, authLogs = nil, nil
	if readable {
		f := filepath.Join(t.TempDir(), "system.journal")
		if err := os.WriteFile(f, nil, 0o600); err != nil {
			t.Fatal(err)
		}
		journalFiles = []string{f}
	}
	var asked [][]string
	logOutput = func(name string, args ...string) ([]byte, error) {
		asked = append(asked, append([]string{name}, args...))
		return []byte(entries), err
	}
	return &asked
}

func entry(pid int, at time.Time, msg string) string {
	return fmt.Sprintf(`{"_PID":"%d","__REALTIME_TIMESTAMP":"%d","MESSAGE":%q}`+"\n", pid, at.UnixMicro(), msg)
}

func anyLogin(*loginRecord) bool { return true }

const accepted = "Accepted publickey for deploy from 10.0.2.2 port %d ssh2: ED25519 SHA256:abc"

func TestReadLoginLogFromTheJournal(t *testing.T) {
	start := time.Date(2026, 12, 25, 10, 0, 0, 0, time.UTC)
	asked := fakeJournal(t, true, entry(901, start.Add(-time.Hour), fmt.Sprintf(accepted, 1))+ // an earlier process with this PID
		`{"_PID":"901","__REALTIME_TIMESTAMP":"1","MESSAGE":[1,2]}`+"\nnot json\n"+
		entry(901, start.Add(time.Second), "Connection from 10.0.2.2")+
		entry(901, start.Add(time.Second), fmt.Sprintf(accepted, 54136)), nil)
	if r := readLoginLog(901, start, anyLogin); r == nil || r.port != 54136 || r.fingerprint != "SHA256:abc" {
		t.Errorf("got %+v", r)
	}
	if len(*asked) != 1 || !slices.Contains((*asked)[0], "_PID=901") || !slices.Contains((*asked)[0], "_UID=0") {
		t.Errorf("asked %q", *asked)
	}

	asked = fakeJournal(t, false, entry(901, start, fmt.Sprintf(accepted, 54136)), nil)
	if r := readLoginLog(901, start, anyLogin); r != nil || len(*asked) != 0 {
		t.Errorf("a journal this user can't read: %+v after asking %q", r, *asked)
	}
}

// A run over every process asks the journal once.
func TestPrefetchLogins(t *testing.T) {
	start := time.Date(2026, 12, 25, 10, 0, 0, 0, time.UTC)
	procs := []model.Process{{PID: 1, Command: "systemd"}, {PID: 700, PPID: 1, Command: "sshd"}, {PID: 901, PPID: 700, Command: "sshd"},
		{PID: 902, PPID: 901, Command: "sshd"}, {PID: 940, PPID: 700, Command: "sshd"}, {PID: 950, PPID: 700, Command: "sshd-session"}, {PID: 960, PPID: 902, Command: "bash"}}
	starts := map[int]time.Time{901: start, 902: start.Add(time.Second), 950: start.Add(time.Minute)}
	defer batch.Begin()()
	asked := fakeJournal(t, true, entry(901, start, fmt.Sprintf(accepted, 11))+entry(950, start.Add(time.Minute), fmt.Sprintf(accepted, 22)), nil)
	PrefetchLogins(procs, func(pid int) time.Time { return starts[pid] })
	if len(*asked) != 1 || !strings.HasSuffix(strings.Join((*asked)[0], " "), fmt.Sprintf("--since=@%d ", start.Unix()-2)+"_PID=901 _UID=0 + _PID=902 _UID=0 + _PID=950 _UID=0") {
		t.Fatalf("asked %q", *asked)
	}
	for pid, port := range map[int]int{901: 11, 950: 22} {
		if r := readLoginLog(pid, starts[pid], anyLogin); r == nil || r.port != port {
			t.Errorf("pid %d: %+v", pid, r)
		}
	}
	if r := readLoginLog(902, starts[902], anyLogin); r != nil {
		t.Errorf("a process that let nobody in: %+v", r)
	}
	if len(*asked) != 1 {
		t.Errorf("asked again: %q", *asked)
	}
	readLoginLog(999, start, anyLogin)
	if len(*asked) != 2 {
		t.Error("a process it wasn't asked about before should be looked up")
	}
}

func TestPrefetchLoginsWithoutAnAnswer(t *testing.T) {
	defer batch.Begin()()
	start := time.Now()
	asked := fakeJournal(t, true, "", errors.New("exit status 1"))
	PrefetchLogins([]model.Process{{PID: 1, Command: "sshd"}, {PID: 2, PPID: 1, Command: "sshd"}, {PID: 3, PPID: 1, Command: "sshd"}}, func(int) time.Time { return start })
	readLoginLog(2, start, anyLogin)
	if len(*asked) != 2 {
		t.Errorf("a login the journal didn't answer about should be asked about by itself: %q", *asked)
	}
}

// A busy jump host's logins are asked about a part at a time, not each alone.
func TestPrefetchLoginsInParts(t *testing.T) {
	defer batch.Begin()()
	start := time.Date(2026, 12, 25, 10, 0, 0, 0, time.UTC)
	procs := []model.Process{{PID: 1, Command: "sshd"}}
	for i := range 2*maxJournalPIDs + 1 {
		procs = append(procs, model.Process{PID: 1000 + i, PPID: 1, Command: "sshd"})
	}
	asked := fakeJournal(t, true, entry(1000, start, fmt.Sprintf(accepted, 11))+entry(2000, start, fmt.Sprintf(accepted, 22)), nil)
	PrefetchLogins(procs, func(int) time.Time { return start })
	for pid, port := range map[int]int{1000: 11, 2000: 22} {
		if r := readLoginLog(pid, start, anyLogin); r == nil || r.port != port {
			t.Errorf("pid %d: %+v", pid, r)
		}
	}
	if len(*asked) != 3 {
		t.Errorf("asked %d times", len(*asked))
	}
}

// When a part gets no answer, what the parts before it found still counts.
func TestPrefetchLoginsPartly(t *testing.T) {
	defer batch.Begin()()
	start := time.Date(2026, 12, 25, 10, 0, 0, 0, time.UTC)
	procs := []model.Process{{PID: 1, Command: "sshd"}}
	for i := range maxJournalPIDs + 1 {
		procs = append(procs, model.Process{PID: 1000 + i, PPID: 1, Command: "sshd"})
	}
	fakeJournal(t, true, entry(1000, start, fmt.Sprintf(accepted, 11)), nil)
	answer, n := logOutput, 0
	logOutput = func(name string, args ...string) ([]byte, error) {
		if n++; n == 2 {
			return nil, errors.New("timed out")
		}
		return answer(name, args...)
	}
	PrefetchLogins(procs, func(int) time.Time { return start })
	if r := readLoginLog(1000, start, anyLogin); r == nil || r.port != 11 || n != 2 {
		t.Errorf("got %+v after %d questions", r, n)
	}
}

// However much a log holds, witr keeps a part of it.
func TestLogOutputIsLimited(t *testing.T) {
	out, err := logOutput("head", "-c", strconv.Itoa(logQueryMax+1), "/dev/zero")
	if err == nil || len(out) > logQueryMax {
		t.Errorf("%d bytes, %v", len(out), err)
	}
	if out, err := logOutput("echo", "hello"); err != nil || string(out) != "hello\n" {
		t.Errorf("got %q, %v", out, err)
	}
}
