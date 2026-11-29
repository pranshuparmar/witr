//go:build linux

package proc

import (
	"fmt"
	"os"
	"strings"

	"github.com/pranshuparmar/witr/pkg/model"
)

// ContainerProcesses returns which of pids run in container m, by their
// cgroups. Podman's conmon, which watches the container from outside, has the
// ID in its own scope's name and is left out.
func ContainerProcesses(m *model.ContainerMatch, pids []int) []int {
	var in []int
	for _, pid := range pids {
		if PIDBelongsToContainer(pid, m.ID) && !conmonOf(pid, m.ID) {
			in = append(in, pid)
		}
	}
	return in
}

func conmonOf(pid int, id string) bool {
	data, err := os.ReadFile(fmt.Sprintf("/proc/%d/cgroup", pid))
	return err == nil && strings.Contains(string(data), "conmon-"+id)
}
