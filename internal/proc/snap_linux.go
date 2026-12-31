package proc

import (
	"fmt"
	"os"
	"path"
	"regexp"
	"strconv"
	"strings"

	"github.com/pranshuparmar/witr/internal/safefile"
)

// snapPath finds a snap's own folders in a command line: /snap/<name>/ (its
// files) or /var/snap/<name>/ (its data).
var snapPath = regexp.MustCompile(`(?:^|[\s=])(/var)?/snap/([a-z0-9][a-z0-9-]*)/`)

// snapOf tells whether a process belongs to a snap, and which, from what anyone
// can read, its command line and its mountinfo: an executable (or the script an
// interpreter runs) under /snap/<name>/; or the snap's own mount namespace,
// where snapd mounts the host at /var/lib/snapd/hostfs, named by the snap
// folders its command line uses. The name is "" when only the namespace tells.
func snapOf(mounts, cmdline string) (name string, ok bool) {
	if name := snapOfProgram(cmdline); name != "" {
		return name, true
	}
	if !strings.Contains(mounts, " /var/lib/snapd/hostfs ") {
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
		if script, module, ok := ScriptArg(base, fields[1:]); ok && !module {
			program = script
		}
	}
	// Fedora, Arch and openSUSE mount snaps in /var/lib/snapd/snap.
	rest, ok := strings.CutPrefix(strings.TrimPrefix(program, "/var/lib/snapd"), "/snap/")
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

// flatpakScope finds a Flatpak app's ID in the systemd scope it runs in,
// app-flatpak-<id>-<n>.scope.
var flatpakScope = regexp.MustCompile(`app-flatpak-(.+)-[0-9]+\.scope`)

// maxFlatpakInfo is more than any sandbox's .flatpak-info, a small INI file.
const maxFlatpakInfo = 1 << 20

// flatpakOf tells whether pid runs in a Flatpak sandbox, and which app's:
// from its cgroup's app-flatpak-<id>-<n>.scope, or the /.flatpak-info that
// every sandbox holds at its root. The ID comes from the scope, the info
// file or FLATPAK_ID in env, and is "" when none says. mounts is its mountinfo.
func flatpakOf(pid int, mounts string, env []string) (app string, ok bool) {
	if data, err := os.ReadFile(fmt.Sprintf("/proc/%d/cgroup", pid)); err == nil {
		if m := flatpakScope.FindStringSubmatch(string(data)); m != nil {
			return unescapeUnit(m[1]), true
		}
	}
	if !looksInRoot(mounts) {
		return "", false
	}
	info, err := flatpakInfo(fmt.Sprintf("/proc/%d/root", pid))
	if err != nil {
		return "", false
	}
	if name := iniValue(info, "Application", "name"); name != "" {
		return name, true
	}
	return envValue(env, "FLATPAK_ID"), true
}

// looksInRoot reports whether the root folder of a process with that mountinfo
// can be Flatpak's, whose file system is in memory (bwrap makes it so), and so is
// the file in it. Nothing else is looked at: another user's FUSE disk, or an
// overlay over one, may never answer (MayLook), and whose it is can't be told,
// since in a user namespace of its own everyone is user 0.
func looksInRoot(mounts string) bool {
	root := false
	for line := range strings.Lines(mounts) {
		mount, system, _ := strings.Cut(line, " - ")
		f := strings.Fields(mount)
		if len(f) < 5 || f[4] != "/" && f[4] != "/.flatpak-info" {
			continue
		}
		if kind, _, _ := strings.Cut(system, " "); kind != "tmpfs" {
			return false
		}
		root = root || f[4] == "/"
	}
	return root
}

// flatpakInfo reads the .flatpak-info at the root folder root of a process,
// which may be anyone's and chooses what its root holds: a FIFO there or a
// link out of it isn't read, so it can't block witr or send it elsewhere.
func flatpakInfo(root string) (string, error) {
	data, err := safefile.Read(root+"/.flatpak-info", maxFlatpakInfo)
	return string(data), err
}

// unescapeUnit undoes systemd's escaping in a unit name: \x2d is a dash.
func unescapeUnit(s string) string {
	return unitEscape.ReplaceAllStringFunc(s, func(e string) string {
		b, err := strconv.ParseUint(e[2:], 16, 8)
		if err != nil {
			return e
		}
		return string([]byte{byte(b)})
	})
}

var unitEscape = regexp.MustCompile(`\\x[0-9a-fA-F]{2}`)

// iniValue is key's value in section of an INI file, or "".
func iniValue(ini, section, key string) string {
	in := false
	for _, line := range strings.Split(ini, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "[") {
			in = line == "["+section+"]"
			continue
		}
		if k, v, found := strings.Cut(line, "="); in && found && strings.TrimSpace(k) == key {
			return strings.TrimSpace(v)
		}
	}
	return ""
}

// envValue is name's value in env (KEY=value entries), or "".
func envValue(env []string, name string) string {
	for _, e := range env {
		if v, ok := strings.CutPrefix(e, name+"="); ok {
			return v
		}
	}
	return ""
}
