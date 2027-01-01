//go:build linux

package proc

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestProcessState(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		fields []string
		want   string
	}{
		{name: "running", fields: []string{"R", "1", "1", "0"}, want: "R"},
		{name: "sleeping", fields: []string{"S", "1", "1"}, want: "S"},
		{name: "zombie", fields: []string{"Z"}, want: "Z"},
		{name: "stopped", fields: []string{"T"}, want: "T"},
		// /proc/<pid>/stat sometimes emits trailing flag letters; only the
		// first character is the canonical state code.
		{name: "extra characters trimmed", fields: []string{"Sl", "1"}, want: "S"},
		{name: "empty fields", fields: nil, want: ""},
		{name: "blank state token", fields: []string{""}, want: ""},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := processState(tt.fields); got != tt.want {
				t.Errorf("processState(%v) = %q, want %q", tt.fields, got, tt.want)
			}
		})
	}
}

func TestFullContainerID(t *testing.T) {
	t.Parallel()

	const id = "a1b2c3d4e5f6a1b2c3d4e5f6a1b2c3d4e5f6a1b2c3d4e5f6a1b2c3d4e5f6a1b2"
	tests := []struct {
		name   string
		cgroup string
		want   string
	}{
		{"podman container", "0::/machine.slice/libpod-" + id + ".scope", id},
		{"podman's conmon monitor", "0::/machine.slice/libpod-conmon-" + id + ".scope", ""},
		{"truncated ID", "0::/machine.slice/libpod-abc123.scope", ""},
	}
	for _, tt := range tests {
		if got := fullContainerID(tt.cgroup, "libpod-", "libpod/"); got != tt.want {
			t.Errorf("%s: fullContainerID(%q) = %q, want %q", tt.name, tt.cgroup, got, tt.want)
		}
	}
}

// A Podman container's cgroup, under each manager and with --cgroups=split
// (Quadlet's default); conmon's scope and the unit holding it aren't one.
func TestPodmanCgroupID(t *testing.T) {
	t.Parallel()

	const id = "a1b2c3d4e5f6a1b2c3d4e5f6a1b2c3d4e5f6a1b2c3d4e5f6a1b2c3d4e5f6a1b2"
	tests := []struct {
		name   string
		cgroup string
		want   string
	}{
		{"systemd manager", "0::/machine.slice/libpod-" + id + ".scope\n", id},
		{"a process below the container's scope", "0::/user.slice/user-1000.slice/user@1000.service/user.slice/libpod-" + id + ".scope/container\n", id},
		{"split, Quadlet", "0::/user.slice/user-1000.slice/user@1000.service/app.slice/web.service/libpod-payload-" + id + "\n", id},
		{"cgroupfs manager", "0::/libpod_parent/libpod-" + id + "\n", id},
		{"cgroups v1 cgroupfs", "12:pids:/libpod_parent/libpod-" + id + "\n11:memory:/libpod_parent/libpod-" + id, id},
		{"conmon's scope", "0::/machine.slice/libpod-conmon-" + id + ".scope\n", ""},
		{"split's conmon, in the unit", "0::/user.slice/user-1000.slice/user@1000.service/app.slice/web.service/supervisor\n", ""},
		{"truncated ID", "0::/machine.slice/libpod-abc123.scope\n", ""},
		{"a longer hex string", "0::/libpod_parent/libpod-" + id + "ff\n", ""},
	}
	for _, tt := range tests {
		if got := podmanCgroupID(tt.cgroup); got != tt.want {
			t.Errorf("%s: podmanCgroupID(%q) = %q, want %q", tt.name, tt.cgroup, got, tt.want)
		}
	}
}

func TestContainerdCgroupID(t *testing.T) {
	t.Parallel()

	const id = "a1b2c3d4e5f6a1b2c3d4e5f6a1b2c3d4e5f6a1b2c3d4e5f6a1b2c3d4e5f6a1b2"
	tests := []struct {
		name   string
		cgroup string
		want   string
	}{
		{"cgroupfs driver, default namespace", "0::/default/" + id, id},
		{"cgroupfs driver, nested cgroup", "0::/default/" + id + "/init.scope", id},
		{"cgroupfs driver, cgroup v1", "12:pids:/default/" + id + "\n11:memory:/default/" + id, id},
		{"systemd driver", "0::/system.slice/nerdctl-" + id + ".scope", id},
		{"rootless systemd driver", "0::/user.slice/user-1000.slice/user@1000.service/user.slice/nerdctl-" + id + ".scope", id},
		{"containerd daemon and shims", "0::/system.slice/containerd.service", ""},
		{"docker container scope", "0::/system.slice/docker-" + id + ".scope", ""},
		{"kubernetes pod", "0::/kubepods/burstable/pod1234/" + id, ""},
		{"user session", "0::/user.slice/user-1000.slice/session-2.scope", ""},
	}
	for _, tt := range tests {
		if got := containerdCgroupID(tt.cgroup); got != tt.want {
			t.Errorf("%s: containerdCgroupID(%q) = %q, want %q", tt.name, tt.cgroup, got, tt.want)
		}
	}
}

func TestExtractContainerID(t *testing.T) {
	t.Parallel()

	const longID = "a1b2c3d4e5f6a1b2c3d4e5f6a1b2c3d4e5f6a1b2c3d4e5f6a1b2c3d4e5f6a1b2"

	tests := []struct {
		name        string
		cgroup      string
		dashPrefix  string
		slashPrefix string
		want        string
	}{
		{
			name:        "docker dash-prefix scope (typical systemd-managed docker)",
			cgroup:      "0::/system.slice/docker-" + longID + ".scope",
			dashPrefix:  "docker-",
			slashPrefix: "docker/",
			want:        longID,
		},
		{
			name:        "docker slash-prefix (cgroupv1 / older docker)",
			cgroup:      "12:devices:/docker/" + longID,
			dashPrefix:  "docker-",
			slashPrefix: "docker/",
			want:        longID,
		},
		{
			name:        "podman libpod-prefix scope",
			cgroup:      "0::/user.slice/user-1000.slice/user@1000.service/app.slice/libpod-" + longID + ".scope",
			dashPrefix:  "libpod-",
			slashPrefix: "libpod/",
			want:        longID,
		},
		{
			name:        "slash-prefix path with extra ID chars uses first 64",
			cgroup:      "0::/docker/" + longID + "/extra",
			dashPrefix:  "docker-",
			slashPrefix: "docker/",
			want:        longID,
		},
		{
			name:        "slash-prefix path with too-short remainder returns empty",
			cgroup:      "0::/docker/shortid",
			dashPrefix:  "docker-",
			slashPrefix: "docker/",
			want:        "",
		},
		{
			name:        "docker.service daemon cgroup has no container ID",
			cgroup:      "0::/system.slice/docker.service",
			dashPrefix:  "docker-",
			slashPrefix: "docker/",
			want:        "",
		},
		{
			name:        "no matching prefix",
			cgroup:      "0::/user.slice/user-1000.slice/session-2.scope",
			dashPrefix:  "docker-",
			slashPrefix: "docker/",
			want:        "",
		},
		{
			name:        "empty cgroup",
			cgroup:      "",
			dashPrefix:  "docker-",
			slashPrefix: "docker/",
			want:        "",
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := extractContainerID(tt.cgroup, tt.dashPrefix, tt.slashPrefix); got != tt.want {
				t.Errorf("extractContainerID(%q, %q, %q) = %q, want %q",
					tt.cgroup, tt.dashPrefix, tt.slashPrefix, got, tt.want)
			}
		})
	}
}

func TestExtractLXCBasedContainerName(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		cgroup string
		want   string
	}{
		{
			name:   "incus user-owned container",
			cgroup: "0::/lxc.payload.user-1000_alpine-container/.lxc",
			want:   "alpine-container",
		},
		{
			name:   "lxc root-owned container (no user prefix)",
			cgroup: "0::/lxc.payload.my-container/.lxc",
			want:   "my-container",
		},
		{
			name:   "lxc container with underscores in name",
			cgroup: "0::/lxc.payload.test_raw_lxc_container_underline/.lxc",
			want:   "test_raw_lxc_container_underline",
		},
		{
			name:   "process in the container's root keeps no newline",
			cgroup: "0::/lxc.payload.witre2e-lxd\n",
			want:   "witre2e-lxd",
		},
		{
			name:   "non-lxc cgroup (docker)",
			cgroup: "0::/system.slice/docker-abc123.scope",
			want:   "",
		},
		{
			name:   "empty cgroup",
			cgroup: "",
			want:   "",
		},
	}
	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := extractLXCBasedContainerName(tt.cgroup); got != tt.want {
				t.Errorf("extractLXCBasedContainerName(%q) = %q, want %q", tt.cgroup, got, tt.want)
			}
		})
	}
}

// The kernel marks a removed executable with " (deleted)"; a file that is
// itself named that way, and still there, isn't removed.
func TestReadExeDeleted(t *testing.T) {
	// A copy of the shell, since one of sleep ends at once under another name
	// where it's part of a single coreutils program (Ubuntu 26.04, Nix).
	shell, err := exec.LookPath("sh")
	if err != nil {
		t.Skip("no sh")
	}
	data, err := os.ReadFile(shell)
	if err != nil {
		t.Skip(err)
	}
	dir := t.TempDir()
	start := func(name string) *exec.Cmd {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, data, 0o755); err != nil {
			t.Fatal(err)
		}
		cmd := exec.Command(path, "-c", "read line")
		if _, err := cmd.StdinPipe(); err != nil {
			t.Fatal(err)
		}
		if err := cmd.Start(); err != nil {
			t.Skip(err)
		}
		t.Cleanup(func() { _ = cmd.Process.Kill(); _ = cmd.Wait() })
		return cmd
	}
	waitExe := func(pid int) {
		for range 100 {
			if l, _ := os.Readlink(fmt.Sprintf("/proc/%d/exe", pid)); strings.HasPrefix(l, dir) {
				return
			}
			time.Sleep(10 * time.Millisecond)
		}
	}

	named := start("witre2e (deleted)")
	waitExe(named.Process.Pid)
	if path, deleted := readExe(named.Process.Pid); deleted || path != filepath.Join(dir, "witre2e (deleted)") {
		t.Errorf("file named \"… (deleted)\": %q, deleted %v", path, deleted)
	}

	gone := start("witre2e-gone")
	waitExe(gone.Process.Pid)
	if err := os.Remove(filepath.Join(dir, "witre2e-gone")); err != nil {
		t.Fatal(err)
	}
	if path, deleted := readExe(gone.Process.Pid); !deleted || path != filepath.Join(dir, "witre2e-gone") {
		t.Errorf("removed executable: %q, deleted %v", path, deleted)
	}
}
