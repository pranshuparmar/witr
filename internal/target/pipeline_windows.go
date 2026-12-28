//go:build windows

package target

import (
	"os"
	"time"

	procpkg "github.com/pranshuparmar/witr/internal/proc"
)

// pipelineSpread is how far apart a shell starts the programs of a pipeline
// at most.
const pipelineSpread = 2 * time.Second

// pipelineMates are the processes that seem to get witr's output (witr nginx |
// findstr nginx): their command lines say what the user looks for, not what
// they are. Windows doesn't tell who has a pipe's other end, so these are the
// programs that the same shell started at the same time, while witr writes to
// a pipe.
func pipelineMates(launchers map[int]bool, _ []int) map[int]bool {
	mates := map[int]bool{}
	if !isPipe(os.Stdout) && !isPipe(os.Stderr) {
		return mates
	}
	own, err := procpkg.ReadProcess(os.Getpid())
	if err != nil || own.StartedAt.IsZero() {
		return mates
	}
	list, _ := procpkg.SharedProcessSnapshot()
	for _, p := range list {
		if launchers[p.PPID] && !launchers[p.PID] && !p.StartedAt.IsZero() && p.StartedAt.Sub(own.StartedAt).Abs() < pipelineSpread {
			mates[p.PID] = true
		}
	}
	return mates
}

func isPipe(f *os.File) bool {
	info, err := f.Stat()
	return err == nil && info.Mode()&os.ModeNamedPipe != 0
}
