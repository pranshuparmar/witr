package proc

import (
	"strings"
	"testing"
)

func TestDetectContainerFromCmdline(t *testing.T) {
	tests := []struct {
		exe     string
		cmdline string
		want    string
	}{
		{"", "", ""},
		{"", "/usr/sbin/nginx -g daemon off;", ""},
		{"", "/usr/local/libexec/container/plugins/container-runtime-linux/bin/container-runtime-linux start --root /Users/me/Library/Application Support/com.apple.container/containers/web --uuid web", "container: web"},
		{"", "container-runtime-linux start --root /srv/apple/containers/db --uuid db", "container: db"},
		{"/usr/local/libexec/container/plugins/container-runtime-linux/bin/container-runtime-linux", "container-runtime-linux start", "container"},
		{"", "/usr/local/bin/container-apiserver start", ""},
		{"", "/run/kubepods/besteffort/pod1/" + strings.Repeat("ab", 32) + "/shim", "k8s (abababababab)"},

		// The runtimes' own programs run on the host, whatever they name.
		{"", "/usr/bin/dockerd --containerd /run/containerd.sock", ""},
		{"", "docker run --name web nginx", ""},
		{"", "docker events", ""},
		{"", "podman run --name db postgres", ""},
		{"", "kind create cluster --name dev", ""},
		{"", "nerdctl run --name app alpine", ""},
		{"", "minikube start -p dev", ""},
		{"", "colima start --profile work", ""},
		{"", "/usr/bin/containerd-shim-runc-v2 -namespace moby", ""},
		{"/Applications/Docker.app/Contents/MacOS/com.docker.backend", "/Applications/Docker.app/Contents/MacOS/com.docker.backend", ""},
		{"/Applications/Docker.app/Contents/MacOS/Docker Desktop.app/Contents/MacOS/Docker Desktop", "/Applications/Docker.app/Contents/MacOS/Docker Desktop.app/Contents/MacOS/Docker Desktop --name=dashboard", ""},
		{`C:\Program Files\Docker\Docker\resources\com.docker.backend.exe`, `"C:\Program Files\Docker\Docker\resources\com.docker.backend.exe" --with-frontend`, ""},
		{"", `"C:\Program Files\RedHat\Podman\podman.exe" machine start`, ""},

		// Words that only mention a runtime or a container's marker.
		{"/usr/bin/vim", "vim docker-tips.md", ""},
		{"/usr/bin/notes", "notes about libpod", ""},
		{"/usr/bin/grep", "grep kubepods log.txt", ""},
		{"/usr/bin/open", "open apple.container container-runtime-linux.txt", ""},
		{"/usr/bin/ssh", "ssh -F /dev/null -o ControlPath=/Users/me/.colima/_lima/colima/ssh.sock -p 50622 127.0.0.1", ""},
	}
	for _, tt := range tests {
		if got := detectContainerFromCmdline(tt.exe, tt.cmdline); got != tt.want {
			t.Errorf("detectContainerFromCmdline(%q, %q) = %q, want %q", tt.exe, tt.cmdline, got, tt.want)
		}
	}
}
