package source

import procpkg "github.com/pranshuparmar/witr/internal/proc"

// readCgroup reads /proc/<pid>/cgroup. A variable for tests.
var readCgroup = procpkg.ReadCgroup
