//go:build linux

package source

import "github.com/pranshuparmar/witr/pkg/model"

// ownService reports whether top, the top of a service's wrapper, is the
// service's own process: it runs in a .service its starter doesn't. A shell
// in a terminal or tmux run as a service shares the service with them.
func ownService(ancestry []model.Process, i int) bool {
	top, starter := ancestry[i], ancestry[i-1]
	return top.Service != "" && starter.Service != top.Service
}

// sameService reports whether p, which main started, is still in main's
// service: a login or an app launch moves a process to a scope of its own.
func sameService(main, p model.Process) bool {
	return p.Service != "" && p.Service == main.Service
}

// adoptedService reports whether p, whose starter exited, is its service's
// main process, as systemd tracks it: a script a Type=forking service's start
// command ran with & and named in its PIDFile. A nohup job typed in a
// terminal the service hosts is in the service's .service too, but isn't its
// main process.
func adoptedService(p model.Process) bool {
	return p.Service != "" && unitMainPID(p) == p.PID
}
