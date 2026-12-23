package source

import (
	"fmt"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/pranshuparmar/witr/internal/proc"
	"github.com/pranshuparmar/witr/pkg/model"
)

func detectContainer(ancestry []model.Process) *model.Source {
	for _, p := range ancestry {
		data, err := os.ReadFile("/proc/" + itoa(p.PID) + "/cgroup")
		if err != nil {
			continue
		}
		content := string(data)

		switch {
		// A Podman container's unit can be named after docker too (Quadlet's
		// docker-registry.service): then no docker ID follows the name.
		case isContainerCgroup(content, "docker") && (!strings.Contains(content, "libpod-") || dockerIDPattern.MatchString(content)):
			return &model.Source{
				Type: model.SourceContainer,
				Name: "docker",
			}
		// Rootless Podman under cgroupfs names a container's cgroup by its
		// ID alone; the process reader asked Podman about it.
		case isContainerCgroup(content, "podman", "libpod"), p.ContainerRuntime == "podman":
			return &model.Source{
				Type: model.SourceContainer,
				Name: "podman",
			}
		case strings.Contains(content, "kubepods"):
			return &model.Source{
				Type: model.SourceContainer,
				Name: "kubernetes",
			}
		case strings.Contains(content, "colima"):
			return &model.Source{
				Type: model.SourceContainer,
				Name: "colima",
			}
		// Containers started directly through containerd (nerdctl) have
		// cgroups that never name it; the process reader recognises them.
		case isContainerCgroup(content, "containerd"), p.ContainerRuntime == "nerdctl":
			return &model.Source{
				Type: model.SourceContainer,
				Name: "containerd",
			}
		case strings.Contains(content, "lxc.payload"):
			return &model.Source{
				Type: model.SourceContainer,
				Name: detectLXCRuntime(ancestry),
			}
		}
	}

	// A snap or Flatpak app, as the process reader found its sandbox. A
	// snap's own systemd service (the lxd daemon) is systemd's to explain;
	// the Container line still names the snap.
	if len(ancestry) > 0 {
		target := ancestry[len(ancestry)-1]
		// A jailed process: the kernel records its jail (FreeBSD). A
		// service jail (svcj-<name>) is only where the rc.d service <name>
		// runs its program: the service started it.
		if target.ContainerRuntime == "jail" && !inServiceJail(ancestry) {
			return &model.Source{
				Type: model.SourceContainer,
				Name: "jail",
			}
		}
		snap := target.Container == "snap" || strings.HasPrefix(target.Container, "snap: ")
		if snap && !inSnapService(ancestry) {
			return &model.Source{
				Type: model.SourceContainer,
				Name: "snap",
			}
		}
		if target.Container == "flatpak" || strings.HasPrefix(target.Container, "flatpak: ") {
			return &model.Source{
				Type: model.SourceContainer,
				Name: "flatpak",
			}
		}
	}

	return nil
}

// inServiceJail reports whether the target runs in the service jail of an
// rc.d service the chain holds, which FreeBSD names svcj-<name>.
func inServiceJail(ancestry []model.Process) bool {
	jail, ok := strings.CutPrefix(ancestry[len(ancestry)-1].Container, "jail: ")
	if !ok || !strings.HasPrefix(jail, "svcj-") {
		return false
	}
	return slices.ContainsFunc(ancestry, func(p model.Process) bool { return p.Service != "" && proc.ServiceJail(p.Service) == jail })
}

var containerIDPattern = regexp.MustCompile("[0-9a-f]{64}")

// isContainerCgroup reports whether cgroup content belongs to a container of
// the runtime named by one of markers. The runtime's own service
// (docker.service, podman.service, containerd.service) names it too, but holds
// its daemons and helpers (dockerd, docker-proxy, containerd-shim); only a
// container's cgroup carries its ID.
func isContainerCgroup(content string, markers ...string) bool {
	// Podman's conmon monitor sits in libpod-conmon-<id>.scope, on the host.
	if !containerIDPattern.MatchString(content) || strings.Contains(content, "-conmon-") {
		return false
	}
	for _, m := range markers {
		if strings.Contains(content, m) {
			return true
		}
	}
	return false
}

// dockerIDPattern matches a Docker container's cgroup, docker/<id> or
// docker-<id>.scope.
var dockerIDPattern = regexp.MustCompile(`docker[-/][0-9a-f]{64}`)

func itoa(n int) string {
	return strconv.Itoa(n)
}

func detectLXCRuntime(ancestry []model.Process) string {
	for _, a := range ancestry {
		switch a.Command {
		case "incusd":
			return "incus"
		case "lxd":
			return "lxd"
		case "lxc-start":
			return "lxc"
		}
	}
	return "lxc" // fallback
}

// ContainerWarnings are the warnings about a container itself, for the view
// shown when its processes aren't visible: the ones a process in it gets for
// the container.
func ContainerWarnings(m *model.ContainerMatch) []string {
	var w []string
	if m.RestartCount > 5 {
		w = append(w, fmt.Sprintf("Container has restarted %d times", m.RestartCount))
	}
	return w
}

// ContainerNotes are the notes about a container itself, for the same view.
// Docker and Podman show a health state exactly when a healthcheck is set.
func ContainerNotes(m *model.ContainerMatch) []string {
	if (m.Runtime == "docker" || m.Runtime == "podman") && m.Health == "" {
		return []string{noHealthcheckNote}
	}
	return nil
}
