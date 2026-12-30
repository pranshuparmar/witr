//go:build windows

package proc

import (
	"sync"

	"golang.org/x/sys/windows"
)

// SystemUser is the name of the account the system's own services run as, as
// this Windows' language has it.
var SystemUser = sync.OnceValue(func() string {
	sid, err := windows.CreateWellKnownSid(windows.WinLocalSystemSid)
	if err != nil {
		return ""
	}
	return accountName(sid)
})
