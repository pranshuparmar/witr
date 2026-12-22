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
	"path"
	"slices"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	sd "github.com/coreos/go-systemd/v22/dbus"
	"github.com/godbus/dbus/v5"
	"github.com/pranshuparmar/witr/internal/batch"
	procpkg "github.com/pranshuparmar/witr/internal/proc"
	"github.com/pranshuparmar/witr/pkg/model"
	"golang.org/x/sys/unix"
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
	if run := enrichFromSystemd(src, unitName, manager); run != nil && len(ancestry) > 0 {
		src.Starts = run.startedAs(ancestry[len(ancestry)-1].PID)
	}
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
// manager. It returns what the unit's ExecStart ran, or nil.
func enrichFromSystemd(src *model.Source, unitName string, manager int) *execRun {
	if unitName == "" {
		return nil
	}
	info := unitInfoOf(unitName, manager)
	unit := info.src
	if unit.Description != "" {
		src.Description = unit.Description
	}
	if unit.UnitFile != "" {
		src.UnitFile = unit.UnitFile
	}
	for k, v := range unit.Details {
		src.Details[k] = v
	}
	src.StdoutTo, src.StderrTo = unit.StdoutTo, unit.StderrTo
	src.Logs = inNamespace(src.Logs, info.logNamespace)
	return info.exec
}

// inNamespace is journalctl's command logs for a unit whose journal is the
// namespace ns (LogNamespace=), which plain journalctl doesn't read.
func inNamespace(logs, ns string) string {
	if rest, ok := strings.CutPrefix(logs, "journalctl "); ok && ns != "" {
		return "journalctl --namespace=" + shellWord(ns) + " " + rest
	}
	return logs
}

// unitInfo is what readUnit reads of a unit: what witr shows, what its
// ExecStart ran, and the PID systemd tracks as its main process.
type unitInfo struct {
	src          model.Source
	exec         *execRun
	mainPID      int
	logNamespace string
}

var unitMemo batch.Memo[string, unitInfo]

// unitInfoOf reads a unit of manager (-1 for the system's, else a user's
// uid) once per run.
func unitInfoOf(unitName string, manager int) unitInfo {
	key := unitName
	if manager >= 0 {
		key = strconv.Itoa(manager) + "/" + unitName
	}
	return unitMemo.Get(key, func() unitInfo { return readUnit(unitName, manager) })
}

// unitMainPID is the main PID systemd tracks for the unit that p's cgroup
// places it in, when that is p's service; 0 otherwise. A variable for tests.
var unitMainPID = func(p model.Process) int {
	data, err := readCgroup(p.PID)
	if err != nil {
		return 0
	}
	unit, manager := unitFromCgroup(data)
	if unit == "" || unit != p.Service {
		return 0
	}
	return unitInfoOf(unit, manager).mainPID
}

// execRun is a service's ExecStart command and the process it started.
type execRun struct {
	path    string
	argv    []string
	pid     uint32
	running bool
}

// startedAs returns the command line ExecStart started pid with, program
// first, when pid is that process and still runs; nil otherwise, and when
// what runs as that process can't be told from the command line: it starts,
// itself or through a wrapper (env, nice), a file that isn't a program of
// this machine (runsAsAnother), or a shell, an interpreter or snap's
// launcher, whose script can exec anything too (bash /opt/app/start.sh, env
// python3 run.py, snap run docker.dockerd).
func (r *execRun) startedAs(pid int) []string {
	if r == nil || !r.running || r.pid == 0 || int(r.pid) != pid || runsAsAnother(r.path) {
		return nil
	}
	cmd := append([]string{r.path}, r.argv...)
	for i, word := range cmd {
		if runsAnother(word) || i > 0 && word != r.path && isExecutable(word) && runsAsAnother(word) {
			return nil
		}
	}
	return cmd
}

// runsAnother reports whether word, a word of a unit's command line, names
// a program that runs what it's given as its own process: a shell, an
// interpreter, or snap, whose snap run execs the app.
func runsAnother(word string) bool {
	name := toolName(path.Base(word))
	return isShell(name) || isRuntime(name) || name == "snap"
}

// runsAsAnother reports whether starting the file path runs another program
// as its process, or may: a script; an AppImage, whose runtime execs the
// program in its image; a program of another kind of machine, or no ELF file
// at all, which the kernel hands to the interpreter registered for it
// (binfmt_misc: qemu, Wine); or a file that can't be read. A variable for
// tests.
var runsAsAnother = func(path string) bool {
	head, own := elfHead(path), ownELF()
	if head == nil || own == nil {
		return true
	}
	return string(head[8:10]) == "AI" || !sameMachine(head, own)
}

// elfHeadLen reaches the machine field, the last one read here, of an ELF
// file's header.
const elfHeadLen = 20

// elfHead is the start of the ELF file path, or nil.
func elfHead(path string) []byte {
	f, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer f.Close()
	head := make([]byte, elfHeadLen)
	if _, err := io.ReadFull(f, head); err != nil || string(head[:4]) != "\x7fELF" {
		return nil
	}
	return head
}

// ownELF is the start of witr's own program, which runs on this machine.
var ownELF = sync.OnceValue(func() []byte { return elfHead("/proc/self/exe") })

// sameMachine reports whether two ELF files are for the same machine: their
// class (32 or 64 bits), byte order and e_machine agree.
func sameMachine(a, b []byte) bool {
	return a[4] == b[4] && a[5] == b[5] && a[18] == b[18] && a[19] == b[19]
}

// isExecutable reports whether word is the absolute path of an executable
// regular file, which a wrapper given it may start. The stat takes what the
// kernel holds and mounts nothing, so a data folder on a dead network mount
// can't block it.
func isExecutable(word string) bool {
	if !path.IsAbs(word) {
		return false
	}
	var stx unix.Statx_t
	err := unix.Statx(unix.AT_FDCWD, word, unix.AT_STATX_DONT_SYNC|unix.AT_NO_AUTOMOUNT, unix.STATX_TYPE|unix.STATX_MODE, &stx)
	return err == nil && stx.Mode&unix.S_IFMT == unix.S_IFREG && stx.Mode&0o111 != 0
}

// execStart reads a service's ExecStart property (a(sasbttttuii): path,
// argv, ignore errors, start and exit times, pid, exit code and status) as
// its first command and the process that command started.
func execStart(svc map[string]interface{}) *execRun {
	cmds, _ := svc["ExecStart"].([][]interface{})
	if len(cmds) == 0 || len(cmds[0]) < 8 {
		return nil
	}
	c := cmds[0]
	path, _ := c[0].(string)
	argv, _ := c[1].([]string)
	exited, _ := c[5].(uint64)
	pid, _ := c[7].(uint32)
	if path == "" {
		return nil
	}
	return &execRun{path: path, argv: argv, pid: pid, running: exited == 0}
}

// readUnit reads what enrichFromSystemd shows of a unit.
func readUnit(unitName string, manager int) unitInfo {
	unit := model.Source{Details: map[string]string{}}
	var exec *execRun
	mainPID, logNamespace := 0, ""

	ctx, cancel := context.WithTimeout(context.Background(), dbusTimeout)
	defer cancel()

	conn, release := systemdConn(ctx, manager)
	if conn == nil {
		return unitInfo{src: unit} // no usable bus — keep the cgroup-derived unit name only
	}
	defer release()

	var triggeredBy []string
	if props, err := conn.GetUnitPropertiesContext(ctx, unitName); err == nil {
		applyUnitProperties(&unit, unitName, props)
		triggeredBy, _ = props["TriggeredBy"].([]string)
	}

	if strings.HasSuffix(unitName, ".service") {
		if svc, err := conn.GetUnitTypePropertiesContext(ctx, unitName, "Service"); err == nil {
			unit.Details["NRestarts"] = restartCount(svc)
			if policy := stringProp(svc, "Restart"); policy != "" {
				unit.Details["Restart"] = policy
			}
			exec = execStart(svc)
			mainPID = int(uint32Prop(svc, "MainPID"))
			unit.StdoutTo, unit.StderrTo = stringProp(svc, "StandardOutput"), stringProp(svc, "StandardError")
			logNamespace = stringProp(svc, "LogNamespace")
		}
		if sched := timerSchedules(ctx, conn, triggeredBy); sched != "" {
			unit.Details["schedule"] = sched
		}
	}
	return unitInfo{src: unit, exec: exec, mainPID: mainPID, logNamespace: logNamespace}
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

// timerSchedules is the schedule of the timers that start a service: the
// active ones among its TriggeredBy (a timer's Unit= may name any service,
// and a stopped one starts nothing), each named when there are several.
func timerSchedules(ctx context.Context, conn *sd.Conn, triggeredBy []string) string {
	var schedules []string
	var timers []string
	for _, u := range triggeredBy {
		if !strings.HasSuffix(u, ".timer") {
			continue
		}
		state, err := conn.GetUnitPropertyContext(ctx, u, "ActiveState")
		if err != nil || state.Value.Value() != "active" {
			continue
		}
		tp, err := conn.GetUnitTypePropertiesContext(ctx, u, "Timer")
		if err != nil {
			continue
		}
		if sched := timerSchedule(tp, time.Now(), monotonicNow()); sched != "" {
			schedules = append(schedules, sched)
			timers = append(timers, u)
		}
	}
	if len(schedules) > 1 {
		for i := range schedules {
			schedules[i] = timers[i] + ": " + schedules[i]
		}
	}
	return strings.Join(schedules, "; ")
}

// timerSchedule is a timer's settings in systemd's own words (OnBootSec=15min,
// OnCalendar=*-*-* 06:00:00), with when it last started its unit and when it
// next will. now and mono are the time and CLOCK_MONOTONIC's reading, which
// a monotonic timer's next elapse counts on.
func timerSchedule(tp map[string]interface{}, now time.Time, mono time.Duration) string {
	specs := timerSpecs(tp)
	if len(specs) == 0 {
		return ""
	}
	parts := []string{strings.Join(specs, "; ")}
	if last := usecToTime(uint64Prop(tp, "LastTriggerUSec")); !last.IsZero() {
		parts = append(parts, "last: "+formatRelativeTime(last, now))
	}
	if next := nextElapse(tp, now, mono); !next.IsZero() {
		parts = append(parts, "next: "+formatRelativeTime(next, now))
	}
	return strings.Join(parts, ", ")
}

// timerSpecs are a timer's settings as its unit file writes them. D-Bus
// gives TimersMonotonic as (base, usec, next), base being the setting with
// USec for Sec (OnUnitActiveUSec), and TimersCalendar as (base, spec, next),
// each list last setting first.
func timerSpecs(tp map[string]interface{}) []string {
	var specs []string
	for _, e := range slices.Backward(timerEntries(tp["TimersMonotonic"])) {
		if len(e) < 2 {
			continue
		}
		base, _ := e[0].(string)
		usec, ok := e[1].(uint64)
		if name, cut := strings.CutSuffix(base, "USec"); cut && ok {
			span := "infinity"
			if usec != math.MaxUint64 {
				span = timeSpan(time.Duration(usec) * time.Microsecond)
			}
			specs = append(specs, name+"Sec="+span)
		}
	}
	for _, e := range slices.Backward(timerEntries(tp["TimersCalendar"])) {
		if len(e) < 2 {
			continue
		}
		base, _ := e[0].(string)
		if spec, ok := e[1].(string); ok && base != "" && spec != "" {
			specs = append(specs, base+"="+spec)
		}
	}
	return specs
}

// nextElapse is when a timer next starts its unit: the sooner of its next
// calendar time and its next monotonic one, which counts on CLOCK_MONOTONIC
// (mono now), as systemctl list-timers reads it.
func nextElapse(tp map[string]interface{}, now time.Time, mono time.Duration) time.Time {
	next := usecToTime(uint64Prop(tp, "NextElapseUSecRealtime"))
	if m := uint64Prop(tp, "NextElapseUSecMonotonic"); m != 0 && m != math.MaxUint64 && mono > 0 {
		at := now.Add(time.Duration(m)*time.Microsecond - mono)
		if next.IsZero() || at.Before(next) {
			next = at
		}
	}
	return next
}

// monotonicNow is CLOCK_MONOTONIC's reading, 0 when it can't be read.
func monotonicNow() time.Duration {
	var ts unix.Timespec
	if unix.ClockGettime(unix.CLOCK_MONOTONIC, &ts) != nil {
		return 0
	}
	return time.Duration(ts.Nano())
}

// timerEntries normalizes a TimersCalendar/TimersMonotonic D-Bus value into a
// slice of struct fields, tolerating any decoding shape it can't read.
func timerEntries(v interface{}) [][]interface{} {
	entries, _ := v.([][]interface{})
	return entries
}

// timeSpan writes d as systemd writes a time span (systemctl show, and the
// units a unit file takes): every unit from years down to microseconds, so
// the value is exact, e.g. "1d 2h 30min", "1w", "1s 500ms".
func timeSpan(d time.Duration) string {
	if d <= 0 {
		return "0"
	}
	units := []struct {
		name string
		size time.Duration
	}{
		{"y", 31557600 * time.Second}, {"month", 2629800 * time.Second}, {"w", 7 * 24 * time.Hour},
		{"d", 24 * time.Hour}, {"h", time.Hour}, {"min", time.Minute}, {"s", time.Second},
		{"ms", time.Millisecond}, {"us", time.Microsecond},
	}
	var parts []string
	for _, u := range units {
		if n := d / u.size; n > 0 {
			parts = append(parts, strconv.FormatInt(int64(n), 10)+u.name)
			d -= n * u.size
		}
	}
	return strings.Join(parts, " ")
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
func formatRelativeTime(t, now time.Time) string {
	d := now.Sub(t)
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

// processUnits are the unit types whose cgroup holds the processes they run:
// a mount's helper (snapfuse, sshfs from fstab) runs in its .mount, swapon in
// its .swap, a socket's ExecStartPre in its .socket.
var processUnits = []string{".service", ".scope", ".mount", ".swap", ".socket"}

// unitFromCgroup returns the nearest unit a process's cgroup places it in,
// and the uid of the user manager running it (-1 for the system's).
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
				if slices.ContainsFunc(processUnits, func(suffix string) bool { return strings.HasSuffix(part, suffix) }) {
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
