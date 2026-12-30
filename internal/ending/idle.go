package ending

import (
	"slices"
	"strings"

	procpkg "github.com/pranshuparmar/witr/internal/proc"
	"github.com/pranshuparmar/witr/pkg/model"
)

// idleService is a service that isn't running, as its manager lists it: next
// to nothing to ask, where why it isn't running takes the logs too.
type idleService struct {
	name string // a lookup of it explains the service
	// also are other names that a lookup takes for the service's own.
	also []string
	// short are those of also that people type for it, and so misspell.
	short []string
	// failed is whether it may have ended badly, which only the logs settle.
	failed bool
	// idle checks that it isn't running, where that takes longer than to list
	// it; nil when the list says so.
	idle func() bool
}

func (s idleService) isIdle() bool { return s.idle == nil || s.idle() }

// listIdle is idleServices, which lists all, or with a name at least those that
// are called that, and searchSystem systemEndings; variables for
// tests.
var (
	listIdle     = idleServices
	searchSystem = systemEndings
)

// IdleNames are the names that alike accepts of the services that aren't
// running, one for each.
func IdleNames(alike func(name string) bool) []string {
	var names []string
	for _, s := range listIdle("") {
		called := append([]string{s.name}, s.short...)
		if i := slices.IndexFunc(called, alike); i >= 0 && !slices.Contains(names, called[i]) && s.isIdle() {
			names = append(names, called[i])
		}
	}
	return names
}

// Failed explains the services that are called exactly name and are down
// without anyone having asked for it, and with containers also those: what a
// lookup of name may have been about when it found something else, that runs.
// late is as in Report.
func Failed(name string, containers bool) (failed []model.Ending, late string) {
	s := search{name: strings.TrimSpace(name), exact: true, soon: true, called: true}
	var r results
	if slices.ContainsFunc(listIdle(s.name), func(i idleService) bool {
		return i.failed && s.matches(append(i.also, i.name)...) == matchExact && i.isIdle()
	}) {
		r = searchSystem(s)
	}
	if containers {
		r = r.with(containerEndings(s))
	}
	r.found = slices.DeleteFunc(r.found, func(f found) bool {
		return f.match != matchExact || f.Type == model.SourceUnknown || !f.State.Bad()
	})
	report := r.report(maxFull, procpkg.BootTime())
	// The details may show that somebody asked for it after all.
	return slices.DeleteFunc(report.Endings, func(e model.Ending) bool { return !e.State.Bad() }), r.late
}
