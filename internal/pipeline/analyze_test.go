package pipeline

import (
	"errors"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/pranshuparmar/witr/internal/source"
	"github.com/pranshuparmar/witr/pkg/model"
)

// TestAnalyzePID_Self drives the full pipeline (ancestry walk → source
// detection → result assembly) against the running test process, which is
// guaranteed to exist on every platform.
func TestAnalyzePID_Self(t *testing.T) {
	self := os.Getpid()

	res, err := AnalyzePID(AnalyzeConfig{PID: self})
	if err != nil {
		t.Fatalf("AnalyzePID(self=%d): %v", self, err)
	}

	if res.Process.PID != self {
		t.Errorf("Process.PID = %d, want %d", res.Process.PID, self)
	}
	if len(res.Ancestry) == 0 {
		t.Fatal("expected a non-empty ancestry chain")
	}
	if last := res.Ancestry[len(res.Ancestry)-1]; last.PID != self {
		t.Errorf("ancestry should end at the target PID; got %d, want %d", last.PID, self)
	}
	if res.ResolvedTarget == "" {
		t.Error("ResolvedTarget should be set to the process command")
	}
	// Detect always classifies a source (at minimum SourceUnknown), never blank.
	if res.Source.Type == "" {
		t.Error("Source.Type should be classified")
	}
}

// TestAnalyzePID_Verbose ensures the verbose/tree path (extended info + child
// collection) runs without error and still returns the target.
func TestAnalyzePID_Verbose(t *testing.T) {
	self := os.Getpid()

	res, err := AnalyzePID(AnalyzeConfig{PID: self, Verbose: true, Tree: true})
	if err != nil {
		t.Fatalf("verbose AnalyzePID(self=%d): %v", self, err)
	}
	if res.Process.PID != self {
		t.Errorf("Process.PID = %d, want %d", res.Process.PID, self)
	}
}

// The children a caller has just listed are taken as they are, and none of them
// is an answer too.
func TestAnalyzePIDGivenChildren(t *testing.T) {
	self := os.Getpid()
	for _, children := range [][]model.Process{{{PID: 900, PPID: self, Command: "listed"}}, {}} {
		res, err := AnalyzePID(AnalyzeConfig{PID: self, Tree: true, Children: children})
		if err != nil {
			t.Fatal(err)
		}
		if len(res.Children) != len(children) || len(children) == 1 && res.Children[0].Command != "listed" {
			t.Errorf("given the children %v, the result has %v", children, res.Children)
		}
	}
	if got := DirectChildren(nil, model.Process{PID: self}); got == nil {
		t.Error("DirectChildren of a list without any is nil, which would list the processes again")
	}
}

// TestAnalyzePID_Nonexistent confirms the pipeline surfaces an error rather than
// returning a zero-value result for a PID that doesn't exist.
func TestAnalyzePID_Nonexistent(t *testing.T) {
	if _, err := AnalyzePID(AnalyzeConfig{PID: 2147483646}); err == nil {
		t.Error("expected an error for a nonexistent PID")
	}
}

// A process older than the one whose PID it names as parent was started by an
// earlier process with that PID, so it isn't listed as a child.
func TestDirectChildren(t *testing.T) {
	at := func(min int) time.Time { return time.Date(2026, 12, 19, 10, min, 0, 0, time.UTC) }
	proc := model.Process{PID: 500, Command: "app.exe", StartedAt: at(30)}
	snapshot := []model.Process{
		{PID: 900, PPID: 500, Command: "worker.exe", StartedAt: at(31)},
		{PID: 700, PPID: 500, Command: "old-child.exe", StartedAt: at(5)}, // the previous PID 500's
		{PID: 600, PPID: 500, Command: "unknown-start.exe"},
		{PID: 800, PPID: 1, Command: "other.exe", StartedAt: at(40)},
	}
	var got []int
	for _, p := range DirectChildren(snapshot, proc) {
		got = append(got, p.PID)
	}
	if !slices.Equal(got, []int{600, 900}) {
		t.Errorf("DirectChildren = %v, want [600 900]", got)
	}
}

// A port launchd holds for a job that isn't running: only that port's
// sockets describe it, and launchd's own notes aren't the job's.
func TestSocketJobKeepsItsOwnSockets(t *testing.T) {
	socks := []model.Socket{
		{Port: 22, Address: "0.0.0.0", State: "LISTEN", Protocol: "TCP"},
		{Port: 8021, Address: "127.0.0.1", State: "LISTEN", Protocol: "TCP"},
		{Port: 22, Address: "::", State: "LISTEN", Protocol: "TCP"},
		{Port: 8021, Address: "::1", State: "LISTEN", Protocol: "TCP"},
	}
	got := socketsOnPort(socks, 8021)
	if len(got) != 2 || got[0].Address != "127.0.0.1" || got[1].Address != "::1" {
		t.Errorf("socketsOnPort = %+v, want the two 8021 sockets", got)
	}
	n := []string{"running as root", source.AllInterfacesNote, "over 2h of CPU time used", "running for over 90 days"}
	if got := socketNotes(n); !slices.Equal(got, []string{source.AllInterfacesNote}) {
		t.Errorf("socketNotes = %q, want the socket's alone", got)
	}
}

// Without its sockets, a report says so: it would look like a process that has
// none.
func TestMissingSocketsAreNoted(t *testing.T) {
	old := socketsUnread
	t.Cleanup(func() { socketsUnread = old })
	const why = "sockstat: no answer within 10s"
	has := func(notes []string) bool {
		return slices.ContainsFunc(notes, func(n string) bool { return strings.Contains(n, why) })
	}
	for _, unread := range []bool{false, true} {
		socketsUnread = func(int) error { return nil }
		if unread {
			socketsUnread = func(int) error { return errors.New(why) }
		}
		pid := os.Getppid()
		one, err := AnalyzePID(AnalyzeConfig{PID: pid})
		if err != nil {
			t.Fatal(err)
		}
		all, _, err := AnalyzeAll(AllConfig{Only: map[int]bool{pid: true}})
		if err != nil {
			t.Fatal(err)
		}
		if has(one.Notes) != unread || has(all.Notes) != unread {
			t.Errorf("unread %v: %q and %q", unread, one.Notes, all.Notes)
		}
	}
}
