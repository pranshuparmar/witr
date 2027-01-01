//go:build freebsd

package proc

import (
	"context"
	"slices"
	"strconv"
	"strings"

	"github.com/pranshuparmar/witr/internal/batch"
	"github.com/pranshuparmar/witr/internal/sysbin"
	"github.com/pranshuparmar/witr/pkg/model"
)

// ContainerProcesses returns which of pids run in container m: those in its
// jail. A jail's ID is its JID, and Podman names a container's jail after the
// container's ID; ps takes either. A container that runs elsewhere, as one of
// a remote Docker does, has no jail here.
func ContainerProcesses(m *model.ContainerMatch, pids []int) []int {
	ctx, cancel := context.WithTimeout(batch.Context(), runtimeQueryTimeout)
	defer cancel()
	out, err := sysbin.CommandContext(ctx, "ps", "-J", m.ID, "-o", "pid=").Output()
	if err != nil {
		return nil
	}
	var in []int
	for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		if pid, err := strconv.Atoi(strings.TrimSpace(line)); err == nil && slices.Contains(pids, pid) {
			in = append(in, pid)
		}
	}
	return in
}
