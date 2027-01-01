//go:build linux

package source

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"
	"unicode"

	sd "github.com/coreos/go-systemd/v22/dbus"

	"github.com/pranshuparmar/witr/internal/batch"
)

// SystemManager is the system's service manager, where a user's is their uid.
const SystemManager = -1

// Unit is a unit a service manager knows: loaded, or only a unit file.
type Unit struct {
	Name      string
	Load      string // loaded, masked, not-found, bad-setting, …; "" for a file that isn't loaded
	Active    string // active, inactive, failed, activating, …
	Sub       string
	FileState string // enabled, disabled, static, masked, …
}

// Units lists the units that manager has loaded, by name, and with a name also
// those it only has a file of whose name contains it, in any case. There are
// none when it doesn't answer. It isn't asked for every file: it would read
// them all, which can take it seconds.
func Units(manager int, name string) map[string]Unit {
	ctx, cancel := context.WithTimeout(batch.Context(), dbusTimeout)
	defer cancel()
	conn, release := systemdConn(ctx, manager)
	if conn == nil {
		return nil
	}
	defer release()
	loaded, err := conn.ListUnitsContext(ctx)
	if err != nil {
		return nil
	}
	units := byName(loaded)
	if name == "" {
		return units
	}
	files, err := conn.ListUnitFilesByPatternsContext(ctx, nil, []string{"*" + unitPattern(name) + "*"})
	if err != nil {
		files, _ = conn.ListUnitFilesContext(ctx) // systemd before 230
	}
	for _, f := range files {
		name := f.Path[strings.LastIndexByte(f.Path, '/')+1:]
		u := units[name]
		u.Name, u.FileState = name, f.Type
		units[name] = u
	}
	return units
}

// LoadedUnits lists the units that manager has loaded and that may have name in
// theirs, in any case.
func LoadedUnits(manager int, name string) map[string]Unit {
	ctx, cancel := context.WithTimeout(batch.Context(), dbusTimeout)
	defer cancel()
	conn, release := systemdConn(ctx, manager)
	if conn == nil {
		return nil
	}
	defer release()
	loaded, err := conn.ListUnitsByPatternsContext(ctx, nil, []string{"*" + unitPattern(name) + "*"})
	if err != nil {
		loaded, _ = conn.ListUnitsContext(ctx) // systemd before 230
	}
	return byName(loaded)
}

// UnitState is the state of the unit called name, which manager loads for it;
// false when it doesn't answer, or name is another name of a unit.
func UnitState(manager int, name string) (Unit, bool) {
	ctx, cancel := context.WithTimeout(batch.Context(), dbusTimeout)
	defer cancel()
	conn, release := systemdConn(ctx, manager)
	if conn == nil {
		return Unit{}, false
	}
	defer release()
	loaded, err := conn.ListUnitsByNamesContext(ctx, []string{name})
	if err != nil {
		return Unit{}, false // systemd before 230
	}
	u, ok := byName(loaded)[name]
	return u, ok
}

func byName(loaded []sd.UnitStatus) map[string]Unit {
	units := make(map[string]Unit, len(loaded))
	for _, u := range loaded {
		units[u.Name] = Unit{Name: u.Name, Load: u.LoadState, Active: u.ActiveState, Sub: u.SubState}
	}
	return units
}

// unitPattern is the glob for the unit names that are name, in any case.
// What isn't a plain letter or digit stands for any character, so it can match
// more than was asked for.
func unitPattern(name string) string {
	var b strings.Builder
	for _, r := range name {
		switch {
		case 'a' <= r && r <= 'z' || 'A' <= r && r <= 'Z':
			fmt.Fprintf(&b, "[%c%c]", unicode.ToLower(r), unicode.ToUpper(r))
		case '0' <= r && r <= '9':
			b.WriteRune(r)
		default:
			b.WriteByte('?') // never *, many of which would keep systemd busy
		}
	}
	return b.String()
}

// UnitProperties are a unit's properties, and those of its type (service,
// timer, socket); nil when manager doesn't answer.
func UnitProperties(name string, manager int) (unit, typed map[string]any) {
	ctx, cancel := context.WithTimeout(batch.Context(), dbusTimeout)
	defer cancel()
	conn, release := systemdConn(ctx, manager)
	if conn == nil {
		return nil, nil
	}
	defer release()
	unit, err := conn.GetUnitPropertiesContext(ctx, name)
	if err != nil {
		return nil, nil
	}
	if kind := unitKind(name); kind != "" {
		typed, _ = conn.GetUnitTypePropertiesContext(ctx, name, kind)
	}
	return unit, typed
}

func unitKind(name string) string {
	switch name[strings.LastIndexByte(name, '.')+1:] {
	case "service":
		return "Service"
	case "timer":
		return "Timer"
	case "socket":
		return "Socket"
	}
	return ""
}

// StartedAt is when the system started, by the clock it had then, as systemd
// noted it; zero when it doesn't answer.
func StartedAt() time.Time {
	ctx, cancel := context.WithTimeout(batch.Context(), dbusTimeout)
	defer cancel()
	conn, release := systemdConn(ctx, SystemManager)
	if conn == nil {
		return time.Time{}
	}
	defer release()
	for _, key := range []string{"KernelTimestamp", "UserspaceTimestamp"} { // a container has only the second
		v, err := conn.GetManagerProperty(key)
		if err != nil {
			continue
		}
		if usec, err := strconv.ParseInt(strings.TrimPrefix(v, "@t "), 10, 64); err == nil && usec > 0 {
			return time.UnixMicro(usec)
		}
	}
	return time.Time{}
}

// MainPIDs maps the PIDs of the services' last main processes, running or
// not, to the units, of those named.
func MainPIDs(names []string, manager int) map[int]string {
	ctx, cancel := context.WithTimeout(batch.Context(), dbusTimeout)
	defer cancel()
	conn, release := systemdConn(ctx, manager)
	if conn == nil {
		return nil
	}
	defer release()
	pids := map[int]string{}
	for _, n := range names {
		p, err := conn.GetUnitTypePropertyContext(ctx, n, "Service", "ExecMainPID")
		if err != nil {
			continue
		}
		if pid, ok := p.Value.Value().(uint32); ok && pid > 0 {
			pids[int(pid)] = n
		}
	}
	return pids
}

// TimerSchedule is the schedule of the timers among triggeredBy, "" for none.
func TimerSchedule(triggeredBy []string, manager int) string {
	ctx, cancel := context.WithTimeout(batch.Context(), dbusTimeout)
	defer cancel()
	conn, release := systemdConn(ctx, manager)
	if conn == nil {
		return ""
	}
	defer release()
	return timerSchedules(ctx, conn, triggeredBy)
}

// UnitLogs is the journalctl command for a unit's logs.
func UnitLogs(unit string, manager int, namespace string) string {
	return inNamespace(unitLogs(unit, manager), namespace)
}

// PropString, PropUint and PropTime read a property by its type: "", 0 and
// the zero time for one that isn't there.
func PropString(m map[string]any, key string) string { return stringProp(m, key) }

func PropUint(m map[string]any, key string) uint64 {
	switch v := m[key].(type) {
	case uint32:
		return uint64(v)
	case uint64:
		return v
	case int32:
		return uint64(max(v, 0))
	}
	return 0
}

func PropTime(m map[string]any, key string) time.Time {
	if usec := uint64Prop(m, key); usec > 0 {
		return usecToTime(usec)
	}
	return time.Time{}
}

// UnitOf is the unit that the process pid is in, and its manager.
func UnitOf(pid int) (unit string, manager int) {
	data, err := readCgroup(pid)
	if err != nil {
		return "", SystemManager
	}
	return unitFromCgroup(data)
}
