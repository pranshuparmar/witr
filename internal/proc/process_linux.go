//go:build linux

package proc

import (
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/pranshuparmar/witr/pkg/model"
)

// imageName returns the executable name of pid, or "".
func imageName(pid int) string {
	data, err := os.ReadFile(fmt.Sprintf("/proc/%d/comm", pid))
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(data))
}

func ReadProcess(pid int) (model.Process, error) {
	if pid <= 0 {
		return model.Process{}, fmt.Errorf("invalid pid %d", pid)
	}
	// Verify process still exists before reading
	if _, err := os.Stat(fmt.Sprintf("/proc/%d", pid)); os.IsNotExist(err) {
		return model.Process{}, fmt.Errorf("process %d does not exist", pid)
	}

	// Read all proc files in a logical order to minimize TOCTOU issues
	// Start with stat file which is most likely to fail if process disappears
	statPath := fmt.Sprintf("/proc/%d/stat", pid)
	stat, err := os.ReadFile(statPath)
	if err != nil {
		return model.Process{}, fmt.Errorf("process %d disappeared during read", pid)
	}

	// Read environment variables
	env := []string{}
	envBytes, errEnv := os.ReadFile(fmt.Sprintf("/proc/%d/environ", pid))
	if errEnv == nil {
		for _, e := range strings.Split(string(envBytes), "\x00") {
			if e != "" {
				env = append(env, e)
			}
		}
	}
	// Health status
	health := "healthy"

	// Working directory
	var cwd, cwdErr = os.Readlink(fmt.Sprintf("/proc/%d/cwd", pid))
	if cwdErr != nil {
		cwd = "unknown"
	} else if cwd == "" {
		cwd = "invalid"
	}

	// Container detection
	container := ""
	var containerID, containerRuntime string
	cgroupFile := fmt.Sprintf("/proc/%d/cgroup", pid)
	if cgroupData, err := os.ReadFile(cgroupFile); err == nil {
		cgroupStr := string(cgroupData)
		// A runtime's own service (docker.service, podman.service,
		// containerd.service) names the runtime too, but holds its daemons and
		// helpers (dockerd, docker-proxy, containerd-shim), not containers. Only
		// a container ID marks a process as inside a container.
		switch {
		// A Podman container's unit can be named after docker too (Quadlet's
		// docker-registry.service): then no docker ID follows the name.
		case strings.Contains(cgroupStr, "docker") && (podmanCgroupID(cgroupStr) == "" || fullContainerID(cgroupStr, "docker-", "docker/") != ""):
			containerID = fullContainerID(cgroupStr, "docker-", "docker/")
			if containerID != "" {
				containerRuntime = "docker"
				if name := resolveContainerName(containerID, "docker"); name != "" {
					container = name
				} else {
					container = "docker (" + model.ShortContainerID(containerID) + ")"
				}
			}

		case strings.Contains(cgroupStr, "podman"), strings.Contains(cgroupStr, "libpod"):
			containerID = podmanCgroupID(cgroupStr)
			if containerID != "" {
				containerRuntime = "podman"
				if name := resolveContainerName(containerID, "podman"); name != "" {
					container = name
				} else {
					container = "podman (" + model.ShortContainerID(containerID) + ")"
				}
			}

		case strings.Contains(cgroupStr, "kubepods"):
			container = "kubernetes"
			containerRuntime = "crictl"
			if id := findLongHexID(cgroupStr); id != "" {
				containerID = id
				if name := resolveContainerName(containerID, "crictl"); name != "" {
					container = "k8s: " + name
				} else {
					container = "k8s (" + model.ShortContainerID(containerID) + ")"
				}
			}

		case strings.Contains(cgroupStr, "containerd"), containerdCgroupID(cgroupStr) != "":
			id := containerdCgroupID(cgroupStr)
			if id == "" {
				id = findLongHexID(cgroupStr)
			}
			if id != "" {
				containerID = id
				containerRuntime = "nerdctl"
				if name := resolveContainerName(containerID, "nerdctl"); name != "" {
					container = name
				} else {
					container = "containerd (" + model.ShortContainerID(containerID) + ")"
				}
			}

		case strings.Contains(cgroupStr, "colima"):
			container = "colima"
			if idx := strings.Index(cgroupStr, "colima-"); idx != -1 {
				rest := cgroupStr[idx+7:]
				if dot := strings.Index(rest, ".scope"); dot != -1 {
					container = "colima: " + rest[:dot]
				}
			} else if strings.Contains(cgroupStr, "colima") {
				container = "colima: default"
			}
		case strings.Contains(cgroupStr, "lxc.payload"):
			name := extractLXCBasedContainerName(cgroupStr)
			containerRuntime = "lxc"
			if name != "" {
				container = "lxc-based: " + name
				containerID = name
			} else {
				container = "lxc-based"
				containerID = "lxc"
			}
		}
		// Rootless Podman under the cgroupfs manager (no systemd: Alpine,
		// WSL without it) names a container's cgroup by its ID alone.
		if container == "" {
			if id := bareCgroupID(cgroupStr); id != "" {
				if name := resolveContainerName(id, "podman"); name != "" {
					container, containerID, containerRuntime = name, id, "podman"
				}
			}
		}
	}

	// Resolve the owning systemd .service from the process cgroup — a cheap file
	// read with no subprocess. (This replaced a per-ancestor `systemctl status`
	// probe whose parser never matched, so the field used to be empty.)
	service := serviceFromCgroup(pid)

	gitRepo, gitBranch, gitCommit := detectGitInfo(cwd)

	// stat format is evil, command is inside ()
	raw := string(stat)
	open := strings.Index(raw, "(")
	close := strings.LastIndex(raw, ")")
	if open == -1 || close == -1 || close+2 >= len(raw) {
		return model.Process{}, fmt.Errorf("invalid stat format for pid %d", pid)
	}

	comm := raw[open+1 : close]
	fields := strings.Fields(raw[close+2:])
	// /proc/[pid]/stat has 52 fields after comm; we need at least index 21 (rss)
	if len(fields) < 22 {
		return model.Process{}, fmt.Errorf("unexpected stat format for pid %d: got %d fields", pid, len(fields))
	}

	ppid, _ := strconv.Atoi(fields[1])
	session, _ := strconv.Atoi(fields[3])
	state := processState(fields)
	startTicks, _ := strconv.ParseInt(fields[19], 10, 64)

	// Fork detection: if ppid != 1 and not systemd, likely forked; also check for vfork/fork/clone flags if possible
	var forked string
	if ppid != 1 && comm != "systemd" {
		forked = "forked"
	} else {
		forked = "not-forked"
	}

	startedAt := startTimeFromTicks(bootTime(), startTicks, ticksPerSecond())

	// Health: zombie/stopped
	switch state {
	case "Z":
		health = "zombie"
	case "T":
		health = "stopped"
	}

	// Flag high CPU (>2h total) and high memory (>1GB RSS). A kernel
	// thread's CPU time is the kernel's own work, not a program's.
	kernel := kernelThreadStat(raw)
	utime, _ := strconv.ParseFloat(fields[11], 64)
	stime, _ := strconv.ParseFloat(fields[12], 64)
	rssPages, _ := strconv.ParseFloat(fields[21], 64)
	clkTck := float64(ticksPerSecond())
	totalCPU := (utime + stime) / clkTck
	if health == "healthy" && !kernel && totalCPU > 60*60*2 { // >2h CPU time
		health = "high-cpu"
	}
	pageSize := float64(os.Getpagesize())
	memBytes := rssPages * pageSize
	memMB := memBytes / (1024 * 1024)
	if health == "healthy" && memMB > 1024 {
		health = "high-mem"
	}

	memPercent := 0.0
	if total := totalMemoryBytes(); total > 0 {
		memPercent = memBytes / float64(total) * 100.0
	}

	// Lifetime-average CPU%: total CPU time over wall-clock time since start.
	cpuPercent := 0.0
	if wall := time.Since(startedAt).Seconds(); wall > 0 {
		cpuPercent = totalCPU / wall * 100.0
	}

	user := readUser(pid)

	sockets, _ := readSocketsCached()
	inodes := socketsForPID(pid)

	// The sockets as the kernel lists them: a :: listener that also accepts
	// IPv4 is one socket, and one with IPV6_V6ONLY (nginx's) accepts no IPv4,
	// whatever the system's default (bindv6only).
	var procSockets []model.Socket
	for _, inode := range inodes {
		if s, ok := sockets[inode]; ok {
			procSockets = append(procSockets, s)
		}
	}
	// Full command line
	cmdline := ""
	cmdlineBytes, err := os.ReadFile(fmt.Sprintf("/proc/%d/cmdline", pid))
	if err == nil {
		cmd := strings.ReplaceAll(string(cmdlineBytes), "\x00", " ")
		cmdline = strings.TrimSpace(cmd)
	}

	// A snap or Flatpak app is told by its sandbox, which anyone can read; its
	// SNAP_NAME or FLATPAK_ID only names it, since every program it starts
	// inherits them, inside the sandbox or not (a terminal in a classic snap).
	if container == "" {
		if name, ok := snapOf(pid, cmdline); ok {
			if name == "" {
				name = envValue(env, "SNAP_NAME")
			}
			container = "snap"
			if name != "" {
				container = "snap: " + name
			}
		} else if app, ok := flatpakOf(pid, env); ok {
			container = "flatpak"
			if app != "" {
				container = "flatpak: " + app
			}
		}
	}

	// Recover full process name when kernel comm field is truncated
	displayName := deriveDisplayCommand(FullComm(comm, cmdlineBytes), cmdline)
	if displayName == "" {
		displayName = comm
	}

	if comm == "docker-proxy" && container == "" {
		container = resolveDockerProxyContainer(cmdline)
	}

	securityModule, securityLabel := readSecurityLabel("", pid)
	exe, exeDeleted := readExe(pid)

	return model.Process{
		PID:              pid,
		PPID:             ppid,
		Command:          displayName,
		Cmdline:          cmdline,
		StartedAt:        startedAt,
		User:             user,
		CPUPercent:       cpuPercent,
		MemoryRSS:        uint64(memBytes),
		MemoryPercent:    memPercent,
		WorkingDir:       cwd,
		GitRepo:          gitRepo,
		GitBranch:        gitBranch,
		GitCommit:        gitCommit,
		Container:        container,
		ContainerID:      containerID,
		ContainerRuntime: containerRuntime,
		Service:          service,
		Sockets:          procSockets,
		Health:           health,
		Forked:           forked,
		Session:          session,
		Kernel:           kernel,
		Env:              env,
		EnvUnreadable:    errEnv != nil,
		Exe:              exe,
		ExeDeleted:       exeDeleted,
		Capabilities:     ReadCapabilities(pid),
		SecurityModule:   securityModule,
		SecurityLabel:    securityLabel,
	}, nil
}

var (
	totalMemOnce  sync.Once
	totalMemBytes uint64
)

// totalMemoryBytes returns total physical RAM in bytes from /proc/meminfo, or 0
// if it can't be read. The value is constant for the machine, so it is resolved
// once rather than re-read on every ancestry hop.
func totalMemoryBytes() uint64 {
	totalMemOnce.Do(func() {
		data, err := os.ReadFile("/proc/meminfo")
		if err != nil {
			return
		}
		for _, line := range strings.Split(string(data), "\n") {
			if strings.HasPrefix(line, "MemTotal:") {
				fields := strings.Fields(line)
				if len(fields) >= 2 {
					kb, _ := strconv.ParseUint(fields[1], 10, 64)
					totalMemBytes = kb * 1024
					return
				}
			}
		}
	})
	return totalMemBytes
}

// readExe returns the process's executable and whether it was deleted after
// the process started; "" when it can't be read (another user's process,
// without root, or a kernel thread).
func readExe(pid int) (path string, deleted bool) {
	exe := fmt.Sprintf("/proc/%d/exe", pid)
	link, err := os.Readlink(exe)
	if err != nil {
		return "", false
	}
	trimmed, marked := strings.CutSuffix(link, " (deleted)")
	if !marked {
		return link, false
	}
	// A file can itself be named "… (deleted)": it's the one running when
	// that path is the executable's own file.
	if named, err := os.Stat(link); err == nil {
		if running, err := os.Stat(exe); err == nil && os.SameFile(named, running) {
			return link, false
		}
	}
	return trimmed, true
}

// The kernel emits the state immediately after the command, so fields[0] always carries it.
func processState(fields []string) string {
	if len(fields) == 0 {
		return ""
	}
	state := fields[0]
	if len(state) == 0 {
		return ""
	}
	return state[:1]
}

func extractContainerID(cgroup, dashPrefix, slashPrefix string) string {
	// Pattern 1: .../prefix-<id>.scope
	if idx := strings.Index(cgroup, dashPrefix); idx != -1 {
		rest := cgroup[idx+len(dashPrefix):]
		if dot := strings.Index(rest, ".scope"); dot != -1 {
			return rest[:dot]
		}
	}
	// Pattern 2: .../prefix/<id>
	if idx := strings.Index(cgroup, slashPrefix); idx != -1 {
		rest := cgroup[idx+len(slashPrefix):]
		if len(rest) >= 64 {
			return rest[:64]
		}
	}
	return ""
}

// containerdCgroupPattern matches the cgroups of containers started directly
// through containerd (e.g. by nerdctl), which never name containerd itself:
// "/<namespace>/<id>" under the cgroupfs driver, or "nerdctl-<id>.scope" under
// the systemd driver.
var containerdCgroupPattern = regexp.MustCompile(`(?m):/[^/\n]+/([0-9a-f]{64})(?:/|$)|/nerdctl-([0-9a-f]{64})\.scope`)

// containerdCgroupID returns the container ID from a containerd cgroup, or ""
// when the cgroup isn't one.
func containerdCgroupID(cgroup string) string {
	m := containerdCgroupPattern.FindStringSubmatch(cgroup)
	if m == nil {
		return ""
	}
	if m[1] != "" {
		return m[1]
	}
	return m[2]
}

// podmanCgroupPattern matches a Podman container's cgroup: libpod-<id>.scope
// (systemd manager), <unit>/libpod-payload-<id> (--cgroups=split, Quadlet's
// default) or /libpod_parent/libpod-<id> (cgroupfs manager). Its conmon
// monitor's libpod-conmon-<id>.scope isn't one.
var podmanCgroupPattern = regexp.MustCompile(`libpod-(?:payload-)?([0-9a-f]{64})(?:\.scope)?(?:/|\n|$)`)

// bareCgroupPattern matches a cgroup named by a container ID and nothing
// else, below any parent.
var bareCgroupPattern = regexp.MustCompile(`(?m)/([0-9a-f]{64})$`)

// bareCgroupID returns the ID a cgroup is named by, or "".
func bareCgroupID(cgroup string) string {
	if m := bareCgroupPattern.FindStringSubmatch(strings.TrimSpace(cgroup)); m != nil {
		return m[1]
	}
	return ""
}

// podmanCgroupID returns the container ID from a Podman cgroup, or "".
func podmanCgroupID(cgroup string) string {
	if m := podmanCgroupPattern.FindStringSubmatch(cgroup); m != nil {
		return m[1]
	}
	return ""
}

// fullContainerID extracts a container ID and accepts it only when it is a
// full 64-character hex ID. That rules out helpers in look-alike scopes, such
// as Podman's conmon monitor (libpod-conmon-<id>.scope).
func fullContainerID(cgroup, dashPrefix, slashPrefix string) string {
	id := extractContainerID(cgroup, dashPrefix, slashPrefix)
	if findLongHexID(id) != id {
		return ""
	}
	return id
}

func extractLXCBasedContainerName(cgroup string) string {
	idx := strings.Index(cgroup, "lxc.payload.")
	if idx == -1 {
		return ""
	}
	rest := cgroup[idx+len("lxc.payload."):]

	// Only strip "user-<uid>_" prefix, not arbitrary underscores
	if strings.HasPrefix(rest, "user-") {
		if u := strings.Index(rest, "_"); u != -1 {
			rest = rest[u+1:]
		}
	}

	// The name ends at the next path element, or with the cgroup file's
	// line for a process in the container's own root.
	if end := strings.IndexAny(rest, "/\n"); end != -1 {
		rest = rest[:end]
	}
	return strings.TrimSpace(rest)
}
