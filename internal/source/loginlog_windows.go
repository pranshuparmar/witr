//go:build windows

package source

import "time"

// LoginLogFast is whether reading sshd's log takes no noticeable time.
const LoginLogFast = true

var authLogFiles []string

// readLoginLog finds the login sshd's process pid let in. Windows keeps
// sshd's messages in an event log that witr doesn't read.
func readLoginLog(int, time.Time, func(*loginRecord) bool) *loginRecord { return nil }
