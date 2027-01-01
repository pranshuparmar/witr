//go:build !linux

package source

// PrefetchUnits does nothing: only Linux has systemd.
func PrefetchUnits([]int) {}
