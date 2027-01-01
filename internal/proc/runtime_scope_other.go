//go:build !linux

package proc

// awaitScope: only Linux's systemd has scopes.
func awaitScope(int) {}
