//go:build !darwin && !freebsd

package sysbin

// Path returns where to run the system tool name from: name itself, for exec
// to find through PATH, or for root the copy only root can change ("" when
// there's just another one, or none).
func Path(name string) string {
	p, _ := resolve(name)
	return p
}

// resolve is Path, with why there's no path to run.
func resolve(name string) (string, error) { return systemLookup(name) }
