//go:build linux

package proc

import (
	"os"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/pranshuparmar/witr/internal/batch"
)

// userNames is /etc/passwd's names by uid, read again now and then: the TUI
// and witr mcp stay up while users come and go.
var userNames batch.Cached[map[uint32]string]

const userNamesTTL = 10 * time.Second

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
	if name, ok := userNames.Get(userNamesTTL, loadUserCache)[uid]; ok {
		return name
	}
	return strconv.FormatUint(uint64(uid), 10)
}
