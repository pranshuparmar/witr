package proc

import (
	"strings"
	"unicode"

	"github.com/pranshuparmar/witr/pkg/model"
)

// detectContainerFromCmdline names the container runtime a process belongs to,
// for darwin, freebsd and windows, where cgroup-based detection isn't
// available. Runtime names are matched against the program's own file name
// (exe, or the first argument when exe is unknown), so a command that only
// mentions one in its arguments, such as an editor opening docker-tips.md or
// an ssh session into a Colima VM, isn't labelled. Only markers no ordinary
// command line contains are looked for anywhere in it.
func detectContainerFromCmdline(exe, cmdline string) string {
	if cmdline == "" && exe == "" {
		return ""
	}
	lowerCmd := strings.ToLower(cmdline)
	prog := programWords(exe, cmdline)

	switch {
	case prog["docker"] || prog["dockerd"]:
		if name := extractFlagValue(cmdline, "--name"); name != "" {
			return "docker: " + name
		}
		return "docker"
	case prog["podman"] || strings.Contains(lowerCmd, "libpod"):
		if name := extractFlagValue(cmdline, "--name"); name != "" {
			return "podman: " + name
		}
		return "podman"
	case prog["minikube"]:
		if profile := extractFlagValue(cmdline, "-p", "--profile"); profile != "" {
			return "k8s: " + profile
		}
		return "kubernetes"
	case prog["kind"]:
		if name := extractFlagValue(cmdline, "--name"); name != "" {
			return "k8s: " + name
		}
		return "kubernetes"
	case strings.Contains(lowerCmd, "kubepods"):
		if id := findLongHexID(cmdline); id != "" {
			if name := resolveContainerName(id, "crictl"); name != "" {
				return "k8s: " + name
			}
			return "k8s (" + model.ShortContainerID(id) + ")"
		}
		return "kubernetes"
	case prog["colima"]:
		if profile := extractFlagValue(cmdline, "-p", "--profile"); profile != "" {
			return "colima: " + profile
		}
		return "colima: default"
	case prog["nerdctl"]:
		if name := extractFlagValue(cmdline, "--name"); name != "" {
			return "containerd: " + name
		}
		return "containerd"
	case prog["containerd"]:
		if name := extractFlagValue(cmdline, "--name"); name != "" {
			return "containerd: " + name
		}
		return "containerd"
	case strings.Contains(lowerCmd, "container-runtime-linux"), strings.Contains(lowerCmd, "apple.container"):
		// Apple container runs one container-runtime-linux helper per
		// container, started with `start --root <dir> --uuid <id>`; the ID is
		// also the container's name.
		if id := extractFlagValue(cmdline, "--uuid"); id != "" {
			return "container: " + id
		}
		return "container"
	}

	return ""
}

// programWords splits the program's file name into lowercase words, so "kind"
// matches kind and kind-darwin-arm64 but not Kindle, and "docker" matches
// com.docker.backend and "Docker Desktop".
func programWords(exe, cmdline string) map[string]bool {
	prog := exe
	if prog == "" {
		prog = firstArg(cmdline)
	}
	base := strings.ToLower(prog[strings.LastIndexAny(prog, `/\`)+1:])
	base = strings.TrimSuffix(base, ".exe")
	words := map[string]bool{}
	for _, w := range strings.FieldsFunc(base, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	}) {
		words[w] = true
	}
	return words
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
