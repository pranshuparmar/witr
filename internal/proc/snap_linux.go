package proc

import (
	"fmt"
	"os"
	"path"
	"regexp"
	"strings"
)

// snapPath finds a snap's own folders in a command line: /snap/<name>/ (its
// files) or /var/snap/<name>/ (its data).
var snapPath = regexp.MustCompile(`(?:^|[\s=])(/var)?/snap/([a-z0-9][a-z0-9-]*)/`)

// snapOf tells whether pid belongs to a snap, and which, from what anyone can
// read: an executable (or the script an interpreter runs) under
// /snap/<name>/; or the snap's own mount namespace, where snapd mounts the host
// at /var/lib/snapd/hostfs, named by the snap folders its command line uses.
// The name is "" when only the namespace tells.
func snapOf(pid int, cmdline string) (name string, ok bool) {
	if name := snapOfProgram(cmdline); name != "" {
		return name, true
	}
	mounts, err := os.ReadFile(fmt.Sprintf("/proc/%d/mountinfo", pid))
	if err != nil || !strings.Contains(string(mounts), " /var/lib/snapd/hostfs ") {
		return "", false
	}
	if m := snapPath.FindStringSubmatch(cmdline); m != nil {
		return m[2], true
	}
	return "", true
}

// snapOfProgram names the snap whose /snap/<name>/ folder holds the program
// cmdline runs: its first word, or an interpreter's script. snapd's own
// programs don't count, as none of them runs as a snap: snapd and snap
// re-execute from the snapd snap (or from core, on systems without it) and
// run their helpers, such as snap-confine and snap-seccomp, by their path
// inside it. The re-executed snapd and snap keep their argv, so only the
// helpers show that path.
func snapOfProgram(cmdline string) string {
	fields := strings.Fields(cmdline)
	if len(fields) == 0 {
		return ""
	}
	program := fields[0]
	switch base := path.Base(program); {
	case base == "sh", base == "bash", base == "dash", base == "perl", strings.HasPrefix(base, "python"):
		for _, arg := range fields[1:] {
			if !strings.HasPrefix(arg, "-") {
				program = arg
				break
			}
		}
	}
	rest, ok := strings.CutPrefix(program, "/snap/")
	if !ok {
		return ""
	}
	name, inSnap, ok := strings.Cut(rest, "/")
	if !ok || name == "bin" || name == "snapd" {
		return ""
	}
	if _, inner, ok := strings.Cut(inSnap, "/"); ok && (strings.HasPrefix(inner, "usr/lib/snapd/") || inner == "usr/bin/snap") {
		return ""
	}
	return name
}
