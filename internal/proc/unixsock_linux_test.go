package proc

import (
	"reflect"
	"testing"
)

func TestParseProcNetUnix(t *testing.T) {
	data := []byte("Num       RefCount Protocol Flags    Type St Inode Path\n" +
		"0000000000000000: 00000002 00000000 00010000 0001 01 18398508 /tmp/w/abs.sock\n" +
		"0000000000000000: 00000002 00000000 00010000 0001 01 18398512 rel.sock\n" +
		"0000000000000000: 00000003 00000000 00000000 0001 03   123 /run/a b.sock\n" + // a short inode is padded
		"0000000000000000: 00000002 00000000 00010000 0001 01 18398513 @/tmp/.X11-unix/X0\n" + // abstract
		"0000000000000000: 00000003 00000000 00000000 0001 03 18398514\n" + // a client
		"\n")
	want := map[string]string{"18398508": "/tmp/w/abs.sock", "18398512": "rel.sock", "123": "/run/a b.sock"}
	if got := parseProcNetUnix(data); !reflect.DeepEqual(got, want) {
		t.Errorf("parseProcNetUnix = %q, want %q", got, want)
	}
	if got := parseProcNetUnix(nil); len(got) != 0 {
		t.Errorf("parseProcNetUnix(nil) = %q", got)
	}
}
