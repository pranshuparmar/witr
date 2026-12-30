package proc

import (
	"regexp"
	"strings"
)

// containerInPath finds the container IDs in a cgroup's path, with what the
// runtime puts before each: docker-<id>.scope, /docker/<id>, libpod-<id>,
// cri-containerd-<id>.scope.
var containerInPath = regexp.MustCompile(`(?:^|/)([a-z][a-z-]*-)?([0-9a-f]{64})(?:\.scope)?(?:/|$)`)

// CgroupContainer is the container whose cgroup path is group, or one below
// it: its ID, or for LXC, LXD and Incus its name; "" for none. Of a container
// in a container it is the outer one, which the runtimes here know.
func CgroupContainer(group string) string {
	if name := extractLXCBasedContainerName(group); name != "" {
		return name
	}
	m := containerInPath.FindStringSubmatch(group)
	if m == nil || strings.Contains(m[1], "conmon") { // Podman's monitor, outside the container
		return ""
	}
	return m[2]
}

// extractLXCBasedContainerName is the name of the LXC, LXD or Incus container
// that a cgroup is of, "" for none.
func extractLXCBasedContainerName(cgroup string) string {
	idx := strings.Index(cgroup, "lxc.payload.")
	if idx == -1 {
		return ""
	}
	rest := cgroup[idx+len("lxc.payload."):]

	// Only strip "user-<uid>_" prefix, not arbitrary underscores
	if strings.HasPrefix(rest, "user-") {
		if u := strings.Index(rest, "_"); u != -1 {
			rest = rest[u+1:]
		}
	}

	// The name ends at the next path element, or with the cgroup file's
	// line for a process in the container's own root.
	if end := strings.IndexAny(rest, "/\n"); end != -1 {
		rest = rest[:end]
	}
	return strings.TrimSpace(rest)
}
