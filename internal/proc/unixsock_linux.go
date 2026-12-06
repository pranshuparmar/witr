package proc

import (
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
)

// parseProcNetUnix maps the inode of each Unix-domain socket bound to a name
// to that name, from /proc/net/unix: "Num RefCount Protocol Flags Type St
// Inode Path", the path last, blanks and all. An abstract socket's name,
// shown with a leading "@", names no file.
func parseProcNetUnix(data []byte) map[string]string {
	names := make(map[string]string)
	lines := strings.Split(string(data), "\n")
	for _, line := range lines[min(1, len(lines)):] { // the first is the header
		var inode string
		rest := line
		for range 7 {
			inode, rest, _ = strings.Cut(strings.TrimLeft(rest, " "), " ")
		}
		if inode != "" && rest != "" && !strings.HasPrefix(rest, "@") {
			names[inode] = rest
		}
	}
	return names
}

// UnixSocketHolders returns the processes with a Unix-domain socket bound
// to the file at path (see socketMatcher). A socket's descriptor links to
// "socket:[inode]", not to its file, and /proc/net/unix names the inode.
// That table lists the sockets of witr's own network namespace.
func UnixSocketHolders(path string) ([]int, error) {
	m, err := newSocketMatcher(path)
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile("/proc/net/unix")
	if err != nil {
		return nil, err
	}
	bound := make(map[string]string) // "socket:[inode]" to the name
	for inode, name := range parseProcNetUnix(data) {
		if m.named(name) {
			bound["socket:["+inode+"]"] = name
		}
	}
	if len(bound) == 0 {
		return nil, nil
	}
	entries, err := os.ReadDir("/proc")
	if err != nil {
		return nil, err
	}
	var holders []int
	for _, e := range entries {
		pid, err := strconv.Atoi(e.Name())
		if err != nil || pid <= 0 {
			continue
		}
		dir := filepath.Join("/proc", e.Name())
		fds, err := os.ReadDir(filepath.Join(dir, "fd"))
		if err != nil {
			continue
		}
		cwd := sync.OnceValue(func() string { s, _ := os.Readlink(filepath.Join(dir, "cwd")); return s })
		for _, fd := range fds {
			link, err := os.Readlink(filepath.Join(dir, "fd", fd.Name()))
			if name, ok := bound[link]; err == nil && ok && m.boundTo(name, cwd) {
				holders = append(holders, pid)
				break
			}
		}
	}
	slices.Sort(holders)
	return holders, nil
}
