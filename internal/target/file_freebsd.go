package target

import (
	"path/filepath"

	procpkg "github.com/pranshuparmar/witr/internal/proc"
)

// ResolveFile finds the processes that have the file open, from their
// descriptor tables (as fstat does).
func ResolveFile(path string) ([]int, error) {
	absPath, err := filepath.Abs(path)
	if err != nil {
		absPath = path
	}
	pids, err := procpkg.FileHolders(absPath)
	if err != nil || len(pids) == 0 {
		return nil, noHolderError(absPath)
	}
	return pids, nil
}
