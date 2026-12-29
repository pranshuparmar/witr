package app

import (
	"bytes"
	"runtime"
	"strings"
	"testing"

	"github.com/spf13/cobra"

	"github.com/pranshuparmar/witr/internal/output"
	procpkg "github.com/pranshuparmar/witr/internal/proc"
	"github.com/pranshuparmar/witr/internal/target"
	"github.com/pranshuparmar/witr/pkg/model"
)

var deniedDocker = &procpkg.RuntimeDeniedError{Runtimes: []string{"docker"}}

// asOrdinaryUser has the package see witr without full access, or with it.
func asOrdinaryUser(t *testing.T, ordinary bool) {
	t.Helper()
	orig, lacks := elevated, rootLacksPtrace
	t.Cleanup(func() { elevated, rootLacksPtrace = orig, lacks })
	elevated = func() bool { return !ordinary }
	rootLacksPtrace = func() bool { return false }
}

// A container that isn't found while a runtime refuses witr may be that
// runtime's: exit 3 and what to try, unless a stopped container answers.
func TestContainerLookupDenied(t *testing.T) {
	orig := stoppedContainers
	defer func() { stoppedContainers = orig }()
	var stopped []*model.ContainerMatch
	stoppedContainers = func(string, bool) []*model.ContainerMatch { return stopped }
	web := model.Target{Type: model.TargetContainer, Value: "not-running"}

	asOrdinaryUser(t, true)
	brief, full, code := resolveFailure(web, noContainerError(web.Value, false, deniedDocker))
	if code != ExitPermission || !strings.HasPrefix(brief, `can't tell whether a container matches "not-running": no access to docker (try `) {
		t.Errorf("exit %d, %q", code, brief)
	}
	if runtime.GOOS != "windows" && !strings.Contains(full, "sudo ") {
		t.Errorf("no sudo command in %q", full)
	}
	asOrdinaryUser(t, false)
	if brief, full, code := resolveFailure(web, noContainerError(web.Value, false, deniedDocker)); code != ExitPermission || strings.Contains(brief+full, "sudo") {
		t.Errorf("as root: exit %d, %q", code, full)
	}
	stopped = []*model.ContainerMatch{{Name: "not-running-1", Runtime: "podman", Status: "Exited (0) 2 days ago"}}
	if brief, _, code := resolveFailure(web, noContainerError(web.Value, false, deniedDocker)); code != ExitNotFound || !strings.Contains(brief, "is not running: Exited") {
		t.Errorf("a stopped container: exit %d, %q", code, brief)
	}

	// So does one that didn't answer in time, which the message names.
	slow := &procpkg.RuntimeTimeoutError{Runtimes: []string{"nerdctl", "podman"}}
	if brief, _, code := resolveFailure(web, noContainerError(web.Value, false, slow)); code != ExitNotFound ||
		brief != "container not-running-1 (podman) is not running: Exited (0) 2 days ago; nerdctl and podman didn't answer within 10s" {
		t.Errorf("a stopped container, others slow: exit %d, %q", code, brief)
	}
	stopped = nil
	if brief, _, code := resolveFailure(web, noContainerError(web.Value, false, slow)); code != ExitInternalError || !strings.HasPrefix(brief, "can't tell whether") {
		t.Errorf("no container, others slow: exit %d, %q", code, brief)
	}
}

// A port nothing holds is still not found, but may be published by the
// runtime that refused; one held out of sight has its own message.
func TestPortLookupDenied(t *testing.T) {
	asOrdinaryUser(t, true)
	orig, origHidden := containerByPort, ownersHidden
	defer func() { containerByPort, ownersHidden = orig, origHidden }()
	ownersHidden = func() bool { return true }
	containerByPort = func(int, string) (*model.ContainerMatch, error) { return nil, deniedDocker }
	port := model.Target{Type: model.TargetPort, Value: "18095"}
	run := func(err error) (int, string) {
		cmd := &cobra.Command{}
		var out, errOut bytes.Buffer
		cmd.SetOut(&out)
		cmd.SetErr(&errOut)
		code := handleResolveError(cmd, &out, output.NewPrinter(&out), port, err, appFlags{}, false, nil)
		return code, errOut.String()
	}
	if code, msg := run(target.NotFound("no process listening on port 18095")); code != ExitNotFound || !strings.HasPrefix(msg, "no process listening on port 18095; a container may publish it, but witr has no access to docker (") {
		t.Errorf("exit %d, %q", code, msg)
	}
	if code, msg := run(target.ErrSocketOwnerUnknown); code != ExitPermission || strings.Contains(msg, "docker") {
		t.Errorf("held out of sight: exit %d, %q", code, msg)
	}
}
