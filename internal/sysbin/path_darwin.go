//go:build darwin

package sysbin

import "os"

// Locations are where macOS installs its own tools. Tests may point an entry
// at a stand-in.
var Locations = map[string]string{
	"ps":        "/bin/ps",
	"sh":        "/bin/sh",
	"launchctl": "/bin/launchctl",
	"lsof":      "/usr/sbin/lsof",
	"netstat":   "/usr/sbin/netstat",
	"sysctl":    "/usr/sbin/sysctl",
	"pmset":     "/usr/bin/pmset",
	"plutil":    "/usr/bin/plutil",
}

// Path returns where macOS keeps the tool name. For any other program, or
// when the file isn't there, it's name itself for exec to find through PATH,
// or for root the copy only root can change ("" when there's just another
// one).
func Path(name string) string {
	if p, ok := Locations[name]; ok {
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}
	return systemPath(name)
}
