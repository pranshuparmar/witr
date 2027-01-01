//go:build unix

package source

import (
	"context"
	"errors"
	"io/fs"
	"net"
	"os"
	"os/user"
	"path/filepath"
	"slices"
	"testing"

	procpkg "github.com/pranshuparmar/witr/internal/proc"
	"github.com/pranshuparmar/witr/pkg/model"
)

// The tmux and supervisord sockets and the pm2 home come from a process's
// environment or title, so none is looked at where witr may not look.
func TestPathsOfProcessesNotLookedAt(t *testing.T) {
	dir, err := os.MkdirTemp("/tmp", "witr") // a socket's path must be short
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	sock, pids := filepath.Join(dir, "sock"), filepath.Join(dir, "pids")
	l, err := net.Listen("unix", sock)
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	if err := os.Mkdir(pids, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(pids, "web-3.pid"), []byte("6132"), 0o644); err != nil {
		t.Fatal(err)
	}
	me, err := user.Current()
	if err != nil {
		t.Fatal(err)
	}

	var asked []string
	defer func(f func(string) bool) { mayLook = f }(mayLook)
	mayLook = func(path string) bool { asked = append(asked, path); return false }
	if tmuxClient(context.Background(), sock, "ls") != nil || tmuxOpenFolder(sock) != "" || ownedBy(sock, me.Username) || pm2AppID(dir, 6132) != "" {
		t.Error("a path witr may not look at was used")
	}
	if want := []string{sock, sock, sock, pids}; !slices.Equal(asked, want) {
		t.Errorf("asked about %q, want %q", asked, want)
	}
}

// A root process called sshd that runs a program on another user's disk isn't
// the system's, and its program isn't looked at.
func TestProgramModeOthersDisk(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	p := model.Process{PID: os.Getpid(), User: "root", Command: "sshd", Exe: exe}
	if !isSystemSSHD(p) {
		t.Fatal("a root process whose program isn't setuid: want the system's")
	}
	defer func(f func(string) bool) { mayLook = f }(mayLook)
	mayLook = func(path string) bool { return path != exe }
	if mode, err := programMode(p); err == nil || isSystemSSHD(p) {
		t.Errorf("programMode = %v, %v; want no look at it, and not the system's", mode, err)
	}
}

// The file another user's process runs isn't witr's to look at. Where its path
// is known, as on FreeBSD, that tells whether the program is setuid; where it
// was replaced since, as by an update of sshd, nothing says so.
func TestProgramModeOfAnothersProcess(t *testing.T) {
	_, err := procpkg.ExeMode(1)
	if err == nil {
		t.Skip("PID 1 is one's own, or this is root")
	}
	setuid := filepath.Join(t.TempDir(), "su")
	if err := os.WriteFile(setuid, nil, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(setuid, 0o755|fs.ModeSetuid); err != nil {
		t.Skipf("no setuid file can be made here: %v", err) // a Nix build
	}
	if mode, err := programMode(model.Process{PID: 1, Exe: setuid}); err != nil || mode&fs.ModeSetuid == 0 {
		t.Errorf("by its path: %v, %v; want setuid", mode, err)
	}
	if _, got := programMode(model.Process{PID: 1, Exe: setuid, ExeDeleted: true}); !errors.Is(got, err) {
		t.Errorf("replaced since: %v, want %v", got, err)
	}
}
