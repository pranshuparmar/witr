//go:build windows

package proc

import (
	"maps"
	"sync"
	"time"
	"unsafe"

	"github.com/pranshuparmar/witr/internal/batch"
	"golang.org/x/sys/windows"
)

// readUser returns the account a process runs as, or "unknown".
func readUser(pid int) string {
	user, _ := readTokenInfo(pid)
	return user
}

// readTokenInfo reads a process's token: the account it runs as ("unknown"
// when the token can't be read) and its integrity level ("" then).
func readTokenInfo(pid int) (user, integrity string) {
	// The System process (the kernel) has no token anyone can open, even as
	// administrator, but always runs as LocalSystem at System integrity.
	unreadable := func() (string, string) {
		if pid == systemPID {
			if name := SystemUser(); name != "" {
				return name, "System"
			}
		}
		return "unknown", ""
	}
	// PROCESS_QUERY_LIMITED_INFORMATION is enough to open the token and is
	// granted for more processes than PROCESS_QUERY_INFORMATION.
	h, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, uint32(pid))
	if err != nil {
		if h, err = windows.OpenProcess(windows.PROCESS_QUERY_INFORMATION, false, uint32(pid)); err != nil {
			return unreadable()
		}
	}
	defer func() { _ = windows.CloseHandle(h) }()

	var token windows.Token
	if err := windows.OpenProcessToken(h, windows.TOKEN_QUERY, &token); err != nil {
		return unreadable()
	}
	defer func() { _ = token.Close() }()

	user = "unknown"
	if tu, err := token.GetTokenUser(); err == nil {
		if name := accountName(tu.User.Sid); name != "" {
			user = name
		}
	}
	return user, tokenIntegrity(token)
}

// systemPID is the System process, the kernel's own, on every Windows NT.
const systemPID = 4

// accountNames are the accounts looked up lately, "" for one that has no name.
// Most processes run as the same few, and for a domain's account a lookup asks
// the domain, which can take seconds where it can't be reached.
var accountNames struct {
	sync.Mutex
	bySID map[string]accountRead
}

type accountRead struct {
	name string
	at   time.Time
}

const accountNamesTTL = time.Minute

// accountName is a SID's account as DOMAIN\name (localized, as Windows names
// it), or "" when it can't be looked up.
func accountName(sid *windows.SID) string {
	id, a := sid.String(), &accountNames
	a.Lock()
	known, ok := a.bySID[id]
	a.Unlock()
	if ok && batch.Fresh(known.at, accountNamesTTL) {
		return known.name
	}
	name := lookUpAccount(sid)
	a.Lock()
	defer a.Unlock()
	if a.bySID == nil {
		a.bySID = map[string]accountRead{}
	}
	maps.DeleteFunc(a.bySID, func(_ string, r accountRead) bool { return !batch.Fresh(r.at, accountNamesTTL) })
	a.bySID[id] = accountRead{name, time.Now()}
	return name
}

// lookUpAccount asks Windows for accountName. A variable for tests.
var lookUpAccount = func(sid *windows.SID) string {
	name, domain, _, err := sid.LookupAccount("")
	if err != nil {
		return ""
	}
	if domain != "" {
		return domain + `\` + name
	}
	return name
}

// tokenIntegrity returns a token's integrity level, or "" when it can't be
// read.
func tokenIntegrity(token windows.Token) string {
	var n uint32
	_ = windows.GetTokenInformation(token, windows.TokenIntegrityLevel, nil, 0, &n)
	if n == 0 {
		return ""
	}
	buf := make([]byte, n)
	if windows.GetTokenInformation(token, windows.TokenIntegrityLevel, &buf[0], n, &n) != nil {
		return ""
	}
	sid := (*windows.Tokenmandatorylabel)(unsafe.Pointer(&buf[0])).Label.Sid
	count := sid.SubAuthorityCount()
	if count == 0 {
		return ""
	}
	return integrityName(sid.SubAuthority(uint32(count) - 1))
}

// integrityName maps a mandatory label's RID to its integrity level.
func integrityName(rid uint32) string {
	switch {
	case rid < 0x1000:
		return "Untrusted"
	case rid < 0x2000:
		return "Low"
	case rid < 0x3000: // includes Medium Plus
		return "Medium"
	case rid < 0x4000:
		return "High"
	case rid < 0x5000:
		return "System"
	}
	return "Protected"
}
