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
			if readSuspendedPIDs()[pid] == want {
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
