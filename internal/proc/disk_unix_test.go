//go:build linux || darwin || freebsd

package proc

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/pranshuparmar/witr/internal/batch"
	"github.com/pranshuparmar/witr/internal/sysbin"
)

// fakeTest has witr run script where it runs test(1), and returns how often it
// did.
func fakeTest(t *testing.T, script string) (started func() int) {
	t.Helper()
	dir := t.TempDir()
	log, tool := filepath.Join(dir, "log"), filepath.Join(dir, "test")
	if err := os.WriteFile(tool, []byte("#!/bin/sh\necho >>'"+log+"'\n"+script), 0o755); err != nil {
		t.Fatal(err)
	}
	useTestTool(t, tool)
	if sysbin.Command("test").Path != tool {
		t.Skip("root runs no program that others could have changed")
	}
	probe := filepath.Join(dir, "probe")
	if err := os.WriteFile(probe, []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := exec.Command(probe).Run(); errors.Is(err, fs.ErrPermission) {
		t.Skip("no program runs from the temporary folder (noexec)")
	} else if err != nil {
		t.Fatal(err)
	}
	return func() int {
		text, _ := os.ReadFile(log)
		return strings.Count(string(text), "\n")
	}
}

func TestDiskAnswers(t *testing.T) {
	dir := t.TempDir()
	for _, path := range []string{dir, filepath.Join(dir, "none"), "/"} {
		if !DiskAnswers(path, DiskWait) {
			t.Errorf("%s: its disk answers", path)
		}
	}

	started := fakeTest(t, "exec sleep 60\n")
	start := time.Now()
	both := make(chan bool, 2)
	for range 2 {
		go func() { both <- DiskAnswers(dir, time.Second) }()
	}
	if a, b := <-both, <-both; a || b {
		t.Error("a disk that is gone answers")
	}
	if took := time.Since(start); took > 5*time.Second || started() != 1 {
		t.Errorf("waited %v, asked %d times", took, started())
	}

	// Nor is it waited for again right after that, be it for as long.
	start = time.Now()
	if DiskAnswers(dir, time.Second) || time.Since(start) > 500*time.Millisecond {
		t.Errorf("waited again, for %v", time.Since(start))
	}

	// A question that is cancelled doesn't wait for it.
	ctx, cancel := context.WithTimeout(t.Context(), 200*time.Millisecond)
	defer cancel()
	defer batch.Answering(ctx)()
	start = time.Now()
	if DiskAnswers(filepath.Join(dir, "other"), time.Minute); time.Since(start) > 10*time.Second {
		t.Errorf("a cancelled question waited %v", time.Since(start))
	}
}

// One that gives up on a disk sooner doesn't decide for the other.
func TestDiskAnswersTheMorePatient(t *testing.T) {
	started := fakeTest(t, "exec sleep 2\n")
	dir := t.TempDir()
	hasty := make(chan bool, 1)
	go func() { hasty <- DiskAnswers(dir, time.Second) }()
	start := time.Now()
	for started() == 0 {
		if time.Since(start) > 10*time.Second {
			t.Fatal("the disk was never asked")
		}
		time.Sleep(5 * time.Millisecond)
	}
	start = time.Now()
	patient := DiskAnswers(dir, 20*time.Second)
	if <-hasty || !patient {
		t.Errorf("the patient one is told that the disk didn't answer, after %v", time.Since(start))
	}
}
