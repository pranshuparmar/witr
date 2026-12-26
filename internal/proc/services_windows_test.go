//go:build windows

package proc

import (
	"encoding/binary"
	"strings"
	"testing"
	"time"

	"github.com/pranshuparmar/witr/internal/batch"
	"golang.org/x/sys/windows"
)

func TestServiceMapCacheRespectsTTL(t *testing.T) {
	first, err := serviceMapForPIDs()
	if err != nil {
		t.Fatalf("serviceMapForPIDs: %v", err)
	}
	second, err := serviceMapForPIDs()
	if err != nil {
		t.Fatalf("second call: %v", err)
	}
	if len(first) != len(second) {
		t.Errorf("cached map size mismatch: %d vs %d", len(first), len(second))
	}
}

func TestServiceMapCacheRefreshesAfterTTL(t *testing.T) {
	originalTTL := serviceMapCacheTTL
	serviceMapCacheTTL = 1 * time.Millisecond
	defer func() { serviceMapCacheTTL = originalTTL }()

	if _, err := serviceMapForPIDs(); err != nil {
		t.Fatalf("first call: %v", err)
	}
	firstTime := serviceMapCacheTime

	time.Sleep(10 * time.Millisecond)

	if _, err := serviceMapForPIDs(); err != nil {
		t.Fatalf("second call: %v", err)
	}
	if !serviceMapCacheTime.After(firstTime) {
		t.Errorf("cache not refreshed after TTL: firstTime=%v secondTime=%v",
			firstTime, serviceMapCacheTime)
	}
}

// Display names come from the same scan, in any case of the service name.
func TestServiceDisplayName(t *testing.T) {
	if got := ServiceDisplayName("EventLog"); got == "" || got == "EventLog" {
		t.Errorf("ServiceDisplayName(EventLog) = %q, want its display name", got)
	}
	if ServiceDisplayName("eventlog") != ServiceDisplayName("EventLog") {
		t.Error("service names should match in any case")
	}
	if got := ServiceDisplayName("witr-no-such-service"); got != "" {
		t.Errorf("ServiceDisplayName(missing) = %q, want empty", got)
	}
}

// A running service is found by either of its names, in any case.
func TestServicePID(t *testing.T) {
	pid := ServicePID("EventLog")
	if pid == 0 {
		t.Fatal("the event log's service isn't running")
	}
	services, err := serviceMapForPIDs()
	if err != nil || !strings.Contains(services[pid], "EventLog") {
		t.Errorf("pid %d runs %q, %v", pid, services[pid], err)
	}
	for _, name := range []string{"eventlog", ServiceDisplayName("EventLog")} {
		if got := ServicePID(name); got != pid {
			t.Errorf("ServicePID(%q) = %d, want %d", name, got, pid)
		}
	}
	if got := ServicePID("witr-no-such-service"); got != 0 {
		t.Errorf("ServicePID(missing) = %d", got)
	}
}

func TestUtf16PtrToStringNilSafe(t *testing.T) {
	if got := utf16PtrToString(nil); got != "" {
		t.Errorf("utf16PtrToString(nil) = %q, want empty string", got)
	}
}

func TestDetectWindowsServiceSourceUnknownPIDReturnsEmpty(t *testing.T) {
	if got := detectWindowsServiceSource(0); got != "" {
		t.Errorf("detectWindowsServiceSource(0) = %q, want empty", got)
	}
}

func TestServiceMapInvariants(t *testing.T) {
	services, err := serviceMapForPIDs()
	if err != nil {
		t.Fatalf("serviceMapForPIDs: %v", err)
	}
	if len(services) == 0 {
		t.Skipf("no running services found; nothing to validate")
	}
	for pid, name := range services {
		if pid == 0 {
			t.Errorf("service map contains zero PID entry (name=%q)", name)
		}
		if name == "" {
			t.Errorf("service map contains empty name for PID %d", pid)
		}
	}
}

// A batch run reads each service's recovery actions once, over one shared
// SCM handle, and gets what a lone lookup does.
func TestServiceRecoveryActionsInBatch(t *testing.T) {
	alone := ServiceRecoveryActions("EventLog")
	end := batch.Begin()
	defer end()
	if got := ServiceRecoveryActions("EventLog"); got != alone {
		t.Errorf("in a run: %q, alone: %q", got, alone)
	}
	if got := ServiceRecoveryActions("eventlog"); got != alone {
		t.Errorf("in a run, lower case: %q, alone: %q", got, alone)
	}
	if got := ServiceRecoveryActions("witr-no-such-service"); got != "" {
		t.Errorf("missing service: %q, want empty", got)
	}
}

// The FailureActions value as the service manager writes it: a header with
// the action count at byte 12, then a (type, delay) pair per action.
func TestParseFailureActions(t *testing.T) {
	value := func(count uint32, types ...uint32) []byte {
		b := make([]byte, 20+8*len(types))
		binary.LittleEndian.PutUint32(b[0:], 86400)
		binary.LittleEndian.PutUint32(b[12:], count)
		binary.LittleEndian.PutUint32(b[16:], 20)
		for i, typ := range types {
			binary.LittleEndian.PutUint32(b[20+8*i:], typ)
			binary.LittleEndian.PutUint32(b[24+8*i:], 60000)
		}
		return b
	}
	for _, tc := range []struct {
		data []byte
		want string
		ok   bool
	}{
		{value(3, 1, 1, 0), "restart, restart, none", true},
		{value(2, 4, 2), "own restart, reboot", true},
		{value(1, 3), "run a program", true},
		{value(1, 9), "action 9", true},
		{value(0), "", true},
		{value(3, 1), "", false}, // shorter than its count says
		{make([]byte, 12), "", false},
	} {
		got, ok := parseFailureActions(tc.data)
		if got != tc.want || ok != tc.ok {
			t.Errorf("parseFailureActions(% x) = %q, %v; want %q, %v", tc.data, got, ok, tc.want, tc.ok)
		}
	}
}

// The registry gives what the service manager does, for every service on
// this machine the manager answers about (some refuse a user who isn't an
// administrator, whose registry keys are still readable).
func TestRegistryRecoveryActionsMatchManager(t *testing.T) {
	services, err := scanServices()
	if err != nil || len(services.display) == 0 {
		t.Skip("no services listed")
	}
	scm, err := windows.OpenSCManager(nil, nil, windows.SC_MANAGER_CONNECT)
	if err != nil {
		t.Skipf("OpenSCManager: %v", err)
	}
	defer func() { _ = windows.CloseServiceHandle(scm) }()
	answers := func(name string) bool {
		p, err := windows.UTF16PtrFromString(name)
		if err != nil {
			return false
		}
		svc, err := windows.OpenService(scm, p, windows.SERVICE_QUERY_CONFIG)
		if err != nil {
			return false
		}
		_ = windows.CloseServiceHandle(svc)
		return true
	}
	compared := 0
	for name := range services.display {
		fromRegistry, ok := registryRecoveryActions(name)
		if !ok || !answers(name) {
			continue
		}
		if fromManager := queryRecoveryActions(name); fromRegistry != fromManager {
			t.Errorf("%s: registry %q, service manager %q", name, fromRegistry, fromManager)
		}
		compared++
	}
	if compared == 0 {
		t.Skip("no service's key could be read")
	}
	t.Logf("compared %d services", compared)
}
