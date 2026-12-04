package proc

import (
	"slices"
	"sync"
	"syscall"

	"golang.org/x/sys/unix"
)

// More of struct socket_fdinfo (sys/proc_info.h), for a Unix-domain socket.
const (
	offSocketKind  = 256 // psi.soi_kind
	offUnixAddr    = 280 // psi.soi_proto.pri_un.unsi_addr: the struct sockaddr_un it's bound to
	socketKindUnix = 3   // SOCKINFO_UN
	sunPathLen     = 104 // sizeof sun_path
)

// unixSocketName is the name a Unix-domain socket is bound to, from its
// struct socket_fdinfo: "" for another kind of socket, or one not bound.
func unixSocketName(info []byte) string {
	if len(info) < sizeofSocketFDInfo ||
		int32(le.Uint32(info[offSocketFamily:])) != syscall.AF_UNIX ||
		int32(le.Uint32(info[offSocketKind:])) != socketKindUnix {
		return ""
	}
	addr := info[offUnixAddr:]
	n := min(int(addr[0])-2, sunPathLen) // sun_len counts itself and sun_family
	if n <= 0 {
		return ""
	}
	return cString(addr[2 : 2+n])
}

// allPIDs lists the processes, in order.
func allPIDs() ([]int, error) {
	procs, err := unix.SysctlKinfoProcSlice("kern.proc.all")
	if err != nil {
		return nil, err
	}
	pids := make([]int, 0, len(procs))
	for i := range procs {
		if pid := int(procs[i].Proc.P_pid); pid > 0 {
			pids = append(pids, pid)
		}
	}
	slices.Sort(pids)
	return slices.Compact(pids), nil
}

// holdersBy lists the processes for which has reports true on one of their
// descriptors. A process whose descriptors can't be read (another user's,
// without root) is left out.
func holdersBy(has func(pid int, fd fdEntry) bool) ([]int, error) {
	pids, err := allPIDs()
	if err != nil {
		return nil, err
	}
	var holders []int
	for _, pid := range pids {
		fds, err := listFDs(pid)
		if err != nil {
			continue
		}
		if slices.ContainsFunc(fds, func(e fdEntry) bool { return has(pid, e) }) {
			holders = append(holders, pid)
		}
	}
	return holders, nil
}

// NamedPipeHolders returns the processes that have the named pipe (FIFO) at
// path open, matched by device and inode: lsof can't find a pipe by name.
func NamedPipeHolders(path string) ([]int, error) {
	var st unix.Stat_t
	if err := unix.Stat(path, &st); err != nil {
		return nil, err
	}
	want := fileKey{uint64(uint32(st.Dev)), st.Ino}
	vbuf := make([]byte, sizeofVnodeFDInfoWithPath)
	return holdersBy(func(pid int, e fdEntry) bool {
		if e.fdType != fdTypeVnode {
			return false
		}
		v, err := readVnodeInfo(pid, e.fd, vbuf)
		return err == nil && fileKey{v.dev, v.ino} == want
	})
}

// UnixSocketHolders returns the processes with a Unix-domain socket bound
// to the file at path (see socketMatcher). lsof finds one only when it's
// given the path exactly as it was bound.
func UnixSocketHolders(path string) ([]int, error) {
	m, err := newSocketMatcher(path)
	if err != nil {
		return nil, err
	}
	sbuf := make([]byte, sizeofSocketFDInfo)
	var cwdOf func() string
	cwdPID := 0
	return holdersBy(func(pid int, e fdEntry) bool {
		if e.fdType != fdTypeSocket || pidFDInfo(pid, e.fd, procPIDFDSocketInfo, sbuf) != nil {
			return false
		}
		if pid != cwdPID {
			cwdPID, cwdOf = pid, sync.OnceValue(func() string { return workingDir(pid) })
		}
		return m.boundTo(unixSocketName(sbuf), cwdOf)
	})
}
