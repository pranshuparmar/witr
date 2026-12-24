//go:build windows

package proc

import (
	"os/exec"
	"strconv"
	"strings"
	"testing"
	"unsafe"

	"golang.org/x/sys/windows"
)

// debugPrivilege reports whether this process's token holds the debug
// privilege, and whether it's on.
func debugPrivilege(t *testing.T) (held, on bool) {
	t.Helper()
	name, err := windows.UTF16PtrFromString("SeDebugPrivilege")
	if err != nil {
		t.Fatal(err)
	}
	var debug windows.LUID
	if err := windows.LookupPrivilegeValue(nil, name, &debug); err != nil {
		t.Fatal(err)
	}
	var token windows.Token
	if err := windows.OpenProcessToken(windows.CurrentProcess(), windows.TOKEN_QUERY, &token); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = token.Close() }()
	var size uint32
	_ = windows.GetTokenInformation(token, windows.TokenPrivileges, nil, 0, &size)
	buf := make([]byte, size)
	if err := windows.GetTokenInformation(token, windows.TokenPrivileges, &buf[0], size, &size); err != nil {
		t.Fatal(err)
	}
	for _, p := range (*windows.Tokenprivileges)(unsafe.Pointer(&buf[0])).AllPrivileges() {
		if p.Luid == debug {
			return true, p.Attributes&windows.SE_PRIVILEGE_ENABLED != 0
		}
	}
	return false, false
}

func TestUseFullAccess(t *testing.T) {
	held, _ := debugPrivilege(t)
	UseFullAccess()
	if _, on := debugPrivilege(t); on != held {
		t.Errorf("the debug privilege is held %v, on %v after UseFullAccess", held, on)
	}
	if held != Elevated() {
		t.Logf("elevated %v, holds the debug privilege %v", Elevated(), held)
	}
	if !held {
		return
	}
	// With it, only processes Windows protects are refused, and it protects
	// none of the ones that host WMI's providers.
	out, err := exec.Command("tasklist", "/fi", "imagename eq WmiPrvSE.exe", "/fo", "csv", "/nh").Output()
	if err != nil {
		t.Skipf("tasklist: %v", err)
	}
	for _, line := range strings.Split(string(out), "\n") {
		f := strings.Split(line, `","`)
		if len(f) < 2 {
			continue
		}
		pid, err := strconv.Atoi(f[1])
		if err != nil {
			continue
		}
		if user, _ := readTokenInfo(pid); user == "unknown" && !Gone(pid) {
			t.Errorf("WmiPrvSE.exe (pid %d) can't be read", pid)
		}
	}
}
