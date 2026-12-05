//go:build freebsd

package sysbin

import "testing"

func TestPathFreeBSD(t *testing.T) {
	t.Setenv("PATH", "/nonexistent")
	for name, want := range map[string]string{"ps": "/bin/ps", "jls": "/usr/sbin/jls", "sockstat": "/usr/bin/sockstat", "sysctl": "/sbin/sysctl"} {
		if got := Path(name); got != want {
			t.Errorf("Path(%q) = %q, want %s whatever PATH holds", name, got, want)
		}
		if !Fixed(name) {
			t.Errorf("Fixed(%q) = false", name)
		}
	}
	if got := Path("docker"); got != "docker" && got != "" {
		t.Errorf("a tool the base system doesn't ship is found through PATH, got %q", got)
	}
	if Fixed("lsof") {
		t.Error("lsof is a package, not part of the base system")
	}
}
