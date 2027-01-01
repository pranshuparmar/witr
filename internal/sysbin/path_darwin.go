//go:build darwin

package sysbin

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
	"log":       "/usr/bin/log",
	"plutil":    "/usr/bin/plutil",
	"test":      "/bin/test",
}
