package pipeline

import (
	"testing"

	"github.com/pranshuparmar/witr/pkg/model"
)

func TestContainerLogs(t *testing.T) {
	longID := "7c41e0b9a2d3f00dfeedbeefcafe0123456789abcdef0123456789abcdef0123"
	tests := []struct {
		name string
		c    *model.ContainerMatch
		p    model.Process
		want string
	}{
		{"docker by name", &model.ContainerMatch{Runtime: "docker", ID: longID, Name: "web-1"}, model.Process{}, "docker logs web-1"},
		{"podman by name", &model.ContainerMatch{Runtime: "podman", Name: "db"}, model.Process{}, "podman logs db"},
		{"nerdctl by name", &model.ContainerMatch{Runtime: "containerd", Name: "app"}, model.Process{}, "nerdctl logs app"},
		{"nerdctl, no details", nil, model.Process{ContainerRuntime: "nerdctl", ContainerID: longID}, "nerdctl logs 7c41e0b9a2d3"},
		{"apple container", &model.ContainerMatch{Runtime: "container", ID: "web", Name: "web"}, model.Process{}, "container logs web"},
		{"kubernetes by id", &model.ContainerMatch{Runtime: "k8s", ID: longID, Name: "api"}, model.Process{}, "crictl logs 7c41e0b9a2d3"},
		{"no details, process id", nil, model.Process{ContainerRuntime: "docker", ContainerID: longID}, "docker logs 7c41e0b9a2d3"},
		{"lxc has no one command", &model.ContainerMatch{Runtime: "lxc", Name: "box"}, model.Process{}, ""},
		{"nothing known", nil, model.Process{}, ""},
	}
	for _, tt := range tests {
		if got := containerLogs(tt.c, tt.p); got != tt.want {
			t.Errorf("%s: containerLogs = %q, want %q", tt.name, got, tt.want)
		}
	}
}
