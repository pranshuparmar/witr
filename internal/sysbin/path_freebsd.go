//go:build freebsd

package sysbin

// Locations are where FreeBSD's base system installs the tools witr runs.
// Cron jobs run with PATH=/usr/bin:/bin, which leaves out jls, service and
// sysctl. Tests may point an entry at a stand-in.
var Locations = map[string]string{
	"ps":       "/bin/ps",
	"sysctl":   "/sbin/sysctl",
	"jls":      "/usr/sbin/jls",
	"service":  "/usr/sbin/service",
	"sockstat": "/usr/bin/sockstat",
	"fstat":    "/usr/bin/fstat",
	"netstat":  "/usr/bin/netstat",
}

// Fixed reports whether name runs from its fixed place in the base system
// rather than through PATH.
func Fixed(name string) bool {
	p, ok := Locations[name]
	if !ok {
		return false
	}
	_, err := stat(p)
	return err == nil
}
