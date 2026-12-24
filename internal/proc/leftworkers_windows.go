package proc

import "github.com/pranshuparmar/witr/pkg/model"

// markLeftWorkers has nothing to add on Windows, which gives an orphan no new
// parent: its source is unknown already.
func markLeftWorkers([]model.Process) {}
