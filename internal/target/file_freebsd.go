package target

import (
	"io/fs"
	"os"
	"path/filepath"

	procpkg "github.com/pranshuparmar/witr/internal/proc"
)

// ResolveFile finds the processes that have the file open, from their
// descriptor tables (as fstat does). A Unix socket's are the processes with
// a socket bound to it.
func ResolveFile(path string) ([]int, error) {
	// Before filepath.Abs, which looks at the working folder for a relative path.
	if !diskAnswers(path) {
		return nil, silentDisk(path)
	}
	absPath, err := filepath.Abs(path)
	if err != nil {
		absPath = path
	}
	holders := procpkg.FileHolders
	if fi, err := os.Stat(absPath); err == nil && fi.Mode()&fs.ModeSocket != 0 {
		holders = procpkg.UnixSocketHolders
	}
	pids, err := holders(absPath)
	if err != nil || len(pids) == 0 {
		return nil, noHolderError(absPath)
	}
	return pids, nil
}
