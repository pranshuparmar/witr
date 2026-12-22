//go:build !freebsd

package proc

// ServiceJail is the name of an rc.d service's own jail; only FreeBSD runs
// services so.
func ServiceJail(service string) string { return "svcj-" + service }
