//go:build linux

package proc

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"testing"

	"golang.org/x/sys/unix"
)

func TestIsInterestingFile(t *testing.T) {
	uninteresting := []string{
		"socket:[12345]", "pipe:[678]", "anon_inode:[eventfd]", "/memfd:foo",
		"/proc/self/status", "/sys/kernel/x", "/dev/null", "/dev/tty1", "/dev/pts/0",
	}
	for _, p := range uninteresting {
		if isInterestingFile(p) {
			t.Errorf("isInterestingFile(%q) = true, want false (kernel/internal fd)", p)
		}
	}
	interesting := []string{"/home/user/notes.txt", "/var/log/app.log", "/etc/hosts"}
	for _, p := range interesting {
		if !isInterestingFile(p) {
			t.Errorf("isInterestingFile(%q) = false, want true (real file)", p)
		}
	}
}

// The program a process runs is among its open files.
func TestListAllOpenFilesHasPrograms(t *testing.T) {
	exe, err := os.Readlink("/proc/self/exe")
	if err != nil {
		t.Skip(err)
	}
	for _, f := range ListAllOpenFiles() {
		if f.PID == os.Getpid() && f.Path == exe {
			if f.Type != "OPEN" || f.Mode != "" {
				t.Errorf("the program's row = %+v, want OPEN with no mode", f)
			}
			return
		}
	}
	t.Errorf("witr's own program %s isn't among its open files", exe)
}

// How a file is open reads the same from the permissions of its entry in
// /proc, which are quick to read, as from its flags.
func TestOpenFileModes(t *testing.T) {
	path := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(path, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct {
		name     string
		flags    int
		want     string
		fromLink string
	}{
		{"for reading", unix.O_RDONLY, "R", "R"},
		{"for writing", unix.O_WRONLY | unix.O_APPEND, "W", "W"},
		{"for both", unix.O_RDWR, "RW", "RW"},
		{"as a path only", unix.O_PATH, "R", ""},
	} {
		fd, err := unix.Open(path, tt.flags|unix.O_CLOEXEC, 0)
		if err != nil {
			t.Fatal(err)
		}
		link := fmt.Sprintf("/proc/%d/fd/%d", os.Getpid(), fd)
		info, err := os.Lstat(link)
		if err != nil {
			t.Fatal(err)
		}
		if got := linkMode(info.Mode().Perm()); got != tt.fromLink {
			t.Errorf("opened %s, its entry %v reads %q, want %q", tt.name, info.Mode(), got, tt.fromLink)
		}
		if got, flags := fdMode(os.Getpid(), strconv.Itoa(fd), link), fdinfoMode(os.Getpid(), strconv.Itoa(fd)); got != tt.want || flags != tt.want {
			t.Errorf("opened %s: %q, from its flags %q, want %q", tt.name, got, flags, tt.want)
		}
		_ = unix.Close(fd)
	}
}
