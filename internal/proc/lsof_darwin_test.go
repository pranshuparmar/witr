package proc

import (
	"context"
	"errors"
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

// fakeLsof has witr run script as lsof, waits for it only briefly, and returns
// how often it was started.
func fakeLsof(t *testing.T, script string) (started func() int) {
	t.Helper()
	dir := t.TempDir()
	log, path := filepath.Join(dir, "log"), filepath.Join(dir, "lsof")
	if err := os.WriteFile(path, []byte("#!/bin/sh\necho >>'"+log+"'\n"+script), 0o755); err != nil {
		t.Fatal(err)
	}
	useFakeTool(t, "lsof", path)
	old := lsofWait
	reset := func() {
		lsofStuck.since = time.Time{}
		openPortsCache, openPortsCacheErr, openPortsCacheTime = nil, nil, time.Time{}
	}
	lsofWait = 2 * time.Second
	reset()
	t.Cleanup(func() { lsofWait = old; reset() })
	return func() int {
		text, _ := os.ReadFile(log)
		return strings.Count(string(text), "\n")
	}
}

// withoutKernelSockets has the kernel's records look unknown, so lsof is asked.
func withoutKernelSockets(t *testing.T) {
	t.Helper()
	orig := kernelSockets
	kernelSockets = func([]int) ([]HeldSocket, bool) { return nil, false }
	t.Cleanup(func() { kernelSockets = orig })
}

// An lsof that hangs is waited for once, however many processes want to know
// something of it, and what it can't tell isn't taken for nothing.
func TestSilentLsof(t *testing.T) {
	withoutKernelSockets(t)
	started := fakeLsof(t, "sleep 60\n") // the shell's child keeps the output open
	start := time.Now()
	defer batch.Begin()()
	ports, err := ListOpenPorts()
	if !errors.Is(err, ErrLsofSilent) {
		t.Fatalf("ListOpenPorts = %d ports, %v", len(ports), err)
	}
	for range 20 {
		socketsForPID(os.Getpid())
		_, _ = Lsof("-p", strconv.Itoa(os.Getpid()))
	}
	if err := SocketsUnread(os.Getpid()); !errors.Is(err, ErrLsofSilent) {
		t.Errorf("SocketsUnread = %v", err)
	}
	if holders, unknown := listenerHolders(model.Process{PID: 11}, []int{12, 1}); holders != nil || !slices.Equal(unknown, []int{12, 1}) {
		t.Errorf("listenerHolders = %v, %v; want nobody, and both unknown", holders, unknown)
	}
	setLockNote("Your processes only.")
	if files := ListAllOpenFiles(); files != nil || LockNote() != ErrLsofSilent.Error()+", so files that are open but not locked are missing. Your processes only." {
		t.Errorf("ListAllOpenFiles = %v, note %q", files, LockNote())
	}
	if n, took := started(), time.Since(start); n != 1 || took > 3*lsofWait {
		t.Errorf("lsof was started %d times, in %v", n, took)
	}
	// A later question (witr mcp, witr -i) asks it again, and it may answer.
	batch.Expire()
	fakeLsof(t, "exit 1\n")
	if _, err := ListOpenPorts(); err != nil {
		t.Errorf("ListOpenPorts, once lsof answers: %v", err)
	}
	if socketsForPID(os.Getpid()); SocketsUnread(0) != nil {
		t.Errorf("SocketsUnread, once lsof answers: %v", SocketsUnread(0))
	}
}

// What lsof says in time counts, though a child of its own still holds the
// output.
func TestLsofsChildHoldsOutput(t *testing.T) {
	fakeLsof(t, "sleep 20 &\necho p12\n")
	if out, err := Lsof("-F", "p", "/x"); err != nil || string(out) != "p12\n" {
		t.Errorf("Lsof = %q, %v", out, err)
	}
}

// A question that is cancelled ends its wait for lsof at once, and the next one
// asks it again: nothing says that it hangs.
func TestLsofOfACancelledQuestion(t *testing.T) {
	started := fakeLsof(t, "exec sleep 60\n")
	ctx, cancel := context.WithTimeout(t.Context(), lsofWait/4) // sooner than lsof's own
	defer cancel()
	done := batch.Answering(ctx)
	start := time.Now()
	_, err := Lsof("-i")
	if took := time.Since(start); err == nil || errors.Is(err, ErrLsofSilent) || took > lsofWait {
		t.Errorf("cancelled after %v: %v, in %v", lsofWait/4, err, took)
	}
	done()
	if _, err := Lsof("-i"); !errors.Is(err, ErrLsofSilent) || started() != 2 {
		t.Errorf("the next one: %v, lsof started %d times", err, started())
	}
}
