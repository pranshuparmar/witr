//go:build windows

package target

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
	"unsafe"
)

// rmUniqueProcess / rmProcessInfo must match the Win32 structs byte-for-byte or
// RmGetList misreads the kernel-filled buffer. RM_PROCESS_INFO = 12 (unique
// process) + 512 (app name) + 128 (service name) + 16 (four 32-bit fields) = 668.
func TestRmProcessInfoSize(t *testing.T) {
	if got := unsafe.Sizeof(rmUniqueProcess{}); got != 12 {
		t.Errorf("sizeof(rmUniqueProcess) = %d, want 12", got)
	}
	if got := unsafe.Sizeof(rmProcessInfo{}); got != 668 {
		t.Errorf("sizeof(rmProcessInfo) = %d, want 668", got)
	}
}

// Restart Manager gets a path as Win32 spells it: without the \\?\ prefix,
// and for a UNC path with its leading \\, not as the relative UNC\srv\share.
func TestRmPathDropsExtendedPrefix(t *testing.T) {
	for in, want := range map[string]string{
		`\\?\C:\dir\f.txt`:        `C:\dir\f.txt`,
		`\\?\UNC\srv\share\f.txt`: `\\srv\share\f.txt`,
		`\\srv\share\f.txt`:       `\\srv\share\f.txt`,
	} {
		if got, err := rmPath(in); err != nil || got != want {
			t.Errorf("rmPath(%q) = %q, %v; want %q", in, got, err, want)
		}
	}
}

// TestHelperSleeper is the process startCopy runs. It sleeps only when
// started that way.
func TestHelperSleeper(t *testing.T) {
	if os.Getenv("WITR_TEST_SLEEPER") != "1" {
		t.Skip("helper process")
	}
	time.Sleep(60 * time.Second)
}

// startCopy runs the test binary at path, a copy of it when path isn't the
// binary itself.
func startCopy(t *testing.T, self, path string) int {
	t.Helper()
	if path != self {
		data, err := os.ReadFile(self)
		if err != nil {
			t.Skip(err)
		}
		if err := os.WriteFile(path, data, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	cmd := exec.Command(path, "-test.run=^TestHelperSleeper$")
	cmd.Env = append(os.Environ(), "WITR_TEST_SLEEPER=1")
	if err := cmd.Start(); err != nil {
		t.Skip(err)
	}
	t.Cleanup(func() { _ = cmd.Process.Kill(); _, _ = cmd.Process.Wait() })
	return cmd.Process.Pid
}

// Another run of the same witr program asking about a file is left out of
// its holders; another program, another build of witr, and every witr when
// the file is witr's own executable are not.
func TestWitrLookups(t *testing.T) {
	self, err := os.Executable()
	if err != nil {
		t.Skip(err)
	}
	dir := t.TempDir()
	file := filepath.Join(dir, "held.dat")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	same := startCopy(t, self, self)
	other := startCopy(t, self, filepath.Join(dir, "witr-other.exe"))
	shell := exec.Command("cmd.exe")
	stdin, err := shell.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := shell.Start(); err != nil {
		t.Skip(err)
	}
	t.Cleanup(func() { _ = stdin.Close(); _ = shell.Process.Kill(); _, _ = shell.Process.Wait() })

	looking := witrLookups(file)
	if !looking(same) {
		t.Errorf("a run of this same program (pid %d) should be left out", same)
	}
	if looking(other) {
		t.Errorf("another build of witr (pid %d) is a holder", other)
	}
	if looking(shell.Process.Pid) {
		t.Errorf("cmd.exe (pid %d) is a holder", shell.Process.Pid)
	}
	if looking(os.Getpid()) {
		t.Errorf("a witr that finds itself (pid %d) holds the file", os.Getpid())
	}
	if witrLookups(self)(same) {
		t.Errorf("for witr's own executable, a running witr (pid %d) is a holder", same)
	}
}
