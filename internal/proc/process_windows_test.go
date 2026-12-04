//go:build windows

package proc

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestIsWindowsBinaryDeleted guards the issue #205 false positive: protected
// processes (e.g. vmmemWSL) only expose a bare image name via the process
// snapshot, which must be treated as "path unknown", not "binary deleted".
func TestIsWindowsBinaryDeleted(t *testing.T) {
	// Bare image names and empty strings are not confirmed-deleted binaries.
	for _, name := range []string{"", "vmmemWSL", "System", "Registry", "wslservice.exe"} {
		if isWindowsBinaryDeleted(name) {
			t.Errorf("isWindowsBinaryDeleted(%q) = true; bare/empty names must be treated as unknown, not deleted", name)
		}
	}

	// The running test binary is a real, existing absolute path.
	exe, err := os.Executable()
	if err != nil {
		t.Fatalf("os.Executable: %v", err)
	}
	if isWindowsBinaryDeleted(exe) {
		t.Errorf("isWindowsBinaryDeleted(%q) = true; the running test binary exists", exe)
	}

	// An absolute path that does not exist is a genuine deleted binary.
	missing := filepath.Join(os.TempDir(), "witr-nonexistent-binary-xyz.exe")
	if !isWindowsBinaryDeleted(missing) {
		t.Errorf("isWindowsBinaryDeleted(%q) = false; want true for a missing absolute path", missing)
	}
}

// The kernel's own processes (Registry, Secure System, Memory Compression)
// trace back to System, whichever start times this user can read.
func TestKernelProcessesTraceToSystem(t *testing.T) {
	procs, err := ListAll()
	if err != nil {
		t.Fatal(err)
	}
	checked := 0
	for _, p := range procs {
		if p.PPID != systemPID {
			continue
		}
		chain, err := ResolveAncestry(p.PID)
		if err != nil {
			continue // exited
		}
		checked++
		if len(chain) != 2 || chain[0].PID != systemPID || chain[1].ParentExited {
			t.Errorf("%s (%d): chain %+v, want System (4) → it", p.Command, p.PID, chain)
		}
	}
	if checked == 0 {
		t.Skip("no process of System's is visible")
	}
	t.Logf("%d of System's processes checked", checked)
}

// A process is named as the system's process list names it, whichever rights
// witr has: by the file's own spelling (WmiPrvSE.exe), not the one the
// program was started with (wmiprvse.exe).
func TestReadProcessNameMatchesProcessList(t *testing.T) {
	procs, err := ListAll()
	if err != nil {
		t.Fatal(err)
	}
	checked := 0
	for _, p := range procs {
		got, err := ReadProcess(p.PID)
		if err != nil || !filepath.IsAbs(got.Exe) {
			continue
		}
		checked++
		if got.Command != p.Command && strings.EqualFold(got.Command, p.Command) {
			t.Errorf("pid %d is named %q, the process list says %q", p.PID, got.Command, p.Command)
		}
	}
	t.Logf("%d processes checked", checked)
}
