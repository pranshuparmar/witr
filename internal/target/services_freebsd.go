//go:build freebsd

package target

import procpkg "github.com/pranshuparmar/witr/internal/proc"

// serviceNames are the rc.d services that run.
func serviceNames() []string { return procpkg.RcServiceNames() }

// servicePIDs is the main process of the service called name.
func servicePIDs(name string) []int { return oneService(resolveRcServicePID)(name) }

// serviceCalled is what a lookup takes for the names of the service called
// name, and the text whose words it goes by.
func serviceCalled(name string) (whole []string, words string) { return []string{name}, name }
