//go:build linux

package proc

import (
	"os"
	"testing"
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
