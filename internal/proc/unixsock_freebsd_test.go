package proc

import (
	"encoding/binary"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"golang.org/x/sys/unix"
)

// unixSocketRecord is a kern.proc.filedesc record for a socket of domain
// bound to name.
func unixSocketRecord(domain int, name string, sunLen int) []byte {
	b := filedescRecord(kfTypeSocket, 0, 0, 0, "")
	binary.NativeEndian.PutUint32(b[kfFDOff:], 5)
	binary.NativeEndian.PutUint32(b[kfSockDomainOff:], uint32(domain))
	b[kfSockLocalOff] = byte(sunLen)
	b[kfSockLocalOff+1] = byte(domain)
	copy(b[kfSockLocalOff+2:kfSockLocalOff+2+sunPathLen], name)
	return b
}

// cwdRecord is the kern.proc.filedesc record for a working directory.
func cwdRecord(path string) []byte {
	b := filedescRecord(kfTypeVnode, 0, 1, 2, path)
	fd := kfFDTypeCWD
	binary.NativeEndian.PutUint32(b[kfFDOff:], uint32(int32(fd)))
	return b
}

func TestParseUnixSockets(t *testing.T) {
	cwd := cwdRecord("/home/u")
	file := filedescRecord(kfTypeVnode, 0, 1, 3, "/etc/passwd")
	full := strings.Repeat("x", sunPathLen)
	buf := slices.Concat(
		cwd, file,
		unixSocketRecord(unix.AF_UNIX, "/var/run/a.sock", 2+15+1),
		unixSocketRecord(unix.AF_UNIX, "rel.sock", 2+8+1),
		unixSocketRecord(unix.AF_UNIX, full, 2+sunPathLen),
		unixSocketRecord(unix.AF_UNIX, "", 106), // a client: not bound
		unixSocketRecord(unix.AF_INET, "", 16),
	)
	names, dir := parseUnixSockets(buf)
	if want := []string{"/var/run/a.sock", "rel.sock", full}; !reflect.DeepEqual(names, want) || dir != "/home/u" {
		t.Errorf("parseUnixSockets = %q, %q; want %q, /home/u", names, dir, want)
	}
}

// UnixSocketHolders reads each process's table and resolves a relative name
// against that process's own working directory.
func TestUnixSocketHoldersTables(t *testing.T) {
	dir := t.TempDir()
	sock := filepath.Join(dir, "s.sock") // the file is all the names are matched against
	if err := os.WriteFile(sock, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	tables := map[int][]byte{
		10: slices.Concat(cwdRecord("/"), unixSocketRecord(unix.AF_UNIX, sock, 2+len(sock)+1)),
		11: slices.Concat(cwdRecord(dir), unixSocketRecord(unix.AF_UNIX, "s.sock", 2+6+1)),
		12: slices.Concat(cwdRecord("/"), unixSocketRecord(unix.AF_UNIX, "s.sock", 2+6+1)),
		13: cwdRecord(dir),
	}
	oldNames, oldRead := listPIDNames, readFiledesc
	t.Cleanup(func() { listPIDNames, readFiledesc = oldNames, oldRead })
	listPIDNames = func() map[int]string {
		return map[int]string{0: "kernel", 10: "a", 11: "b", 12: "c", 13: "d", 14: "gone"}
	}
	readFiledesc = func(pid int) ([]byte, error) {
		if b, ok := tables[pid]; ok {
			return b, nil
		}
		return nil, unix.ESRCH
	}
	got, err := UnixSocketHolders(sock)
	if want := []int{10, 11}; err != nil || !slices.Equal(got, want) {
		t.Errorf("UnixSocketHolders = %v, %v; want %v", got, err, want)
	}
}
