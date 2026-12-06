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
	got := byJID([]*model.ContainerMatch{db13, web}, "3")
	if len(got) != 1 || got[0] != web {
		t.Errorf("byJID = %v, want only jail 3", got)
	}
	docker := &model.ContainerMatch{Runtime: "docker", ID: "3", Name: "x"}
	if got := byJID([]*model.ContainerMatch{docker, db13}, "3"); len(got) != 2 {
		t.Error("byJID narrowed a list with no jail of that JID")
	}
}
