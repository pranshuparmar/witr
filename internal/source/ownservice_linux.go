//go:build linux

package source

import "github.com/pranshuparmar/witr/pkg/model"

// ownService reports whether top, the top of a service's wrapper, is the
// service's own process: it runs in a .service its starter doesn't. A shell
// in a terminal or tmux run as a service shares the service with them.
func ownService(top, starter model.Process) bool {
	return top.Service != "" && starter.Service != top.Service
}

// adoptedService is false: a nohup job typed in a service's terminal is in
// the service's .service too, so a starter that exited leaves p a shell.
func adoptedService(model.Process) bool { return false }
