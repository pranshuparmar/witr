//go:build freebsd

package ending

import (
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/pranshuparmar/witr/pkg/model"
)

// A process that kill(2) doesn't find, where the system hides some from
// witr's user or the pidfile may be another jail's, need not be gone.
func TestServiceUp(t *testing.T) {
	oldHidden, oldJailed, oldType := othersHidden, jailed, fsType
	t.Cleanup(func() { othersHidden, jailed, fsType = oldHidden, oldJailed, oldType })
	cmd := exec.Command("true")
	if err := cmd.Run(); err != nil {
		t.Fatal(err)
	}
	gone, me := strconv.Itoa(cmd.Process.Pid), strconv.Itoa(os.Getuid())
	const other = "12345"
	dir := t.TempDir()
	write := func(name, text string) string {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
		return p
	}
	pidfile := write("webd.pid", gone+"\n")
	long := write("long.pid", gone+"\n"+strings.Repeat("what it was started with\n", 9))
	running := write("up.pid", strconv.Itoa(os.Getpid()))
	none := filepath.Join(dir, "none.pid")
	folder := filepath.Join(dir, "folder.pid")
	if err := os.Mkdir(folder, 0o755); err != nil {
		t.Fatal(err)
	}
	const others, jails = "security.bsd.see_other_uids", "security.bsd.see_jail_proc"
	for _, tt := range []struct {
		name            string
		pidfile, uid    string
		hides, fs       string // fs: that of the pidfile, in a jail
		ownJail         bool
		up, known       bool
		stale           bool
		unread, removed bool
	}{
		{name: "gone", pidfile: pidfile, known: true, stale: true},
		{name: "running", pidfile: running, up: true, known: true},
		{name: "a longer pidfile", pidfile: long, known: true, stale: true},
		{name: "no pidfile", pidfile: none, known: true, removed: true},
		{name: "a pidfile that isn't a file", pidfile: folder, known: true, unread: true},
		{name: "hidden, maybe", pidfile: pidfile, hides: others, stale: true},
		{name: "hidden, without a pidfile", pidfile: none, hides: others, removed: true},
		{name: "another user's, hidden", pidfile: pidfile, uid: other, hides: others, stale: true},
		{name: "witr's own user's", pidfile: pidfile, uid: me, hides: others, known: true, stale: true},
		{name: "jails hidden", pidfile: pidfile, hides: jails, known: true, stale: true},
		{name: "jails hidden, its own too", pidfile: pidfile, hides: jails, ownJail: true, stale: true},
		{name: "in a jail", pidfile: pidfile, fs: "zfs", known: true, stale: true},
		{name: "in a jail, by the host's pidfile", pidfile: pidfile, fs: "nullfs", stale: true},
		{name: "in a jail, by no pidfile", pidfile: none, fs: "nullfs", known: true, removed: true},
	} {
		othersHidden = func() string { return tt.hides }
		jailed = func() bool { return tt.fs != "" }
		fsType = func(string) string { return tt.fs }
		// The program is one that's there, and isn't a script.
		svc := rcService{name: "webd", program: "/bin/sleep", pidfile: tt.pidfile, uid: tt.uid, ownJail: tt.ownJail, booted: time.Now().Add(-time.Hour)}
		up, known := serviceUp(&svc, []model.Process{{PID: os.Getpid(), Command: "test"}})
		if up != tt.up || known != tt.known || (svc.stale > 0) != tt.stale || svc.unread != tt.unread || svc.removed != tt.removed {
			t.Errorf("%s: up %v, known %v, stale %d, unread %v, removed %v", tt.name, up, known, svc.stale, svc.unread, svc.removed)
		}
	}
}

// A lookup of a PID tells of the services that had it, not of all those whose
// processes are hidden.
func TestHiddenServicesOfAnotherPID(t *testing.T) {
	old := othersHidden
	t.Cleanup(func() { othersHidden = old })
	othersHidden = func() string { return "security.bsd.see_other_uids" }
	for _, n := range systemEndings(search{pid: 99999999}).notes {
		if strings.HasPrefix(n, "Whether these run") {
			t.Error(n)
		}
	}
}
