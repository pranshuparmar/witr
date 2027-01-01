//go:build !windows

package proc

import (
	"errors"
	"testing"

	"github.com/pranshuparmar/witr/pkg/model"
)

// A runtime that refuses witr isn't one without containers.
func TestRuntimeDenied(t *testing.T) {
	patient(t)
	tests := []struct {
		name, stderr string
		denied       bool
	}{
		{"docker", "permission denied while trying to connect to the Docker daemon socket at unix:///var/run/docker.sock", true},
		{"incus", "Error: You don't have the needed permissions to talk to the incus daemon (socket path: /var/lib/incus/unix.socket)", true},
		{"windows", "error during connect: open //./pipe/docker_engine: Access is denied.", true},
		{"not running", "Cannot connect to the Docker daemon at unix:///var/run/docker.sock. Is the docker daemon running?", false},
		{"not running, config unreadable", "WARNING: Error loading config file: open /root/.docker/config.json: permission denied\nCannot connect to the Docker daemon", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fakeRuntime(t, "docker", "cat >&2 <<'EOF'\n"+tt.stderr+"\nEOF\nexit 1\n")
			got, err := dockerLikeList("docker", "docker")
			var de *RuntimeDeniedError
			if denied := errors.As(err, &de); denied != tt.denied || err == nil || len(got) != 0 {
				t.Errorf("dockerLikeList: %v, %v; want denied %v", got, err, tt.denied)
			}
			_, err = toolListing("docker", "docker", "ps")
			if denied := errors.As(err, &de); denied != tt.denied {
				t.Errorf("toolListing: %v; want denied %v", err, tt.denied)
			}
		})
	}
}

// Lookups that find nothing name the runtimes that refused, after any that
// didn't answer in time; one that finds a container has no need to.
func TestLookupsNameDeniedRuntimes(t *testing.T) {
	orig, origRuntimes := listRuntimeContainers, registeredRuntimes
	t.Cleanup(func() { listRuntimeContainers, registeredRuntimes = orig, origRuntimes })
	docker := error(&RuntimeDeniedError{Runtimes: []string{"docker"}})
	podman := error(nil)
	listRuntimeContainers = func(bin string) ([]*model.ContainerMatch, error) {
		switch bin {
		case "docker":
			return nil, docker
		case "podman":
			return []*model.ContainerMatch{{Runtime: "podman", ID: "1", Name: "web", Ports: "0.0.0.0:8080->80/tcp"}}, podman
		}
		return nil, nil
	}
	if m, err := ResolveContainerByPort(8080, "tcp"); m == nil || err != nil {
		t.Errorf("a published port: %v, %v", m, err)
	}
	if m, err := ResolveContainerByPort(9999, "tcp"); m != nil || err == nil || err.Error() != "no access to docker" {
		t.Errorf("no container's port: %v, %v; want docker's refusal", m, err)
	}
	podman = &RuntimeTimeoutError{Runtimes: []string{"podman"}}
	var te *RuntimeTimeoutError
	if _, err := ResolveContainerByPort(9999, "tcp"); !errors.As(err, &te) {
		t.Errorf("one timed out, one refused: %v, want the timeout", err)
	}

	registeredRuntimes = []ContainerRuntime{deniedRuntime{}}
	if ms, err := ResolveContainer("web", false); len(ms) != 0 || deniedOf(err) == nil {
		t.Errorf("ResolveContainer: %v, %v; want the refusal", ms, err)
	}
	if ms, err := ListAllContainers(); len(ms) != 0 || deniedOf(err) == nil {
		t.Errorf("ListAllContainers: %v, %v; want the refusal", ms, err)
	}
}

type deniedRuntime struct{}

func (deniedRuntime) Name() string                  { return "incus" }
func (deniedRuntime) Available() bool               { return true }
func (deniedRuntime) List() []*model.ContainerMatch { return nil }
func (deniedRuntime) HostPID(string) int            { return 0 }
func (deniedRuntime) listChecked() ([]*model.ContainerMatch, error) {
	return nil, &RuntimeDeniedError{Runtimes: []string{"incus"}}
}

// A forwarder whose container only a runtime that refused could name stays
// the ordinary listener it was: it may forward something else.
func TestPublishedContainerDenied(t *testing.T) {
	name, cmdline, byPort := imageNameOf, cmdlineOf, containerByPort
	t.Cleanup(func() { imageNameOf, cmdlineOf, containerByPort = name, cmdline, byPort })
	imageNameOf = func(int) string { return "rootlessport" }
	cmdlineOf = func(int) string { return "rootlessport" }
	containerByPort = func(int, string) (*model.ContainerMatch, error) {
		return nil, &RuntimeDeniedError{Runtimes: []string{"docker"}}
	}
	if m, names, err := PublishedContainer(8080, []int{30}); m != nil || names != nil || err != nil {
		t.Errorf("PublishedContainer = %v, %v, %v; want none", m, names, err)
	}
}

// Podman on FreeBSD works only as root: without it, its containers are
// missing, not none.
func TestRootOnlyRuntimeIsDenied(t *testing.T) {
	rootOnlyPodman(t, false)
	if _, err := listRuntimeContainers("podman"); deniedOf(err) == nil {
		t.Errorf("podman without root: %v, want a refusal", err)
	}
	orig := registeredRuntimes
	t.Cleanup(func() { registeredRuntimes = orig })
	registeredRuntimes = []ContainerRuntime{podmanRuntime{}}
	if _, err := ResolveContainer("web", false); deniedOf(err) == nil {
		t.Errorf("ResolveContainer without root: %v, want a refusal", err)
	}
	binAvailable = func(string) bool { return false }
	if _, err := listRuntimeContainers("podman"); err != nil {
		t.Errorf("podman not installed: %v, want nothing", err)
	}
}
