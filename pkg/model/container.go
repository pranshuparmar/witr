package model

import "time"

// ContainerMatch is a container, in its runtime's words. What the runtime
// doesn't say is empty.
type ContainerMatch struct {
	Runtime           string // the runtime: docker, podman, containerd (nerdctl), k8s, incus, lxd, lxc, jail or container (Apple's)
	ID                string
	Name              string
	Image             string
	Command           string    // what the container runs
	State             string    // the runtime's word for its state, such as running or exited
	Status            string    // the runtime's longer text, such as "Up 3 hours (healthy)"
	Health            string    // its healthcheck's verdict, when it has one
	RestartCount      int       `json:",omitempty"` // restarts by the runtime (Kubernetes: the container's attempt number)
	RestartPolicy     string    `json:",omitempty"` // its restart policy, such as always, unless-stopped or on-failure:5
	CreatedAt         time.Time `json:",omitzero"`  // when it was created, when the runtime says
	StartedAt         time.Time `json:",omitzero"`  // when it last started, when the runtime says
	Networks          string
	Mounts            string
	Ports             string // the published ports, such as "0.0.0.0:8080->80/tcp"
	ComposeProject    string `json:",omitempty"`
	ComposeService    string `json:",omitempty"`
	ComposeConfigFile string `json:",omitempty"`
	ComposeWorkingDir string `json:",omitempty"`
	// LogDriver is the runtime's logging driver for the container (json-file,
	// journald, none, passthrough, ...), when inspect said.
	LogDriver string `json:"-"`
}

// LogsCommand is the runtime's command for the container's logs, or "" when
// the runtime keeps none to read: no logging driver (none), or Podman's
// passthrough drivers, which hand the container the caller's own output.
func (c *ContainerMatch) LogsCommand() string {
	switch c.LogDriver {
	case "none", "passthrough", "passthrough-tty":
		return ""
	}
	return ContainerLogsCommand(c.Runtime, c.Name, c.ID)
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
