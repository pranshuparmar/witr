//go:build freebsd

package app

import (
	"os"
	"testing"

	procpkg "github.com/pranshuparmar/witr/internal/proc"
)

// FreeBSD shows other users' socket owners to everyone unless see_other_uids
// or see_other_gids is 0, so only then is sudo the next step.
func TestOwnersHiddenFollowsSeeOtherUIDs(t *testing.T) {
	want := os.Geteuid() != 0 && procpkg.OthersHiddenSetting() != ""
	if got := ownersHidden(); got != want {
		t.Errorf("ownersHidden() = %v, want %v (euid %d, hiding setting %q)", got, want, os.Geteuid(), procpkg.OthersHiddenSetting())
	}
}
