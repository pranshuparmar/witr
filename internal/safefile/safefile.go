// Package safefile reads small files that someone other than witr's user may
// control: pidfiles in a service's own folder, a pm2 home named by a process
// title, a .git in a process's working folder. As root, a plain read of such
// a path could be made to block forever (a FIFO) or never end (a link to
// /dev/zero), so Read opens only a regular file, never through a symlink, and
// reads at most max bytes.
package safefile

import (
	"bytes"
	"errors"
	"fmt"
	"io"
)

// ErrNotRegular is Read's error for a path that isn't a regular file.
var ErrNotRegular = errors.New("not a regular file")

// ErrTooLarge is Read's error for a file over the limit.
var ErrTooLarge = errors.New("file too large")

// Read returns the contents of the regular file at path, at most max bytes:
// ErrTooLarge for more, ErrNotRegular for anything else at path (a FIFO, a
// device, a folder), and an error for a symlink.
func Read(path string, max int64) ([]byte, error) {
	f, err := open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	fi, err := f.Stat()
	if err != nil {
		return nil, err
	}
	if !fi.Mode().IsRegular() {
		return nil, fmt.Errorf("%s: %w", path, ErrNotRegular)
	}
	if fi.Size() > max {
		return nil, fmt.Errorf("%s: %w", path, ErrTooLarge)
	}
	data, err := io.ReadAll(io.LimitReader(f, max+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > max {
		return nil, fmt.Errorf("%s: %w", path, ErrTooLarge)
	}
	return data, nil
}

// Tail returns the last max bytes of the regular file at path, from the first
// whole line on when the file is longer, with the same checks as Read.
func Tail(path string, max int64) ([]byte, error) {
	f, err := open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	fi, err := f.Stat()
	if err != nil {
		return nil, err
	}
	if !fi.Mode().IsRegular() {
		return nil, fmt.Errorf("%s: %w", path, ErrNotRegular)
	}
	start := fi.Size() - max
	if start <= 0 {
		return io.ReadAll(io.LimitReader(f, max))
	}
	data := make([]byte, max)
	n, err := f.ReadAt(data, start)
	if err != nil && !errors.Is(err, io.EOF) {
		return nil, err
	}
	data = data[:n]
	if i := bytes.IndexByte(data, '\n'); i >= 0 {
		data = data[i+1:]
	}
	return data, nil
}
