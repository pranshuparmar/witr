//go:build unix

package safefile

import (
	"os"
	"syscall"
)

// open opens path for reading without following a final symlink and without
// waiting for a writer, so a FIFO doesn't block: Read then refuses it.
func open(path string) (*os.File, error) {
	return os.OpenFile(path, os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
}
