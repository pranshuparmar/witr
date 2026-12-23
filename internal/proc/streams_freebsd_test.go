//go:build freebsd

package proc

import (
	"encoding/binary"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"testing"
)

// streamRecord is a descriptor's record: a vnode of vnode type vtype, or
// another descriptor type.
func streamRecord(fd, typ, vtype, flags int, dev, ino uint64, path string) []byte {
	b := filedescRecord(typ, flags, dev, ino, path)
	binary.NativeEndian.PutUint32(b[kfFDOff:], uint32(int32(fd)))
	binary.NativeEndian.PutUint32(b[kfFileTypeOff:], uint32(vtype))
	return b
}

func TestStreamsFromRecords(t *testing.T) {
	stat := func(path string) (uint64, uint64, error) {
		switch path {
		case "/var/log/nginx/error.log":
			return 7, 70, nil
		case "/var/log/renamed.log":
			return 7, 99, nil
		case "/root/app.log":
			return 0, 0, fs.ErrPermission
		}
		return 0, 0, fs.ErrNotExist
	}
	recs := fileRecords(slices.Concat(
		streamRecord(kfFDTypeText, kfTypeVnode, kfVTypeReg, kfFlagRead, 7, 1, "/usr/local/sbin/nginx"),
		streamRecord(1, kfTypeVnode, 4, kfFlagRead|kfFlagWrite, 3, 4, "/dev/null"), // a character device
		streamRecord(2, kfTypeVnode, kfVTypeReg, kfFlagWrite, 7, 70, "/var/log/nginx/error.log"),
		streamRecord(3, kfTypeVnode, kfVTypeReg, kfFlagRead, 7, 71, "/var/db/data"),
	))
	if got := streamOf(recs, 1, stat); got.Kind != StreamOther {
		t.Errorf("/dev/null: %+v, want nowhere", got)
	}
	if got := streamOf(recs, 2, stat); got.Kind != StreamFile || got.Path != "/var/log/nginx/error.log" || got.Deleted || got.ID != "7:70" {
		t.Errorf("error.log: %+v", got)
	}
	if got := streamOf(recs, 0, stat); got.Kind != StreamOther {
		t.Errorf("closed: %+v", got)
	}
	pipe := fileRecords(streamRecord(1, kfTypePipe, 0, kfFlagRead|kfFlagWrite, 0, 0, ""))
	if got := streamOf(pipe, 1, stat); got.Kind != StreamPipe {
		t.Errorf("pipe: %+v", got)
	}
	// A file read-only, one the name cache can't name, one renamed over.
	for _, r := range []fileRecord{
		{fd: 1, typ: kfTypeVnode, vtype: kfVTypeReg, path: "/var/log/x.log"},
		{fd: 1, typ: kfTypeVnode, vtype: kfVTypeReg, write: true},
	} {
		if got := fileStream(r, stat); got.Kind != StreamOther {
			t.Errorf("%+v: %+v, want no file", r, got)
		}
	}
	if got := fileStream(fileRecord{typ: kfTypeVnode, vtype: kfVTypeReg, write: true, dev: 7, ino: 98, path: "/var/log/renamed.log"}, stat); !got.Deleted {
		t.Errorf("renamed over: %+v, want deleted", got)
	}
	if got := fileStream(fileRecord{typ: kfTypeVnode, vtype: kfVTypeReg, write: true, dev: 7, ino: 70, path: "/var/log/nginx/error.log", gone: true}, stat); !got.Deleted {
		t.Errorf("no links: %+v, want deleted", got)
	}
	if got := fileStream(fileRecord{typ: kfTypeVnode, vtype: kfVTypeReg, write: true, dev: 7, ino: 70, gone: true}, stat); got.Kind != StreamFile || !got.Deleted || got.Path != "" || got.ID != "7:70" {
		t.Errorf("no links and no name (UFS forgets a deleted file's): %+v, want a deleted file", got)
	}
	if got := fileStream(fileRecord{typ: kfTypeVnode, vtype: kfVTypeReg, dev: 7, ino: 70, gone: true}, stat); got.Kind != StreamOther {
		t.Errorf("a deleted file open for reading: %+v, want no file", got)
	}
	if got := fileStream(fileRecord{typ: kfTypeVnode, vtype: kfVTypeReg, write: true, dev: 7, ino: 70, path: "/var/log/none.log"}, stat); !got.Deleted {
		t.Errorf("nothing at its path: %+v, want deleted", got)
	}
	if got := fileStream(fileRecord{typ: kfTypeVnode, vtype: kfVTypeReg, write: true, dev: 7, ino: 70, path: "/root/app.log"}, stat); got.Kind != StreamFile || got.Deleted {
		t.Errorf("a folder the user can't enter: %+v, want the file, not deleted", got)
	}
}

// daemon -o: daemon's output file is open past the standard descriptors for
// appending only, and not in its child; its pidfile is locked, and what
// whoever started daemon had open is in the child too, or open another way.
func TestDaemonFile(t *testing.T) {
	stat := func(string) (uint64, uint64, error) { return 7, 50, nil }
	out := fileRecord{fd: 4, typ: kfTypeVnode, vtype: kfVTypeReg, write: true, append: true, dev: 7, ino: 50, path: "/var/log/app.log"}
	pid := fileRecord{fd: 3, typ: kfTypeVnode, vtype: kfVTypeReg, write: true, locked: true, dev: 7, ino: 51, path: "/var/run/app.pid"}
	null := fileRecord{fd: 1, typ: kfTypeVnode, vtype: 4, write: true, path: "/dev/null"}
	if s, ok := daemonFile([]fileRecord{null, pid, out}, nil, stat); !ok || s.Path != "/var/log/app.log" {
		t.Errorf("daemon -o -P: %+v, %v", s, ok)
	}
	if _, ok := daemonFile([]fileRecord{null, pid}, nil, stat); ok {
		t.Error("daemon without -o has no output file")
	}
	other := out
	other.fd, other.ino, other.path = 9, 52, "/home/u/other.log"
	if _, ok := daemonFile([]fileRecord{out, other}, nil, stat); ok {
		t.Error("two candidates: none is sure")
	}
	if s, ok := daemonFile([]fileRecord{null, other}, []fileRecord{null, other}, stat); ok {
		t.Errorf("a file daemon's starter had open, without -o: %+v, want none", s)
	}
	if s, ok := daemonFile([]fileRecord{out, other}, []fileRecord{other}, stat); !ok || s.Path != "/var/log/app.log" {
		t.Errorf("-o beside a file daemon's starter had open: %+v, %v", s, ok)
	}
	// The child closed its copy: daemon's kqueue came before the file, but
	// after its own.
	kqueue := fileRecord{fd: 5, typ: kfTypeKqueue}
	if s, ok := daemonFile([]fileRecord{null, kqueue, other}, nil, stat); ok {
		t.Errorf("a file daemon's starter had open and its child closed: %+v, want none", s)
	}
	if s, ok := daemonFile([]fileRecord{null, out, kqueue, other}, nil, stat); !ok || s.Path != "/var/log/app.log" {
		t.Errorf("-o beside such a file: %+v, %v", s, ok)
	}
	for what, change := range map[string]func(*fileRecord){
		"not for appending": func(r *fileRecord) { r.append = false },
		"also for reading":  func(r *fileRecord) { r.read = true },
	} {
		r := out
		change(&r)
		if s, ok := daemonFile([]fileRecord{r}, nil, stat); ok {
			t.Errorf("a file open %s: %+v, want none", what, s)
		}
	}
}

// A file the kernel has no name for is found by its inode in the folders its
// output may be in; one that isn't there stays without a name.
func TestNameFiles(t *testing.T) {
	empty, dir := t.TempDir(), t.TempDir()
	for i := range 300 { // more than one read's worth of a small folder
		if err := os.WriteFile(filepath.Join(dir, "file"+strconv.Itoa(i)), nil, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	log := filepath.Join(dir, "server.log")
	if err := os.WriteFile(log, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	dev, ino, err := statFile(log)
	if err != nil {
		t.Fatal(err)
	}
	rec := func(fd int, dev, ino uint64) fileRecord {
		return fileRecord{fd: fd, typ: kfTypeVnode, vtype: kfVTypeReg, write: true, dev: dev, ino: ino}
	}
	recs := []fileRecord{rec(1, dev, ino), rec(2, dev, 1<<62), rec(1, dev+1, ino), rec(9, dev, ino)}
	nameFiles(recs, 1, 2, func() []string { return []string{"", "relative", "/nonexistent", log, empty, dir} })
	for i, want := range []string{log, "", "", ""} {
		if recs[i].path != want {
			t.Errorf("record %d: %q, want %q", i, recs[i].path, want)
		}
	}
}

// The test's own descriptors read, whatever they point to.
func TestReadStreamsLive(t *testing.T) {
	if s := readStreams(os.Getpid(), nil); s.Stdout.Kind == StreamUnknown {
		t.Errorf("own streams unreadable: %+v", s)
	}
}
