//go:build freebsd

package proc

import "github.com/pranshuparmar/witr/pkg/model"

// GetResourceContext returns the resource usage context of p, a process that
// ReadProcess read. FreeBSD has neither macOS's power assertions nor its thermal
// state. MemoryUsage, shown as Private memory, stays unset: ps gives only the
// resident size, already the Resident line, and private memory is several times
// smaller.
func GetResourceContext(p model.Process) *model.ResourceContext {
	return &model.ResourceContext{CPUUsage: p.CPUPercent}
}
