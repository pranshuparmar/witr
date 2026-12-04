package target

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"

	procpkg "github.com/pranshuparmar/witr/internal/proc"
)

// ResolveFile finds the processes that have the file open. A Unix socket's
// are the processes with a socket bound to it: a socket's descriptor links
// to "socket:[inode]", not to its file.
func ResolveFile(path string) ([]int, error) {
	absPath, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}

	if fi, err := os.Stat(absPath); err == nil && fi.Mode()&fs.ModeSocket != 0 {
		pids, err := procpkg.UnixSocketHolders(absPath)
		if err != nil || len(pids) == 0 {
			return nil, noHolderError(absPath)
		}
		return pids, nil
	}

	realPath, err := filepath.EvalSymlinks(absPath)
	if err != nil {
		realPath = absPath
	}

	var pids []int

	procDirs, err := os.ReadDir("/proc")
	if err != nil {
		return nil, fmt.Errorf("failed to read /proc: %w", err)
	}

	for _, d := range procDirs {
		if !d.IsDir() {
			continue
		}
		pid, err := strconv.Atoi(d.Name())
		if err != nil {
			continue
		}

		fdDir := filepath.Join("/proc", d.Name(), "fd")
		fds, err := os.ReadDir(fdDir)
		if err != nil {
			continue
		}

		for _, fd := range fds {
			linkPath, err := os.Readlink(filepath.Join(fdDir, fd.Name()))
			if err != nil {
				continue
			}

			if linkPath == realPath || linkPath == absPath {
				pids = append(pids, pid)
				break
			}
		}
	}

	if len(pids) == 0 {
		return nil, noHolderError(absPath)
	}

	return pids, nil
}
