package proc

import (
	"path"
	"strings"

	"github.com/pranshuparmar/witr/pkg/model"
)

// conmonContainer is the container a Podman conmon watches, from its command
// line (conmon --api-version 1 -c <id> ...), or "" for any other process.
// CRI-O runs its containers under conmon too, but their cgroups name them.
func conmonContainer(command, cmdline string) string {
	if path.Base(command) != "conmon" || !strings.Contains(cmdline, "libpod") && !strings.Contains(cmdline, "podman") {
		return ""
	}
	id := extractFlagValue(cmdline, "-c", "--cid")
	if id == "" || findLongHexID(id) != id {
		return ""
	}
	return id
}

// markConmonContainers names the container of the processes in chain (root
// first) that run below a Podman conmon but whose cgroup names none: a
// container started with --cgroups=disabled stays in the cgroup Podman ran in.
func markConmonContainers(chain []model.Process) {
	id := ""
	for i := range chain {
		p := &chain[i]
		if watched := conmonContainer(p.Command, p.Cmdline); watched != "" {
			id = watched
			continue
		}
		if id == "" || p.ContainerID != "" || p.Container != "" {
			continue
		}
		p.ContainerID, p.ContainerRuntime = id, "podman"
		if p.Container = resolveContainerName(id, "podman"); p.Container == "" {
			p.Container = "podman (" + model.ShortContainerID(id) + ")"
		}
	}
}
