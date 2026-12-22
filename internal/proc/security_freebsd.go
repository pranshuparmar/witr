//go:build freebsd

package proc

import (
	"strconv"
	"strings"

	"golang.org/x/sys/unix"
)

// mpcObjectCred is MPC_OBJECT_CRED (security/mac/mac_policy.h): the bit of
// security.mac.labeled saying a loaded MAC policy labels credentials, which
// is where a process's label lives.
const mpcObjectCred = 0x1

// securityLabel describes what confines pid: Capsicum's capability mode, and
// its MAC label when a loaded policy (biba, mls, lomac, partition) labels
// processes. "" for neither.
func securityLabel(pid int) string {
	var parts []string
	if inCapabilityMode(kernelRecord(pid)) {
		parts = append(parts, "Capsicum capability mode")
	}
	if credentialsLabeled() {
		if out, err := toolCommand("ps", "-p", strconv.Itoa(pid), "-o", "label=").Output(); err == nil {
			if label := macLabel(string(out)); label != "" {
				parts = append(parts, "MAC "+label)
			}
		}
	}
	return strings.Join(parts, "; ")
}

// credentialsLabeled reports whether a loaded MAC policy labels credentials.
// security.mac.labeled is read whole, as its width has changed between
// releases; the low byte comes first on amd64 and arm64.
func credentialsLabeled() bool {
	buf, err := unix.SysctlRaw("security.mac.labeled")
	return err == nil && len(buf) > 0 && buf[0]&mpcObjectCred != 0
}

// macLabel is the label ps prints for a process, or "" for none ("-").
func macLabel(out string) string {
	label := strings.TrimSpace(out)
	if label == "-" {
		return ""
	}
	return label
}
