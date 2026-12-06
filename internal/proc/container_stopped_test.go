package proc

import (
	"slices"
	"testing"

	"github.com/pranshuparmar/witr/pkg/model"
)

// stoppedRuntime is a runtime that can list its stopped instances.
type stoppedRuntime struct {
	name      string
	available bool
	stopped   []*model.ContainerMatch
}

func (r stoppedRuntime) Name() string                         { return r.name }
func (r stoppedRuntime) Available() bool                      { return r.available }
func (r stoppedRuntime) List() []*model.ContainerMatch        { return nil }
func (r stoppedRuntime) HostPID(string) int                   { return 0 }
func (r stoppedRuntime) listStopped() []*model.ContainerMatch { return r.stopped }

// listOnlyRuntime can't list stopped instances; what it lists is running.
type listOnlyRuntime struct{}

func (listOnlyRuntime) Name() string    { return "jail" }
func (listOnlyRuntime) Available() bool { return true }
func (listOnlyRuntime) List() []*model.ContainerMatch {
	return []*model.ContainerMatch{{Runtime: "jail", ID: "1", Name: "web", State: "stopped"}}
}
func (listOnlyRuntime) HostPID(string) int { return 0 }

// Besides Podman, Docker and nerdctl, a lookup that found nothing running asks
// every available runtime that can list its stopped instances, and matches
// them as ResolveContainer matches running ones.
func TestStoppedContainersAsksStoppedListers(t *testing.T) {
	origAll, origRuntimes := listAllRuntimeContainers, registeredRuntimes
	t.Cleanup(func() { listAllRuntimeContainers, registeredRuntimes = origAll, origRuntimes })
	listAllRuntimeContainers = func(string) []*model.ContainerMatch { return nil }
	registeredRuntimes = []ContainerRuntime{
		stoppedRuntime{name: "lxd", available: true, stopped: []*model.ContainerMatch{
			{Runtime: "lxd", ID: "web-old", Name: "web-old", State: "Stopped"},
			{Runtime: "lxd", ID: "webapp", Name: "webapp", State: "Stopped"},
			{Runtime: "lxd", ID: "db", Name: "db", State: "Stopped"},
		}},
		stoppedRuntime{name: "incus", available: false, stopped: []*model.ContainerMatch{
			{Runtime: "incus", ID: "web", Name: "web", State: "Stopped"},
		}},
		listOnlyRuntime{},
	}
	names := func(ms []*model.ContainerMatch) []string {
		var out []string
		for _, c := range ms {
			out = append(out, c.Runtime+":"+c.Name)
		}
		return out
	}
	if got, want := names(StoppedContainers("web", false)), []string{"lxd:web-old", "lxd:webapp"}; !slices.Equal(got, want) {
		t.Errorf("StoppedContainers(web) = %v, want %v", got, want)
	}
	if got, want := names(StoppedContainers("web-old", true)), []string{"lxd:web-old"}; !slices.Equal(got, want) {
		t.Errorf("exact: StoppedContainers(web-old) = %v, want %v", got, want)
	}
}
