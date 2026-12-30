package target

import (
	"strings"
	"time"

	"github.com/pranshuparmar/witr/internal/batch"
)

// Service is a running service, by a name that its service manager has for it
// and that a lookup finds it by too: a systemd unit, a launchd job, an rc.d or
// a Windows service. Its process can be called anything, such as node.
type Service struct {
	Name string
	PIDs []int // what a lookup of Name explains
}

// serviceNamesRead are the names of the running services when last listed: a
// command line can have several names that nothing goes by.
var serviceNamesRead batch.Cached[[]string]

// Services are the running services whose name alike accepts. Only those are
// asked for their processes, which can start a program for each.
func Services(alike func(name string) bool) []Service {
	var out []Service
	for _, name := range serviceNamesRead.Get(5*time.Second, serviceNames) {
		if !alike(name) {
			continue
		}
		if pids := servicePIDs(name); len(pids) > 0 {
			out = append(out, Service{Name: name, PIDs: pids})
		}
	}
	return out
}

// MisspeltService is Misspelt for the name of a service, which can be typed as
// systemd's units are called.
func MisspeltService(typed, name string) (distance int, ok bool) {
	if d, ok := Misspelt(typed, name); ok {
		return d, true
	}
	if unit, ok := strings.CutSuffix(typed, ".service"); ok {
		return Misspelt(unit, name)
	}
	return 0, false
}
