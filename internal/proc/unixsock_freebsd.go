package proc

import (
	"slices"

	"golang.org/x/sys/unix"
)

// More of struct kinfo_file (sys/user.h), for a socket.
const (
	kfSockDomainOff = 36 // kf_sock_domain0
	kfSockLocalOff  = 48 // kf_sa_local: for AF_UNIX, the struct sockaddr_un it's bound to
	kfTypeSocket    = 2
	sunPathLen      = 104
)

// parseUnixSockets reads a process's kern.proc.filedesc records: the names
// its Unix-domain sockets are bound to, and its working directory ("" when
// the kernel couldn't name it).
func parseUnixSockets(buf []byte) (names []string, cwd string) {
	for len(buf) >= kfPathOff {
		size := readInt32(buf, kfStructSizeOff)
		if size < kfPathOff || size > len(buf) {
			break
		}
		rec := buf[:size]
		buf = buf[size:]
		switch readInt32(rec, kfTypeOff) {
		case kfTypeVnode:
			if readInt32(rec, kfFDOff) == kfFDTypeCWD {
				cwd = nulTerminated(rec[kfPathOff:])
			}
		case kfTypeSocket:
			if readInt32(rec, kfSockDomainOff) != unix.AF_UNIX {
				continue
			}
			sa := rec[kfSockLocalOff:]
			n := min(int(sa[0])-2, sunPathLen) // sun_len counts itself and sun_family
			if n <= 0 {
				continue
			}
			if name := nulTerminated(sa[2 : 2+n]); name != "" {
				names = append(names, name)
			}
		}
	}
	return names, cwd
}

// UnixSocketHolders returns the processes with a Unix-domain socket bound
// to the file at path (see socketMatcher), from each one's descriptor table:
// a socket is open as a socket, not as its file, so FileHolders misses it.
// A user can read only their own processes' tables.
func UnixSocketHolders(path string) ([]int, error) {
	m, err := newSocketMatcher(path)
	if err != nil {
		return nil, err
	}
	var pids []int
	for pid := range listPIDNames() {
		if pid > 0 {
			pids = append(pids, pid)
		}
	}
	slices.Sort(pids)
	var holders []int
	for _, pid := range pids {
		buf, err := readFiledesc(pid)
		if err != nil {
			continue
		}
		names, cwd := parseUnixSockets(buf)
		if slices.ContainsFunc(names, func(name string) bool { return m.boundTo(name, func() string { return cwd }) }) {
			holders = append(holders, pid)
		}
	}
	return holders, nil
}
