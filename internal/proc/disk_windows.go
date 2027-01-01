package proc

import "time"

// DiskAnswers is true: Windows itself gives up on a network folder that it
// can't reach.
func DiskAnswers(string, time.Duration) bool { return true }
