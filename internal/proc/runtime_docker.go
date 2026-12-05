package proc

import "github.com/pranshuparmar/witr/pkg/model"

func init() { registerRuntime(dockerRuntime{}) }

type dockerRuntime struct{}

func (dockerRuntime) Name() string    { return "docker" }
func (dockerRuntime) Available() bool { return runtimeAvailable("docker") }
func (dockerRuntime) List() []*model.ContainerMatch {
	ms, _ := runtimeContainers("docker")
	return ms
}
func (dockerRuntime) listChecked() ([]*model.ContainerMatch, error) {
	return runtimeContainers("docker")
}
func (dockerRuntime) HostPID(id string) int              { return dockerLikeHostPID("docker", id) }
func (dockerRuntime) Enrich(match *model.ContainerMatch) { dockerLikeEnrich("docker", match) }
