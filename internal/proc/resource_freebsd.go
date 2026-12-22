//go:build freebsd

package proc

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/pranshuparmar/witr/internal/batch"
	"github.com/pranshuparmar/witr/internal/sysbin"
	"github.com/pranshuparmar/witr/pkg/model"
)

// GetResourceContext returns resource usage context for a process
// FreeBSD implementation - basic support
func GetResourceContext(pid int) *model.ResourceContext {
	// FreeBSD doesn't have macOS-style power assertions or thermal monitoring
	// Could potentially check CPU temperature via sysctl dev.cpu.*.temperature
	// but this is not process-specific

	// MemoryUsage, shown as Private memory, stays unset: ps gives only the
	// resident size, already the Resident line, and private memory is
	// several times smaller.
	if fields := cpuAndRSS(pid); len(fields) >= 2 {
		if cpu, err := strconv.ParseFloat(fields[0], 64); err == nil {
			return &model.ResourceContext{CPUUsage: cpu}
		}
	}
	return nil
}

// cpuAndRSS returns pid's CPU percentage and resident size (KB) as ps prints
// them, or nil.
func cpuAndRSS(pid int) []string {
	if batch.Active() {
		row, _ := psRow(pid, "%cpu=,rss=")
		return row
	}
	cmd := sysbin.Command("ps", "-p", fmt.Sprintf("%d", pid), "-o", "%cpu,rss")
	cmd.Env = buildEnvForPS()
	out, err := cmd.Output()
	if err != nil {
		return nil
	}
	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	return strings.Fields(lines[len(lines)-1])
}
