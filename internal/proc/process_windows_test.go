//go:build windows

package proc

import (
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"golang.org/x/sys/windows"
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

	// A file server that can't be reached says nothing about the file.
	unreachable := `\\witr-no-such-server.invalid\share\app.exe`
	if _, err := os.Stat(unreachable); !errors.Is(err, windows.ERROR_BAD_NETPATH) {
		t.Skipf("no server by that name, but: %v", err)
	}
	if isWindowsBinaryDeleted(unreachable) {
		t.Errorf("isWindowsBinaryDeleted(%q) = true; its server can't be reached", unreachable)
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

// Windows ignores a PID's two low bits, and OpenProcess takes only 32 of
// them, so these numbers open the test's own process; they name none.
func TestReadProcessRefusesPIDAliases(t *testing.T) {
	self := os.Getpid()
	if _, err := ReadProcess(self); err != nil {
		t.Fatalf("ReadProcess(self): %v", err)
	}
	aliases := []int{self + 1, self + 3}
	if strconv.IntSize == 64 {
		aliases = append(aliases, int(int64(self)+int64(1)<<32))
	}
	for _, pid := range aliases {
		if p, err := ReadProcess(pid); err == nil {
			t.Errorf("ReadProcess(%d) read %s, the test's own process (%d); want an error, as no process has that PID", pid, p.Command, self)
		}
	}
}

// A process witr may not open still has its start time, from the process
// list, so a reused parent PID is caught as it is for any other process; the
// TUI's list gives the same time. Only a user without administrator rights
// sees such processes (other users' and the system's).
func TestStartTimeOfProcessesWitrCannotOpen(t *testing.T) {
	listed, err := ListProcesses()
	if err != nil {
		t.Fatal(err)
	}
	checked := 0
	for _, p := range listed {
		h, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, uint32(p.PID))
		if err == nil {
			_ = windows.CloseHandle(h)
			continue
		}
		if !errors.Is(err, windows.ERROR_ACCESS_DENIED) {
			continue
		}
		got, err := ReadProcess(p.PID)
		if err != nil {
			continue // exited
		}
		checked++
		if got.StartedAt.IsZero() || p.StartedAt.IsZero() {
			t.Errorf("%s (%d) has no start time: ReadProcess %v, ListProcesses %v", p.Command, p.PID, got.StartedAt, p.StartedAt)
		} else if !got.StartedAt.Equal(p.StartedAt) {
			t.Errorf("%s (%d) started at %v by ReadProcess, %v by ListProcesses", p.Command, p.PID, got.StartedAt, p.StartedAt)
		}
	}
	if checked == 0 {
		t.Skip("this user may open every process")
	}
	t.Logf("%d processes checked", checked)
}

// A process witr may query but not read the memory of (a protected one, or
// an elevated one for a user) still gets its whole command line, as the TUI's
// list shows it.
func TestCommandLineWithLimitedAccess(t *testing.T) {
	procs, err := ListAll()
	if err != nil {
		t.Fatal(err)
	}
	checked := 0
	for _, p := range procs {
		h, err := windows.OpenProcess(windows.PROCESS_QUERY_INFORMATION|windows.PROCESS_VM_READ, false, uint32(p.PID))
		if err == nil {
			_ = windows.CloseHandle(h)
			continue
		}
		want := windowsProcessCmdline(p.PID)
		if want == "" {
			continue // not even limited access, or a process without one
		}
		got, err := ReadProcess(p.PID)
		if err != nil {
			continue // exited
		}
		checked++
		if got.Cmdline != want {
			t.Errorf("%s (%d): command line %q, want %q", p.Command, p.PID, got.Cmdline, want)
		}
	}
	if checked == 0 {
		t.Skip("no process this user may query but not read")
	}
	t.Logf("%d processes checked", checked)
}

// Services run in session 0, which the process list gives for every process,
// whoever may open it.
func TestInServicesSession(t *testing.T) {
	if !inServicesSession(4) {
		t.Error("the System process runs in session 0")
	}
	if inServicesSession(1 << 30) {
		t.Error("a process that isn't listed isn't known to run anywhere")
	}
	procs, err := enumerateProcesses()
	if err != nil {
		t.Fatal(err)
	}
	var desktop int
	for _, p := range procs {
		if strings.EqualFold(p.Exe, "explorer.exe") {
			desktop = p.PID
		}
	}
	if desktop != 0 && inServicesSession(desktop) {
		t.Errorf("explorer.exe (pid %d) runs in a login's session, not the services'", desktop)
	}
}
