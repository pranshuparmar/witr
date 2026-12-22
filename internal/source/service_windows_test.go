//go:build windows

package source

import (
	"strings"
	"testing"

	"github.com/pranshuparmar/witr/pkg/model"
)

// A process under a shared host isn't credited to one of its services.
func TestDetectWindowsServiceSharedHost(t *testing.T) {
	ancestry := []model.Process{
		{PID: 1372, Command: "services.exe"},
		{PID: 1736, PPID: 1372, Command: "svchost.exe", Service: "RpcEptMapper, RpcSs"},
		{PID: 4000, PPID: 1736, Command: "worker.exe"},
	}
	src := detectWindowsService(ancestry)
	if src == nil || src.Name != "RpcEptMapper, RpcSs" || src.UnitFile != "" || !strings.Contains(src.Description, "Shared service host (svchost.exe, pid 1736)") {
		t.Errorf("detectWindowsService = %+v", src)
	}
}

// The DcomLaunch host is credited with what it starts, but is itself every
// service it runs.
func TestDetectWindowsServiceDcomLaunchHost(t *testing.T) {
	all := "BrokerInfrastructure, DcomLaunch, PlugPlay, Power"
	ancestry := []model.Process{
		{PID: 1372, Command: "services.exe"},
		{PID: 900, PPID: 1372, Command: "svchost.exe", Service: all},
		{PID: 4000, PPID: 900, Command: "app.exe"},
	}
	child := detectWindowsService(ancestry)
	if child == nil || child.Name != "DcomLaunch" || child.Details["service"] != "DcomLaunch" || child.UnitFile == "" {
		t.Errorf("what it started: %+v", child)
	}
	host := detectWindowsService(ancestry[:2])
	if host == nil || host.Name != all || host.Details["service"] != all || host.UnitFile != "" || !strings.Contains(host.Description, "Shared service host (svchost.exe, pid 900)") {
		t.Errorf("the host itself: %+v", host)
	}
}

// A process the service started shows the service's recovery actions as the
// service process's, not its own.
func TestDetectWindowsServiceRecoveryNamesItsProcess(t *testing.T) {
	ancestry := []model.Process{
		{PID: 1372, Command: "services.exe"},
		{PID: 999990, PPID: 1372, Command: "svchost.exe", Service: "EventLog"},
		{PID: 999991, PPID: 999990, Command: "worker.exe"},
	}
	own := detectWindowsService(ancestry[:2])
	if own == nil || own.Details["recovery"] == "" {
		t.Skip("EventLog has no recovery actions here")
	}
	if strings.Contains(own.Details["recovery"], "for its service's process") {
		t.Errorf("service's own process: recovery = %q", own.Details["recovery"])
	}
	child := detectWindowsService(ancestry)
	want := own.Details["recovery"] + ", for its service's process svchost.exe (pid 999990)"
	if child == nil || child.Details["recovery"] != want {
		t.Errorf("child: recovery = %q, want %q", child.Details["recovery"], want)
	}
}
