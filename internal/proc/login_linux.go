package proc

import (
	"math"
	"os"
	"strconv"
	"strings"
)

// loginUser names the user whose login pid comes from, or "" when it comes
// from none, as a service does. The kernel keeps the uid a login set (the
// audit login uid, which PAM sets) in everything that login starts, whoever
// it runs as (sudo, su), and lets any user read it.
func loginUser(pid int, _ string) string {
	data, err := os.ReadFile("/proc/" + strconv.Itoa(pid) + "/loginuid")
	if err != nil {
		return "" // a kernel without auditing
	}
	uid, err := ParseUID(strings.TrimSpace(string(data)))
	if err != nil || uid == math.MaxUint32 { // -1, not set
		return ""
	}
	return UserName(uid)
}
