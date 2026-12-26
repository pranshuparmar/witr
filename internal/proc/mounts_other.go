//go:build !linux

package proc

// mayLook reports whether witr may look at path at all, which only Linux has
// a reason to refuse.
func mayLook(string) bool { return true }
