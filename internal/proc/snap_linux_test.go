package proc

import (
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

// A snap's program is named by its path; a process merely naming a snap's
// folder (snapfuse mounting it) isn't one.
func TestSnapOfProgram(t *testing.T) {
	for cmdline, want := range map[string]string{
		"/bin/sh /snap/lxd/41296/commands/daemon.start":                                  "lxd",
		"/snap/code/207/usr/share/code/code --unity-launch":                              "code",
		"/usr/bin/python3 -u /snap/certbot/4000/bin/certbot renew":                       "certbot",
		"snapfuse /var/lib/snapd/snaps/lxd_40958.snap /snap/lxd/40958 -o ro,nodev":       "",
		"lxcfs --enable-pidfd /var/snap/lxd/common/var/lib/lxcfs -p /var/snap/lxd/c.pid": "",
		"/snap/bin/lxc list":                    "",
		"/snap/snapd/25935/usr/lib/snapd/snapd": "",
		"/snap/core/16928/usr/lib/snapd/snapd":  "", // snapd's own programs inside core
		"/snap/core/16928/usr/bin/snap run x":   "",
		// snapd's helpers as a re-executed snapd and snap run them from core
		"/snap/core/17290/usr/lib/snapd/snap-confine snap.hello-world.hello-world /usr/lib/snapd/snap-exec hello-world":                                               "",
		"/snap/core/17290/usr/lib/snapd/snap-seccomp compile /var/lib/snapd/seccomp/bpf/snap.hello-world.env.src /var/lib/snapd/seccomp/bpf/snap.hello-world.env.bin": "",
		"/snap/core/16928/usr/bin/snapctl":                      "core",
		"/snap/mysnap/3/usr/lib/snapd-helper/x":                 "mysnap",
		"/var/lib/snapd/snap/intellij-idea/500/jbr/bin/java -x": "intellij-idea",
		"": "",
	} {
		if got := snapOfProgram(cmdline); got != want {
			t.Errorf("snapOfProgram(%q) = %q, want %q", cmdline, got, want)
		}
	}
}

// Inside a snap's mount namespace, the snap's folders in the command line
// name it.
func TestSnapPath(t *testing.T) {
	for cmdline, want := range map[string]string{
		"lxcfs --enable-pidfd /var/snap/lxd/common/var/lib/lxcfs":                "lxd",
		"dnsmasq --dhcp-leasefile=/var/snap/lxd/common/lxd/networks/x.leases":    "lxd",
		"lxd --logfile /var/snap/lxd/common/lxd/logs/lxd.log --group lxd":        "lxd",
		"helper --root=/home/u/snap/x/ --other /snapshots/2/ /tmp/snap/notreal/": "",
	} {
		got := ""
		if m := snapPath.FindStringSubmatch(cmdline); m != nil {
			got = m[2]
		}
		if got != want {
			t.Errorf("snapPath in %q = %q, want %q", cmdline, got, want)
		}
	}
}

// A Flatpak app's ID comes from its scope; the info file's [Application]
// name, or FLATPAK_ID, names it only inside a sandbox.
func TestFlatpakScopeAndInfo(t *testing.T) {
	for cg, want := range map[string]string{
		"0::/user.slice/user-1000.slice/user@1000.service/app.slice/app-flatpak-org.gimp.GIMP-12345.scope\n":     "org.gimp.GIMP",
		"0::/user.slice/user-1000.slice/user@1000.service/app.slice/app-flatpak-com.visualstudio.code-9.scope\n": "com.visualstudio.code",
		"0::/user.slice/user-1000.slice/session-2.scope\n":                                                       "",
	} {
		got := ""
		if m := flatpakScope.FindStringSubmatch(cg); m != nil {
			got = m[1]
		}
		if got != want {
			t.Errorf("flatpakScope(%q) = %q, want %q", cg, got, want)
		}
	}
	info := "[Application]\nname=org.gimp.GIMP\nruntime=runtime/org.gnome.Platform/x86_64/46\n\n[Instance]\nname=other\n"
	if got := iniValue(info, "Application", "name"); got != "org.gimp.GIMP" {
		t.Errorf("iniValue = %q", got)
	}
	if got := iniValue(info, "Context", "name"); got != "" {
		t.Errorf("iniValue of a missing section = %q", got)
	}
	// This test runs in no sandbox: FLATPAK_ID alone isn't one.
	mounts, _ := os.ReadFile("/proc/self/mountinfo")
	if app, ok := flatpakOf(os.Getpid(), "", string(mounts), []string{"FLATPAK_ID=org.gimp.GIMP"}); ok {
		t.Errorf("flatpakOf(self) = %q, true; want no sandbox", app)
	}
}

// Only a root in memory can be Flatpak's. One on a FUSE disk isn't looked at, nor
// one over it: in a user namespace, another user's says it's user 0's.
func TestLooksInRoot(t *testing.T) {
	const (
		disk     = "50 1 259:2 / / rw shared:1 - ext4 /dev/root rw\n"
		sandbox  = "60 59 0:50 /newroot / rw,nosuid,nodev - tmpfs tmpfs rw\n"
		proc     = "61 60 0:51 / /proc rw - proc proc rw\n"
		theirs   = "70 1 0:45 /jail / rw - fuse.sshfs h:/x rw,user_id=1001,group_id=1001,allow_other\n"
		hidden   = "72 60 0:45 / /.flatpak-info rw - fuse h:/x rw,user_id=0,group_id=0\n"
		rootless = "73 1 0:45 / / rw - fuse.fuse-overlayfs fuse-overlayfs rw,user_id=0,group_id=0\n"
		info     = "74 60 0:50 /bindfileAbc123 /.flatpak-info ro,nosuid,nodev - tmpfs tmpfs rw\n"
		overlay  = "75 1 0:46 / / rw - overlay overlay rw,lowerdir=/theirs,upperdir=/tmp/u,workdir=/tmp/w\n"
		inside   = "71 1 0:45 / /data rw - fuse.sshfs h:/x rw,user_id=1001,group_id=1001,allow_other\n"
	)
	for _, tc := range []struct {
		name, mounts string
		want         bool
	}{
		{"an ordinary process", disk + proc, false},
		{"a sandbox", sandbox + proc, true},
		{"their disk elsewhere", sandbox + inside, true},
		{"the sandbox's own file", sandbox + info, true},
		{"an overlay, which may be over their disk", overlay + proc, false},
		{"an overlay over the file", sandbox + strings.Replace(overlay, " / rw", " /.flatpak-info rw", 1), false},
		{"their disk as the root", theirs + proc, false},
		{"a disk of a user namespace as the root", rootless + proc, false},
		{"a disk over the file", sandbox + hidden, false},
		{"a chroot in a folder, whose mount it doesn't see", proc, false},
		{"unreadable", "", false},
	} {
		if got := looksInRoot(tc.mounts); got != tc.want {
			t.Errorf("%s: %v, want %v", tc.name, got, tc.want)
		}
	}
}

// A process chooses what its own root holds: only a regular file there is
// read, and a FIFO doesn't block.
func TestFlatpakInfo(t *testing.T) {
	const info = "[Application]\nname=org.gimp.GIMP\n"
	root := t.TempDir()
	path := filepath.Join(root, ".flatpak-info")
	if err := os.WriteFile(path, []byte(info), 0o600); err != nil {
		t.Fatal(err)
	}
	if got, err := flatpakInfo(root); err != nil || got != info {
		t.Errorf("flatpakInfo = %q, %v; want the file", got, err)
	}

	linked := t.TempDir()
	if err := os.Symlink(path, filepath.Join(linked, ".flatpak-info")); err != nil {
		t.Fatal(err)
	}
	if got, err := flatpakInfo(linked); err == nil {
		t.Errorf("flatpakInfo follows a link: %q", got)
	}

	fifo := t.TempDir()
	if err := syscall.Mkfifo(filepath.Join(fifo, ".flatpak-info"), 0o600); err != nil {
		t.Skip("no FIFOs here:", err)
	}
	done := make(chan error, 1)
	go func() { _, err := flatpakInfo(fifo); done <- err }()
	select {
	case err := <-done:
		if err == nil {
			t.Error("flatpakInfo reads a FIFO")
		}
	case <-time.After(5 * time.Second):
		t.Fatal("flatpakInfo blocks on a FIFO")
	}
}

// Flatpak escapes an ID's dashes in the scope's name.
func TestUnescapeUnit(t *testing.T) {
	for in, want := range map[string]string{
		`com.github.iwalton3.jellyfin\x2dmedia\x2dplayer`: "com.github.iwalton3.jellyfin-media-player",
		"org.gimp.GIMP": "org.gimp.GIMP",
	} {
		if got := unescapeUnit(in); got != want {
			t.Errorf("unescapeUnit(%q) = %q, want %q", in, got, want)
		}
	}
}
