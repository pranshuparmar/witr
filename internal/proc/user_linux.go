//go:build linux

package proc

import (
	"os"
	"strconv"
	"strings"
	"sync"
	"syscall"
)

var (
	userCache     map[int]string
	userCacheOnce sync.Once
)

func loadUserCache() map[int]string {
	cache := make(map[int]string)
	cache[0] = "root"

	data, err := os.ReadFile("/etc/passwd")
	if err != nil {
		return cache
	}

	for line := range strings.Lines(string(data)) {
		fields := strings.Split(line, ":")
		if len(fields) > 2 {
			if uid, err := ParseUID(fields[2]); err == nil {
				cache[uid] = fields[0]
			}
		}
	}
	return cache
}

func readUser(pid int) string {
	path := "/proc/" + strconv.Itoa(pid)

	info, err := os.Stat(path)
	if err != nil {
		return "unknown"
	}

	stat, ok := info.Sys().(*syscall.Stat_t)
	if !ok {
		return "unknown"
	}

	return UserName(int(stat.Uid))
}

// ParseUID reads a uid from /etc/passwd or /proc. Uids go up to 2^32-2, so on a
// 32-bit system an int holds the upper half as negative numbers, which
// UserName turns back; only -1 is no uid anywhere.
func ParseUID(s string) (int, error) {
	n, err := strconv.ParseUint(s, 10, 32)
	return int(uint32(n)), err
}

// UserName returns the name of the user with uid, or the uid itself when
// /etc/passwd doesn't list it.
func UserName(uid int) string {
	userCacheOnce.Do(func() {
		userCache = loadUserCache()
	})
	if name, ok := userCache[uid]; ok {
		return name
	}
	return strconv.FormatUint(uint64(uint32(uid)), 10)
}
