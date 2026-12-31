//go:build darwin

package target

import (
	"maps"
	"slices"
	"strings"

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

// serviceCalled is what a lookup takes for the names of the job labelled label,
// and the text whose words it goes by: without the com. or org. that so many
// begin with. macOS's own jobs go by their labels alone, since their programs
// are called much the same.
func serviceCalled(label string) (whole []string, words string) {
	if strings.HasPrefix(label, "com.apple.") {
		return []string{label}, ""
	}
	words = label
	if _, rest, ok := strings.Cut(label, "."); ok && strings.Contains(rest, ".") {
		words = rest
	}
	return []string{label, launchd.LastPart(label)}, words // jobLabel has the other label of a Homebrew service
}
