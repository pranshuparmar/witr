package proc

import (
	"strings"

	"github.com/pranshuparmar/witr/pkg/model"
)

// detectContainerFromCmdline names the container a process belongs to, for
// darwin, freebsd and windows, where cgroup-based detection isn't available,
// from the few command lines that name one: Apple container's
// container-runtime-linux helper, one per container (`start --root <dir>
// --uuid <id>`, the ID being the container's name), and a Kubernetes pod's
// process, with kubepods and the container's ID. The runtimes' own programs
// (docker, Docker Desktop, podman, minikube, kind, colima, nerdctl,
// containerd) run on the host, not in a container, whatever their arguments
// name (`docker run --name web`).
func detectContainerFromCmdline(exe, cmdline string) string {
	if cmdline == "" && exe == "" {
		return ""
	}
	if programName(exe, cmdline) == "container-runtime-linux" {
		if id := extractFlagValue(cmdline, "--uuid"); id != "" {
			return "container: " + id
		}
		return "container"
	}
	if strings.Contains(strings.ToLower(cmdline), "kubepods") {
		if id := findLongHexID(cmdline); id != "" {
			if name := resolveContainerName(id, "crictl"); name != "" {
				return "k8s: " + name
			}
			return "k8s (" + model.ShortContainerID(id) + ")"
		}
	}
	return ""
}

// programName is the lowercase file name of the program: exe, or the first
// argument when exe is unknown, without Windows' .exe.
func programName(exe, cmdline string) string {
	prog := exe
	if prog == "" {
		prog = firstArg(cmdline)
	}
	return strings.TrimSuffix(strings.ToLower(prog[strings.LastIndexAny(prog, `/\`)+1:]), ".exe")
}

// firstArg returns the program part of a command line, which Windows quotes
// when its path contains spaces.
func firstArg(cmdline string) string {
	s := strings.TrimSpace(cmdline)
	if rest, ok := strings.CutPrefix(s, `"`); ok {
		if end := strings.IndexByte(rest, '"'); end >= 0 {
			return rest[:end]
		}
		return rest
	}
	if i := strings.IndexAny(s, " \t"); i >= 0 {
		return s[:i]
	}
	return s
}
