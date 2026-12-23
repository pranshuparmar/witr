//go:build linux || freebsd

package managertest

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"
)

// cronJob has the machine's cron start the probe at the next minute, once.
func cronJob(t *testing.T, h *harness, w want) {
	_, err := os.Stat("/etc/cron.d")
	h.need(t, err == nil && canRoot(), "cron and root")
	pidFile := h.path(t, "pid")
	from := h.write(t, "crontab", 0o644, fmt.Sprintf("* * * * * root [ -e %s ] || %s\n", pidFile, h.probeLine(t)))
	file := "/etc/cron.d/witr-" + h.suffix + "-" + filepath.Base(t.Name())
	h.root(t, "install", "-m", "644", from, file)
	cleanUp(t, rootCommand, "rm", "-f", file)
	pid := pidIn(t, pidFile, 150*time.Second)
	cleanUp(t, rootCommand, "kill", strconv.Itoa(pid))
	h.check(t, pid, w)
}
