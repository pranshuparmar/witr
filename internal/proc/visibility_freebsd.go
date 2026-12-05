//go:build freebsd

package proc

import (
	"os"

	"golang.org/x/sys/unix"
)

// OthersHiddenSetting names the setting that hides other users' processes,
// and so the owners of their sockets, from witr: security.bsd.see_other_uids=0
// or see_other_gids=0. It's "" when neither does (FreeBSD's default, where
// every owner is visible without root), and always as root.
func OthersHiddenSetting() string {
	if os.Geteuid() == 0 {
		return ""
	}
	for _, name := range []string{"security.bsd.see_other_uids", "security.bsd.see_other_gids"} {
		if v, err := unix.SysctlUint32(name); err == nil && v == 0 {
			return name
		}
	}
	return ""
}
