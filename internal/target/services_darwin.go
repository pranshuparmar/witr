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

// servicePIDs are the processes of the job labelled name.
func servicePIDs(name string) []int { return jobPIDs(name) }
