//go:build linux

package target

import (
	"os"
	"path/filepath"
	"strconv"
	"testing"
)

// A comm that is only the main thread's name (Node 24's MainThread) matches
// as the program from argv[0]; any other short comm matches as itself.
func TestProgramNameOfMainThread(t *testing.T) {
	self := strconv.Itoa(os.Getpid())
	if got, want := programNameOf(self, "MainThread"), filepath.Base(os.Args[0]); got != want {
		t.Errorf("programNameOf(self, MainThread) = %q, want %q", got, want)
	}
	if got := programNameOf(self, "bash"); got != "bash" {
		t.Errorf("programNameOf(self, bash) = %q, want bash", got)
	}
	if got := programNameOf("999999999", "MainThread"); got != "MainThread" {
		t.Errorf("programNameOf(gone, MainThread) = %q, want MainThread", got)
	}
}
