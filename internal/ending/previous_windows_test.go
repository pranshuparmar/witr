//go:build windows

package ending

import (
	"testing"
	"time"

	procpkg "github.com/pranshuparmar/witr/internal/proc"
	"github.com/pranshuparmar/witr/pkg/model"
)

// A crash before the run a service is on may be missing when the event log
// doesn't answer in time, and the answer says so. It isn't asked about a
// service that Windows wouldn't have started again, nor about a process that
// runs several, which it has nothing on.
func TestPreviousRunSaysWhenTheLogIsUnread(t *testing.T) {
	old := previousWait
	t.Cleanup(func() { previousWait = old })
	previousWait = time.Nanosecond

	asked := map[bool]int{}
	for _, name := range append(procpkg.RunningServiceNames(), "BFE, mpssvc") {
		want := procpkg.ServiceRecoveryActions(name) != ""
		if asked[want]++; asked[want] > 5 && name != "BFE, mpssvc" {
			continue
		}
		e, note := Previous(model.Result{
			Process: model.Process{PID: 1000, StartedAt: time.Now()},
			Source:  model.Source{Type: model.SourceWindowsService, Name: name},
		})
		if e != nil || (note != "") != want {
			t.Errorf("%s: %v, note %q, want one: %v", name, e, note, want)
		}
	}
	if asked[true] == 0 || asked[false] == 0 {
		t.Errorf("no service of both kinds runs here: %v", asked)
	}
}
