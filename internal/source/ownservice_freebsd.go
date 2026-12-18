//go:build freebsd

package source

import "github.com/pranshuparmar/witr/pkg/model"

// ownService reports whether top, the top of a service's wrapper, is an rc.d
// service's own process: its pidfile names top, or names the daemon(8) that
// started top (daemon -P).
func ownService(top, starter model.Process) bool {
	return top.Service != "" || isDaemon8(starter) && starter.Service != ""
}

// adoptedService reports whether p, whose starter exited, is an rc.d
// service's own process: a script its rc.d script ran with & and named in
// its pidfile. A nohup'd job has no pidfile naming it.
func adoptedService(p model.Process) bool { return p.Service != "" }
