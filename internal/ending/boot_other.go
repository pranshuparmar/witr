//go:build !linux

package ending

import (
	"time"

	procpkg "github.com/pranshuparmar/witr/internal/proc"
)

// BootTime is when the system started.
func BootTime() time.Time { return procpkg.BootTime() }
