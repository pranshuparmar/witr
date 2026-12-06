//go:build !linux && !windows

package proc

// rootfulStoreExists is Linux's: elsewhere rootful containers live in a VM
// that the user's connection reaches.
func rootfulStoreExists(string) bool { return false }
