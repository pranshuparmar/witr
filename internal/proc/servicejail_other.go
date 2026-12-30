//go:build !freebsd

package proc

// ServiceJail is the name of an rc.d service's own jail; only FreeBSD runs
// services so.
func ServiceJail(service string) string { return "svcj-" + service }

// VnetSocketsHidden reports whether jails keep their sockets in networks of
// their own that witr may not read. Only FreeBSD has them.
func VnetSocketsHidden() bool { return false }
