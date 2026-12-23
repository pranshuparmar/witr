//go:build !linux

package target

// inOwnNetworks is for Linux's network namespaces. FreeBSD's port lookup
// covers the jails with a network stack of their own; macOS and Windows have
// no such processes.
func inOwnNetworks(_ int, err error) error { return err }
