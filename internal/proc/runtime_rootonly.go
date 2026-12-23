package proc

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"runtime"
)

// rootOnlyBins are container runtimes that work only as root on this system:
// Podman on FreeBSD, which has no rootless mode. Run as any other user it
// fails ("rootless mode is not supported on FreeBSD"), and still leaves its
// storage folders behind in that user's home and /tmp. witr runs these only
// as root: not at all without root, and under sudo as root itself, not as the
// sudo user. A variable for tests.
var rootOnlyBins = map[string]bool{"podman": runtime.GOOS == "freebsd"}

var errRootOnly = errors.New("runs only as root here")

// asRoot reports whether witr runs as root. A variable for tests.
var asRoot = func() bool { return os.Geteuid() == 0 }

// runtimeAvailable reports whether witr can ask the container runtime bin:
// it is installed (binAvailable), and witr is root when bin works only as
// root.
func runtimeAvailable(bin string) bool {
	return binAvailable(bin) && (!rootOnlyBins[bin] || asRoot())
}

// needsRoot reports whether bin is installed but witr can't ask it for want
// of root.
func needsRoot(bin string) bool { return rootOnlyBins[bin] && !asRoot() && binAvailable(bin) }

// rootOnlyCommand runs a root-only runtime as root itself (rootCommand). For
// any other user, or a copy someone other than root could have changed, it is
// a command that fails without running.
func rootOnlyCommand(ctx context.Context, bin string, args ...string) *exec.Cmd {
	if asRoot() {
		if cmd := rootCommand(ctx, bin, args...); cmd != nil {
			return cmd
		}
	}
	return &exec.Cmd{Path: bin, Args: append([]string{bin}, args...), Err: errRootOnly}
}

// userStores lists the users whose own store of bin root asks as well
// (rootlessOwners): none for a runtime that works only as root.
func userStores(bin string) []int {
	if rootOnlyBins[bin] {
		return nil
	}
	return rootlessOwners(bin)
}
