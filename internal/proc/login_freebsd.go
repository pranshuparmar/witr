package proc

import (
	"strings"

	"github.com/pranshuparmar/witr/internal/sysbin"
)

// loginUser names the user whose login pid comes from, or "" when the kernel
// has none. Its session has the name (setlogin), which everything started in
// the login inherits, whoever it runs as (sudo, su). owner is the user pid
// runs as.
func loginUser(pid int, owner string) string {
	return loginFromRecord(kernelRecord(pid), owner)
}

// loginFromRecord reads a kinfo_proc record's ki_login. The kernel cuts the
// name to fit, so a full field is made whole when it is the owner's, and
// marked as cut when no user has the name.
func loginFromRecord(record []byte, owner string) string {
	if len(record) < kiProcSize {
		return ""
	}
	name := nulTerminated(record[kiLoginOff : kiLoginOff+kiLoginLen])
	switch {
	case len(name) < kiLoginLen-1:
		return name
	case strings.HasPrefix(owner, name):
		return owner
	case userExists(name):
		return name
	}
	return strings.ToValidUTF8(name, "") + "…"
}

// userExists reports whether name is a user's. A variable for tests.
var userExists = func(name string) bool {
	_, err := sysbin.LookupUser(name)
	return err == nil
}
