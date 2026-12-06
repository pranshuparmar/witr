//go:build darwin || windows

package proc

import "github.com/pranshuparmar/witr/pkg/model"

// ContainerProcesses returns which of pids run in container m: none, since
// nothing here ties a host process to a container (the same limit as
// --container, which then shows the runtime's view of it).
func ContainerProcesses(*model.ContainerMatch, []int) []int { return nil }
