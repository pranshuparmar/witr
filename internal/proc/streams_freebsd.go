//go:build freebsd

package proc

import (
	"encoding/binary"
	"errors"
	"os"
	"strconv"
	"syscall"
)

// struct kinfo_file's descriptor types and a vnode's type (sys/user.h).
const (
	kfTypePipe    = 3   // KF_TYPE_PIPE
	kfFileTypeOff = 32  // kf_file_type, the vnode's type
	kfVTypeReg    = 1   // KF_VTYPE_VREG
	kfPipeAddrOff = 304 // kf_un.kf_pipe.kf_pipe_addr, which tells one pipe from another
)

// fileRecord is what witr reads of one kinfo_file record.
type fileRecord struct {
	fd, typ, vtype int
	write, locked  bool
	dev, ino       uint64
	path           string
	pipe           uint64 // a pipe's address
	gone           bool   // the file has no links left
}

// fileRecords reads the records of kern.proc.filedesc.
func fileRecords(buf []byte) []fileRecord {
	var out []fileRecord
	for len(buf) >= kfPathOff {
		size := readInt32(buf, kfStructSizeOff)
		if size < kfPathOff || size > len(buf) {
			break
		}
		rec := buf[:size]
		buf = buf[size:]
		flags := readInt32(rec, kfFlagsOff)
		var pipe uint64
		if readInt32(rec, kfTypeOff) == kfTypePipe {
			pipe = binary.NativeEndian.Uint64(rec[kfPipeAddrOff:])
		}
		out = append(out, fileRecord{
			pipe:   pipe,
			fd:     readInt32(rec, kfFDOff),
			typ:    readInt32(rec, kfTypeOff),
			vtype:  readInt32(rec, kfFileTypeOff),
			write:  flags&kfFlagWrite != 0,
			locked: flags&kfFlagHasLock != 0,
			dev:    binary.NativeEndian.Uint64(rec[kfFileFSIDOff:]),
			ino:    binary.NativeEndian.Uint64(rec[kfFileIDOff:]),
			path:   nulTerminated(rec[kfPathOff:]),
			gone:   binary.NativeEndian.Uint16(rec[kfStatusOff:])&kfAttrValid != 0 && binary.NativeEndian.Uint64(rec[kfFileNlinkOff:]) == 0,
		})
	}
	return out
}

// readStreams reads pid's descriptors 1 and 2 from its descriptor table
// (kern.proc.filedesc); a user can read only their own processes'. Output
// piped to daemon(8) goes where daemon writes it: its -o file.
func readStreams(pid int, _ []string) Streams {
	buf, err := readFiledesc(pid)
	if err != nil {
		return Streams{}
	}
	recs := fileRecords(buf)
	s := Streams{Stdout: streamOf(recs, 1, statFile), Stderr: streamOf(recs, 2, statFile)}
	if s.Stdout.Kind == StreamPipe || s.Stderr.Kind == StreamPipe {
		if out, ok := daemonOutput(ParentPID(pid)); ok {
			if s.Stdout.Kind == StreamPipe {
				s.Stdout = out
			}
			if s.Stderr.Kind == StreamPipe {
				s.Stderr = out
			}
		}
	}
	return s
}

// streamOf is descriptor fd's stream among recs: a file only when it's a
// regular file open for writing. The kernel names a file from its name
// cache, which can have no entry for it: a file a shell just created, until
// something looks it up, and on UFS a deleted one, whose entry goes with it.
func streamOf(recs []fileRecord, fd int, stat func(string) (dev, ino uint64, err error)) Stream {
	for _, r := range recs {
		if r.fd != fd {
			continue
		}
		switch {
		case r.typ == kfTypePipe:
			s := Stream{Kind: StreamPipe}
			if r.pipe != 0 {
				s.ID = "pipe:" + strconv.FormatUint(r.pipe, 16)
			}
			return s
		case r.typ != kfTypeVnode:
			return Stream{Kind: StreamOther}
		}
		return fileStream(r, stat)
	}
	return Stream{Kind: StreamOther} // closed
}

// fileStream is the stream an open vnode is: a regular file open for
// writing, deleted when it has no links left or its path names another file
// now, or none; a path that can't be checked (a folder the user can't enter)
// counts as still there. A file the kernel can't name is known only when it's
// deleted, by its links, and has no path. Anything else (a terminal,
// /dev/null) goes nowhere to read later.
func fileStream(r fileRecord, stat func(string) (dev, ino uint64, err error)) Stream {
	s := Stream{Kind: StreamOther, ID: strconv.FormatUint(r.dev, 10) + ":" + strconv.FormatUint(r.ino, 10)}
	if r.vtype != kfVTypeReg || !r.write || r.path == "" && !r.gone {
		return s
	}
	s.Kind, s.Path, s.Deleted = StreamFile, r.path, r.gone
	if r.gone {
		return s
	}
	dev, ino, err := stat(r.path)
	s.Deleted = os.IsNotExist(err) || err == nil && (dev != r.dev || ino != r.ino)
	return s
}

// daemonOutput is the file daemon(8), when pid is one, writes its child's
// output to (-o): its one regular file open for writing past the standard
// descriptors that holds no lock, since its pidfile (-p, -P) is locked.
func daemonOutput(pid int) (Stream, bool) {
	if pid <= 1 || kernelName(pid) != "daemon" {
		return Stream{}, false
	}
	buf, err := readFiledesc(pid)
	if err != nil {
		return Stream{}, false
	}
	return daemonFile(fileRecords(buf), statFile)
}

func daemonFile(recs []fileRecord, stat func(string) (dev, ino uint64, err error)) (Stream, bool) {
	var found []fileRecord
	for _, r := range recs {
		if r.fd > 2 && r.typ == kfTypeVnode && r.vtype == kfVTypeReg && r.write && !r.locked {
			found = append(found, r)
		}
	}
	if len(found) != 1 {
		return Stream{}, false
	}
	s := fileStream(found[0], stat)
	return s, s.Kind == StreamFile
}

// statFile returns the device and inode path names.
func statFile(path string) (dev, ino uint64, err error) {
	st, err := os.Stat(path)
	if err != nil {
		return 0, 0, err
	}
	sys, ok := st.Sys().(*syscall.Stat_t)
	if !ok {
		return 0, 0, errors.ErrUnsupported
	}
	return sys.Dev, sys.Ino, nil
}
