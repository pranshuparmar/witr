package source

import (
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"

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
		case isContainerCgroup(content, "docker"):
			return &model.Source{
				Type: model.SourceContainer,
				Name: "docker",
			}
		case isContainerCgroup(content, "podman", "libpod"):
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

	// Snap/Flatpak sandbox detection via environment variables, or, where
	// they can't be read, the snap the process reader recognised. A snap's
	// own systemd service (the lxd daemon) is systemd's to explain; the
	// Container line still names the snap.
	if len(ancestry) > 0 {
		target := ancestry[len(ancestry)-1]
		// A jailed process: the kernel records its jail (FreeBSD).
		if target.ContainerRuntime == "jail" {
			return &model.Source{
				Type: model.SourceContainer,
				Name: "jail",
			}
		}
		snap := target.Container == "snap" || strings.HasPrefix(target.Container, "snap: ")
		for _, e := range target.Env {
			snap = snap || strings.HasPrefix(e, "SNAP_NAME=")
		}
		if snap && !inSnapService(ancestry) {
			return &model.Source{
				Type: model.SourceContainer,
				Name: "snap",
			}
		}
		for _, e := range target.Env {
			if strings.HasPrefix(e, "FLATPAK_ID=") {
				return &model.Source{
					Type: model.SourceContainer,
					Name: "flatpak",
				}
			}
		}
	}

	return nil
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
// the container. Docker and Podman show a health state exactly when a
// healthcheck is set.
func ContainerWarnings(m *model.ContainerMatch) []string {
	var w []string
	if m.RestartCount > 5 {
		w = append(w, fmt.Sprintf("Container has restarted %d times", m.RestartCount))
	}
	if (m.Runtime == "docker" || m.Runtime == "podman") && m.Health == "" {
		w = append(w, "Container has no healthcheck configured")
	}
	return w
}
