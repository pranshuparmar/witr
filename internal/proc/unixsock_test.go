//go:build darwin || freebsd || linux

package proc

import (
	"net"
	"os"
	"path/filepath"
	"testing"
)

// A socket's bound name is matched as a file: absolute, or relative to the
// process's working directory, through any spelling of the path.
func TestSocketMatcher(t *testing.T) {
	dir := t.TempDir()
	if len(dir) > 60 { // a sockaddr_un holds 104 bytes on macOS and FreeBSD
		var err error
		if dir, err = os.MkdirTemp("/tmp", "witr"); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = os.RemoveAll(dir) })
	}
	sock := filepath.Join(dir, "s.sock")
	l, err := net.Listen("unix", sock)
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	other := filepath.Join(dir, "sub")
	if err := os.Mkdir(other, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(other, "s.sock"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(dir, "link")
	if err := os.Symlink(dir, link); err != nil {
		t.Fatal(err)
	}

	asked := 0
	cwd := func(d string) func() string { return func() string { asked++; return d } }
	m, err := newSocketMatcher(filepath.Join(link, "s.sock"))
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		name, cwd string
		want      bool
	}{
		{sock, "", true},
		{filepath.Join(link, "s.sock"), "", true},
		{"s.sock", dir, true},
		{"./s.sock", link, true},
		{"../s.sock", other, true},
		{"s.sock", other, false}, // a file of the same name elsewhere
		{"s.sock", "", false},    // a working directory that can't be read
		{filepath.Join(dir, "t.sock"), "", false},
		{"", dir, false}, // not bound
	} {
		if got := m.boundTo(c.name, cwd(c.cwd)); got != c.want {
			t.Errorf("boundTo(%q, cwd %q) = %v, want %v", c.name, c.cwd, got, c.want)
		}
	}
	asked = 0
	m.boundTo(sock, cwd(dir))
	m.boundTo("t.sock", cwd(dir))
	if asked != 0 {
		t.Errorf("the working directory was read %d times, for an absolute name or another file's", asked)
	}
	if _, err := newSocketMatcher(filepath.Join(dir, "missing")); err == nil {
		t.Error("newSocketMatcher of a missing file: no error")
	}
}
