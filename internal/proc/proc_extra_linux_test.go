//go:build linux

package proc

import (
	"context"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
)

func TestPIDBelongsToContainer(t *testing.T) {
	if PIDBelongsToContainer(0, "abc") {
		t.Error("a non-positive PID should never belong to a container")
	}
	if PIDBelongsToContainer(os.Getpid(), "") {
		t.Error("an empty container id should never match")
	}
	// Our own cgroup won't contain a random fabricated container id.
	if PIDBelongsToContainer(os.Getpid(), "deadbeefdeadbeefdeadbeefdeadbeef") {
		t.Error("self should not belong to a fabricated container id")
	}
}

func TestGetLockedFilesFindsHeldLock(t *testing.T) {
	f, err := os.CreateTemp(t.TempDir(), "witr-flock")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()

	lk := syscall.Flock_t{Type: syscall.F_WRLCK, Whence: 0}
	if err := syscall.FcntlFlock(f.Fd(), syscall.F_SETLK, &lk); err != nil {
		t.Skipf("cannot place POSIX lock: %v", err)
	}

	// getLockedFiles reads /proc/locks and resolves the held lock to the open
	// file's path via this process's own fds.
	got := getLockedFiles(os.Getpid())
	if len(got) == 0 {
		t.Fatal("getLockedFiles(self) returned nothing while holding a lock")
	}
	found := false
	for _, p := range got {
		if p == f.Name() {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("getLockedFiles(self) = %v, want it to include %q", got, f.Name())
	}
}

func TestCommandAsOriginalUser(t *testing.T) {
	// Without root it behaves exactly like exec.CommandContext: the command
	// and args pass through unchanged. As root the tool runs from the copy
	// sysbin trusts, named by its path, and under sudo as the sudo user.
	cmd := commandAsOriginalUser(context.Background(), "echo", "hello")
	if cmd == nil {
		t.Fatal("commandAsOriginalUser returned nil")
	}
	first := "echo"
	if os.Geteuid() == 0 {
		first = cmd.Path
	}
	if len(cmd.Args) != 2 || cmd.Args[0] != first || filepath.Base(cmd.Args[0]) != "echo" || cmd.Args[1] != "hello" {
		t.Errorf("cmd.Args = %v, want [%s hello]", cmd.Args, first)
	}
	if uid := os.Getenv("SUDO_UID"); os.Geteuid() == 0 && uid != "" {
		if c := cmd.SysProcAttr; c == nil || c.Credential == nil || strconv.Itoa(int(c.Credential.Uid)) != uid {
			t.Errorf("under sudo the tool should run as uid %s: %+v", uid, c)
		}
	}
}

// A named (LXC-based) container holds only the processes under its exact
// payload cgroup: not the host's monitor for it, nor another container whose
// name it begins.
func TestCgroupHasContainer(t *testing.T) {
	id := strings.Repeat("ab", 32)
	lxdProjectsMu.Lock()
	saved := lxdProjects
	lxdProjects = map[string]map[string]bool{}
	lxdProjectsMu.Unlock()
	t.Cleanup(func() { lxdProjectsMu.Lock(); lxdProjects = saved; lxdProjectsMu.Unlock() })
	rememberLXDProject("web", "dev")
	rememberLXDProject("db", "default")
	tests := []struct {
		cgroup, id string
		want       bool
	}{
		{"0::/lxc.payload.web\n", "web", true},
		{"0::/lxc.payload.web/init.scope\n", "web", true},
		{"0::/lxc.payload.user-1000_web/.lxc\n", "web", true},
		{"0::/lxc.monitor.web\n", "web", false},
		{"0::/lxc.payload.web2\n", "web", false},
		// An instance listed in a project other than the default one.
		{"0::/lxc.payload.dev_web/init.scope\n", "web", true},
		{"0::/lxc.payload.user-1000_dev_web/.lxc\n", "web", true},
		{"0::/lxc.payload.dev_web2\n", "web", false},
		{"0::/lxc.payload.qa_web\n", "web", false},
		// A plain LXC container whose name holds "_", or an instance in a
		// project no listing named for this one.
		{"0::/lxc.payload.old_db\n", "db", false},
		{"0::/lxc.payload.old_db\n", "old_db", true},
		{"0::/user.slice/user-1000.slice/web.scope\n", "web", false},
		{"0::/system.slice/docker-" + id + ".scope\n", id, true},
		{"0::/system.slice/docker-" + strings.Repeat("cd", 32) + ".scope\n", id, false},
	}
	for _, tt := range tests {
		if got := cgroupHasContainer(tt.cgroup, tt.id); got != tt.want {
			t.Errorf("cgroupHasContainer(%q, %q) = %v, want %v", tt.cgroup, tt.id, got, tt.want)
		}
	}
}
