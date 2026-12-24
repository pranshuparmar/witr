package proc

// initSession has no answer on Windows, which has no PID 1.
func initSession() (int, bool) { return 0, false }
