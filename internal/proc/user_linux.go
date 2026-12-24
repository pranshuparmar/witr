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
	userCache     map[uint32]string
	userCacheOnce sync.Once
)

func loadUserCache() map[uint32]string {
	cache := make(map[uint32]string)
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

	return UserName(stat.Uid)
}

// ParseUID reads a uid from /etc/passwd or /proc. Uids go up to 2^32-2, past
// what an int holds on a 32-bit system.
func ParseUID(s string) (uint32, error) {
	n, err := strconv.ParseUint(s, 10, 32)
	return uint32(n), err
}

// UserName returns the name of the user with uid, or the uid itself when
// /etc/passwd doesn't list it.
func UserName(uid uint32) string {
	userCacheOnce.Do(func() {
		userCache = loadUserCache()
	})
	if name, ok := userCache[uid]; ok {
		return name
	}
	return strconv.FormatUint(uint64(uid), 10)
}
