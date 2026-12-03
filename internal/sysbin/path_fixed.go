//go:build darwin || freebsd

package sysbin

// Path returns where the operating system keeps the tool name (Locations).
// For any other program, or when the file isn't there, it's name itself for
// exec to find through PATH, or for root the copy only root can change (""
// when there's just another one).
func Path(name string) string {
	if p, ok := Locations[name]; ok {
		if _, err := stat(p); err == nil {
			return p
		}
	}
	return systemPath(name)
}
