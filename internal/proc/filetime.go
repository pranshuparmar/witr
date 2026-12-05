package proc

import "time"

// filetimeEpoch is the Unix epoch as a Windows FILETIME: 100 ns ticks since
// 1601-01-01 UTC.
const filetimeEpoch = 116444736000000000

// filetimeToTime converts a FILETIME count of ticks to a time, as
// syscall.Filetime.Nanoseconds does. 0, which the System Idle Process has,
// is the zero time.
func filetimeToTime(ticks int64) time.Time {
	if ticks <= 0 {
		return time.Time{}
	}
	return time.Unix(0, (ticks-filetimeEpoch)*100)
}
