//go:build freebsd

package proc

import (
	"bytes"
	"os"
	"time"

	"github.com/pranshuparmar/witr/internal/batch"
	"github.com/pranshuparmar/witr/internal/sysbin"
	"golang.org/x/sys/unix"
)

// jailProcSetting hides the processes in jails, whoever owns them, from
// everyone outside those jails but root.
const jailProcSetting = "security.bsd.see_jail_proc"

// OthersHiddenSetting names the setting that hides other users' processes,
// and so the owners of their sockets, from witr: security.bsd.see_other_uids=0
// or see_other_gids=0, or see_jail_proc=0 while a jail runs. It's "" when none
// does (FreeBSD's default, where every owner is visible without root), and
// always as root.
func OthersHiddenSetting() string {
	if os.Geteuid() == 0 {
		return ""
	}
	for _, name := range []string{"security.bsd.see_other_uids", "security.bsd.see_other_gids"} {
		if v, err := sysctlUint32(name); err == nil && v == 0 {
			return name
		}
	}
	if v, err := sysctlUint32(jailProcSetting); err == nil && v == 0 && jailsRun() {
		return jailProcSetting
	}
	return ""
}

// sysctlUint32 reads a sysctl. A variable for tests.
var sysctlUint32 = unix.SysctlUint32

// jailsRun reports whether a jail runs below witr's own: jls lists jails to
// every user, even where see_jail_proc=0 hides their processes. A variable for
// tests.
var jailsRun = func() bool {
	return jailsRunAnswer.Get(10*time.Second, func() bool {
		out, err := sysbin.Command("jls", "jid").Output()
		return err == nil && len(bytes.TrimSpace(out)) > 0
	})
}

var jailsRunAnswer batch.Cached[bool]
