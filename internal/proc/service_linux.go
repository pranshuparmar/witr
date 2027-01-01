//go:build linux

package proc

import "strings"

// serviceUnitFromCgroup parses /proc/<pid>/cgroup content, which anyone can read
// for any process, and returns the deepest systemd unit the process belongs to,
// but only when that unit is a .service. A process whose nearest unit is a .scope (a session or app scope,
// or init.scope) is not a managed service, so it yields "". A user manager is
// one: user@<uid>.service, whose init.scope it keeps itself in.
func serviceUnitFromCgroup(content string) string {
	for _, line := range strings.Split(content, "\n") {
		parts := strings.SplitN(line, ":", 3)
		if len(parts) < 3 {
			continue
		}
		controllers, path := parts[1], strings.TrimSpace(parts[2])
		// cgroup v2 (unified) lines have an empty controller field; cgroup v1
		// carries a name=systemd controller. Skip other v1 hierarchies, whose
		// paths don't reflect unit membership.
		if controllers != "" && !strings.Contains(controllers, "systemd") {
			continue
		}
		segments := strings.Split(path, "/")
		for i := len(segments) - 1; i >= 0; i-- {
			switch {
			case segments[i] == "init.scope" && i > 0 && strings.HasPrefix(segments[i-1], "user@"):
				continue
			case strings.HasSuffix(segments[i], ".service"):
				return segments[i]
			case strings.HasSuffix(segments[i], ".scope"):
				return ""
			}
		}
	}
	return ""
}
