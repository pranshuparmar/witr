package proc

import (
	"github.com/pranshuparmar/witr/internal/launchd"
	"github.com/pranshuparmar/witr/pkg/model"
)

// adopts reports whether orphans can be re-parented to p: only launchd adopts
// them.
func adopts(p model.Process) bool { return p.PID == 1 }

// launchdAdopted reports whether launchd only adopted pid. A variable for
// tests.
var launchdAdopted = launchd.Adopted

func init() { launchd.CoalitionOf = CoalitionID }
