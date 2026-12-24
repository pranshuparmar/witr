package source

import (
	"path/filepath"

	"github.com/pranshuparmar/witr/pkg/model"
)

// detectCron finds a cron daemon above the target; the daemon's own process
// isn't a job of its own.
func detectCron(ancestry []model.Process) *model.Source {
	for _, p := range aboveTarget(ancestry) {
		base := filepath.Base(p.Command)
		if base == "cron" || base == "crond" {
			return &model.Source{
				Type: model.SourceCron,
				Name: "cron",
			}
		}
	}
	return nil
}
