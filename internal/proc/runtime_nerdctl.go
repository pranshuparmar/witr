package proc

import "github.com/pranshuparmar/witr/pkg/model"

func init() { registerRuntime(nerdctlRuntime{}) }

type nerdctlRuntime struct{}

func (nerdctlRuntime) Name() string    { return "containerd" }
func (nerdctlRuntime) Available() bool { return runtimeAvailable("nerdctl") }
func (nerdctlRuntime) List() []*model.ContainerMatch {
	ms, _ := runtimeContainers("nerdctl")
	return ms
}
func (nerdctlRuntime) listChecked() ([]*model.ContainerMatch, error) {
	return runtimeContainers("nerdctl")
}
func (nerdctlRuntime) HostPID(id string) int              { return dockerLikeHostPID("nerdctl", id) }
func (nerdctlRuntime) Enrich(match *model.ContainerMatch) { dockerLikeEnrich("nerdctl", match) }
