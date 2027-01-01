//go:build freebsd

package proc

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"strings"

	"golang.org/x/sys/unix"
)

// What witr reads straight from the kernel's process sysctls, as procstat
// and ps do underneath, but without their text: ps splits on blanks, prints
// bytes that aren't UTF-8 as "?" and stops arguments at 2048 bytes, and
// procstat writes Latin-1 outside a UTF-8 locale.

// struct kinfo_proc (sys/user.h) on the platforms witr ships for FreeBSD,
// amd64 and arm64, where KINFO_PROC_SIZE is 1088. The ABI keeps these fixed.
const (
	kiProcSize = 1088
	kiPIDOff   = 72
	kiPPIDOff  = 76
	kiUIDOff   = 168 // ki_uid, the effective user
	kiLoginOff = 420
	kiLoginLen = 18 // LOGNAMELEN + 1
	kiCommOff  = 447
	kiCommLen  = 20 // COMMLEN + 1
	kiJIDOff   = 592

	kiTdevOff = 560       // ki_tdev, the controlling terminal
	kiNoDev   = 1<<64 - 1 // NODEV

	kiCrFlagsOff        = 588 // ki_cr_flags, just before ki_jid
	kiCrfCapabilityMode = 0x1 // KI_CRF_CAPABILITY_MODE: in Capsicum's capability mode
)

// struct kinfo_file's descriptor number, and the numbers it gives the entries
// that aren't descriptors (KF_FD_TYPE_*); a vnode's link count, and the
// status flag that says its attributes, the link count among them, were read
// (KF_ATTR_VALID).
const (
	kfFDOff        = 8
	kfFDTypeCWD    = -1
	kfFDTypeText   = -5
	kfFileNlinkOff = 280
	kfStatusOff    = 336
	kfAttrValid    = 0x0001
)

// rlimitNoFile is RLIMIT_NOFILE (sys/resource.h); rlimInfinity is RLIM_INFINITY.
const (
	rlimitNoFile = 8
	rlimInfinity = 1<<63 - 1
)

func init() { commMapFromKernel = kernelNames }

// KernelProcess is a process as kern.proc.proc and kern.proc.args give it.
type KernelProcess struct {
	PID  int
	Comm string   // ki_comm, byte for byte (at most 19 bytes)
	Args []string // nil where they can't be read (kernel processes)
}

// KernelProcesses lists every process this user can see with its name and
// arguments, exactly as the kernel keeps them: blanks, tabs, newlines and
// bytes that aren't UTF-8 included.
func KernelProcesses() ([]KernelProcess, error) {
	names, err := kernelNames()
	if err != nil {
		return nil, err
	}
	procs := make([]KernelProcess, 0, len(names))
	for pid, comm := range names {
		p := KernelProcess{PID: pid, Comm: comm}
		p.Args, _ = kernelArgs(pid)
		procs = append(procs, p)
	}
	return procs, nil
}

// kernelNames maps every process to its name (ki_comm) from kern.proc.proc.
func kernelNames() (map[int]string, error) {
	buf, err := sysctlTable("kern.proc.proc")
	if err != nil {
		return nil, err
	}
	return parseKinfoProcNames(buf)
}

func parseKinfoProcNames(buf []byte) (map[int]string, error) {
	table, err := parseKinfoProcs(buf)
	if err != nil {
		return nil, err
	}
	names := make(map[int]string, len(table))
	for _, p := range table {
		names[p.pid] = p.comm
	}
	return names, nil
}

// tableEntry is a process as kern.proc.proc lists it.
type tableEntry struct {
	pid, ppid int
	uid       uint32
	comm      string
}

// kernelTable lists every process this user can see.
func kernelTable() ([]tableEntry, error) {
	buf, err := sysctlTable("kern.proc.proc")
	if err != nil {
		return nil, err
	}
	return parseKinfoProcs(buf)
}

func parseKinfoProcs(buf []byte) ([]tableEntry, error) {
	table := make([]tableEntry, 0, len(buf)/kiProcSize)
	for len(buf) > 0 {
		if len(buf) < kiProcSize {
			return nil, fmt.Errorf("kern.proc.proc: %d bytes left over", len(buf))
		}
		if size := readInt32(buf, 0); size != kiProcSize {
			return nil, fmt.Errorf("kern.proc.proc: kinfo_proc is %d bytes, want %d", size, kiProcSize)
		}
		rec := buf[:kiProcSize]
		buf = buf[kiProcSize:]
		table = append(table, tableEntry{
			pid: readInt32(rec, kiPIDOff), ppid: readInt32(rec, kiPPIDOff),
			uid:  binary.NativeEndian.Uint32(rec[kiUIDOff:]),
			comm: nulTerminated(rec[kiCommOff : kiCommOff+kiCommLen]),
		})
	}
	return table, nil
}

// kernelName returns one process's name (ki_comm) from kern.proc.pid.
func kernelName(pid int) string {
	buf, err := unix.SysctlRaw("kern.proc.pid", pid)
	if err != nil {
		return ""
	}
	names, err := parseKinfoProcNames(buf)
	if err != nil {
		return ""
	}
	return names[pid]
}

// kernelJID returns the JID of the jail pid runs in (ki_jid) from
// kern.proc.pid, and whether it could be read. As ps's jid column, it is 0 for
// a process in witr's own jail, the host included.
func kernelJID(pid int) (int, bool) {
	buf := kernelRecord(pid)
	if buf == nil {
		return 0, false
	}
	return readInt32(buf, kiJIDOff), true
}

// kernelRecord returns pid's kinfo_proc from kern.proc.pid, or nil.
func kernelRecord(pid int) []byte {
	buf, err := unix.SysctlRaw("kern.proc.pid", pid)
	if err != nil || len(buf) < kiProcSize || readInt32(buf, 0) != kiProcSize || readInt32(buf, kiPIDOff) != pid {
		return nil
	}
	return buf[:kiProcSize]
}

// ParentPID returns pid's parent from the kernel (ki_ppid), or 0 when it
// can't be read.
func ParentPID(pid int) int {
	if buf := kernelRecord(pid); buf != nil {
		return readInt32(buf, kiPPIDOff)
	}
	return 0
}

// noTerminal reports whether a kinfo_proc record's process has no controlling
// terminal; false when there is no record.
func noTerminal(record []byte) bool {
	return len(record) >= kiProcSize && binary.NativeEndian.Uint64(record[kiTdevOff:]) == kiNoDev
}

// inCapabilityMode reports whether a kinfo_proc record's process has entered
// Capsicum's capability mode, the sandbox where it can reach only the
// descriptors it holds.
func inCapabilityMode(record []byte) bool {
	return len(record) >= kiProcSize && binary.NativeEndian.Uint32(record[kiCrFlagsOff:])&kiCrfCapabilityMode != 0
}

// kernelArgs returns pid's arguments from kern.proc.args, all of them.
func kernelArgs(pid int) ([]string, error) {
	buf, err := unix.SysctlRaw("kern.proc.args", pid)
	if err != nil {
		return nil, err
	}
	buf = bytes.TrimSuffix(buf, []byte{0})
	if len(buf) == 0 {
		return nil, errors.New("no arguments")
	}
	return strings.Split(string(buf), "\x00"), nil
}

// kernelExe returns pid's executable from kern.proc.pathname, which any user
// who can see the process may read: "" for a kernel process, which has none.
// ENOENT means the file has no name left: it was deleted, or replaced (a
// package upgrade), after the process started it.
func kernelExe(pid int) (string, error) {
	buf, err := unix.SysctlRaw("kern.proc.pathname", pid)
	if err != nil {
		return "", err
	}
	return nulTerminated(buf), nil
}

// kernelCwd returns pid's working directory from kern.proc.cwd, which only
// its owner and root may read: "(deleted)" for one removed after the process
// went there, which keeps no name, and "" when it can't be read or the
// kernel's name cache has no name for it.
func kernelCwd(pid int) string {
	buf, err := unix.SysctlRaw("kern.proc.cwd", pid)
	if err != nil {
		return ""
	}
	return cwdFromRecord(buf)
}

// cwdFromRecord reads kern.proc.cwd's record. A directory with no name and
// no links left was removed: Linux and macOS show it as "/path (deleted)",
// but FreeBSD's kernel no longer knows the path.
func cwdFromRecord(buf []byte) string {
	if len(buf) <= kfPathOff || readInt32(buf, kfFDOff) != kfFDTypeCWD {
		return ""
	}
	if path := nulTerminated(buf[kfPathOff:]); path != "" {
		return path
	}
	if binary.NativeEndian.Uint16(buf[kfStatusOff:])&kfAttrValid != 0 && binary.NativeEndian.Uint64(buf[kfFileNlinkOff:]) == 0 {
		return "(deleted)"
	}
	return ""
}

// kernelFDCount counts pid's open descriptors in kern.proc.filedesc, without
// the entries for its working directory, root, jail, text and terminal.
func kernelFDCount(pid int) (int, bool) {
	buf, err := readFiledesc(pid)
	if err != nil {
		return 0, false
	}
	return countDescriptors(buf), true
}

func countDescriptors(buf []byte) int {
	n := 0
	for len(buf) >= kfPathOff {
		size := readInt32(buf, kfStructSizeOff)
		if size < kfPathOff || size > len(buf) {
			break
		}
		if readInt32(buf, kfFDOff) >= 0 {
			n++
		}
		buf = buf[size:]
	}
	return n
}

// kernelFDLimit returns pid's soft limit on open files from kern.proc.rlimit,
// 0 for none. ok is false when it can't be read.
func kernelFDLimit(pid int) (limit uint64, ok bool) {
	buf, err := unix.SysctlRaw("kern.proc.rlimit", pid, rlimitNoFile)
	if err != nil || len(buf) < 16 {
		return 0, false
	}
	cur := int64(binary.NativeEndian.Uint64(buf))
	if cur < 0 || cur == rlimInfinity {
		return 0, true
	}
	return uint64(cur), true
}
