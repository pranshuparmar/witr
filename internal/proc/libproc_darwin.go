//go:build darwin

package proc

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io/fs"
	"net"
	"strconv"
	"syscall"
	"unsafe"

	"github.com/pranshuparmar/witr/pkg/model"
)

// The kernel's proc_info system call, which libproc's proc_pidinfo,
// proc_pidfdinfo and proc_pid_rusage wrap. witr is built with CGO_ENABLED=0,
// so libproc isn't linked and the call is made directly. The record layouts
// below are the kernel's (sys/proc_info.h, sys/resource.h); they are the same
// on arm64 and amd64, which was checked with offsetof on both.
const (
	sysProcInfo = 336 // SYS_proc_info

	// Call numbers (the first argument).
	procInfoCallPIDInfo   = 2
	procInfoCallPIDFDInfo = 3
	procInfoCallPIDRusage = 9

	// PROC_INFO_CALL_PIDINFO flavors.
	procPIDListFDs        = 1
	procPIDTaskInfo       = 4
	procPIDRegionPathInfo = 8
	procPIDVnodePathInfo  = 9
	procPIDPathInfo       = 11
	procPIDCoalitionInfo  = 20

	// procPIDPathInfoMaxSize is PROC_PIDPATHINFO_MAXSIZE (4*MAXPATHLEN).
	procPIDPathInfoMaxSize = 4096

	// PROC_INFO_CALL_PIDFDINFO flavors.
	procPIDFDVnodePathInfo = 2
	procPIDFDSocketInfo    = 3

	rusageInfoV2 = 2

	sizeofProcTaskInfo        = 96
	sizeofProcVnodePathInfo   = 2352
	sizeofProcFDInfo          = 8
	sizeofVnodeFDInfoWithPath = 1200
	sizeofSocketFDInfo        = 792
	sizeofRusageInfoV2        = 160
	sizeofRegionWithPathInfo  = 1272
	sizeofPIDCoalitionInfo    = 40

	// maxScannedRegions bounds the regions read to find the executable's,
	// which comes first, or nearly so, in a process's address space.
	maxScannedRegions = 16

	// struct proc_fdinfo.proc_fdtype values (PROX_FDTYPE_*).
	fdTypeVnode     = 1
	fdTypeSocket    = 2
	fdTypePSHM      = 3
	fdTypePSEM      = 4
	fdTypeKqueue    = 5
	fdTypePipe      = 6
	fdTypeFSEvents  = 7
	fdTypeNetPolicy = 9
	fdTypeChannel   = 10
	fdTypeNexus     = 11

	vnodeTypeRegular = 1 // VREG

	// maxListedFDs bounds the descriptor list witr asks for, well above the
	// default per-process limit.
	maxListedFDs = 1 << 18

	// Bits of proc_fileinfo.fi_openflags, the open file's flags. FHASLOCK is
	// the kernel's own (sys/fcntl.h, kernel-private): set once the open file
	// takes a flock() lock (or is opened with O_EXLOCK/O_SHLOCK), and not
	// cleared by LOCK_UN. fcntl() byte-range locks set no flag.
	openFlagRead    = 0x0001 // FREAD
	openFlagWrite   = 0x0002 // FWRITE
	openFlagHasLock = 0x4000

	// proc_fileinfo.fi_status's PROC_FP_SHARED: more than one descriptor
	// refers to the open file, as after fork or dup.
	fileStatusShared = 0x1
)

// Field offsets.
const (
	offTaskVirtualSize  = 0
	offTaskResidentSize = 8
	offTaskThreadNum    = 84

	offRusageDiskRead  = 144
	offRusageDiskWrite = 152

	offVnodeOpenFlags = 0   // pfi.fi_openflags
	offVnodeStatus    = 4   // pfi.fi_status
	offVnodeDev       = 24  // pvip.vip_vi.vi_stat.vst_dev (uint32)
	offVnodeIno       = 32  // pvip.vip_vi.vi_stat.vst_ino (uint64)
	offVnodeType      = 160 // pvip.vip_vi.vi_type
	offVnodePath      = 176 // pvip.vip_path, MAXPATHLEN bytes
	offCwdDev         = 0   // pvi_cdir.vip_vi.vi_stat.vst_dev in proc_vnodepathinfo (uint32)
	offCwdIno         = 8   // pvi_cdir.vip_vi.vi_stat.vst_ino (uint64)
	offCwdPath        = 152 // pvi_cdir.vip_path
	maxPathLen        = 1024

	offRegionAddress = 80  // prp_prinfo.pri_address in proc_regionwithpathinfo
	offRegionSize    = 88  // prp_prinfo.pri_size
	offRegionDev     = 96  // prp_vip.vip_vi.vi_stat.vst_dev (uint32)
	offRegionMode    = 100 // prp_vip.vip_vi.vi_stat.vst_mode (uint16)
	offRegionIno     = 104 // prp_vip.vip_vi.vi_stat.vst_ino (uint64)
	offRegionPath    = 248 // prp_vip.vip_path

	offSocketFamily = 184 // psi.soi_family
	offSocketInet   = 264 // psi.soi_proto: in_sockinfo, also tcpsi_ini
	offInetFPort    = 0
	offInetLPort    = 4
	offInetVFlag    = 24
	offInetFAddr    = 32
	offInetLAddr    = 48
	inetVFlagIPv4   = 0x1
	inetVFlagIPv6   = 0x2
	offIn4in6Addr4  = 12
)

// procInfo makes the proc_info call, returning the byte count it reports.
func procInfo(call, pid, flavor int, arg uint64, buf []byte) (int, error) {
	var p unsafe.Pointer
	if len(buf) > 0 {
		p = unsafe.Pointer(&buf[0])
	}
	r, _, errno := syscall.Syscall6(sysProcInfo, uintptr(call), uintptr(pid), uintptr(flavor), uintptr(arg), uintptr(p), uintptr(len(buf)))
	if errno != 0 {
		return 0, errno
	}
	return int(r), nil
}

// pidInfo is proc_pidinfo: it fails with EIO when the kernel returns less
// than want bytes, as libproc's callers treat a short record.
func pidInfo(pid, flavor int, buf []byte, want int) error {
	n, err := procInfo(procInfoCallPIDInfo, pid, flavor, 0, buf)
	if err != nil {
		return err
	}
	if n < want {
		return syscall.EIO
	}
	return nil
}

// pidFDInfo is proc_pidfdinfo, for one descriptor of a process.
func pidFDInfo(pid, fd, flavor int, buf []byte) error {
	n, err := procInfo(procInfoCallPIDFDInfo, pid, flavor, uint64(uint32(fd)), buf)
	if err != nil {
		return err
	}
	if n < len(buf) {
		return syscall.EIO
	}
	return nil
}

// unreadable reports whether err means the process is gone or not ours to
// read, which the extended view leaves blank rather than reporting.
func unreadable(err error) bool {
	return errors.Is(err, syscall.ESRCH) || errors.Is(err, syscall.EPERM)
}

var le = binary.LittleEndian

// readDarwinIO is the bytes pid read from and wrote to disk, nil when they
// can't be read.
func readDarwinIO(pid int) (*model.IOStats, error) {
	buf := make([]byte, sizeofRusageInfoV2)
	// proc_pid_rusage passes no buffer size: the flavor sets the record.
	_, _, errno := syscall.Syscall6(sysProcInfo, procInfoCallPIDRusage, uintptr(pid), rusageInfoV2, 0, uintptr(unsafe.Pointer(&buf[0])), 0)
	if errno != 0 {
		if unreadable(errno) {
			return nil, nil
		}
		return nil, fmt.Errorf("proc_pid_rusage: %w", errno)
	}
	return &model.IOStats{
		ReadBytes:  le.Uint64(buf[offRusageDiskRead:]),
		WriteBytes: le.Uint64(buf[offRusageDiskWrite:]),
	}, nil
}

// readDarwinTaskInfo is pid's memory, nil when it can't be read, and its
// number of threads.
func readDarwinTaskInfo(pid int) (*model.MemoryInfo, int, error) {
	buf := make([]byte, sizeofProcTaskInfo)
	if err := pidInfo(pid, procPIDTaskInfo, buf, sizeofProcTaskInfo); err != nil {
		if unreadable(err) {
			return nil, 0, nil
		}
		return nil, 0, fmt.Errorf("proc_pidinfo taskinfo: %w", err)
	}
	vms := le.Uint64(buf[offTaskVirtualSize:])
	rss := le.Uint64(buf[offTaskResidentSize:])
	mem := &model.MemoryInfo{
		VMS:   vms,
		RSS:   rss,
		VMSMB: float64(vms) / (1024 * 1024),
		RSSMB: float64(rss) / (1024 * 1024),
	}
	return mem, int(int32(le.Uint32(buf[offTaskThreadNum:]))), nil
}

// executablePath is the file pid runs (proc_pidpath), "" when it can't be
// read. Unlike its argument list or ps's comm, a process can't rewrite it.
// buf holds procPIDPathInfoMaxSize bytes and is reused across calls.
func executablePath(pid int, buf []byte) string {
	clear(buf)
	// The kernel returns 0, not the length, and a NUL-terminated path.
	if _, err := procInfo(procInfoCallPIDInfo, pid, procPIDPathInfo, 0, buf); err != nil {
		return ""
	}
	return cString(buf)
}

// ExecutableNames maps pids to the name of the file each runs, which the
// process list (and the TUI's -x) names a process after: ps names it after
// what it was started as, which a link, a login shell's "-zsh" or a retitled
// server changes. A pid the kernel won't say for is left out.
func ExecutableNames(pids []int) map[int]string {
	buf := make([]byte, procPIDPathInfoMaxSize)
	names := make(map[int]string, len(pids))
	for _, pid := range pids {
		if name := binaryBasename(executablePath(pid, buf)); name != "" {
			names[pid] = name
		}
	}
	return names
}

// CoalitionID is the ID of pid's resource coalition, or 0 when the kernel won't
// say. launchd puts each job it starts in a coalition, and a process inherits
// its parent's, as Linux's cgroups work: it stays there when that parent, or
// the job itself, exits. The kernel answers for other users' processes too.
func CoalitionID(pid int) uint64 {
	buf := make([]byte, sizeofPIDCoalitionInfo)
	if err := pidInfo(pid, procPIDCoalitionInfo, buf, sizeofPIDCoalitionInfo); err != nil {
		return 0
	}
	return le.Uint64(buf) // coalition_id[COALITION_TYPE_RESOURCE]
}

// fdEntry is one struct proc_fdinfo.
type fdEntry struct {
	fd     int
	fdType uint32
}

// listFDs returns a process's open descriptors (PROC_PIDLISTFDS). Without a
// buffer the kernel returns the size it needs, plus room for 20 more; with
// one it fills what fits and stops, so a full buffer is tried again bigger.
func listFDs(pid int) ([]fdEntry, error) {
	need, err := procInfo(procInfoCallPIDInfo, pid, procPIDListFDs, 0, nil)
	if err != nil {
		return nil, err
	}
	size := need/sizeofProcFDInfo + 32
	for {
		buf := make([]byte, size*sizeofProcFDInfo)
		n, err := procInfo(procInfoCallPIDInfo, pid, procPIDListFDs, 0, buf)
		if err != nil {
			return nil, err
		}
		if n >= len(buf) && size < maxListedFDs {
			size *= 2
			continue
		}
		if n%sizeofProcFDInfo != 0 {
			return nil, errors.New("listfds returned partial record")
		}
		out := make([]fdEntry, n/sizeofProcFDInfo)
		for i := range out {
			rec := buf[i*sizeofProcFDInfo:]
			out[i] = fdEntry{fd: int(int32(le.Uint32(rec))), fdType: le.Uint32(rec[4:])}
		}
		return out, nil
	}
}

// vnodeInfo is what witr uses of struct vnode_fdinfowithpath.
type vnodeInfo struct {
	openFlags uint32
	status    uint32 // fi_status
	dev       uint64
	ino       uint64
	vtype     int32
	path      string
}

func readVnodeInfo(pid, fd int, buf []byte) (vnodeInfo, error) {
	if err := pidFDInfo(pid, fd, procPIDFDVnodePathInfo, buf); err != nil {
		return vnodeInfo{}, err
	}
	return vnodeInfo{
		openFlags: le.Uint32(buf[offVnodeOpenFlags:]),
		status:    le.Uint32(buf[offVnodeStatus:]),
		dev:       uint64(le.Uint32(buf[offVnodeDev:])),
		ino:       le.Uint64(buf[offVnodeIno:]),
		vtype:     int32(le.Uint32(buf[offVnodeType:])),
		path:      cString(buf[offVnodePath:]),
	}, nil
}

// workingDir returns a process's working directory as the kernel names it
// (PROC_PIDVNODEPATHINFO's pvi_cdir), byte for byte, or "" when it can't be
// read: another user's process when witr isn't root, or one that exited. A
// folder removed after the process went there keeps its last path.
func workingDir(pid int) string {
	dir, _, _ := workingDirFile(pid)
	return dir
}

// workingDirFile is workingDir with the device and inode of the folder the
// process is in, which tell whether its path still names it (a folder
// removed and made again doesn't); ok is false when it can't be read.
func workingDirFile(pid int) (dir string, id fileKey, ok bool) {
	buf := make([]byte, sizeofProcVnodePathInfo)
	if err := pidInfo(pid, procPIDVnodePathInfo, buf, len(buf)); err != nil {
		return "", fileKey{}, false
	}
	id = fileKey{uint64(le.Uint32(buf[offCwdDev:])), le.Uint64(buf[offCwdIno:])}
	return cString(buf[offCwdPath : offCwdPath+maxPathLen]), id, true
}

// executableFile returns the device and inode of the file pid runs: those of
// its first mapped region the kernel names by path, the executable's path
// proc_pidpath gave. A program whose file was replaced (a new one renamed
// over it, as upgrades and builds do) runs the old file, which proc_pidpath
// still names by that path. ok is false when the regions can't be read
// (another user's process without root) or none is named path.
func executableFile(pid int, path string) (id fileKey, ok bool) {
	buf := make([]byte, sizeofRegionWithPathInfo)
	var addr uint64
	for range maxScannedRegions {
		clear(buf)
		// Each call reports the region at addr, or the next one after it.
		n, err := procInfo(procInfoCallPIDInfo, pid, procPIDRegionPathInfo, addr, buf)
		if err != nil || n < len(buf) {
			return fileKey{}, false
		}
		if cString(buf[offRegionPath:offRegionPath+maxPathLen]) == path {
			return fileKey{uint64(le.Uint32(buf[offRegionDev:])), le.Uint64(buf[offRegionIno:])}, true
		}
		next := le.Uint64(buf[offRegionAddress:]) + le.Uint64(buf[offRegionSize:])
		if next <= addr {
			return fileKey{}, false
		}
		addr = next
	}
	return fileKey{}, false
}

// programRegion is what the kernel says of the first region mapped in pid, which
// is the program's own: of the file it runs, renamed, replaced or deleted since
// as it may be. Only the process's owner and root may read it.
func programRegion(pid int) ([]byte, error) {
	buf := make([]byte, sizeofRegionWithPathInfo)
	n, err := procInfo(procInfoCallPIDInfo, pid, procPIDRegionPathInfo, 0, buf)
	if errors.Is(err, fs.ErrPermission) {
		return nil, err
	}
	if err != nil || n < len(buf) {
		return nil, fs.ErrNotExist
	}
	return buf, nil
}

// mappedExecutable is the last path of the file pid runs, with its device and
// inode, for one proc_pidpath can't name as it was deleted. It is "" when the
// kernel has none either, as on a disk that was ejected by force: the regions
// that follow are named, but they are dyld's and the libraries'.
func mappedExecutable(pid int) (path string, id fileKey) {
	buf, err := programRegion(pid)
	if err != nil {
		return "", fileKey{}
	}
	id = fileKey{uint64(le.Uint32(buf[offRegionDev:])), le.Uint64(buf[offRegionIno:])}
	return cString(buf[offRegionPath : offRegionPath+maxPathLen]), id
}

// ExeMode is the mode of the file pid runs itself (see programRegion).
func ExeMode(pid int) (fs.FileMode, error) {
	buf, err := programRegion(pid)
	if err != nil {
		return 0, err
	}
	if le.Uint64(buf[offRegionIno:]) == 0 {
		return 0, fs.ErrNotExist
	}
	m := uint32(le.Uint16(buf[offRegionMode:]))
	mode := fs.FileMode(m & 0o777)
	if m&syscall.S_ISUID != 0 {
		mode |= fs.ModeSetuid
	}
	if m&syscall.S_ISGID != 0 {
		mode |= fs.ModeSetgid
	}
	return mode, nil
}

func cString(b []byte) string {
	for i, c := range b {
		if c == 0 {
			return string(b[:i])
		}
	}
	return string(b)
}

func readDarwinFDs(pid int) (int, []string, error) {
	entries, err := listFDs(pid)
	if err != nil {
		if unreadable(err) {
			return 0, nil, nil
		}
		return 0, nil, fmt.Errorf("proc_pidinfo listfds: %w", err)
	}
	return len(entries), formatFDEntries(pid, entries), nil
}

// formatFDEntries describes a process's descriptors: "fd -> path" for files,
// "fd -> local -> remote" for internet sockets, "fd (kind)" otherwise.
func formatFDEntries(pid int, entries []fdEntry) []string {
	out := make([]string, 0, len(entries))
	vbuf := make([]byte, sizeofVnodeFDInfoWithPath)
	sbuf := make([]byte, sizeofSocketFDInfo)
	for _, e := range entries {
		switch e.fdType {
		case fdTypeVnode:
			if v, err := readVnodeInfo(pid, e.fd, vbuf); err == nil {
				path := v.path
				if path == "" {
					path = "<anonymous>"
				}
				out = append(out, fmt.Sprintf("%d -> %s", e.fd, path))
				continue
			}
		case fdTypeSocket:
			if err := pidFDInfo(pid, e.fd, procPIDFDSocketInfo, sbuf); err == nil {
				if desc := describeSocket(sbuf); desc != "" {
					out = append(out, fmt.Sprintf("%d -> %s", e.fd, desc))
					continue
				}
			}
		}
		out = append(out, fmt.Sprintf("%d (%s)", e.fd, fdTypeLabel(e.fdType)))
	}
	return out
}

func fdTypeLabel(fdType uint32) string {
	switch fdType {
	case fdTypeVnode:
		return "vnode"
	case fdTypeSocket:
		return "socket"
	case fdTypePSHM:
		return "shared memory"
	case fdTypePSEM:
		return "semaphore"
	case fdTypePipe:
		return "pipe"
	case fdTypeKqueue:
		return "kqueue"
	case fdTypeFSEvents:
		return "fsevents"
	case fdTypeNetPolicy:
		return "netpolicy"
	case fdTypeChannel:
		return "channel"
	case fdTypeNexus:
		return "nexus"
	default:
		return fmt.Sprintf("fdtype-%d", fdType)
	}
}

// describeSocket formats an internet socket from a struct socket_fdinfo as
// "local -> remote"; "" for other families, which fall back to "(socket)".
func describeSocket(info []byte) string {
	if len(info) < sizeofSocketFDInfo {
		return ""
	}
	family := int32(le.Uint32(info[offSocketFamily:]))
	if family != syscall.AF_INET && family != syscall.AF_INET6 {
		return ""
	}
	in := info[offSocketInet:]
	vflag := in[offInetVFlag]
	var laddr, faddr net.IP
	switch {
	case vflag&inetVFlagIPv4 != 0:
		laddr = net.IP(append([]byte(nil), in[offInetLAddr+offIn4in6Addr4:offInetLAddr+offIn4in6Addr4+4]...))
		faddr = net.IP(append([]byte(nil), in[offInetFAddr+offIn4in6Addr4:offInetFAddr+offIn4in6Addr4+4]...))
	case vflag&inetVFlagIPv6 != 0:
		laddr = net.IP(append([]byte(nil), in[offInetLAddr:offInetLAddr+16]...))
		faddr = net.IP(append([]byte(nil), in[offInetFAddr:offInetFAddr+16]...))
	default:
		return ""
	}
	// The ports are stored in network byte order in an int.
	lport := binary.BigEndian.Uint16(in[offInetLPort:])
	fport := binary.BigEndian.Uint16(in[offInetFPort:])
	return net.JoinHostPort(laddr.String(), strconv.Itoa(int(lport))) + " -> " + net.JoinHostPort(faddr.String(), strconv.Itoa(int(fport)))
}
