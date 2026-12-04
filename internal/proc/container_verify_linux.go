//go:build linux

package proc

import (
	"fmt"
	"maps"
	"os"
	"slices"
	"strings"
)

// PIDBelongsToContainer verifies that the host process at pid actually belongs
// to the given container by checking its cgroup membership. Guards against
// the case where docker inspect returns a PID that's namespaced to a Docker
// VM (macOS, Windows) and happens to coincide with an unrelated host PID.
func PIDBelongsToContainer(pid int, containerID string) bool {
	if pid <= 0 || containerID == "" {
		return false
	}
	data, err := os.ReadFile(fmt.Sprintf("/proc/%d/cgroup", pid))
	if err != nil {
		return false
	}
	return cgroupHasContainer(string(data), containerID)
}

// cgroupHasContainer reports whether a /proc/PID/cgroup file puts the process
// in the container with id. LXC-based containers (LXD, Incus, LXC) go by their
// name: their processes are under lxc.payload.<name>, while the host's monitor
// for the container is under lxc.monitor.<name>, and one name can begin
// another, so only the exact payload name counts. An LXD or Incus instance in
// a project other than the default one is lxc.payload.<project>_<name>, for
// the projects its listing named (lxdProjects): a plain LXC container's name
// may hold "_" itself, so old_web is not web.
func cgroupHasContainer(cgroup, id string) bool {
	if findLongHexID(id) == id {
		return strings.Contains(cgroup, id)
	}
	lxdProjectsMu.Lock()
	projects := slices.Collect(maps.Keys(lxdProjects[id]))
	lxdProjectsMu.Unlock()
	for _, line := range strings.Split(cgroup, "\n") {
		if !strings.Contains(line, "lxc.payload.") {
			continue
		}
		name := extractLXCBasedContainerName(line)
		if name == id || slices.ContainsFunc(projects, func(p string) bool { return name == p+"_"+id }) {
			return true
		}
	}
	return false
}
