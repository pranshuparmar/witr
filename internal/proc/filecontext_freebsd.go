//go:build freebsd

package proc

import (
	"math"
	"strconv"
	"strings"

	"github.com/pranshuparmar/witr/pkg/model"
)

// GetFileContext returns file descriptor and lock info for a process
func GetFileContext(pid int) *model.FileContext {
	ctx := &model.FileContext{}

	// Open descriptors and their limit come from the kernel, as do locks
	// (locks_freebsd.go).
	if n, ok := kernelFDCount(pid); ok {
		ctx.OpenFiles = n
	}
	ctx.FileLimit = getFileLimit(pid)

	paths, unclear := pidLocks(pid)
	ctx.LockedFiles = paths
	ctx.LockNote = pidLockNote(runningAsRoot(), jailed(), unclear, filesOutOfSight(pid))

	// Only return if we have meaningful data to show
	// Show if: high file usage (>50% of limit) or has locks
	if len(ctx.LockedFiles) > 0 || ctx.LockNote != "" {
		return ctx
	}

	if ctx.FileLimit > 0 && ctx.OpenFiles > 0 {
		usagePercent := float64(ctx.OpenFiles) / float64(ctx.FileLimit) * 100
		if usagePercent > 50 {
			return ctx
		}
	}

	return nil
}

// getFileLimit returns the process's soft limit on open files (0 for none),
// or the system's per-process limit when it can't be read.
func getFileLimit(pid int) int {
	if limit, ok := kernelFDLimit(pid); ok {
		return int(min(limit, uint64(math.MaxInt32)))
	}
	out, err := sharedOutput("sysctl", "-n", "kern.maxfilesperproc")
	if err == nil {
		if limit, err := strconv.Atoi(strings.TrimSpace(string(out))); err == nil {
			return limit
		}
	}
	return 0
}
