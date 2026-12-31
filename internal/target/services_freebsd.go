//go:build freebsd

package target

import procpkg "github.com/pranshuparmar/witr/internal/proc"

// serviceNames are the rc.d services that run.
func serviceNames() []string { return procpkg.RcServiceNames() }

// servicePIDs is the main process of the service called name.
func servicePIDs(name string) []int { return oneService(resolveRcServicePID)(name) }

// serviceCalled has a service go by the name its script gives itself, too. A
// variable for tests.
var serviceCalled = func(name string) (whole []string, words string) {
	whole = []string{name}
	if own := procpkg.RcOwnName(name); own != "" {
		whole = append(whole, own) // mysql, of the script mysql-server
	}
	return whole, name
}
