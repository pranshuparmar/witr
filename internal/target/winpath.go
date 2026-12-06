package target

import "strings"

// Windows lifts its path length limit for a path written with the \\?\
// prefix, which a UNC path takes as \\?\UNC\server\share.
const (
	extendedPrefix = `\\?\`
	extendedUNC    = `\\?\UNC\`
)

// win32Path is p without the \\?\ prefix, as Restart Manager takes it:
// \\?\C:\f is C:\f, and \\?\UNC\srv\share\f is \\srv\share\f.
func win32Path(p string) string {
	if len(p) >= len(extendedUNC) && strings.EqualFold(p[:len(extendedUNC)], extendedUNC) {
		return `\\` + p[len(extendedUNC):]
	}
	return strings.TrimPrefix(p, extendedPrefix)
}

// extendedPath is the Win32 path p with the \\?\ prefix.
func extendedPath(p string) string {
	if strings.HasPrefix(p, `\\`) {
		return extendedUNC + p[len(`\\`):]
	}
	return extendedPrefix + p
}
