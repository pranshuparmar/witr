//go:build linux

package source

import (
	"context"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"syscall"
	"time"

	sd "github.com/coreos/go-systemd/v22/dbus"
	"github.com/godbus/dbus/v5"
	"github.com/pranshuparmar/witr/internal/batch"
	procpkg "github.com/pranshuparmar/witr/internal/proc"
	"github.com/pranshuparmar/witr/pkg/model"
)

// dbusTimeout bounds each systemd D-Bus interaction so a hung bus can't stall
// witr. It is generous relative to a healthy bus (single-digit milliseconds).
const dbusTimeout = 2 * time.Second

// IsSystemdRunning checks whether systemd is actually the running init system.
// This is the canonical check used by sd_booted() in libsystemd.
func IsSystemdRunning() bool {
	_, err := os.Stat("/run/systemd/system")
	return err == nil
}

func detectSystemd(ancestry []model.Process) *model.Source {
	// Verify systemd is actually the init system, not just that PID 1
	// happens to be named "init" (which could be SysVinit, OpenRC, runit, etc.)
	if !IsSystemdRunning() {
		return nil
	}

	hasPID1 := false
	for _, p := range ancestry {
		if p.PID == 1 {
			hasPID1 = true
			break
		}
	}
	if !hasPID1 {
		return nil
	}

	// The unit name comes from the process cgroup; description, unit file,
	// restart count and timer schedule are best-effort enrichment over
	// systemd's D-Bus API.
	unitName, manager := unitOf(ancestry)

	src := &model.Source{
		Type:    model.SourceSystemd,
		Name:    unitName,
		Logs:    unitLogs(unitName, manager),
		Details: map[string]string{},
	}
	enrichFromSystemd(src, unitName, manager)
	return src
}

// unitLogs is journalLogs for a unit of manager (-1 for the system's, else the
// uid of the user whose manager it is). --user means the reader's own journal,
// so another user's unit is named by what --user -u matches for that user: the
// unit's own messages, and its manager's about it. Root, and members of the
// adm or systemd-journal groups, can read them. A manager's own init.scope
// has no logs line, whoever's manager it is (journalLogs).
func unitLogs(unit string, manager int) string {
	if unit == "" || unit == "init.scope" {
		return ""
	}
	if manager >= 0 && manager != geteuid() {
		return fmt.Sprintf("journalctl _UID=%d %s + _UID=%d %s",
			manager, shellWord("_SYSTEMD_USER_UNIT="+unit), manager, shellWord("USER_UNIT="+unit))
	}
	return journalLogs(unit, manager >= 0)
}

// geteuid is os.Geteuid; a variable for tests.
var geteuid = os.Geteuid

// enrichFromSystemd fills Description, UnitFile, NRestarts and (for timer-
// triggered services) the schedule via systemd's D-Bus API, from the system's
// service manager or, for a user unit (manager >= 0), from that user's. Every
// step is best-effort: a missing bus, a permission error, or an unloaded unit
// just leaves the corresponding field empty rather than failing detection. A
// run over many processes reads each unit once, over one connection per
// manager.
func enrichFromSystemd(src *model.Source, unitName string, manager int) {
	if unitName == "" {
		return
	}
	key := unitName
	if manager >= 0 {
		key = strconv.Itoa(manager) + "/" + unitName
	}
	unit := unitMemo.Get(key, func() model.Source { return readUnit(unitName, manager) })
	if unit.Description != "" {
		src.Description = unit.Description
	}
	if unit.UnitFile != "" {
		src.UnitFile = unit.UnitFile
	}
	for k, v := range unit.Details {
		src.Details[k] = v
	}
}

var unitMemo batch.Memo[string, model.Source]

// readUnit reads what enrichFromSystemd shows of a unit.
func readUnit(unitName string, manager int) model.Source {
	unit := model.Source{Details: map[string]string{}}

	ctx, cancel := context.WithTimeout(context.Background(), dbusTimeout)
	defer cancel()

	conn, release := systemdConn(ctx, manager)
	if conn == nil {
		return unit // no usable bus — keep the cgroup-derived unit name only
	}
	defer release()

	if props, err := conn.GetUnitPropertiesContext(ctx, unitName); err == nil {
		applyUnitProperties(&unit, unitName, props)
	}

	if strings.HasSuffix(unitName, ".service") {
		if svc, err := conn.GetUnitTypePropertiesContext(ctx, unitName, "Service"); err == nil {
			unit.Details["NRestarts"] = restartCount(svc)
			if policy := stringProp(svc, "Restart"); policy != "" {
				unit.Details["Restart"] = policy
			}
		}
		timerUnit := strings.TrimSuffix(unitName, ".service") + ".timer"
		if sched := timerSchedule(ctx, conn, timerUnit); sched != "" {
			unit.Details["schedule"] = sched
		}
	}
	return unit
}

// systemdConn connects to a service manager for one lookup: the system's, or
// with manager >= 0 the user manager of that uid (user@<uid>.service). A batch
// run shares one connection per manager, closed when the run ends.
func systemdConn(ctx context.Context, manager int) (conn *sd.Conn, release func()) {
	if !batch.Active() {
		conn, err := dialManager(ctx, manager)
		if err != nil {
			return nil, nil
		}
		return conn, conn.Close
	}
	conn = connMemo.Get(manager, func() *sd.Conn { return sharedSystemdConn(manager) })
	return conn, func() {}
}

var connMemo batch.Memo[int, *sd.Conn]

// dialManager connects to the system's service manager, or to a user's.
func dialManager(ctx context.Context, manager int) (*sd.Conn, error) {
	if manager < 0 {
		return sd.NewSystemConnectionContext(ctx)
	}
	return userManagerConn(ctx, manager)
}

// userManagerConn connects to the service manager of the user with uid. It
// talks to the manager directly over its private socket, as systemctl --user
// does: the user's bus, /run/user/<uid>/bus, would start that user's D-Bus
// daemon where nothing has used it yet, and leave it running. The private
// socket admits only the user and root, and is used only when it is the
// user's own (ownSocket). Without it the bus is used; it admits
// only its own user, so root goes through a systemd-stdio-bridge run as that
// user (dialUserBus). Anyone else is refused, and the unit keeps its
// cgroup-derived name only.
func userManagerConn(ctx context.Context, uid int) (*sd.Conn, error) {
	private := fmt.Sprintf("/run/user/%d/systemd/private", uid)
	if ownSocket(private, uid) {
		conn, err := sd.NewConnection(func() (*dbus.Conn, error) { return dialPrivate(ctx, private) })
		if err == nil {
			return conn, nil
		}
	}
	path := fmt.Sprintf("/run/user/%d/bus", uid)
	if _, err := os.Stat(path); err != nil {
		return nil, err
	}
	return sd.NewConnection(func() (*dbus.Conn, error) {
		conn, bridged, err := dialUserBus(ctx, uid, path)
		if err != nil {
			return nil, err
		}
		return conn, greet(conn, bridged)
	})
}

// ownSocket reports whether path is a socket owned by uid, as that user's
// manager creates it, rather than a link or another user's socket put in its
// place, which root would otherwise follow.
func ownSocket(path string, uid int) bool {
	fi, err := os.Lstat(path)
	if err != nil || fi.Mode()&os.ModeSocket == 0 {
		return false
	}
	st, ok := fi.Sys().(*syscall.Stat_t)
	return ok && int(st.Uid) == uid
}

// dialPrivate opens a connection to a service manager's private socket. No bus
// daemon is there, so it authenticates without saying hello.
func dialPrivate(ctx context.Context, path string) (*dbus.Conn, error) {
	conn, err := dbus.Dial("unix:path="+path, dbus.WithContext(ctx))
	if err != nil {
		return nil, err
	}
	if err := conn.Auth([]dbus.Auth{dbus.AuthExternal(strconv.Itoa(os.Getuid()))}); err != nil {
		_ = conn.Close()
		return nil, err
	}
	return conn, nil
}

// greet authenticates a new bus connection and says hello, closing it on
// failure. A bridge's end of the pipe has no peer credentials to check, so it
// may take an anonymous login instead.
func greet(conn *dbus.Conn, bridged bool) error {
	auth := []dbus.Auth{dbus.AuthExternal(strconv.Itoa(os.Getuid()))}
	if bridged {
		auth = append(auth, dbus.AuthAnonymous())
	}
	err := conn.Auth(auth)
	if err == nil {
		err = conn.Hello()
	}
	if err != nil {
		_ = conn.Close()
	}
	return err
}

// dialUserBus opens the user's bus at path: directly, or for root reading
// another user's manager through systemd-stdio-bridge run as that user, which
// the bus admits. The bridge lives as long as ctx or the connection.
func dialUserBus(ctx context.Context, uid int, path string) (conn *dbus.Conn, bridged bool, err error) {
	euid := os.Geteuid()
	if euid != 0 || uid == euid {
		conn, err := dbus.Dial("unix:path="+path, dbus.WithContext(ctx))
		return conn, false, err
	}
	cmd := procpkg.CommandAsUID(ctx, uid, "systemd-stdio-bridge", "--bus-path=unix:path="+path)
	if cmd == nil {
		return nil, true, errors.New("no systemd-stdio-bridge only root can change")
	}
	conn, err = dialBridge(ctx, cmd)
	return conn, true, err
}

// dialBridge starts cmd, a systemd-stdio-bridge, and speaks D-Bus over its
// stdin and stdout.
func dialBridge(ctx context.Context, cmd *exec.Cmd) (*dbus.Conn, error) {
	in, err := cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	conn, err := dbus.NewConn(&bridge{Reader: out, WriteCloser: in, cmd: cmd}, dbus.WithContext(ctx))
	if err != nil {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
	}
	return conn, err
}

// bridge is a D-Bus connection over a systemd-stdio-bridge's stdin and stdout.
type bridge struct {
	io.Reader
	io.WriteCloser
	cmd *exec.Cmd
}

// Close ends the bridge and waits for it, so it doesn't outlive the connection.
func (b *bridge) Close() error {
	_ = b.WriteCloser.Close()
	_ = b.cmd.Process.Kill()
	_ = b.cmd.Wait()
	return nil
}

// sharedSystemdConn opens the connection a batch run shares with a manager.
// Its context lives as long as the run, since the connection closes when it
// is done; only connecting is bounded by the usual timeout.
func sharedSystemdConn(manager int) *sd.Conn {
	ctx, cancel := context.WithCancel(context.Background())
	timer := time.AfterFunc(dbusTimeout, cancel)
	conn, err := dialManager(ctx, manager)
	if !timer.Stop() || err != nil {
		cancel()
		if conn != nil {
			conn.Close()
		}
		return nil
	}
	batch.OnEnd(func() {
		conn.Close()
		cancel()
	})
	return conn
}

// applyUnitProperties takes a unit's description and file from its D-Bus
// properties. A unit without a description reports its own name; that's
// skipped. The unit's own file wins over the file it was generated from.
func applyUnitProperties(src *model.Source, unitName string, unit map[string]interface{}) {
	if desc := stringProp(unit, "Description"); desc != unitName {
		src.Description = desc
	}
	if fp := stringProp(unit, "FragmentPath"); fp != "" {
		src.UnitFile = fp
	} else if sp := stringProp(unit, "SourcePath"); sp != "" {
		src.UnitFile = sp
	}
}

// restartCount is a service's NRestarts property, as the decimal string the
// restart warning reads.
func restartCount(svc map[string]interface{}) string {
	return strconv.FormatUint(uint64(uint32Prop(svc, "NRestarts")), 10)
}

// timerSchedule renders a "<spec>, last: …, next: …" line for a .timer unit,
// or "" when the timer isn't loaded.
func timerSchedule(ctx context.Context, conn *sd.Conn, timerUnit string) string {
	tp, err := conn.GetUnitTypePropertiesContext(ctx, timerUnit, "Timer")
	if err != nil {
		return ""
	}

	spec := calendarSpec(tp["TimersCalendar"])
	if spec == "" {
		spec = monotonicSpec(tp["TimersMonotonic"])
	}
	if spec == "" {
		return ""
	}

	parts := []string{spec}
	if last := usecToTime(uint64Prop(tp, "LastTriggerUSec")); !last.IsZero() {
		parts = append(parts, "last: "+formatRelativeTime(last))
	}
	if next := usecToTime(uint64Prop(tp, "NextElapseUSecRealtime")); !next.IsZero() {
		parts = append(parts, "next: "+formatRelativeTime(next))
	}
	return strings.Join(parts, ", ")
}

// calendarSpec extracts the calendar expression from a TimersCalendar value,
// which D-Bus delivers as an array of (base, spec, next): e.g. "*-*-* 06,18:00:00".
func calendarSpec(v interface{}) string {
	for _, e := range timerEntries(v) {
		if len(e) >= 2 {
			if spec, ok := e[1].(string); ok && spec != "" {
				return spec
			}
		}
	}
	return ""
}

// monotonicSpec renders a TimersMonotonic value (base, usec, next) as a human
// phrase like "every 1d" or "every boot + 15min".
func monotonicSpec(v interface{}) string {
	for _, e := range timerEntries(v) {
		if len(e) < 2 {
			continue
		}
		base, _ := e[0].(string)
		usec, _ := e[1].(uint64)
		if usec == 0 {
			continue
		}
		human := humanDuration(time.Duration(usec) * time.Microsecond)
		switch {
		case strings.HasPrefix(base, "OnBoot"):
			return "every boot + " + human
		case strings.HasPrefix(base, "OnUnitInactive"):
			return "every " + human + " after idle"
		default: // OnUnitActive, OnActive, OnStartup
			return "every " + human
		}
	}
	return ""
}

// timerEntries normalizes a TimersCalendar/TimersMonotonic D-Bus value into a
// slice of struct fields, tolerating any decoding shape it can't read.
func timerEntries(v interface{}) [][]interface{} {
	entries, _ := v.([][]interface{})
	return entries
}

func humanDuration(d time.Duration) string {
	switch {
	case d >= 24*time.Hour:
		days := int(d / (24 * time.Hour))
		if hrs := int(d % (24 * time.Hour) / time.Hour); hrs > 0 {
			return fmt.Sprintf("%dd %dh", days, hrs)
		}
		return fmt.Sprintf("%dd", days)
	case d >= time.Hour:
		hrs := int(d / time.Hour)
		if mins := int(d % time.Hour / time.Minute); mins > 0 {
			return fmt.Sprintf("%dh %dmin", hrs, mins)
		}
		return fmt.Sprintf("%dh", hrs)
	case d >= time.Minute:
		mins := int(d / time.Minute)
		if secs := int(d % time.Minute / time.Second); secs > 0 {
			return fmt.Sprintf("%dmin %ds", mins, secs)
		}
		return fmt.Sprintf("%dmin", mins)
	default:
		return fmt.Sprintf("%ds", int(d.Seconds()))
	}
}

// usecToTime converts a systemd microseconds-since-epoch value to a time,
// treating 0 and the uint64 "infinity" sentinel as "no value".
func usecToTime(usec uint64) time.Time {
	if usec == 0 || usec == math.MaxUint64 {
		return time.Time{}
	}
	return time.UnixMicro(int64(usec))
}

func stringProp(m map[string]interface{}, key string) string {
	s, _ := m[key].(string)
	return s
}

func uint32Prop(m map[string]interface{}, key string) uint32 {
	n, _ := m[key].(uint32)
	return n
}

func uint64Prop(m map[string]interface{}, key string) uint64 {
	n, _ := m[key].(uint64)
	return n
}

// formatRelativeTime returns a human-friendly relative time string.
func formatRelativeTime(t time.Time) string {
	d := time.Since(t)
	if d < 0 {
		d = -d
		switch {
		case d < time.Minute:
			return "in <1 min"
		case d < time.Hour:
			return fmt.Sprintf("in %d min", int(d.Minutes()))
		case d < 24*time.Hour:
			return fmt.Sprintf("in %dh", int(d.Hours()))
		default:
			return fmt.Sprintf("in %dd", int(d.Hours()/24))
		}
	}
	switch {
	case d < time.Minute:
		return "<1 min ago"
	case d < time.Hour:
		return fmt.Sprintf("%d min ago", int(d.Minutes()))
	case d < 24*time.Hour:
		return fmt.Sprintf("%dh ago", int(d.Hours()))
	default:
		return fmt.Sprintf("%dd ago", int(d.Hours()/24))
	}
}

// inSnapService reports whether the last process of ancestry runs in a snap's
// own systemd service (snap.<snap>.<app>.service), which systemd starts and
// restarts though the process is a snap's. A variable for tests.
var inSnapService = func(ancestry []model.Process) bool {
	unit, _ := unitOf(ancestry)
	return strings.HasPrefix(unit, "snap.") && strings.HasSuffix(unit, ".service")
}

// unitOf returns the unit that runs the last process of ancestry and the uid
// of the user manager it belongs to, or -1 for a system unit. A process in the
// root cgroup has left its unit's own (the LXD snap's daemon does, so that
// stopping the service leaves its instances running); it's credited to the
// unit systemd still tracks it or its nearest ancestor by, such as a
// service's main process.
func unitOf(ancestry []model.Process) (string, int) {
	for i := len(ancestry) - 1; i >= 0 && ancestry[i].PID > 1; i-- {
		pid := ancestry[i].PID
		data, err := readCgroup(pid)
		if err != nil {
			break
		}
		if unit, manager := unitFromCgroup(data); unit != "" {
			return unit, manager
		}
		if !inRootCgroup(data) {
			break
		}
		if unit := trackedUnit(pid); unit != "" {
			return unit, -1
		}
	}
	return "", -1
}

// readCgroup reads /proc/<pid>/cgroup. A variable for tests.
var readCgroup = func(pid int) (string, error) {
	data, err := os.ReadFile(fmt.Sprintf("/proc/%d/cgroup", pid))
	return string(data), err
}

// inRootCgroup reports whether /proc/<pid>/cgroup content places the process
// in the root of the unified hierarchy, or of systemd's own on cgroup v1.
func inRootCgroup(data string) bool {
	for _, line := range strings.Split(data, "\n") {
		parts := strings.SplitN(line, ":", 3)
		if len(parts) == 3 && (parts[1] == "" || strings.Contains(parts[1], "systemd")) {
			return strings.TrimSpace(parts[2]) == "/"
		}
	}
	return false
}

// trackedUnit asks the system's service manager which unit it tracks pid by,
// or "". A variable for tests.
var trackedUnit = func(pid int) string {
	return trackedMemo.Get(pid, func() string {
		ctx, cancel := context.WithTimeout(context.Background(), dbusTimeout)
		defer cancel()
		conn, release := systemdConn(ctx, -1)
		if conn == nil {
			return ""
		}
		defer release()
		unit, err := conn.GetUnitNameByPID(ctx, uint32(pid))
		if err != nil {
			return ""
		}
		return unit
	})
}

var trackedMemo batch.Memo[int, string]

func unitFromCgroup(data string) (string, int) {
	lines := strings.Split(data, "\n")
	for _, line := range lines {
		parts := strings.SplitN(line, ":", 3)
		if len(parts) < 3 {
			continue
		}
		controllers := parts[1]
		path := parts[2]

		if controllers == "" || strings.Contains(controllers, "systemd") {
			path = strings.TrimSpace(path)
			pathParts := strings.Split(path, "/")

			for i := len(pathParts) - 1; i >= 0; i-- {
				part := pathParts[i]
				if strings.HasSuffix(part, ".service") || strings.HasSuffix(part, ".scope") {
					return part, userManager(pathParts[:i])
				}
			}
		}
	}
	return "", -1
}

// userManager returns the uid of the user's service manager,
// user@<uid>.service, that a cgroup path runs through, or -1.
func userManager(parents []string) int {
	for _, p := range parents {
		if id, ok := strings.CutPrefix(p, "user@"); ok && strings.HasSuffix(id, ".service") {
			if uid, err := strconv.Atoi(strings.TrimSuffix(id, ".service")); err == nil && uid >= 0 {
				return uid
			}
		}
	}
	return -1
}
