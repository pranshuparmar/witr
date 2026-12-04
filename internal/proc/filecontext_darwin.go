//go:build darwin

package proc

import (
	"github.com/pranshuparmar/witr/pkg/model"
)

// GetFileContext returns file descriptor and lock info for a process. macOS
// doesn't let witr read another process's open-file limit (see FDLimitKnown),
// so there's no headroom to judge the count against: the context is worth
// showing only for its locks.
func GetFileContext(pid int) *model.FileContext {
	ctx := &model.FileContext{FileLimitUnknown: true}
	ctx.LockedFiles = getLockedFiles(pid)
	if len(ctx.LockedFiles) == 0 {
		return nil
	}
	ctx.OpenFiles = getOpenFileCount(pid)
	return ctx
}

// getOpenFileCount returns how many descriptors the process has open.
func getOpenFileCount(pid int) int {
	fds, err := listFDs(pid)
	if err != nil {
		return 0
	}
	return len(fds)
}

// getLockedFiles returns the files the process holds a lock on, read from
// the kernel as ListLockedFiles does.
func getLockedFiles(pid int) []string {
	return lockedPathsOf(pid, newLockProbeGuard())
}
