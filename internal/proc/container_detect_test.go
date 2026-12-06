package proc

import "testing"

func TestDetectContainerFromCmdline(t *testing.T) {
	tests := []struct {
		exe     string
		cmdline string
		want    string
	}{
		{"", "", ""},
		{"", "/usr/sbin/nginx -g daemon off;", ""},
		{"", "/usr/bin/dockerd --containerd /run/containerd.sock", "docker"},
		{"", "docker run --name web nginx", "docker: web"},
		{"", "podman run --name db postgres", "podman: db"},
		{"", "kind create cluster --name dev", "k8s: dev"},
		{"", "nerdctl run --name app alpine", "containerd: app"},
		{"", "minikube start", "kubernetes"},
		{"", "minikube start -p dev", "k8s: dev"},
		{"", "colima start", "colima: default"},
		{"", "colima start --profile work", "colima: work"},
		{"", "/run/kubepods/besteffort/podxyz/shim", "kubernetes"},
		{"", "/usr/bin/containerd-shim-runc-v2 -namespace moby", "containerd"},
		{"", "podman", "podman"},
		{"", "/usr/local/libexec/container/plugins/container-runtime-linux/bin/container-runtime-linux start --root /Users/me/Library/Application Support/com.apple.container/containers/web --uuid web", "container: web"},
		{"", "container-runtime-linux start --root /srv/apple/containers/db --uuid db", "container: db"},
		{"", "/usr/local/bin/container-apiserver start", ""},

		// Runtime names are matched in the program's name, not its arguments.
		{"/Applications/Kindle.app/Contents/MacOS/Kindle", "/Applications/Kindle.app/Contents/MacOS/Kindle", ""},
		{"/Users/kindra/bin/sync", "/Users/kindra/bin/sync --all", ""},
		{"/usr/bin/vim", "vim docker-tips.md", ""},
		{"/usr/bin/ssh", "ssh -F /dev/null -o ControlPath=/Users/me/.colima/_lima/colima/ssh.sock -p 50622 127.0.0.1", ""},
		{`C:\Program Files\Microsoft VS Code\Code.exe`, `"C:\Program Files\Microsoft VS Code\Code.exe" C:\notes\podman-setup.md`, ""},

		// Real runtimes, found by their executable.
		{"/Applications/Docker.app/Contents/MacOS/com.docker.backend", "/Applications/Docker.app/Contents/MacOS/com.docker.backend", "docker"},
		{"/Applications/Docker.app/Contents/MacOS/Docker Desktop.app/Contents/MacOS/Docker Desktop", "/Applications/Docker.app/Contents/MacOS/Docker Desktop.app/Contents/MacOS/Docker Desktop", "docker"},
		{`C:\Program Files\Docker\Docker\resources\com.docker.backend.exe`, `"C:\Program Files\Docker\Docker\resources\com.docker.backend.exe" --with-frontend`, "docker"},
		{"", `"C:\Program Files\RedHat\Podman\podman.exe" machine start`, "podman"},
		{"/opt/homebrew/bin/kind", "kind create cluster --name dev", "k8s: dev"},
		{"/usr/local/bin/kind-darwin-arm64", "kind-darwin-arm64 create cluster", "kubernetes"},
		{"/opt/homebrew/bin/colima", "colima start --profile work", "colima: work"},
	}
	for _, tt := range tests {
		if got := detectContainerFromCmdline(tt.exe, tt.cmdline); got != tt.want {
			t.Errorf("detectContainerFromCmdline(%q, %q) = %q, want %q", tt.exe, tt.cmdline, got, tt.want)
		}
	}
}
