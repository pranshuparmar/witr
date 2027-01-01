//go:build linux

package proc

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/pranshuparmar/witr/pkg/model"
)

// ListLockedFiles returns every file lock currently held on the system,
// parsed from /proc/locks. Inodes are resolved to paths by scanning the
// owning process's /proc/<pid>/fd/* — incomplete coverage is acceptable
// (anonymous fds, vanished processes, etc. just get the device:inode literal).
func ListLockedFiles() []*model.LockedFile {
	data, err := os.ReadFile("/proc/locks")
	if err != nil {
		return nil
	}

	pathCache := make(map[int]map[string]string)
	commCache := make(map[int]string)

	var out []*model.LockedFile
	for _, line := range strings.Split(string(data), "\n") {
		fields := strings.Fields(line)
		// /proc/locks: <id>: <type> <kind> <access> <pid> <maj:min:inode> <start> <end>
		if len(fields) < 8 {
			continue
		}
		lockType := fields[1]
		access := fields[3]
		pidStr := fields[4]
		devInode := fields[5]

		pid, err := strconv.Atoi(pidStr)
		if err != nil || pid <= 0 {
			continue
		}

		path := resolveLockPath(pid, devInode, pathCache)
		if path == "" {
			path = devInode
		}

		out = append(out, &model.LockedFile{
			PID:     pid,
			Process: lockProcessName(pid, commCache),
			Path:    path,
			Type:    lockType,
			Mode:    access,
		})
	}
	return out
}

// resolveLockPath walks /proc/<pid>/fd to map a /proc/locks device:inode
// entry back to a file path. Cached per-PID across all locks in this scan.
// Matches on inode alone (last segment of the device:inode key): the device
// /proc/locks gives isn't always the one stat does, and two of a process's
// files hardly ever share an inode.
func resolveLockPath(pid int, devInode string, cache map[int]map[string]string) string {
	inodeKey := devInode
	if i := strings.LastIndex(inodeKey, ":"); i >= 0 {
		inodeKey = inodeKey[i+1:]
	}

	if m, ok := cache[pid]; ok {
		return m[inodeKey]
	}

	m := make(map[string]string)
	cache[pid] = m

	fdDir := fmt.Sprintf("/proc/%d/fd", pid)
	entries, err := os.ReadDir(fdDir)
	if err != nil {
		return ""
	}
	for _, entry := range entries {
		fdPath := fdDir + "/" + entry.Name()
		target, err := os.Readlink(fdPath)
		if err != nil || !strings.HasPrefix(target, "/") || strings.HasSuffix(target, " (deleted)") {
			continue
		}
		if id, ok := statID(fdPath); ok {
			m[strconv.FormatUint(id.ino, 10)] = target
		}
	}
	return m[inodeKey]
}

func lockProcessName(pid int, cache map[int]string) string {
	if name, ok := cache[pid]; ok {
		return name
	}
	data, err := os.ReadFile(fmt.Sprintf("/proc/%d/comm", pid))
	if err != nil {
		cache[pid] = ""
		return ""
	}
	name := commOf(pid, strings.TrimSpace(string(data)))
	cache[pid] = name
	return name
}
