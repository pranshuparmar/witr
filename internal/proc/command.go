package proc

import (
	"os"
	"path/filepath"
	"strings"
)

// deriveDisplayCommand returns a human-readable command name that avoids
// kernel comm-field truncation (typically 15-16 chars on Linux/macOS/FreeBSD)
// by falling back to the executable name extracted from the full command line
// when the short name looks clipped.
func deriveDisplayCommand(comm, cmdline string) string {
	trimmedComm := strings.TrimSpace(comm)
	// Daemons that set their process title write "name: what it does"
	// (nginx, postgres), so the first token carries a trailing colon.
	exe := strings.TrimSuffix(extractExecutableName(cmdline), ":")
	if trimmedComm == "" {
		return exe
	}
	if exe == "" {
		return trimmedComm
	}
	if strings.HasPrefix(exe, trimmedComm) && len(trimmedComm) < len(exe) {
		return exe
	}
	return trimmedComm
}

// binaryBasename returns the executable name from a string that is known to
// be a single full binary path (e.g. from `lsof ftxt`, `/proc/<pid>/exe`, or
// `ps -o comm=` on its own line). Unlike extractExecutableName it does NOT
// tokenize on whitespace, so paths containing spaces — like macOS .app
// bundles ("/Applications/Microsoft Teams.app/Contents/MacOS/Microsoft Teams")
// — are preserved intact.
func binaryBasename(rawPath string) string {
	s := strings.TrimSpace(rawPath)
	s = strings.Trim(s, `"'`)
	if s == "" {
		return ""
	}
	base := filepath.Base(s)
	if base == "." || isPathSeparator(base) {
		return ""
	}
	return base
}

// isPathSeparator reports whether s is a single bare path separator. filepath.Base
// returns the platform separator for a root path ("/" on Unix, "\\" on Windows),
// which is never a real binary name.
func isPathSeparator(s string) bool {
	return len(s) == 1 && os.IsPathSeparator(s[0])
}

func extractExecutableName(cmdline string) string {
	args := splitCmdline(cmdline)
	for _, arg := range args {
		if arg == "" {
			continue
		}
		if name, _, assignment := strings.Cut(arg, "="); assignment && name != "" && !strings.ContainsAny(name, `/`) {
			// Skip leading environment assignments; their value may hold a path
			// (LD_LIBRARY_PATH=/opt/lib), which is no executable.
			continue
		}
		clean := strings.Trim(arg, "\"'")
		if clean == "" {
			continue
		}
		base := filepath.Base(clean)
		if base == "." || base == "" || isPathSeparator(base) {
			continue
		}
		return base
	}
	return ""
}
