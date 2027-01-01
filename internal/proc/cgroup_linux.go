package proc

import (
	"os"
	"strconv"

	"github.com/pranshuparmar/witr/internal/batch"
)

type cgroupRead struct {
	content string
	err     error
}

var cgroups batch.Memo[int, cgroupRead]

// ReadCgroup is the content of /proc/<pid>/cgroup, which tells a process's
// systemd unit, its container and its Flatpak sandbox. A run reads it once for
// all of them.
func ReadCgroup(pid int) (string, error) {
	r := cgroups.Get(pid, func() cgroupRead {
		data, err := os.ReadFile("/proc/" + strconv.Itoa(pid) + "/cgroup")
		return cgroupRead{string(data), err}
	})
	return r.content, r.err
}
