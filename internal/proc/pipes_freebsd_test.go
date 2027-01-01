//go:build freebsd

package proc

import (
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

// Both ends of a named pipe have one ID too.
func TestPipeEndsNamed(t *testing.T) {
	path := filepath.Join(t.TempDir(), "fifo")
	if err := syscall.Mkfifo(path, 0o600); err != nil {
		t.Fatal(err)
	}
	open := func(flags int) int {
		f, err := os.OpenFile(path, flags, 0)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = f.Close() })
		return int(f.Fd())
	}
	r := open(os.O_RDONLY | syscall.O_NONBLOCK)
	w := open(os.O_WRONLY)
	ends, err := PipeEnds(os.Getpid())
	if err != nil {
		t.Fatal(err)
	}
	found := map[int]PipeEnd{}
	for _, e := range ends {
		found[e.FD] = e
	}
	if found[r].ID == "" || found[r].ID != found[w].ID || found[r].Write || !found[w].Write {
		t.Errorf("read end %+v, write end %+v", found[r], found[w])
	}
}
