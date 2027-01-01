package target

import procpkg "github.com/pranshuparmar/witr/internal/proc"

// serviceNames are the services that run, by their own names and the ones the
// Services console shows.
func serviceNames() []string { return procpkg.RunningServiceNames() }

// servicePIDs are the processes of the services called name.
func servicePIDs(name string) []int { return procpkg.ServicePIDs(name) }

// serviceCalled has a service go by its name alone. A variable for tests.
var serviceCalled = func(name string) (whole []string, words string) { return []string{name}, name }
