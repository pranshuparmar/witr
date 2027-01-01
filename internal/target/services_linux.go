//go:build linux

package target

import (
	"context"
	"os"
	"strings"
	"time"

	"github.com/pranshuparmar/witr/internal/batch"
	procpkg "github.com/pranshuparmar/witr/internal/proc"
)

// serviceNames are the services that systemd has started, and the user's own,
// without .service.
func serviceNames() []string {
	if !systemdRuns() {
		return nil
	}
	scopes := []string{"--system"}
	if os.Geteuid() != 0 {
		scopes = append(scopes, "--user")
	}
	var names []string
	for _, scope := range scopes {
		names = append(names, unitNames(listUnits(scope))...)
	}
	return names
}

// listUnits is what systemctl lists of the services that are up. A variable
// for tests.
var listUnits = func(scope string) string {
	ctx, cancel := context.WithTimeout(batch.Context(), time.Second)
	defer cancel()
	out, err := procpkg.Systemctl(ctx, scope, "list-units", "--type=service",
		"--state=active,activating,reloading", "--plain", "--no-legend", "--no-pager")
	if err != nil {
		return ""
	}
	return string(out)
}

// unitNames reads the first column of systemctl's list of services.
func unitNames(list string) []string {
	var names []string
	for line := range strings.Lines(list) {
		unit, _, _ := strings.Cut(strings.TrimSpace(line), " ")
		if name, ok := strings.CutSuffix(unit, ".service"); ok && name != "" {
			names = append(names, name)
		}
	}
	return names
}

// servicePIDs is the main process of the service called name.
func servicePIDs(name string) []int { return oneService(resolveSystemdServiceMainPID)(name) }

// serviceCalled has a service go by its name alone. A variable for tests.
var serviceCalled = func(name string) (whole []string, words string) { return []string{name}, name }
