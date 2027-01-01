package target

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"

	procpkg "github.com/pranshuparmar/witr/internal/proc"
)

// lsof is procpkg.Lsof; a variable for tests.
var lsof = procpkg.Lsof

func ResolveFile(path string) ([]int, error) {
	// Before filepath.Abs, which looks at the working folder for a relative path.
	if !diskAnswers(path) {
		return nil, silentDisk(path)
	}
	// Absolute path so a leading-dash path can't be parsed as an lsof option.
	absPath, err := filepath.Abs(path)
	if err != nil {
		absPath = path
	}

	// lsof can't find a named pipe by its name, nor a Unix socket unless
	// it's given exactly the name the socket was bound to: those are found
	// in the processes' descriptors.
	if fi, err := os.Stat(absPath); err == nil {
		var holders func(string) ([]int, error)
		switch mode := fi.Mode(); {
		case mode&fs.ModeNamedPipe != 0:
			holders = procpkg.NamedPipeHolders
		case mode&fs.ModeSocket != 0:
			holders = procpkg.UnixSocketHolders
		}
		if holders != nil {
			pids, err := holders(absPath)
			if err != nil || len(pids) == 0 {
				return nil, noHolderError(absPath)
			}
			return pids, nil
		}
	}

	out, err := lsof("-F", "p", absPath)
	if errors.Is(err, procpkg.ErrLsofSilent) {
		return nil, fmt.Errorf("can't tell which process holds %s: %w", absPath, err)
	}
	if err != nil {
		if exitError, ok := err.(*exec.ExitError); ok && exitError.ExitCode() == 1 {
			return nil, noHolderError(absPath)
		}
		return nil, fmt.Errorf("lsof failed: %w", err)
	}

	var pids []int
	lines := strings.Split(string(out), "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "p") {
			pidStr := line[1:]
			pid, err := strconv.Atoi(pidStr)
			if err == nil {
				pids = append(pids, pid)
			}
		}
	}

	if len(pids) == 0 {
		return nil, noHolderError(absPath)
	}
	return pids, nil
}
