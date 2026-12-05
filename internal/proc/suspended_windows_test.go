//go:build windows

package proc

import (
	"os/exec"
	"runtime"
	"testing"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

func TestSystemInformationLayout(t *testing.T) {
	// sizeof(SYSTEM_PROCESS_INFORMATION) and sizeof(SYSTEM_THREAD_INFORMATION)
	// in the Windows SDK.
	wantProc, wantThread := uintptr(0x100), uintptr(0x50)
	if runtime.GOARCH == "386" || runtime.GOARCH == "arm" {
		wantProc, wantThread = 0xb8, 0x40
	}
	if got := unsafe.Sizeof(windows.SYSTEM_PROCESS_INFORMATION{}); got != wantProc {
		t.Errorf("SYSTEM_PROCESS_INFORMATION is %#x bytes, want %#x", got, wantProc)
	}
	if threadEntrySize != wantThread {
		t.Errorf("thread entries are %#x bytes apart, want %#x", threadEntrySize, wantThread)
	}
}

func TestSuspendedPIDs(t *testing.T) {
	cmd := exec.Command("ping", "-n", "60", "127.0.0.1")
	if err := cmd.Start(); err != nil {
		t.Skipf("can't start ping: %v", err)
	}
	defer func() {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
	}()
	pid := cmd.Process.Pid

	h, err := windows.OpenProcess(windows.PROCESS_SUSPEND_RESUME, false, uint32(pid))
	if err != nil {
		t.Fatalf("OpenProcess: %v", err)
	}
	defer func() { _ = windows.CloseHandle(h) }()
	ntdll := windows.NewLazySystemDLL("ntdll.dll")
	call := func(name string) {
		if r, _, _ := ntdll.NewProc(name).Call(uintptr(h)); r != 0 {
			t.Fatalf("%s: NTSTATUS %#x", name, r)
		}
	}
	// waitFor polls, since threads reach the suspended state asynchronously.
	waitFor := func(want bool) bool {
		for deadline := time.Now().Add(3 * time.Second); time.Now().Before(deadline); time.Sleep(50 * time.Millisecond) {
			if Suspended(pid) == want {
				return true
			}
		}
		return false
	}

	if !waitFor(false) {
		t.Fatal("a running process is reported as suspended")
	}
	call("NtSuspendProcess")
	if !waitFor(true) {
		t.Error("a suspended process isn't reported as suspended")
	}
	call("NtResumeProcess")
	if !waitFor(false) {
		t.Error("a resumed process is still reported as suspended")
	}
}

// threadsOf lists the IDs of pid's threads.
func threadsOf(t *testing.T, pid int) []uint32 {
	t.Helper()
	snap, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPTHREAD, 0)
	if err != nil {
		t.Fatalf("CreateToolhelp32Snapshot: %v", err)
	}
	defer func() { _ = windows.CloseHandle(snap) }()
	var ids []uint32
	te := windows.ThreadEntry32{Size: uint32(unsafe.Sizeof(windows.ThreadEntry32{}))}
	for err = windows.Thread32First(snap, &te); err == nil; err = windows.Thread32Next(snap, &te) {
		if te.OwnerProcessID == uint32(pid) {
			ids = append(ids, te.ThreadID)
		}
	}
	return ids
}

// One suspended thread among running ones makes a process partly suspended,
// not suspended.
func TestSomeThreadSuspended(t *testing.T) {
	cmd := exec.Command("ping", "-n", "60", "127.0.0.1")
	if err := cmd.Start(); err != nil {
		t.Skipf("can't start ping: %v", err)
	}
	defer func() {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
	}()
	pid := cmd.Process.Pid
	ids := threadsOf(t, pid)
	for deadline := time.Now().Add(2 * time.Second); len(ids) < 2 && time.Now().Before(deadline); time.Sleep(20 * time.Millisecond) {
		ids = threadsOf(t, pid)
	}
	if len(ids) < 2 {
		t.Skipf("ping has %d thread(s); the test needs two", len(ids))
	}
	th, err := windows.OpenThread(windows.THREAD_SUSPEND_RESUME, false, ids[0])
	if err != nil {
		t.Fatalf("OpenThread: %v", err)
	}
	defer func() { _ = windows.CloseHandle(th) }()

	waitFor := func(want bool) bool {
		for deadline := time.Now().Add(3 * time.Second); time.Now().Before(deadline); time.Sleep(50 * time.Millisecond) {
			if SomeThreadSuspended(pid) == want {
				return true
			}
		}
		return false
	}
	if !waitFor(false) {
		t.Fatal("a running process is reported as partly suspended")
	}
	if r, _, err := modkernel32.NewProc("SuspendThread").Call(uintptr(th)); r == 0xFFFFFFFF {
		t.Fatalf("SuspendThread: %v", err)
	}
	if !waitFor(true) {
		t.Error("a process with a suspended thread isn't reported as partly suspended")
	}
	if Suspended(pid) {
		t.Error("a process with running threads is reported as suspended")
	}
	if _, err := windows.ResumeThread(th); err != nil {
		t.Fatalf("ResumeThread: %v", err)
	}
	if !waitFor(false) {
		t.Error("a resumed thread is still reported as suspended")
	}
}
