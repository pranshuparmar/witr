package ending

import (
	"errors"
	"testing"
	"time"

	procpkg "github.com/pranshuparmar/witr/internal/proc"
)

// Only a lookup that is about a container waits for a slow runtime as long as
// it takes, and says nothing of being late.
func TestContainersSoon(t *testing.T) {
	defer func(f func(string, bool) ([]procpkg.EndedContainer, error)) { endedContainers = f }(endedContainers)
	slow := &procpkg.RuntimeTimeoutError{Runtimes: []string{"podman"}, Within: runtimeWait}
	for _, tt := range []struct {
		name string
		err  error
		soon bool
		want string
	}{
		{"slow", slow, true, "podman didn't answer within 2s"},
		{"slow, for a container", slow, false, ""},
		{"refused", &procpkg.RuntimeDeniedError{Runtimes: []string{"docker"}}, true, ""},
		{"down", errors.New("no daemon"), true, ""},
		{"answered", nil, true, ""},
	} {
		endedContainers = func(string, bool) ([]procpkg.EndedContainer, error) { return nil, tt.err }
		r := results{}.with(containerEndings(search{name: "x", soon: tt.soon})).report(1, time.Time{})
		if r.Late != tt.want || (tt.err != nil) != (len(r.Notes) == 1) {
			t.Errorf("%s: late %q, notes %q", tt.name, r.Late, r.Notes)
		}
	}
}
