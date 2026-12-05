//go:build linux

package source

import (
	"os"
	"strings"

	"github.com/pranshuparmar/witr/internal/batch"
)

// mountPoints shares the answers across a batch run, keyed by folder.
var mountPoints batch.Memo[string, bool]

// isMountPoint reports whether dir is a mount point, by the mount table: an
// AppImage's FUSE mount refuses a stat to every user but its own, root
// included, as any FUSE mount without allow_other does, and a FUSE server
// that never answers would hang one. A variable for tests.
var isMountPoint = func(dir string) bool {
	return mountPoints.Get(dir, func() bool {
		data, err := os.ReadFile("/proc/self/mountinfo")
		return err == nil && mountinfoHas(string(data), dir)
	})
}

// mountinfoHas reports whether a mountinfo table has a mount on dir: its
// fifth field, where a space, tab, newline or backslash in the path is an
// octal escape.
func mountinfoHas(table, dir string) bool {
	for line := range strings.Lines(table) {
		if f := strings.Fields(line); len(f) > 4 && unescapeMountPath(f[4]) == dir {
			return true
		}
	}
	return false
}

func unescapeMountPath(s string) string {
	if !strings.Contains(s, `\`) {
		return s
	}
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] == '\\' && i+3 < len(s) && isOctal(s[i+1]) && isOctal(s[i+2]) && isOctal(s[i+3]) {
			b.WriteByte((s[i+1]-'0')<<6 | (s[i+2]-'0')<<3 | (s[i+3] - '0'))
			i += 3
			continue
		}
		b.WriteByte(s[i])
	}
	return b.String()
}

func isOctal(c byte) bool { return c >= '0' && c <= '7' }
