//go:build linux

package proc

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/pranshuparmar/witr/internal/batch"
	"github.com/pranshuparmar/witr/internal/sysbin"
)

// SystemctlWait is how long systemctl may take to find what witr was asked
// about. A systemd that hangs would otherwise hold witr up for good.
const SystemctlWait = 5 * time.Second

// SystemdRuns reports whether systemd is the running init system, as
// libsystemd's sd_booted() tells. Without it there is no user's service manager
// either: systemd --user refuses to start.
func SystemdRuns() bool {
	_, err := os.Stat("/run/systemd/system")
	return err == nil
}

// Systemctl is the output of systemctl with args.
func Systemctl(ctx context.Context, args ...string) ([]byte, error) {
	cmd := sysbin.CommandContext(ctx, "systemctl", args...)
	cmd.WaitDelay = 100 * time.Millisecond // for a wrapper's child that keeps the output open
	out, err := cmd.Output()
	if errors.Is(err, exec.ErrWaitDelay) { // only after exit status 0
		err = nil
	}
	return out, err
}

// ResolveSystemdService attempts to find the systemd service name associated with a port.
// It uses `systemctl list-sockets` to find the socket unit and then maps it to the service unit.
func ResolveSystemdService(port int) (string, error) {
	// check if systemctl is available
	if _, err := exec.LookPath("systemctl"); err != nil {
		return "", fmt.Errorf("systemctl not found")
	}

	ctx, cancel := context.WithTimeout(batch.Context(), SystemctlWait)
	defer cancel()
	out, err := Systemctl(ctx, "list-sockets", "--no-legend", "--full")
	if err != nil {
		return "", err
	}

	portStr := fmt.Sprintf(":%d", port)
	lines := strings.Split(string(out), "\n")

	for _, line := range lines {
		fields := strings.Fields(line)
		if len(fields) < 3 {
			continue
		}
		if strings.HasSuffix(fields[0], portStr) {
			return fields[2], nil
		}
	}

	return "", fmt.Errorf("no systemd service found for port %d", port)
}
