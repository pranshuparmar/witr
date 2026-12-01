//go:build !linux

package proc

// rootlessOwners is Linux's: elsewhere rootless runtimes run in a VM or not at
// all.
func rootlessOwners(string) []int { return nil }
