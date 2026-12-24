//go:build darwin

package proc

import (
	"io/fs"
	"os"
	"testing"
)

func TestVnodeStream(t *testing.T) {
	stat := func(path string) (uint64, uint64, error) {
		switch path {
		case "/Users/u/app.log":
			return 16777230, 4242, nil
		case "/private/closed/app.log":
			return 0, 0, fs.ErrPermission
		}
		return 0, 0, fs.ErrNotExist
	}
	log := vnodeInfo{openFlags: openFlagWrite, dev: 16777230, ino: 4242, vtype: vnodeTypeRegular, path: "/Users/u/app.log"}
	if got := vnodeStream(log, 1, stat); got.Kind != StreamFile || got.Path != log.path || got.Deleted || got.ID != "16777230:4242" {
		t.Errorf("log: %+v", got)
	}
	if got := vnodeStream(log, 0, stat); !got.Deleted {
		t.Errorf("no links: %+v, want deleted", got)
	}
	renamed := log
	renamed.ino = 4241
	if got := vnodeStream(renamed, 1, stat); !got.Deleted {
		t.Errorf("a new file renamed over it: %+v, want deleted", got)
	}
	moved := log
	moved.path = "/Users/u/none.log"
	if got := vnodeStream(moved, 1, stat); !got.Deleted {
		t.Errorf("nothing at its path: %+v, want deleted", got)
	}
	closed := log
	closed.path = "/private/closed/app.log"
	if got := vnodeStream(closed, 1, stat); got.Kind != StreamFile || got.Deleted {
		t.Errorf("a folder the user can't enter: %+v, want the file, not deleted", got)
	}
	readOnly := log
	readOnly.openFlags = openFlagRead
	if got := vnodeStream(readOnly, 1, stat); got.Kind != StreamOther {
		t.Errorf("read-only: %+v, want no file", got)
	}
	tty := vnodeInfo{openFlags: openFlagRead | openFlagWrite, vtype: 4, path: "/dev/ttys001"}
	if got := vnodeStream(tty, 1, stat); got.Kind != StreamOther {
		t.Errorf("terminal: %+v", got)
	}
}

// witr's own descriptors read, whatever they point to.
func TestReadStreamsSelf(t *testing.T) {
	if s := readStreams(os.Getpid(), nil); s.Stdout.Kind == StreamUnknown && s.Stderr.Kind == StreamUnknown {
		t.Errorf("own streams unreadable: %+v", s)
	}
}
