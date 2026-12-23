//go:build freebsd

package proc

import (
	"sort"
	"strings"

	"github.com/pranshuparmar/witr/pkg/model"
)

// kinfo_file's kf_flags for a descriptor opened for reading or writing.
const (
	kfFlagRead   = 0x01
	kfFlagWrite  = 0x02
	kfFlagAppend = 0x04
)

// openDescriptor is a file on disk a process has open through a descriptor.
type openDescriptor struct {
	path string
	mode string // "R", "W" or "RW"
}

// ListAllOpenFiles lists the files on disk that processes have open through
// a descriptor, and the programs they run, from each one's descriptor table
// (kern.proc.filedesc), as on Linux. fstat(1) shows no names without file arguments, and its columns
// shift for a process name with a blank. Pipes, sockets and the like, files
// the kernel has no name for, terminals and /dev/null are left out. A user
// can read only their own processes' tables.
func ListAllOpenFiles() []*model.LockedFile {
	names := listPIDNames()
	pids := make([]int, 0, len(names))
	for pid := range names {
		if pid > 0 {
			pids = append(pids, pid)
		}
	}
	sort.Ints(pids)
	var files []*model.LockedFile
	for _, pid := range pids {
		buf, err := readFiledesc(pid)
		if err != nil {
			continue // another user's, or gone
		}
		for _, d := range parseOpenDescriptors(buf) {
			if !isInterestingFreebsdPath(d.path) {
				continue
			}
			files = append(files, &model.LockedFile{PID: pid, Process: names[pid], Path: d.path, Type: "OPEN", Mode: d.mode})
		}
	}
	return files
}

// parseOpenDescriptors reads the descriptors that are files, and the
// program the process runs (its text vnode), from kern.proc.filedesc's
// records; the working directory and the other entries with negative
// numbers are left out. The program comes without a mode, as on Linux.
func parseOpenDescriptors(buf []byte) []openDescriptor {
	var out []openDescriptor
	for len(buf) >= kfPathOff {
		size := readInt32(buf, kfStructSizeOff)
		if size < kfPathOff || size > len(buf) {
			break
		}
		rec := buf[:size]
		buf = buf[size:]
		fd := readInt32(rec, kfFDOff)
		if readInt32(rec, kfTypeOff) != kfTypeVnode || fd < 0 && fd != kfFDTypeText {
			continue
		}
		if fd == kfFDTypeText {
			out = append(out, openDescriptor{path: nulTerminated(rec[kfPathOff:])})
			continue
		}
		mode := ""
		flags := readInt32(rec, kfFlagsOff)
		if flags&kfFlagRead != 0 {
			mode += "R"
		}
		if flags&kfFlagWrite != 0 {
			mode += "W"
		}
		out = append(out, openDescriptor{path: nulTerminated(rec[kfPathOff:]), mode: mode})
	}
	return out
}

func isInterestingFreebsdPath(p string) bool {
	if p == "" || p == "-" || p == "/dev/null" {
		return false
	}
	if strings.HasPrefix(p, "/dev/tty") || strings.HasPrefix(p, "/dev/pts/") {
		return false
	}
	return true
}
