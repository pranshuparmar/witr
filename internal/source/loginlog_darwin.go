//go:build darwin

package source

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

// LoginLogFast is whether reading sshd's log takes no noticeable time. The
// system's log takes half a second to search, however short the search.
const LoginLogFast = false

var authLogFiles []string

// readLoginLog finds the login sshd's process pid let in, in the system's
// log, whose record of who wrote a message no program can choose. It takes
// root or an administrator to read.
func readLoginLog(pid int, started time.Time, fits func(*loginRecord) bool) *loginRecord {
	out, err := logOutput("log", "show", "--style", "ndjson", "--info",
		"--start", fmt.Sprintf("@%d", started.Unix()-2), "--end", fmt.Sprintf("@%d", started.Add(loginWindow).Unix()),
		"--predicate", fmt.Sprintf(`processIdentifier == %d AND eventMessage BEGINSWITH "Accepted "`, pid))
	if err != nil {
		return nil
	}
	for line := range strings.Lines(string(out)) {
		var entry struct {
			ProcessID    int
			Image        string `json:"processImagePath"`
			EventMessage string
		}
		if json.Unmarshal([]byte(line), &entry) != nil || entry.ProcessID != pid || !systemSSHD[entry.Image] {
			continue
		}
		if r := parseAccepted(entry.EventMessage); r != nil && fits(r) {
			return r
		}
	}
	return nil
}

// systemSSHD are macOS's own SSH server programs, in folders that not even
// root can change.
var systemSSHD = map[string]bool{"/usr/sbin/sshd": true, "/usr/libexec/sshd-session": true}
