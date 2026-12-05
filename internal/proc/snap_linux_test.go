package proc

import "testing"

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
		"/snap/core/16928/usr/bin/snapctl":      "core",
		"/snap/mysnap/3/usr/lib/snapd-helper/x": "mysnap",
		"":                                      "",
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
