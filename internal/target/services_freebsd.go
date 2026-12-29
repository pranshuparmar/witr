//go:build freebsd

package target

import procpkg "github.com/pranshuparmar/witr/internal/proc"

// serviceNames are the rc.d services that run.
func serviceNames() []string { return procpkg.RcServiceNames() }

// servicePIDs is the main process of the service called name.
func servicePIDs(name string) []int { return oneService(resolveRcServicePID)(name) }
