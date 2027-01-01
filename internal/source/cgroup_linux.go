package source

import (
	"fmt"
	"os"
)

// readCgroup reads /proc/<pid>/cgroup. A variable for tests.
var readCgroup = func(pid int) (string, error) {
	data, err := os.ReadFile(fmt.Sprintf("/proc/%d/cgroup", pid))
	return string(data), err
}
