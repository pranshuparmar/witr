//go:build !darwin && !freebsd

package sysbin

// Path returns where to run the system tool name from: name itself, for exec
// to find through PATH, or for root the copy only root can change ("" when
// there's just another one).
func Path(name string) string { return systemPath(name) }
