//go:build !linux

package proc

// MayLook reports whether witr may look at path at all, which only Linux has
// a reason to refuse.
func MayLook(string) bool { return true }
