//go:build windows

package proc

import (
	"encoding/binary"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"

	"github.com/pranshuparmar/witr/internal/batch"
	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

const (
	scManagerEnumerateService uint32 = 0x0004
	scEnumProcessInfo         uint32 = 0
	serviceWin32              uint32 = 0x00000030
	serviceStateAll           uint32 = 0x00000003
)

var (
	modadvapi32               = syscall.NewLazyDLL("advapi32.dll")
	procOpenSCManagerW        = modadvapi32.NewProc("OpenSCManagerW")
	procCloseServiceHandle    = modadvapi32.NewProc("CloseServiceHandle")
	procEnumServicesStatusExW = modadvapi32.NewProc("EnumServicesStatusExW")
)

type serviceStatusProcess struct {
	ServiceType             uint32
	CurrentState            uint32
	ControlsAccepted        uint32
	Win32ExitCode           uint32
	ServiceSpecificExitCode uint32
	CheckPoint              uint32
	WaitHint                uint32
	ProcessId               uint32
	ServiceFlags            uint32
}

type enumServiceStatusProcessW struct {
	ServiceName          *uint16
	DisplayName          *uint16
	ServiceStatusProcess serviceStatusProcess
}

// serviceTable is one scan of the installed Windows services.
type serviceTable struct {
	byPID   map[int]string    // running service PID → its serviceLabel
	display map[string]string // lower-cased service name → display name
	shared  map[int]bool      // PIDs that run more than one service
	running map[string][]int  // lower-cased service or display name → PIDs of the running services with it
	names   []string          // the names in running, as Windows writes them
	stopped []StoppedService
}

// installedService is a service as the Service Control Manager lists it, with
// PID 0 when it isn't running.
type installedService struct {
	name, display string
	pid           int
}

func newServiceTable(services []installedService) *serviceTable {
	t := &serviceTable{
		byPID: make(map[int]string, len(services)), display: make(map[string]string, len(services)),
		shared: map[int]bool{}, running: make(map[string][]int, len(services)),
	}
	hosted, shown := make(map[int][]string), make(map[string][]int)
	for _, s := range services {
		t.display[strings.ToLower(s.name)] = s.display
		if s.pid == 0 {
			continue
		}
		hosted[s.pid] = append(hosted[s.pid], s.name)
		t.running[strings.ToLower(s.name)] = []int{s.pid}
		t.names = append(t.names, s.name)
		if s.display != "" && !strings.EqualFold(s.display, s.name) {
			t.names = append(t.names, s.display)
		}
		// Windows lets several services have one display name.
		if display := strings.ToLower(s.display); display != "" && !slices.Contains(shown[display], s.pid) {
			shown[display] = append(shown[display], s.pid)
		}
	}
	for display, pids := range shown {
		if _, own := t.display[display]; !own { // a service's own name comes first, running or not
			slices.Sort(pids)
			t.running[display] = pids
		}
	}
	for pid, names := range hosted {
		t.byPID[pid] = serviceLabel(names)
		t.shared[pid] = len(names) > 1
	}
	return t
}

// StoppedService is an installed service that isn't running, with how its
// last run ended: ExitCode is a Windows error, or for 1066 the service's own
// code in ServiceCode.
type StoppedService struct {
	Name, Display         string
	ExitCode, ServiceCode uint32

	// From its configuration in the registry.
	Start       int // 2 automatic, 3 on demand, 4 disabled
	Delayed     bool
	Triggered   bool // something else than the system's start starts it
	ImagePath   string
	Account     string
	Description string
}

// IdleServices lists the installed services that aren't running, without
// their configuration.
func IdleServices() []StoppedService {
	t, err := scanServices()
	if err != nil {
		return nil
	}
	return slices.Clone(t.stopped)
}

// StoppedServices is IdleServices with their configuration.
func StoppedServices() []StoppedService {
	out := IdleServices()
	for i := range out {
		out[i].configure()
	}
	return out
}

// ConfiguredService is the configuration of the service called name, which may
// be running.
func ConfiguredService(name string) StoppedService {
	s := StoppedService{Name: name}
	s.configure()
	return s
}

func (s *StoppedService) configure() {
	k, err := registry.OpenKey(registry.LOCAL_MACHINE, `SYSTEM\CurrentControlSet\Services\`+s.Name, registry.QUERY_VALUE|registry.ENUMERATE_SUB_KEYS)
	if err != nil {
		return
	}
	defer func() { _ = k.Close() }()
	if v, _, err := k.GetIntegerValue("Start"); err == nil {
		s.Start = int(v)
	}
	if v, _, err := k.GetIntegerValue("DelayedAutostart"); err == nil {
		s.Delayed = v != 0
	}
	if v, _, err := k.GetStringValue("ImagePath"); err == nil {
		if s.ImagePath, err = registry.ExpandString(v); err != nil {
			s.ImagePath = v
		}
	}
	s.Account, _, _ = k.GetStringValue("ObjectName")
	if v, _, err := k.GetStringValue("Description"); err == nil && !strings.HasPrefix(v, "@") {
		s.Description = v
	}
	if t, err := registry.OpenKey(k, "TriggerInfo", registry.QUERY_VALUE); err == nil {
		s.Triggered = true
		_ = t.Close()
	}
}

var (
	serviceMapCache     *serviceTable
	serviceMapCacheTime time.Time
	serviceMapCacheMu   sync.Mutex
	serviceMapCacheTTL  = 2 * time.Second
)

// serviceMapForPIDs returns PID → the service each running service host
// stands for (see serviceLabel).
func serviceMapForPIDs() (map[int]string, error) {
	t, err := scanServices()
	if err != nil {
		return nil, err
	}
	return t.byPID, nil
}

// ServiceDisplayName returns the name Windows shows for a service, as in the
// Services console, or "" if no such service is installed.
func ServiceDisplayName(name string) string {
	t, err := scanServices()
	if err != nil {
		return ""
	}
	return t.display[strings.ToLower(name)]
}

// ServicePIDs returns the process of the running service of that name, or
// those of the services with that name in the Services console, in any case.
func ServicePIDs(name string) []int {
	t, err := scanServices()
	if err != nil {
		return nil
	}
	return t.running[strings.ToLower(name)]
}

// RunningServiceNames are the names that ServicePIDs knows.
func RunningServiceNames() []string {
	t, err := scanServices()
	if err != nil {
		return nil
	}
	return t.names
}

// scanServices lists the installed Windows services. Cached so an ancestry
// walk pays one SCM scan, not N.
func scanServices() (*serviceTable, error) {
	serviceMapCacheMu.Lock()
	defer serviceMapCacheMu.Unlock()

	if serviceMapCache != nil && batch.Fresh(serviceMapCacheTime, serviceMapCacheTTL) {
		return serviceMapCache, nil
	}

	scm, _, callErr := procOpenSCManagerW.Call(0, 0, uintptr(scManagerEnumerateService))
	if scm == 0 {
		return nil, fmt.Errorf("OpenSCManager: %w", callErr)
	}
	defer procCloseServiceHandle.Call(scm)

	buf, count, err := growing(func(buf []byte) (count, more uint32, err error) {
		var at *byte
		if len(buf) > 0 {
			at = &buf[0]
		}
		var resume uint32
		ret, _, callErr := procEnumServicesStatusExW.Call(
			scm,
			uintptr(scEnumProcessInfo),
			uintptr(serviceWin32),
			uintptr(serviceStateAll),
			uintptr(unsafe.Pointer(at)),
			uintptr(len(buf)),
			uintptr(unsafe.Pointer(&more)),
			uintptr(unsafe.Pointer(&count)),
			uintptr(unsafe.Pointer(&resume)),
			0,
		)
		if ret != 0 {
			return count, 0, nil
		}
		return 0, more, callErr
	})
	if err != nil {
		return nil, fmt.Errorf("EnumServicesStatusEx: %w", err)
	}
	if count == 0 {
		serviceMapCache = newServiceTable(nil)
		serviceMapCacheTime = time.Now()
		return serviceMapCache, nil
	}

	services := make([]installedService, 0, count)
	var stopped []StoppedService
	entrySize := unsafe.Sizeof(enumServiceStatusProcessW{})
	base := unsafe.Pointer(&buf[0])
	for i := uintptr(0); i < uintptr(count); i++ {
		entry := (*enumServiceStatusProcessW)(unsafe.Pointer(uintptr(base) + i*entrySize))
		if name := utf16PtrToString(entry.ServiceName); name != "" {
			services = append(services, installedService{name, utf16PtrToString(entry.DisplayName), int(entry.ServiceStatusProcess.ProcessId)})
			if st := entry.ServiceStatusProcess; st.CurrentState == uint32(windows.SERVICE_STOPPED) {
				stopped = append(stopped, StoppedService{Name: name, Display: utf16PtrToString(entry.DisplayName),
					ExitCode: st.Win32ExitCode, ServiceCode: st.ServiceSpecificExitCode})
			}
		}
	}

	t := newServiceTable(services)
	t.stopped = stopped
	serviceMapCache = t
	serviceMapCacheTime = time.Now()
	return t, nil
}

// growing calls list with no buffer, and then with one large enough for what
// list says it has more of, until everything fits: services can be installed
// between two calls.
func growing(list func(buf []byte) (count, more uint32, err error)) (buf []byte, count uint32, err error) {
	for range 5 {
		var more uint32
		if count, more, err = list(buf); err == nil {
			return buf, count, nil
		}
		if more == 0 || !errors.Is(err, windows.ERROR_MORE_DATA) {
			return nil, 0, err
		}
		buf = make([]byte, len(buf)+int(more))
	}
	return nil, 0, err
}

// serviceLabel names the services a host process runs: its only one, or for
// a shared host all of them, sorted. (What a shared host starts may still be
// one service's: source.detectWindowsService credits DcomLaunch.)
func serviceLabel(names []string) string {
	if len(names) == 1 {
		return names[0]
	}
	sorted := slices.Clone(names)
	slices.Sort(sorted)
	return strings.Join(sorted, ", ")
}

// utf16PtrToString converts a null-terminated UTF-16 pointer to a Go string.
func utf16PtrToString(p *uint16) string {
	if p == nil {
		return ""
	}
	return syscall.UTF16ToString((*[1 << 20]uint16)(unsafe.Pointer(p))[:])
}

// ServiceHostShared reports whether the process pid runs more than one
// service, as a shared svchost.exe does.
func ServiceHostShared(pid int) bool {
	t, err := scanServices()
	return err == nil && t.shared[pid]
}

// scActionOwnRestart is SC_ACTION_OWN_RESTART from the Windows SDK, which
// x/sys doesn't define: the service restarts itself, as Task Scheduler does.
const scActionOwnRestart = 4

// recoveryActionNames are the words the Services console uses for each
// recovery action.
var recoveryActionNames = map[uint32]string{
	windows.SC_ACTION_NONE:        "none",
	windows.SC_ACTION_RESTART:     "restart",
	windows.SC_ACTION_REBOOT:      "reboot",
	windows.SC_ACTION_RUN_COMMAND: "run a program",
	scActionOwnRestart:            "own restart",
}

// recoveryMemo keeps each service's recovery actions for a batch run, where
// every process a service started would otherwise ask again.
var recoveryMemo batch.Memo[string, string]

// ServiceRecoveryActions lists the recovery actions stored for a service,
// one for each failure in turn (the last repeats for any later one), as
// "restart, restart, none"; "" when none are stored or they can't be read.
func ServiceRecoveryActions(name string) string {
	return recoveryMemo.Get(strings.ToLower(name), func() string { return readRecoveryActions(name) })
}

var scmMemo batch.Memo[struct{}, windows.Handle]

// scmHandle connects to the service control manager for one lookup. A batch
// run shares one handle, closed when the run ends.
func scmHandle() (scm windows.Handle, release func()) {
	if !batch.Active() {
		scm, err := windows.OpenSCManager(nil, nil, windows.SC_MANAGER_CONNECT)
		if err != nil {
			return 0, nil
		}
		return scm, func() { _ = windows.CloseServiceHandle(scm) }
	}
	scm = scmMemo.Get(struct{}{}, func() windows.Handle {
		scm, err := windows.OpenSCManager(nil, nil, windows.SC_MANAGER_CONNECT)
		if err != nil {
			return 0
		}
		batch.OnEnd(func() { _ = windows.CloseServiceHandle(scm) })
		return scm
	})
	return scm, func() {}
}

// readRecoveryActions reads a service's recovery actions from where the
// service manager stores them, the FailureActions value of its registry key,
// which is ten to twenty times faster than asking the manager, 1-3 ms a
// service. The value's layout isn't documented, so one that can't be read
// falls back to asking the manager.
func readRecoveryActions(name string) string {
	if actions, ok := registryRecoveryActions(name); ok {
		return actions
	}
	return queryRecoveryActions(name)
}

// registryRecoveryActions reads the FailureActions value of a service's key;
// ok is false when it couldn't be read and the manager should be asked.
func registryRecoveryActions(name string) (actions string, ok bool) {
	if name == "" || strings.ContainsAny(name, `\/`) {
		return "", false
	}
	key, err := registry.OpenKey(registry.LOCAL_MACHINE, `SYSTEM\CurrentControlSet\Services\`+name, registry.QUERY_VALUE)
	if err != nil {
		return "", false
	}
	defer func() { _ = key.Close() }()
	data, kind, err := key.GetBinaryValue("FailureActions")
	switch {
	case errors.Is(err, registry.ErrNotExist):
		return "", true // none stored
	case err != nil || kind != registry.BINARY:
		return "", false
	}
	return parseFailureActions(data)
}

// parseFailureActions reads a FailureActions value: a SERVICE_FAILURE_ACTIONS
// with 32-bit fields in place of its pointers (reset period, reboot message,
// command, action count, actions), then an SC_ACTION (type, delay) for each
// action. ok is false for a value that doesn't fit that layout.
func parseFailureActions(data []byte) (actions string, ok bool) {
	const header, action = 20, 8
	if len(data) < header {
		return "", false
	}
	count := binary.LittleEndian.Uint32(data[12:16])
	if count > 64 || len(data) < header+int(count)*action {
		return "", false
	}
	names := make([]string, count)
	for i := range names {
		names[i] = recoveryActionName(binary.LittleEndian.Uint32(data[header+i*action:]))
	}
	return strings.Join(names, ", "), true
}

// recoveryActionName is the Services console's word for an action type.
func recoveryActionName(t uint32) string {
	if n := recoveryActionNames[t]; n != "" {
		return n
	}
	return fmt.Sprintf("action %d", t)
}

// queryRecoveryActions asks the service manager for a service's recovery
// actions.
func queryRecoveryActions(name string) string {
	scm, release := scmHandle()
	if scm == 0 {
		return ""
	}
	defer release()
	namePtr, err := windows.UTF16PtrFromString(name)
	if err != nil {
		return ""
	}
	svc, err := windows.OpenService(scm, namePtr, windows.SERVICE_QUERY_CONFIG)
	if err != nil {
		return ""
	}
	defer func() { _ = windows.CloseServiceHandle(svc) }()

	var needed uint32
	err = windows.QueryServiceConfig2(svc, windows.SERVICE_CONFIG_FAILURE_ACTIONS, nil, 0, &needed)
	if err != windows.ERROR_INSUFFICIENT_BUFFER || needed < uint32(unsafe.Sizeof(windows.SERVICE_FAILURE_ACTIONS{})) {
		return ""
	}
	// A []uint64 keeps the buffer aligned for the struct and its pointers.
	buf := make([]uint64, (needed+7)/8)
	if err := windows.QueryServiceConfig2(svc, windows.SERVICE_CONFIG_FAILURE_ACTIONS, (*byte)(unsafe.Pointer(&buf[0])), uint32(len(buf)*8), &needed); err != nil {
		return ""
	}
	fa := (*windows.SERVICE_FAILURE_ACTIONS)(unsafe.Pointer(&buf[0]))
	if fa.ActionsCount == 0 || fa.Actions == nil {
		return ""
	}
	actions := unsafe.Slice(fa.Actions, fa.ActionsCount)
	names := make([]string, len(actions))
	for i, a := range actions {
		names[i] = recoveryActionName(a.Type)
	}
	return strings.Join(names, ", ")
}
