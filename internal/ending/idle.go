package ending

import (
	"regexp"
	"slices"
	"strings"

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

// maxBeside is how many of the services that only have the name as a word are
// explained beside what runs.
const maxBeside = 3

// perConnection is a service that systemd starts for one connection, as
// sshd@12-10.0.0.5:22-10.0.0.7:5022.service: that one failed says little.
var perConnection = regexp.MustCompile(`@\d+-`)

// Failed explains the services that go by name and are down without anyone
// having asked for it, and with containers also those: what a lookup of name
// may have been about though it found something that runs. Those called exactly
// that come alone; without any, those that have it as a word of their name do,
// unless exact is set. late is as in Report.
func Failed(name string, exact, containers bool) (failed []model.Ending, late string) {
	s := search{name: strings.TrimSpace(name), exact: true, soon: true, called: true}
	var whole, word []idleService
	for _, i := range listIdle(s.name) {
		if !i.failed {
			continue
		}
		switch names := append([]string{i.name}, i.also...); {
		case s.matches(names...) == matchExact:
			if i.isIdle() {
				whole = append(whole, i)
			}
		// macOS's own jobs exit with errors as a matter of course.
		case !exact && len(word) < maxBeside && !perConnection.MatchString(i.name) && !strings.HasPrefix(i.name, "com.apple.") &&
			(search{name: s.name}).matches(names...) >= matchWord && i.isIdle():
			word = append(word, i)
		}
	}
	var r results
	least := matchExact
	switch {
	case len(whole) > 0:
		r = searchSystem(s)
	case len(word) > 0:
		s.exact, least = false, matchWord
		for _, i := range word {
			s.only = append(s.only, i.name)
		}
		r = searchSystem(s)
		r.found = slices.DeleteFunc(r.found, func(f found) bool {
			return !slices.ContainsFunc(word, func(i idleService) bool { return f.Name == i.name || slices.Contains(i.also, f.Name) })
		})
		s.exact = true // for the containers
	}
	if containers {
		r = r.with(containerEndings(s))
	}
	r.found = slices.DeleteFunc(r.found, func(f found) bool {
		return f.match < least || f.container != "" && f.match != matchExact || f.Type == model.SourceUnknown || !f.State.Bad()
	})
	report := r.report(maxFull, BootTime())
	// The details may show that somebody asked for it after all.
	return slices.DeleteFunc(report.Endings, func(e model.Ending) bool { return !e.State.Bad() }), r.late
}
