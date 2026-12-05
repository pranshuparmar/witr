//go:build windows

package safefile

import "os"

// open opens path for reading. Read refuses anything but a regular file.
func open(path string) (*os.File, error) {
	return os.Open(path)
}
