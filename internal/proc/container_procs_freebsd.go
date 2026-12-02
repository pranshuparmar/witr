//go:build freebsd

package proc

import (
	"context"
	"slices"
	"strconv"
	"strings"

	"github.com/pranshuparmar/witr/internal/sysbin"
	"github.com/pranshuparmar/witr/pkg/model"
)

// ContainerProcesses returns which of pids run in container m. Only jails run
// their processes on this host.
func ContainerProcesses(m *model.ContainerMatch, pids []int) []int {
	if m.Runtime != "jail" {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), runtimeQueryTimeout)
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
