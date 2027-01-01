package proc

import (
	"io/fs"
	"os"

	"github.com/pranshuparmar/witr/pkg/model"
)

func init() { registerRuntime(lxdRuntime{}) }

type lxdRuntime struct{}

func (lxdRuntime) Name() string { return "lxd" }

// LXD's client binary is `lxc`, which collides with classic LXC's CLI prefix.
// We require both `lxc` and the `lxd` daemon binary to be present so we don't
// accidentally call into classic LXC's tooling (which doesn't take a `list`
// subcommand) on a system that has lxc-* installed but no LXD. Ubuntu ships
// both as lxd-installer's stand-ins, which install the LXD snap when root
// runs one, so LXD also needs its daemon's socket (lxdSockets).
func (lxdRuntime) Available() bool {
	return binAvailable("lxc") && binAvailable("lxd") && lxdSocketExists()
}
func (lxdRuntime) List() []*model.ContainerMatch { return lxdLikeList("lxc", "lxd") }
func (lxdRuntime) listChecked() ([]*model.ContainerMatch, error) {
	return lxdLikeListChecked("lxc", "lxd")
}
func (lxdRuntime) listStopped() ([]*model.ContainerMatch, error) {
	return lxdLikeListStopped("lxc", "lxd")
}
func (lxdRuntime) HostPID(id string) int              { return lxdLikeHostPID("lxc", id) }
func (lxdRuntime) Enrich(match *model.ContainerMatch) { lxdLikeEnrich("lxc", match) }

// lxdSockets are where LXD's daemon listens: the snap's, and a deb or source
// install's. A variable for tests.
var lxdSockets = []string{"/var/snap/lxd/common/lxd/unix.socket", "/var/lib/lxd/unix.socket"}

// lxdSocketExists reports whether one of lxdSockets is a socket. It only looks
// at the file, never connects to it.
func lxdSocketExists() bool {
	for _, path := range lxdSockets {
		if fi, err := os.Stat(path); err == nil && fi.Mode()&fs.ModeSocket != 0 {
			return true
		}
	}
	return false
}
