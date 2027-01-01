//go:build freebsd

package proc

import (
	"encoding/binary"
	"errors"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"

	"golang.org/x/sys/unix"
)

// struct kinfo_file's descriptor types and a vnode's type (sys/user.h).
const (
	kfTypePipe    = 3   // KF_TYPE_PIPE
	kfTypeKqueue  = 5   // KF_TYPE_KQUEUE
	kfFileTypeOff = 32  // kf_file_type, the vnode's type
	kfVTypeReg    = 1   // KF_VTYPE_VREG
	kfFileModeOff = 328 // kf_file_mode, the vnode's mode with its type
	kfPipeAddrOff = 304 // kf_un.kf_pipe.kf_pipe_addr, which tells one pipe from another
)

// fileRecord is what witr reads of one kinfo_file record.
type fileRecord struct {
	fd, typ, vtype      int
	read, write, append bool
	locked              bool
	dev, ino            uint64
	path                string
	pipe, pipePeer      uint64 // a pipe's address, and its other end's
	gone                bool   // the file has no links left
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
		var pipe, peer uint64
		if readInt32(rec, kfTypeOff) == kfTypePipe {
			pipe = binary.NativeEndian.Uint64(rec[kfPipeAddrOff:])
			peer = binary.NativeEndian.Uint64(rec[kfPipePeerOff:])
		}
		out = append(out, fileRecord{
			pipe: pipe, pipePeer: peer,
			fd:     readInt32(rec, kfFDOff),
			typ:    readInt32(rec, kfTypeOff),
			vtype:  readInt32(rec, kfFileTypeOff),
			read:   flags&kfFlagRead != 0,
			write:  flags&kfFlagWrite != 0,
			append: flags&kfFlagAppend != 0,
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
// piped to daemon(8) goes where daemon writes it: its -o file. env is the
// process's environment, which names folders its output may be in.
func readStreams(pid int, env []string) Streams {
	buf, err := readFiledesc(pid)
	if err != nil {
		return Streams{}
	}
	recs := fileRecords(buf)
	nameFiles(recs, 1, 2, func() []string { return outputFolders(pid, env) })
	s := Streams{Stdout: streamOf(recs, 1, statFile), Stderr: streamOf(recs, 2, statFile)}
	if s.Stdout.Kind == StreamPipe || s.Stderr.Kind == StreamPipe {
		if out, ok := daemonOutput(ParentPID(pid), pid, recs, env); ok {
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

// nameFiles finds the paths of the files open for writing, at descriptors
// from first to last, that the kernel has no name for: it names a file from
// its name cache, which has no entry for one a shell just created until
// something looks it up, and forgets those of files nobody looks up again.
// The file is looked for by its device and inode in folders.
func nameFiles(recs []fileRecord, first, last int, folders func() []string) {
	for i, r := range recs {
		if r.fd >= first && r.fd <= last && r.typ == kfTypeVnode && r.vtype == kfVTypeReg && r.write && !r.gone && r.path == "" {
			recs[i].path = findFile(r.dev, r.ino, folders())
		}
	}
}

// outputFolders are the folders a process's output file is likely in: the
// one it runs in, the one it was started from (PWD, as its shell set it),
// its user's home, where nohup falls back to, and those for logs and
// temporary files.
func outputFolders(pid int, env []string) []string {
	folders := []string{kernelCwd(pid)}
	for _, key := range []string{"PWD=", "HOME="} {
		for _, e := range env {
			if v, ok := strings.CutPrefix(e, key); ok {
				folders = append(folders, v)
			}
		}
	}
	folders = append(folders, "/var/log")
	if name := kernelName(pid); name != "" {
		folders = append(folders, filepath.Join("/var/log", name))
	}
	return append(folders, "/tmp", "/var/tmp")
}

// maxFolderRead is the most of a folder's entries findFile reads, around
// 100,000 of them.
const maxFolderRead = 4 << 20

// findFile returns the path of the file with that device and inode in one of
// folders, or "". A folder's entries carry their inodes, so no file needs
// looking up but the one that matches.
func findFile(dev, ino uint64, folders []string) string {
	seen := map[string]bool{}
	for _, dir := range folders {
		dir = filepath.Clean(dir)
		if !filepath.IsAbs(dir) || seen[dir] {
			continue
		}
		seen[dir] = true
		if name := findInFolder(dir, dev, ino); name != "" {
			path := filepath.Join(dir, name)
			if d, i, err := statFile(path); err == nil && d == dev && i == ino {
				return path
			}
		}
	}
	return ""
}

func findInFolder(dir string, dev, ino uint64) string {
	fd, err := unix.Open(dir, unix.O_RDONLY|unix.O_DIRECTORY|unix.O_NONBLOCK|unix.O_CLOEXEC, 0)
	if err != nil {
		return ""
	}
	defer func() { _ = unix.Close(fd) }()
	var st unix.Stat_t
	if unix.Fstat(fd, &st) != nil || uint64(st.Dev) != dev {
		return ""
	}
	buf := make([]byte, 64<<10)
	for read := 0; read < maxFolderRead; {
		n, err := unix.Getdents(fd, buf)
		if err != nil || n <= 0 {
			return ""
		}
		read += n
		if name := entryNamed(buf[:n], ino); name != "" {
			return name
		}
	}
	return ""
}

// struct dirent (sys/dirent.h), as getdirentries(2) gives a folder's entries.
const (
	direntReclenOff = 16
	direntNamlenOff = 20
	direntNameOff   = 24
)

// entryNamed is the name of the entry for inode ino among a folder's
// entries, or "".
func entryNamed(buf []byte, ino uint64) string {
	for len(buf) >= direntNameOff {
		size := int(binary.NativeEndian.Uint16(buf[direntReclenOff:]))
		end := direntNameOff + int(binary.NativeEndian.Uint16(buf[direntNamlenOff:]))
		if size < direntNameOff || size > len(buf) || end > size {
			return ""
		}
		if binary.NativeEndian.Uint64(buf) == ino {
			return string(buf[direntNameOff:end])
		}
		buf = buf[size:]
	}
	return ""
}

// streamOf is descriptor fd's stream among recs: a file only when it's a
// regular file open for writing. A file can have no name: one nameFiles
// didn't find, and on UFS a deleted one, whose entry in the kernel's name
// cache goes with it.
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

// daemonOutput is the file daemon(8), when daemon is one, writes the output
// of child, the process it started, to (-o). childRecs and env are the
// child's descriptors and environment.
func daemonOutput(daemon, child int, childRecs []fileRecord, env []string) (Stream, bool) {
	if daemon <= 1 || kernelName(daemon) != "daemon" {
		return Stream{}, false
	}
	buf, err := readFiledesc(daemon)
	if err != nil {
		return Stream{}, false
	}
	recs := fileRecords(buf)
	nameFiles(recs, 3, math.MaxInt, func() []string { return append(outputFolders(child, env), kernelCwd(daemon)) })
	return daemonFile(recs, childRecs, statFile)
}

// daemonFile picks daemon(8)'s -o file from its descriptors. daemon hides its
// arguments, but opens that file one way: past the standard descriptors, for
// appending only, closed in the child, and, where daemon waits on a kqueue,
// which no process inherits, before that. So a file whoever started daemon
// had open is told apart: the child has it too, it's open some other way, or
// it comes after the kqueue. A pidfile (-p, -P) is locked. Two that fit leave
// none sure.
func daemonFile(recs, child []fileRecord, stat func(string) (dev, ino uint64, err error)) (Stream, bool) {
	last := math.MaxInt
	if i := slices.IndexFunc(recs, func(r fileRecord) bool { return r.typ == kfTypeKqueue }); i >= 0 {
		last = recs[i].fd
	}
	var found []fileRecord
	for _, r := range recs {
		if r.fd <= 2 || r.fd > last || r.typ != kfTypeVnode || r.vtype != kfVTypeReg || r.locked || !r.write || r.read || !r.append {
			continue
		}
		inherited := slices.ContainsFunc(child, func(c fileRecord) bool {
			return c.fd == r.fd && c.typ == kfTypeVnode && c.dev == r.dev && c.ino == r.ino
		})
		if !inherited {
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

// ExeMode is the mode of the file pid runs, as the kernel has it (its text
// vnode in kern.proc.filedesc): the file may have been replaced or deleted
// since. Only the process's owner and root may read it.
func ExeMode(pid int) (fs.FileMode, error) {
	buf, err := readFiledesc(pid)
	if errors.Is(err, unix.ESRCH) {
		return 0, fs.ErrNotExist
	}
	if err != nil {
		return 0, err
	}
	for len(buf) >= kfPathOff {
		size := readInt32(buf, kfStructSizeOff)
		if size < kfPathOff || size > len(buf) {
			break
		}
		if readInt32(buf, kfFDOff) == kfFDTypeText && binary.NativeEndian.Uint16(buf[kfStatusOff:])&kfAttrValid != 0 {
			raw := binary.NativeEndian.Uint16(buf[kfFileModeOff:])
			mode := fs.FileMode(raw) & fs.ModePerm
			if raw&unix.S_ISUID != 0 {
				mode |= fs.ModeSetuid
			}
			return mode, nil
		}
		buf = buf[size:]
	}
	return 0, fs.ErrNotExist
}
