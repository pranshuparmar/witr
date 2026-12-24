//go:build darwin

package proc

import (
	"errors"

	"github.com/pranshuparmar/witr/pkg/model"
)

// ReadExtendedInfo assembles the additional process facts.
// Child PID discovery is handled by the caller to avoid redundant process scans.
func ReadExtendedInfo(pid int) (*model.MemoryInfo, *model.IOStats, []string, int, uint64, int, error) {
	memInfo, threadCount, memErr := readDarwinTaskInfo(pid)
	fdCount, fileDescs, fdErr := readDarwinFDs(pid)
	ioStats, ioErr := readDarwinIO(pid)
	const fdLimit = 0 // unknown: see FDLimitKnown

	if memErr != nil && fdErr != nil && ioErr != nil {
		return memInfo, ioStats, fileDescs, fdCount, fdLimit, threadCount, errors.Join(memErr, fdErr, ioErr)
	}

	return memInfo, ioStats, fileDescs, fdCount, fdLimit, threadCount, nil
}
