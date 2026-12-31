package proc

import (
	"errors"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/pranshuparmar/witr/internal/batch"
	"github.com/pranshuparmar/witr/pkg/model"
)

// stoppedRuntime is a runtime that can list its stopped instances.
type stoppedRuntime struct {
	name      string
	available bool
	stopped   []*model.ContainerMatch
	err       error
}

func (r stoppedRuntime) Name() string                  { return r.name }
func (r stoppedRuntime) Available() bool               { return r.available }
func (r stoppedRuntime) List() []*model.ContainerMatch { return nil }
func (r stoppedRuntime) HostPID(string) int            { return 0 }
func (r stoppedRuntime) listStopped() ([]*model.ContainerMatch, error) {
	return r.stopped, r.err
}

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

// A runtime that isn't docker-compatible and doesn't answer, or refuses witr, is
// named by what it couldn't list, as Docker, Podman and nerdctl are.
func TestEndedContainersNamesEveryRuntime(t *testing.T) {
	origList, origRuntimes := listWithStopped, registeredRuntimes
	t.Cleanup(func() { listWithStopped, registeredRuntimes = origList, origRuntimes })
	var docker error
	listWithStopped = func(bin string) ([]*model.ContainerMatch, error) {
		if bin == "docker" {
			return []*model.ContainerMatch{{Runtime: "docker", Name: "web", State: "exited"}}, docker
		}
		return nil, nil
	}
	slow, denied := &RuntimeTimeoutError{Runtimes: []string{"lxd"}}, &RuntimeDeniedError{Runtimes: []string{"incus"}}
	for _, tt := range []struct {
		docker, other error
		want          string
	}{
		{nil, slow, "lxd didn't answer within 10s"},
		{&RuntimeTimeoutError{Runtimes: []string{"docker"}}, slow, "docker and lxd didn't answer within 10s"},
		{nil, denied, "no access to incus"},
		{nil, errors.New("no daemon"), ""},
		{nil, nil, ""},
	} {
		docker = tt.docker
		batch.Expire() // no listing of the row before
		registeredRuntimes = []ContainerRuntime{stoppedRuntime{name: "other", available: true, err: tt.other}}
		list, err := EndedContainers("web", false)
		got := ""
		if err != nil {
			got = err.Error()
		}
		if got != tt.want || len(list) != 1 {
			t.Errorf("docker %v, other %v: found %d, %q, want %q", tt.docker, tt.other, len(list), got, tt.want)
		}
	}
	// Each passes its listing's error on (Apple's container: TestAppleContainerStoppedIsNotFound).
	for name, rt := range map[string]stoppedLister{"lxc-ls": lxcRuntime{}, "lxd": lxdRuntime{}, "incus": incusRuntime{}} {
		WithoutAsking(&RuntimeTimeoutError{Runtimes: []string{name}}, func() {
			if _, err := rt.listStopped(); err == nil || err.Error() != name+" didn't answer within 10s" {
				t.Errorf("%s: %v", name, err)
			}
		})
	}
}

// slowRuntime answers after a while, and only once the others were asked too.
type slowRuntime struct {
	name   string
	others *sync.WaitGroup
}

func (r slowRuntime) Name() string       { return r.name }
func (r slowRuntime) Available() bool    { return true }
func (r slowRuntime) HostPID(string) int { return 0 }
func (r slowRuntime) List() []*model.ContainerMatch {
	r.others.Done()
	r.others.Wait()
	return []*model.ContainerMatch{{Runtime: r.name, ID: r.name, Name: "web"}}
}

// Each runtime can take all its time to answer, so they're asked at once; what
// they list keeps their order.
func TestRuntimesAreAskedAtOnce(t *testing.T) {
	orig := registeredRuntimes
	t.Cleanup(func() { registeredRuntimes = orig })
	var others sync.WaitGroup
	others.Add(3)
	registeredRuntimes = []ContainerRuntime{slowRuntime{"one", &others}, slowRuntime{"two", &others}, slowRuntime{"three", &others}}
	done := make(chan []*model.ContainerMatch, 1)
	go func() {
		found, _ := ResolveContainer("web", false)
		done <- found
	}()
	select {
	case found := <-done:
		if len(found) != 3 || found[0].Runtime != "one" || found[1].Runtime != "two" || found[2].Runtime != "three" {
			t.Errorf("found %v", found)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("the runtimes are asked one after the other")
	}
}

// A container whose whole name a lookup gives is the one that's meant, also
// when it has exited and others that contain the name run.
func TestContainerCalled(t *testing.T) {
	origAll, origRuntimes := listAllRuntimeContainers, registeredRuntimes
	t.Cleanup(func() { listAllRuntimeContainers, registeredRuntimes = origAll, origRuntimes })
	var asked atomic.Int32 // the runtimes are asked at once
	listAllRuntimeContainers = func(bin string) []*model.ContainerMatch {
		if asked.Add(1); bin != "docker" {
			return nil
		}
		return []*model.ContainerMatch{
			{Runtime: "docker", ID: "aa11aa11aa11", Name: "Billing", State: "exited"},
			{Runtime: "docker", ID: "bb11bb11bb11", Name: "billing-old", State: "exited"},
			{Runtime: "docker", ID: "cc11cc11cc11", Name: "orders", Image: "shop", State: "exited"},
		}
	}
	registeredRuntimes = []ContainerRuntime{runningRuntime{
		{Runtime: "docker", ID: "dd11dd11dd11", Name: "billing-db", State: "running"},
		{Runtime: "docker", ID: "ee11ee11ee11", Name: "web", Image: "shop", State: "running"},
		{Runtime: "docker", ID: "ff11ff11ff11", Name: "web-db", Command: "orders", Image: "redis:latest", State: "running"},
	}}
	names := func(list []*model.ContainerMatch) string {
		var out []string
		for _, c := range list {
			out = append(out, c.Name)
		}
		return strings.Join(out, " ")
	}
	for _, tt := range []struct {
		query            string
		exact            bool
		running, stopped string
	}{
		{"billing", false, "", "Billing"},
		{"BILLING", false, "", "Billing"},
		{"billing", true, "", "Billing"},
		{"bill", false, "billing-db", "Billing billing-old"},
		{"web", false, "web", ""},
		{"we", false, "web web-db", ""},
		{"web", true, "web", ""},
		{"shop", true, "web", "orders"},
		{"orders", true, "", "orders"}, // not the one that runs "orders"
		{"dd11", false, "billing-db", ""},
	} {
		got, err := ResolveContainer(tt.query, tt.exact)
		if names(got) != tt.running || err != nil {
			t.Errorf("%s, exact %v: running %q, %v, want %q", tt.query, tt.exact, names(got), err, tt.running)
		}
		if got := names(StoppedContainers(tt.query, tt.exact)); got != tt.stopped {
			t.Errorf("%s, exact %v: stopped %q, want %q", tt.query, tt.exact, got, tt.stopped)
		}
	}
	// Asking for the stopped ones takes as long as for those that run.
	for _, query := range []string{"web", "nothing", "dd11", "redis:latest", "web db"} {
		asked.Store(0)
		_, _ = ResolveContainer(query, false)
		if asked.Load() != 0 {
			t.Errorf("%s: asked for the stopped ones without need", query)
		}
	}
}

// runningRuntime lists its containers as the running ones.
type runningRuntime []*model.ContainerMatch

func (runningRuntime) Name() string                    { return "docker" }
func (runningRuntime) Available() bool                 { return true }
func (r runningRuntime) List() []*model.ContainerMatch { return r }
func (runningRuntime) HostPID(string) int              { return 0 }
