//go:build freebsd

package source

import "time"

// LoginLogFast is whether reading sshd's log takes no noticeable time.
const LoginLogFast = true

var authLogFiles = []string{"/var/log/auth.log"}

// readLoginLog finds the login sshd's process pid let in, in the system's
// log, which takes root to read.
func readLoginLog(pid int, started time.Time, fits func(*loginRecord) bool) *loginRecord {
	return fileLoginRecord(pid, started, fits)
}
