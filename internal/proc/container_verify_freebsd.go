//go:build freebsd

package proc

import (
	"context"
	"strconv"
	"strings"

	"github.com/pranshuparmar/witr/internal/batch"
	"github.com/pranshuparmar/witr/internal/sysbin"
)

// PIDBelongsToContainer reports whether pid runs in the jail containerID
// names, by its JID or its name. The kernel records each process's jail, so
// unlike the Linux check there's nothing to guess.
func PIDBelongsToContainer(pid int, containerID string) bool {
	if pid <= 0 || containerID == "" {
		return false
	}
	ctx, cancel := context.WithTimeout(batch.Context(), runtimeQueryTimeout)
	defer cancel()
	cmd := sysbin.CommandContext(ctx, "ps", "-o", "jid=", "-o", "jail=", "-p", strconv.Itoa(pid))
	cmd.Env = buildEnvForPS()
	out, err := cmd.Output()
	if err != nil {
		return false
	}
	jid, name, ok := parseJailOf(string(out))
	return ok && jid != "0" && (jid == containerID || name == containerID)
}

// parseJailOf reads ps's `jid= jail=` row: the JID, then the jail's name,
// which may hold blanks ("-" for none).
func parseJailOf(out string) (jid, name string, ok bool) {
	line := strings.TrimSpace(out)
	if line == "" || strings.Contains(line, "\n") {
		return "", "", false
	}
	jid, name, _ = strings.Cut(line, " ")
	if _, err := strconv.Atoi(jid); err != nil {
		return "", "", false
	}
	return jid, strings.TrimSpace(name), true
}
