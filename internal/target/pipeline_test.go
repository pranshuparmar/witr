package target

import (
	"os"
	"os/exec"
	"slices"
	"strconv"
	"testing"
	"time"
)

// TestReader is the process that TestExactLeavesOutReaders looks up.
func TestReader(t *testing.T) {
	if os.Getenv("WITR_TEST_READER") == "" {
		t.Skip("run by TestExactLeavesOutReaders")
	}
	_, _ = os.Stdin.Read(make([]byte, 1)) // until the pipe closes
}

// --exact too: the grep in "witr -x foo | grep foo" isn't foo.
func TestExactLeavesOutReaders(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	word := "witrreader" + strconv.Itoa(os.Getpid())
	start := func() int {
		cmd := exec.Command(exe, "-test.run=^TestReader$", word)
		cmd.Env = append(os.Environ(), "WITR_TEST_READER=1")
		in, err := cmd.StdinPipe()
		if err != nil {
			t.Fatal(err)
		}
		if err := cmd.Start(); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = in.Close(); _ = cmd.Wait() })
		return cmd.Process.Pid
	}
	reader, other := start(), start()
	old := outputReaders
	t.Cleanup(func() { outputReaders = old })
	readers := map[int]bool{}
	outputReaders = func(callers map[int]bool, _ []int) map[int]bool {
		if !callers[os.Getpid()] {
			t.Errorf("callers %v don't have witr", callers)
		}
		return readers
	}

	var found []int
	for range 50 { // a process just forked has its parent's arguments
		if found, _ = resolveExact(word); len(found) == 2 {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if slices.Sort(found); !slices.Equal(found, []int{min(reader, other), max(reader, other)}) {
		t.Fatalf("found %v, want %d and %d", found, reader, other)
	}
	readers[reader] = true
	if found, err := resolveExact(word); err != nil || !slices.Equal(found, []int{other}) {
		t.Errorf("found %v, %v, want %d", found, err, other)
	}
	readers[other] = true
	if found, err := resolveExact(word); err == nil {
		t.Errorf("found %v, want none", found)
	}
}
