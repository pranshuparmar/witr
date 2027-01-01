//go:build windows

package target

import (
	"slices"
	"testing"

	procpkg "github.com/pranshuparmar/witr/internal/proc"
)

// A running service is found by its own name and by the one the Services
// console shows, though its program is called something else.
func TestResolveNameOfService(t *testing.T) {
	want := procpkg.ServicePIDs("EventLog")
	if len(want) != 1 {
		t.Fatalf("the event log's service runs as %v, want one process", want)
	}
	for _, name := range []string{"EventLog", "eventlog", procpkg.ServiceDisplayName("EventLog")} {
		for _, exact := range []bool{false, true} {
			if got, err := ResolveName(name, exact); err != nil || !slices.Equal(got, want) {
				t.Errorf("ResolveName(%q, exact %v) = %v, %v; want the service's process %d", name, exact, got, err, want)
			}
		}
	}
}
