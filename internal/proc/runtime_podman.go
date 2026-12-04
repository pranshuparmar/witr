package proc

import "github.com/pranshuparmar/witr/pkg/model"

func init() { registerRuntime(podmanRuntime{}) }

type podmanRuntime struct{}

func (podmanRuntime) Name() string    { return "podman" }
func (podmanRuntime) Available() bool { return runtimeAvailable("podman") }
func (podmanRuntime) List() []*model.ContainerMatch {
	ms, _ := runtimeContainers("podman")
	return ms
}
func (podmanRuntime) listChecked() ([]*model.ContainerMatch, error) {
	return runtimeContainers("podman")
}
func (podmanRuntime) HostPID(id string) int              { return dockerLikeHostPID("podman", id) }
func (podmanRuntime) Enrich(match *model.ContainerMatch) { dockerLikeEnrich("podman", match) }
