//go:build linux

package source

import "github.com/pranshuparmar/witr/pkg/model"

// ownService reports whether top, the top of a service's wrapper, is the
// service's own process: it runs in a .service its starter doesn't. A shell
// in a terminal or tmux run as a service shares the service with them.
func ownService(top, starter model.Process) bool {
	return top.Service != "" && starter.Service != top.Service
}
