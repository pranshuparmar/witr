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

// ConmonContainer is what a conmon's command line (Podman's or CRI-O's) says
// it watches: the container's ID and name, and whether that is the container
// itself or only a program `podman exec` started in it, which has a session
// ID of its own.
func ConmonContainer(cmdline string) (id, name string, exec bool) {
	id = extractFlagValue(cmdline, "-c", "--cid")
	session := extractFlagValue(cmdline, "-u", "--cuuid")
	return id, extractFlagValue(cmdline, "-n", "--name"), session != "" && session != id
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
