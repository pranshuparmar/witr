//go:build darwin

package sysbin

import "testing"

func TestPath(t *testing.T) {
	if got := Path("ps"); got != "/bin/ps" {
		t.Errorf(`Path("ps") = %q, want /bin/ps`, got)
	}
	if got := Path("lsof"); got != "/usr/sbin/lsof" {
		t.Errorf(`Path("lsof") = %q, want /usr/sbin/lsof`, got)
	}
	if got := Path("docker"); got != "docker" {
		t.Errorf("a tool macOS doesn't ship is found through PATH, got %q", got)
	}
}
