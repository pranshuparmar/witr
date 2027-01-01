package target

import (
	"slices"
	"testing"

	"github.com/pranshuparmar/witr/internal/batch"
)

func TestUnitNames(t *testing.T) {
	t.Parallel()
	got := unitNames("cron.service                 loaded active running Regular background program processing daemon\n" +
		"postgresql@16-main.service loaded active running PostgreSQL Cluster 16-main\n" +
		"  snap.lxd.daemon.service loaded active running Service for snap application lxd.daemon\n" +
		"\ndbus.socket loaded active running D-Bus System Message Bus Socket\n.service\nnothing\n")
	if want := []string{"cron", "postgresql@16-main", "snap.lxd.daemon"}; !slices.Equal(got, want) {
		t.Errorf("unitNames = %q, want %q", got, want)
	}
}

// A service that has no process now, or that systemd can't say one of, is none
// to suggest.
func TestServices(t *testing.T) {
	oldRuns, oldList := systemdRuns, listUnits
	t.Cleanup(func() { systemdRuns, listUnits = oldRuns, oldList; batch.Expire() })
	batch.Expire()
	systemdRuns = func() bool { return true } // a container or a build sandbox has none
	asked := 0
	listUnits = func(string) string { asked++; return "witr-no-such-unit.service loaded active running x\n" }
	for range 2 {
		seen := 0
		if got := Services(func(name string) bool { seen++; return name == "witr-no-such-unit" }); len(got) != 0 || seen == 0 {
			t.Errorf("Services = %v after %d names", got, seen)
		}
	}
	if asked > 2 { // the system's and the user's
		t.Errorf("systemd was asked %d times for one command", asked)
	}
}
