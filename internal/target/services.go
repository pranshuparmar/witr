package target

import (
	"slices"
	"strings"
	"time"

	"github.com/pranshuparmar/witr/internal/batch"
	"github.com/pranshuparmar/witr/internal/launchd"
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

// nameOf is the first of the names of the running service called service that
// is accepts, "" for none. serviceCalled is what a lookup takes for those names,
// that one first, and the text whose words the service goes by.
func nameOf(service string, is func(name string) bool) string {
	names, _ := serviceCalled(service)
	if i := slices.IndexFunc(names, is); i >= 0 {
		return names[i]
	}
	return ""
}

// jobCalled is serviceCalled for the launchd job labelled label. Its words are
// those without the com. or org. that so many begin with. macOS's own jobs go
// by their labels alone, since their programs are called much the same.
func jobCalled(label string) (whole []string, words string) {
	whole = []string{label}
	if strings.HasPrefix(label, "com.apple.") {
		return whole, ""
	}
	if last := launchd.LastPart(label); !isNumber(last) { // jobLabel has the other label of a Homebrew service
		whole = append(whole, last)
	}
	words = label
	if _, rest, ok := strings.Cut(label, "."); ok && strings.Contains(rest, ".") {
		words = rest
	}
	return whole, words
}

// isNumber reports whether s has nothing but digits, if it has anything.
func isNumber(s string) bool { return strings.Trim(s, "0123456789") == "" }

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

// serviceFit is how closely name, in any case, fits a running service, by what
// finds it when it isn't running too: its whole name, a word of it or the start
// of one. A number is more often a PID, a port or a user's than what somebody
// calls user@1000.service, so it has to be the whole name.
func serviceFit(service, name string) Fit {
	if name = strings.TrimSpace(name); isNumber(name) && name != service {
		return NoFit
	}
	whole, words := serviceCalled(service)
	if unit := strings.TrimSuffix(name, ".service"); unit != "" && slices.ContainsFunc(whole, func(n string) bool { return strings.EqualFold(n, name) || strings.EqualFold(n, unit) }) {
		return IsName
	}
	if fit := NameFit(words, name); fit == IsName || fit == NameWord || fit == NameStart {
		return fit
	}
	return NoFit
}

// withServices adds to found, the processes that name fits, those of the
// running services that it fits. Only when no process goes by that name: what
// a service runs can be called anything.
func withServices(name string, found []Found) []Found {
	return WithServices(name, found, runningServices)
}

// WithServices is withServices for the running services that running gives.
func WithServices(name string, found []Found, running func(alike func(name string) bool) []Service) []Found {
	if len(keep(found, func(f Fit) bool { return f.Explains() && f.ByName() })) > 0 {
		return found
	}
	fits := map[int]Fit{}
	for _, f := range found {
		fits[f.PID] = f.Fit
	}
	for _, s := range running(func(n string) bool { return serviceFit(n, name) != NoFit }) {
		for _, pid := range s.PIDs {
			fits[pid] = closer(fits[pid], serviceFit(s.Name, name))
		}
	}
	return foundBy(fits)
}

// calledExactly is withServices for --exact.
func calledExactly(name string) []int {
	return CalledExactly(name, runningServices)
}

// CalledExactly is calledExactly for the running services that running gives.
func CalledExactly(name string, running func(alike func(name string) bool) []Service) []int {
	var pids []int
	for _, s := range running(func(n string) bool { return serviceFit(n, name) == IsName }) {
		pids = append(pids, s.PIDs...)
	}
	slices.Sort(pids)
	return slices.Compact(pids)
}

// runningServices is Services; a variable for tests.
var runningServices = Services
