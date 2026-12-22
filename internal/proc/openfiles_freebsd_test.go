//go:build freebsd

package proc

import (
	"encoding/binary"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/pranshuparmar/witr/pkg/model"
)

func descriptorRecord(fd, typ, flags int, path string) []byte {
	b := filedescRecord(typ, flags, 1, 2, path)
	binary.NativeEndian.PutUint32(b[kfFDOff:], uint32(int32(fd)))
	return b
}

func TestParseOpenDescriptors(t *testing.T) {
	buf := slices.Concat(
		descriptorRecord(kfFDTypeText, kfTypeVnode, kfFlagRead, "/usr/sbin/x"),
		descriptorRecord(kfFDTypeCWD, kfTypeVnode, kfFlagRead, "/"),
		descriptorRecord(0, kfTypeVnode, kfFlagRead|kfFlagWrite, "/dev/null"),
		descriptorRecord(3, kfTypeVnode, kfFlagRead, "/var/db/my file.db"),
		descriptorRecord(4, kfTypeVnode, kfFlagWrite, "/var/log/x.log"),
		descriptorRecord(5, 2, kfFlagRead|kfFlagWrite, ""), // a socket
	)
	want := []openDescriptor{{"/usr/sbin/x", ""}, {"/dev/null", "RW"}, {"/var/db/my file.db", "R"}, {"/var/log/x.log", "W"}}
	if got := parseOpenDescriptors(buf); !slices.Equal(got, want) {
		t.Errorf("parseOpenDescriptors = %+v, want %+v", got, want)
	}
}

// A file this test has open is listed under its PID, with its name whole.
// It's opened by name: a file just created has no name in the kernel's name
// cache until it's looked up.
func TestListAllOpenFilesLive(t *testing.T) {
	path := filepath.Join(t.TempDir(), "held file.txt")
	if err := os.WriteFile(path, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	f, err := os.OpenFile(path, os.O_RDWR, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if !slices.ContainsFunc(ListAllOpenFiles(), func(l *model.LockedFile) bool {
		return l.PID == os.Getpid() && l.Path == path && l.Mode == "RW"
	}) {
		t.Errorf("ListAllOpenFiles has no RW entry for %q under PID %d", path, os.Getpid())
	}
}

// The test's own program is among its open files, as Linux lists
// /proc/PID/exe, so the Locks tab finds a running program.
func TestListAllOpenFilesProgram(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Skip(err)
	}
	if !slices.ContainsFunc(ListAllOpenFiles(), func(l *model.LockedFile) bool {
		return l.PID == os.Getpid() && l.Path == exe
	}) {
		t.Errorf("ListAllOpenFiles has no entry for the test's program %q", exe)
	}
}
