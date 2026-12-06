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

	ctx := &model.ResourceContext{}

	if fields := cpuAndRSS(pid); len(fields) >= 2 {
		if cpu, err := strconv.ParseFloat(fields[0], 64); err == nil {
			ctx.CPUUsage = cpu
		}
		if rssKB, err := strconv.ParseUint(fields[1], 10, 64); err == nil {
			ctx.MemoryUsage = rssKB * 1024
		}
	}

	if ctx.CPUUsage > 0 || ctx.MemoryUsage > 0 {
		return ctx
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
