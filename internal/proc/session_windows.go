package proc

// initSession has no answer on Windows, which has no PID 1.
func initSession() (int, bool) { return 0, false }

// SessionID is 0, unknown: Windows' sessions, one for each user signed in,
// have no leader and say nothing about what started a process.
func SessionID(int) int { return 0 }
