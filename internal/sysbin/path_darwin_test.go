//go:build darwin

package sysbin

import (
	"errors"
	"os/exec"
	"testing"
)

func TestPath(t *testing.T) {
	if got := Path("ps"); got != "/bin/ps" {
		t.Errorf(`Path("ps") = %q, want /bin/ps`, got)
	}
	if got := Path("lsof"); got != "/usr/sbin/lsof" {
		t.Errorf(`Path("lsof") = %q, want /usr/sbin/lsof`, got)
	}

	// A tool macOS doesn't ship is looked up through PATH. For a user that's
	// its name. For root it's a copy only root can change, so Docker
	// Desktop's (a link into /Applications/Docker.app) gives "": pin the
	// user, and check root with a name nothing has.
	euid := geteuid
	t.Cleanup(func() { geteuid = euid })
	geteuid = func() int { return 501 }
	if got := Path("docker"); got != "docker" {
		t.Errorf("for a user, a tool macOS doesn't ship is found through PATH, got %q", got)
	}
	// For root, a tool found nowhere isn't handed to exec, whose own search
	// of PATH checks nothing: the command fails with exec's not-found error.
	geteuid = func() int { return 0 }
	if got := Path("witr-no-such-tool"); got != "" {
		t.Errorf("for root, a tool found nowhere gives %q, want \"\"", got)
	}
	if err := Command("witr-no-such-tool").Err; !errors.Is(err, exec.ErrNotFound) {
		t.Errorf("for root, running a tool found nowhere gives %v, want exec.ErrNotFound", err)
	}
}
