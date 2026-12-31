package target

import procpkg "github.com/pranshuparmar/witr/internal/proc"

// serviceNames are the services that run, by their own names and the ones the
// Services console shows.
func serviceNames() []string { return procpkg.RunningServiceNames() }

// servicePIDs are the processes of the services called name.
func servicePIDs(name string) []int { return procpkg.ServicePIDs(name) }

// serviceCalled is what a lookup takes for the names of the service called
// name, and the text whose words it goes by.
func serviceCalled(name string) (whole []string, words string) { return []string{name}, name }
