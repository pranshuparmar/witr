package model

import "testing"

// A hexadecimal ID is cut to 12 characters, as runtimes show it; an ID that
// is a name (LXC, LXD, Incus, Apple's container) or a jail number stays whole.
func TestShortContainerID(t *testing.T) {
	for in, want := range map[string]string{
		"a1b2c3d4e5f6a1b2c3d4e5f6": "a1b2c3d4e5f6",
		"A1B2C3D4E5F6A1B2C3D4E5F6": "A1B2C3D4E5F6",
		"a1b2c3d4e5f6":             "a1b2c3d4e5f6",
		"a1b2":                     "a1b2",
		"":                         "",
		"witre2e-stopped":          "witre2e-stopped",
		"my-long-lxd-instance":     "my-long-lxd-instance",
		"12":                       "12",
	} {
		if got := ShortContainerID(in); got != want {
			t.Errorf("ShortContainerID(%q) = %q, want %q", in, got, want)
		}
	}
	if got := ContainerLogsCommand("container", "", "witre2e-stopped"); got != "container logs witre2e-stopped" {
		t.Errorf("Apple's container logs command = %q", got)
	}
}

// No logs command for a container whose runtime keeps no logs.
func TestLogsCommand(t *testing.T) {
	for driver, want := range map[string]string{
		"":                "docker logs web",
		"json-file":       "docker logs web",
		"journald":        "docker logs web",
		"none":            "",
		"passthrough":     "",
		"passthrough-tty": "",
	} {
		c := ContainerMatch{Runtime: "docker", Name: "web", ID: "a1b2c3d4e5f6a1b2", LogDriver: driver}
		if got := c.LogsCommand(); got != want {
			t.Errorf("log driver %q: LogsCommand() = %q, want %q", driver, got, want)
		}
	}
}
