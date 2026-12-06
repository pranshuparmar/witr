package model

import "time"

type ContainerMatch struct {
	Runtime           string
	ID                string
	Name              string
	Image             string
	Command           string
	State             string
	Status            string
	Health            string
	RestartCount      int       `json:",omitempty"` // restarts by the runtime (Kubernetes: the container's attempt number)
	RestartPolicy     string    `json:",omitempty"` // e.g. always, unless-stopped, on-failure:5
	CreatedAt         time.Time `json:",omitzero"`  // unknown for jails, and StartedAt for a container never started
	StartedAt         time.Time `json:",omitzero"`
	Networks          string
	Mounts            string
	Ports             string
	ComposeProject    string `json:",omitempty"`
	ComposeService    string `json:",omitempty"`
	ComposeConfigFile string `json:",omitempty"`
	ComposeWorkingDir string `json:",omitempty"`
}

// ContainerLogsCommand is the runtime's command for a container's logs, or ""
// for a runtime without one. Docker, Podman and nerdctl take the name;
// Kubernetes, through crictl, takes the ID. nerdctl's containers are reported
// under the runtime "containerd"; a process read as in one says "nerdctl".
func ContainerLogsCommand(runtime, name, id string) string {
	id = ShortContainerID(id)
	if name == "" {
		name = id
	}
	switch runtime {
	case "docker", "podman", "nerdctl":
		if name != "" {
			return runtime + " logs " + name
		}
	case "containerd":
		if name != "" {
			return "nerdctl logs " + name
		}
	case "container": // Apple's container, where the ID is the name
		if name != "" {
			return "container logs " + name
		}
	case "k8s", "crictl":
		if id != "" {
			return "crictl logs " + id
		}
	}
	return ""
}

// ShortContainerID is a container ID as runtimes show it: a hexadecimal ID
// (Docker, Podman, containerd, Kubernetes) cut to its first 12 characters.
// Other runtimes' IDs are names (LXC, LXD, Incus, Apple's container) or jail
// numbers, and stay whole.
func ShortContainerID(id string) string {
	if len(id) <= 12 {
		return id
	}
	for _, c := range id {
		if !('0' <= c && c <= '9' || 'a' <= c && c <= 'f' || 'A' <= c && c <= 'F') {
			return id
		}
	}
	return id[:12]
}
