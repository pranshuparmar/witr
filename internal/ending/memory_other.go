//go:build !linux

package ending

import "time"

// memoryKills are the kills for lack of memory since a time. Outside Linux,
// containers run in a virtual machine, whose kernel says nothing here.
func memoryKills(time.Time) []oomKill { return nil }
