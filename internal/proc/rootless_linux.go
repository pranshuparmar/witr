package proc

import (
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
)

// rootlessMonitors are the processes that run beside each user's rootless
// containers, by runtime: Podman's conmon, nerdctl's RootlessKit.
var rootlessMonitors = map[string]string{"podman": "conmon", "nerdctl": "rootlesskit"}

// rootlessOwners lists, for root without sudo, the users other than root
// running rootless containers of bin: the owners of its monitor processes.
// Otherwise, and for runtimes without rootless containers, it's nil. A
// variable for tests.
var rootlessOwners = func(bin string) []int {
	monitor := rootlessMonitors[bin]
	if monitor == "" || !rootWithoutSudo() {
		return nil
	}
	entries, err := os.ReadDir("/proc")
	if err != nil {
		return nil
	}
	var owners []int
	for _, e := range entries {
		if _, err := strconv.Atoi(e.Name()); err != nil {
			continue
		}
		dir := filepath.Join("/proc", e.Name())
		comm, err := os.ReadFile(filepath.Join(dir, "comm"))
		if err != nil || strings.TrimSpace(string(comm)) != monitor {
			continue
		}
		info, err := os.Stat(dir)
		if err != nil {
			continue
		}
		if st, ok := info.Sys().(*syscall.Stat_t); ok && st.Uid != 0 && !slices.Contains(owners, int(st.Uid)) {
			owners = append(owners, int(st.Uid))
		}
	}
	slices.Sort(owners)
	return owners
}

// rootfulStores are where each rootless-typical runtime keeps root's own
// containers: rootful Podman's storage, rootful nerdctl's data.
var rootfulStores = map[string]string{
	"podman":  "/var/lib/containers/storage",
	"nerdctl": "/var/lib/nerdctl",
}

// rootfulStoreExists reports whether root has containers of bin's, so that
// listing them can't create a store root never used.
func rootfulStoreExists(bin string) bool {
	dir := rootfulStores[bin]
	if dir == "" {
		return false
	}
	info, err := os.Stat(dir)
	return err == nil && info.IsDir()
}
