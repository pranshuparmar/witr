//go:build darwin

package target

import (
	"maps"
	"slices"

	"github.com/pranshuparmar/witr/internal/launchd"
)

// serviceNames are the labels of the launchd jobs that run, without what
// launchd adds to those it starts several of. Apps' aren't among them: a lookup
// goes by the app's name.
func serviceNames() []string {
	labels := map[string]bool{}
	for _, domain := range launchd.UserDomains() {
		for _, j := range launchd.LoadedJobs(domain) {
			if j.PID > 0 && !launchd.IsApp(j.Label) {
				labels[launchd.CleanLabel(j.Label)] = true
			}
		}
	}
	return slices.Sorted(maps.Keys(labels))
}

// servicePIDs are the processes of the job labelled name, as jobPIDs has them.
func servicePIDs(name string) []int {
	var own, instances []int
	for _, domain := range launchd.UserDomains() {
		for _, j := range launchd.LoadedJobs(domain) {
			switch {
			case j.PID <= 0 || launchd.IsApp(j.Label):
			case j.Label == name:
				own = append(own, j.PID)
			case launchd.CleanLabel(j.Label) == name:
				instances = append(instances, j.PID)
			}
		}
	}
	if len(own) > 0 {
		return own[:1]
	}
	return instances
}

// serviceCalled is jobCalled; a variable for tests.
var serviceCalled = jobCalled
