package proc

import (
	"testing"

	"github.com/pranshuparmar/witr/pkg/model"
)

// B8 in the FreeBSD regression: a jail is found by its JID, and a JID beats
// jails whose names merely contain the digits.
func TestJailByJID(t *testing.T) {
	web := &model.ContainerMatch{Runtime: "jail", ID: "3", Name: "web"}
	db13 := &model.ContainerMatch{Runtime: "jail", ID: "5", Name: "db13"}
	if !matchContainer(web, "3", false) || !matchContainer(web, "3", true) {
		t.Error("jail 3 isn't matched by its JID")
	}
	if matchContainer(web, "33", false) {
		t.Error("jail 3 matched JID 33")
	}
	if got := byJID([]*model.ContainerMatch{db13, web}, "3"); got != web {
		t.Errorf("byJID = %v, want jail 3", got)
	}
	docker := &model.ContainerMatch{Runtime: "docker", ID: "3", Name: "x"}
	if got := byJID([]*model.ContainerMatch{docker, db13}, "3"); got != nil {
		t.Errorf("byJID = %v with no jail of that JID", got)
	}
}

// listedRuntime is a container runtime that lists a fixed set.
type listedRuntime struct {
	ContainerRuntime
	name string
	list []*model.ContainerMatch
}

func (r listedRuntime) Name() string                  { return r.name }
func (r listedRuntime) Available() bool               { return true }
func (r listedRuntime) List() []*model.ContainerMatch { return r.list }

// B26 in the FreeBSD regression: Podman runs each container in a jail named
// after the container's ID. That's one container, whatever finds it, and a
// jail of its own stays one too.
func TestPodmanContainersJail(t *testing.T) {
	const id = "7098a76ed315ec453f3d9c3b43965e43b48c0023f09368befcbbfb5502ca082c"
	web := &model.ContainerMatch{Runtime: "podman", ID: id, Name: "web"}
	webJail := &model.ContainerMatch{Runtime: "jail", ID: "2", Name: id}
	db := &model.ContainerMatch{Runtime: "jail", ID: "5", Name: "db"}
	old := registeredRuntimes
	t.Cleanup(func() { registeredRuntimes = old })
	registeredRuntimes = []ContainerRuntime{
		listedRuntime{name: "jail", list: []*model.ContainerMatch{webJail, db}},
		listedRuntime{name: "podman", list: []*model.ContainerMatch{web}},
	}

	names := func(list []*model.ContainerMatch) []string {
		var out []string
		for _, c := range list {
			out = append(out, c.Runtime+":"+c.Name)
		}
		return out
	}
	for query, want := range map[string]*model.ContainerMatch{
		"web": web, id: web, id[:12]: web, "db": db, "5": db, "2": webJail,
		"d315ec45": nil, // from the middle of the ID, which Podman refuses too
	} {
		got, err := ResolveContainer(query, false)
		if err != nil || (want == nil) != (len(got) == 0) || want != nil && (len(got) != 1 || got[0] != want) {
			t.Errorf("--container %s = %v, %v; want %v", query, names(got), err, want)
		}
	}
	if got, _ := ListAllContainers(); len(got) != 2 || got[0] != db || got[1] != web {
		t.Errorf("ListAllContainers = %v, want db and web once each", names(got))
	}
}
