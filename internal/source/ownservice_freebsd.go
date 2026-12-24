//go:build freebsd

package source

import (
	"slices"

	"github.com/pranshuparmar/witr/pkg/model"
)

// ownService reports whether top, the top of a service's wrapper, is an rc.d
// service's own process: its pidfile names top, or names the daemon(8) that
// started top (daemon -P), or, when init started top, names a process below
// it: mysql-server's daemon -f (no pidfile option) becomes mysqld_safe, whose
// mysqld the pidfile names. A wrapper run by hand has a shell or sshd above
// it, and a nohup'd one outlived its starter.
func ownService(ancestry []model.Process, i int) bool {
	top, starter := ancestry[i], ancestry[i-1]
	if top.Service != "" || isDaemon8(starter) && starter.Service != "" {
		return true
	}
	return starter.PID == 1 && slices.ContainsFunc(ancestry[i+1:], func(p model.Process) bool { return p.Service != "" })
}

// sameService is true: what a service's process started belongs to it.
func sameService(_, _ model.Process) bool { return true }

// adoptedService reports whether p, whose starter exited, is an rc.d
// service's own process: a script its rc.d script ran with & and named in
// its pidfile. A nohup'd job has no pidfile naming it.
func adoptedService(p model.Process) bool { return p.Service != "" }
