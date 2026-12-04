package proc

import (
	"strings"
	"syscall"
	"testing"
)

func TestUnixSocketName(t *testing.T) {
	info := func(family, kind int32, name string, sunLen int) []byte {
		b := make([]byte, sizeofSocketFDInfo)
		le.PutUint32(b[offSocketFamily:], uint32(family))
		le.PutUint32(b[offSocketKind:], uint32(kind))
		b[offUnixAddr] = byte(sunLen)
		b[offUnixAddr+1] = syscall.AF_UNIX
		copy(b[offUnixAddr+2:offUnixAddr+2+sunPathLen], name)
		return b
	}
	full := strings.Repeat("x", sunPathLen)
	for _, c := range []struct {
		info []byte
		want string
	}{
		{info(syscall.AF_UNIX, socketKindUnix, "/tmp/a.sock", 2+11+1), "/tmp/a.sock"},
		{info(syscall.AF_UNIX, socketKindUnix, "rel.sock", 2+8+1), "rel.sock"},
		{info(syscall.AF_UNIX, socketKindUnix, full, 2+sunPathLen), full}, // no NUL
		{info(syscall.AF_UNIX, socketKindUnix, "", 106), ""},              // not bound
		{info(syscall.AF_UNIX, socketKindUnix, "", 0), ""},
		{info(syscall.AF_INET, 2, "/tmp/a.sock", 14), ""},
		{info(syscall.AF_UNIX, socketKindUnix, "/tmp/a.sock", 14)[:100], ""},
	} {
		if got := unixSocketName(c.info); got != c.want {
			t.Errorf("unixSocketName = %q, want %q", got, c.want)
		}
	}
}
