//go:build darwin

package proc

import (
	"errors"
	"os"
	"strconv"
	"syscall"
)

// offVnodeNlink is pvip.vip_vi.vi_stat.vst_nlink (uint16): 0 once the file
// was deleted.
const offVnodeNlink = 30

// struct pipe_fdinfo (PROC_PIDFDPIPEINFO) and its pipeinfo.pipe_handle, which
// tells one pipe from another.
const (
	procPIDFDPipeInfo = 6
	sizeofPipeFDInfo  = 184
	offPipeHandle     = 160
)

// readStreams reads pid's descriptors 1 and 2 from the kernel (proc_pidfdinfo).
// Another user's process can't be read without root.
func readStreams(pid int, _ []string) Streams {
	fds, err := listFDs(pid)
	if err != nil {
		return Streams{}
	}
	types := map[int]uint32{}
	for _, f := range fds {
		types[f.fd] = f.fdType
	}
	return Streams{Stdout: readStream(pid, 1, types), Stderr: readStream(pid, 2, types)}
}

// readStream reads descriptor fd of pid: a file is its stream only when it's
// a regular file open for writing.
func readStream(pid, fd int, types map[int]uint32) Stream {
	typ, ok := types[fd]
	switch {
	case !ok:
		return Stream{Kind: StreamOther} // closed
	case typ == fdTypePipe:
		s := Stream{Kind: StreamPipe}
		buf := make([]byte, sizeofPipeFDInfo)
		if pidFDInfo(pid, fd, procPIDFDPipeInfo, buf) == nil {
			s.ID = "pipe:" + strconv.FormatUint(le.Uint64(buf[offPipeHandle:]), 16)
		}
		return s
	case typ != fdTypeVnode:
		return Stream{Kind: StreamOther} // a socket, a kqueue
	}
	buf := make([]byte, sizeofVnodeFDInfoWithPath)
	v, err := readVnodeInfo(pid, fd, buf)
	if err != nil {
		return Stream{}
	}
	return vnodeStream(v, le.Uint16(buf[offVnodeNlink:]), statFile)
}

// vnodeStream is the stream an open vnode is: a regular file open for
// writing, deleted when it has no links left, or whose path names another
// file now (a new log renamed over it) or none; a path that can't be checked
// (a folder the user can't enter) counts as still there, as fileGone has it.
// Anything else, a terminal or /dev/null, goes nowhere to read later.
func vnodeStream(v vnodeInfo, nlink uint16, stat func(string) (dev, ino uint64, err error)) Stream {
	s := Stream{Kind: StreamOther, ID: strconv.FormatUint(v.dev, 10) + ":" + strconv.FormatUint(v.ino, 10)}
	if v.vtype != vnodeTypeRegular || v.openFlags&openFlagWrite == 0 {
		return s
	}
	s.Kind, s.Path = StreamFile, v.path
	dev, ino, err := stat(v.path)
	s.Deleted = nlink == 0 || os.IsNotExist(err) || err == nil && (dev != v.dev || ino != v.ino)
	return s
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
	return uint64(uint32(sys.Dev)), sys.Ino, nil
}
