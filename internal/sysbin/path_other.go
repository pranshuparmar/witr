//go:build !darwin

package sysbin

// Path returns name: elsewhere witr's tools are found through PATH.
func Path(name string) string { return name }
