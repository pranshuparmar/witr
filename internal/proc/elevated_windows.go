//go:build windows

package proc

import (
	"unsafe"

	"golang.org/x/sys/windows"
)

// Elevated reports whether witr runs with full access: as administrator,
// with an elevated token.
func Elevated() bool { return windows.GetCurrentProcessToken().IsElevated() }

// UseFullAccess turns on the debug privilege, which an administrator's token
// holds but leaves off: without it, Windows refuses even an administrator some
// processes of other accounts, such as a service's helpers. For anyone else it
// changes nothing. Processes Windows protects stay closed.
func UseFullAccess() {
	var token windows.Token
	if err := windows.OpenProcessToken(windows.CurrentProcess(), windows.TOKEN_ADJUST_PRIVILEGES|windows.TOKEN_QUERY, &token); err != nil {
		return
	}
	defer func() { _ = token.Close() }()
	name, err := windows.UTF16PtrFromString("SeDebugPrivilege")
	if err != nil {
		return
	}
	on := windows.Tokenprivileges{PrivilegeCount: 1}
	on.Privileges[0].Attributes = windows.SE_PRIVILEGE_ENABLED
	if err := windows.LookupPrivilegeValue(nil, name, &on.Privileges[0].Luid); err != nil {
		return
	}
	_ = windows.AdjustTokenPrivileges(token, false, &on, uint32(unsafe.Sizeof(on)), nil, nil)
}
