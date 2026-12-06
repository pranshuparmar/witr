package app

// fileUID and pid1UID are Unix's; Windows has no uid.
func fileUID(string) (int, bool) { return 0, false }

func pid1UID() (int, bool) { return 0, false }
