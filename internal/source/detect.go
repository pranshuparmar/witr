package source

import (
	"fmt"
	"runtime"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/pranshuparmar/witr/pkg/model"
)

var unusualDirs = map[string]bool{"/": true, "/tmp": true, "/var/tmp": true}

// serviceManagers start jobs in "/" unless told otherwise (systemd's,
// launchd's and supervisord's default working directory), as daemons chdir
// to it by convention, so "/" is no warning sign for what they run.
var serviceManagers = map[model.SourceType]bool{
	model.SourceSystemd: true, model.SourceLaunchd: true, model.SourceBsdRc: true,
	model.SourceInit: true, model.SourceWindowsService: true, model.SourceSupervisor: true,
}

// isDaemon8 reports whether p is FreeBSD's daemon(8).
func isDaemon8(p model.Process) bool {
	return p.Command == "daemon" && (p.Exe == "" || p.Exe == "/usr/sbin/daemon")
}

// unusualWorkingDir reports whether dir is a working directory worth a note
// for a process started by st. macOS's /tmp and /var/tmp are links to
// /private/tmp and /private/var/tmp, which is what a process there reports.
func unusualWorkingDir(dir string, st model.SourceType) bool {
	dir = strings.TrimPrefix(dir, "/private")
	if dir == "" {
		return false
	}
	return unusualDirs[dir] && (dir != "/" || !serviceManagers[st])
}

// tempDirs are folders anyone can write to and that don't last, so software
// that's installed doesn't run from them.
var tempDirs = []string{"/tmp/", "/var/tmp/", "/dev/shm/"}

// inTempDir reports whether exe lives in a temporary folder: macOS's shared
// ones are under /private, and each user's is /var/folders/xx/yyyy/T. An
// AppImage's program runs from the image's mount under /tmp/.mount_*, which
// is how those apps ship, so it doesn't count; a plain folder with that name
// does. Likewise an app opened from Downloads, which Gatekeeper's App
// Translocation runs from a read-only mount at T/AppTranslocation/<UUID>.
func inTempDir(exe string) bool {
	exe = strings.TrimPrefix(exe, "/private")
	if rest, ok := strings.CutPrefix(exe, "/tmp/.mount_"); ok {
		name, _, _ := strings.Cut(rest, "/")
		if isMountPoint("/tmp/.mount_" + name) {
			return false
		}
	}
	for _, dir := range tempDirs {
		if strings.HasPrefix(exe, dir) {
			return true
		}
	}
	// /var/folders/<2>/<random>/T/...
	if rest, ok := strings.CutPrefix(exe, "/var/folders/"); ok {
		if parts := strings.SplitN(rest, "/", 4); len(parts) == 4 && parts[2] == "T" {
			return !translocated("/private/var/folders/"+parts[0]+"/"+parts[1]+"/T", parts[3])
		}
	}
	return false
}

// translocated reports whether rest, a path in the temporary folder tmp, is
// in an app Gatekeeper translocated: AppTranslocation/<UUID>/d/<App>.app,
// with a mount at <UUID> (or its d folder); a plain folder so named doesn't
// count.
func translocated(tmp, rest string) bool {
	inner, ok := strings.CutPrefix(rest, "AppTranslocation/")
	if !ok {
		return false
	}
	id, _, _ := strings.Cut(inner, "/")
	if id == "" {
		return false
	}
	dir := tmp + "/AppTranslocation/" + id
	return isMountPoint(dir) || isMountPoint(dir+"/d")
}

var dangerousCapabilities = map[string]bool{
	"CAP_SYS_ADMIN":       true,
	"CAP_SYS_PTRACE":      true,
	"CAP_NET_RAW":         true,
	"CAP_DAC_OVERRIDE":    true,
	"CAP_DAC_READ_SEARCH": true,
	"CAP_FOWNER":          true,
	"CAP_SYS_MODULE":      true,
	"CAP_SYS_RAWIO":       true,
}

func isDangerousCapability(cap string) bool {
	return dangerousCapabilities[cap]
}

type envSuspiciousRule struct {
	pattern     string
	match       func(key, pattern string) bool
	warning     string
	includeKeys bool
	// goos lists the systems whose dynamic loader reads the variable; it's
	// inert, and not worth a warning, anywhere else.
	goos []string
}

// envGOOS is the system whose loader rules apply. A variable for tests.
var envGOOS = runtime.GOOS

var (
	envVarRules = []envSuspiciousRule{
		{
			pattern: "LD_PRELOAD",
			match:   func(key, pattern string) bool { return key == pattern },
			warning: "Process sets LD_PRELOAD (potential library injection)",
			goos:    []string{"linux", "freebsd"},
		},

		{
			pattern:     "DYLD_",
			match:       strings.HasPrefix,
			warning:     "Process sets DYLD_* variables (potential library injection)",
			includeKeys: true,
			goos:        []string{"darwin"},
		},
	}
)

const (
	// orphanedDescription explains an unknown source whose chain was cut
	// where the process that started the target exited.
	orphanedDescription = "The process that started it has exited; what remains above it only adopted it"
	// adoptedByInitDescription qualifies an init source for such a chain.
	adoptedByInitDescription = "Adopted by init after the process that started it exited"
)

func Detect(ancestry []model.Process) model.Source {
	return forOrphan(detect(ancestry), ancestry)
}

// forOrphan adjusts src when the chain was cut where the process that started
// the target exited, so the source doesn't credit what merely adopted it.
func forOrphan(src model.Source, ancestry []model.Process) model.Source {
	cut := parentExitedAt(ancestry)
	switch {
	case cut < 0:
		return src
	case (src.Type == model.SourceInit || initSupervisor(src, ancestry)) && ancestry[cut].LeftWorkers == 0:
		// Without a richer service manager, daemons are routinely adopted by
		// init, so keep init as the source but say it only adopted the process.
		// Not for the workers a killed server left: those are no daemons.
		src.Description = adoptedByInitDescription
		if cut < len(ancestry)-1 {
			src.Description = fmt.Sprintf("%s was adopted by init after the process that started it exited", procName(ancestry[cut]))
		}
		return src
	case !explainsOrphan(src, ancestry[cut:]):
		return model.Source{Type: model.SourceUnknown, Description: orphanDescription(ancestry, cut)}
	}
	return src
}

// initSupervisor reports whether src names a PID 1 that detectSupervisor
// knows (tini, docker-init, runit) and nothing below it: it adopted the
// process as any init does. A job manager as PID 1 (supervisord) isn't one,
// since what it starts, it keeps track of.
func initSupervisor(src model.Source, ancestry []model.Process) bool {
	return src.Type == model.SourceSupervisor && ancestry[0].PID == 1 &&
		detectJobManager(ancestry) == nil && detectSupervisor(ancestry[1:]) == nil
}

// orphanDescription explains an unknown source whose chain was cut where the
// process that started the target exited, or one of its ancestors: then it
// names that ancestor. With nothing above the cut (Windows doesn't reparent
// orphans), nothing adopted it either, or a PID 1 that witr can't read did.
func orphanDescription(ancestry []model.Process, cut int) string {
	own := cut == len(ancestry)-1
	name := procName(ancestry[cut])
	switch {
	case cut > 0 && own:
		return orphanedDescription
	case cut > 0:
		return fmt.Sprintf("The process that started %s has exited; what remains above %s only adopted it", name, ancestry[cut].Command)
	case ancestry[0].PPID > 1 && own:
		return fmt.Sprintf("The process that started it (pid %d) has exited", ancestry[0].PPID)
	case ancestry[0].PPID > 1:
		return fmt.Sprintf("The process (pid %d) that started %s has exited", ancestry[0].PPID, name)
	case own:
		return "The process that started it has exited"
	}
	return fmt.Sprintf("The process that started %s has exited", name)
}

// orphanWarning says the chain is cut where the process that started the
// target exited, or names the ancestor whose starter exited.
func orphanWarning(ancestry []model.Process, cut int) string {
	if cut == len(ancestry)-1 {
		return "Original parent process has exited, so what started this process can't be traced"
	}
	return fmt.Sprintf("The process that started %s has exited, so what started this process can't be traced", procName(ancestry[cut]))
}

// procName names p as the ancestry does: "relay (pid 100)".
func procName(p model.Process) string {
	return fmt.Sprintf("%s (pid %d)", p.Command, p.PID)
}

// parentExitedAt returns the index of the last process in the chain that what
// is above it only adopted, its parent having exited, or -1 when everything
// above the target led to it.
func parentExitedAt(ancestry []model.Process) int {
	for i := len(ancestry) - 1; i >= 0; i-- {
		if ancestry[i].Orphaned() {
			return i
		}
	}
	return -1
}

// AllInterfacesNote is the note for a socket listening on every interface.
// All interfaces, not public: on a machine with only private addresses,
// binding them all exposes nothing to the internet.
const AllInterfacesNote = "listening on all interfaces"

// Untraced reports whether a source of type st leaves what started the
// process unknown. On Windows too: the session processes, whose launchers
// exit by design, are init's, so an unknown source there is a real cut.
func Untraced(st model.SourceType) bool {
	return st == model.SourceUnknown
}

// explainsOrphan reports whether src still names a real cause once the chain
// is cut at an exited parent, since everything above the cut merely adopted
// the process. Sources read from the process itself (its container, systemd
// service, launchd job or rc service) still hold; sources found from its
// ancestors only hold when found below the cut, the part of the chain that
// actually started it.
func explainsOrphan(src model.Source, below []model.Process) bool {
	switch src.Type {
	case model.SourceContainer:
		return true
	case model.SourceSystemd:
		// A service, login session or app launch scope says where the process
		// came from. init.scope (systemd itself, and every process under
		// WSL) and the user manager only say what adopted it.
		return src.Name != "" && src.Name != "init.scope" && !strings.HasPrefix(src.Name, "user@")
	case model.SourceLaunchd:
		return src.Name != "launchd"
	case model.SourceBsdRc:
		return src.Details["service"] != "" || src.UnitFile != ""
	case model.SourceShell:
		return detectShell(below) != nil
	case model.SourceSSH:
		return detectSSH(below) != nil
	case model.SourceSupervisor:
		return detectJobManager(below) != nil || detectSupervisor(below) != nil
	case model.SourceCron:
		return detectJobManager(below) != nil || detectCron(below) != nil
	case model.SourceWindowsService:
		return detectWindowsService(below) != nil
	}
	return false
}

func detect(ancestry []model.Process) model.Source {
	// A cron daemon or process manager above the target says more than the
	// session, shell or init system that runs it, so it comes right after
	// containers. The generic supervisor check stays behind the init systems
	// and Windows' service manager to avoid false positives, and so that a
	// manager they run (nssm as a Windows service) is credited to them.
	if src := detectContainer(ancestry); src != nil {
		return *src
	}
	if src := detectJobManager(ancestry); src != nil {
		return *src
	}
	if src := detectSSH(ancestry); src != nil {
		return *src
	}
	if src := detectShell(ancestry); src != nil {
		return *src
	}
	if src := detectSystemd(ancestry); src != nil {
		return *src
	}
	if src := detectLaunchd(ancestry); src != nil {
		return *src
	}
	if src := detectBsdRc(ancestry); src != nil {
		return *src
	}
	if src := detectWindowsService(ancestry); src != nil {
		return *src
	}
	if src := detectSupervisor(ancestry); src != nil {
		return *src
	}
	if src := detectCron(ancestry); src != nil {
		return *src
	}
	if src := detectInit(ancestry); src != nil {
		return *src
	}

	return model.Source{
		Type: model.SourceUnknown,
	}
}

// env suspicious warnings returns warnings for known env based library injection patterns
func envSuspiciousWarnings(env []string) []string {
	matched := make([]bool, len(envVarRules))
	matchedKeys := make([]map[string]struct{}, len(envVarRules))

	// init per rule key capture only for rules that include keys
	for i, rule := range envVarRules {
		if rule.includeKeys {
			matchedKeys[i] = map[string]struct{}{}
		}
	}

	// scan env entries and record which rules match
	for _, entry := range env {
		key, value, ok := strings.Cut(entry, "=")
		if !ok || value == "" {
			continue
		}

		// check this key against each configured rule
		for i, rule := range envVarRules {
			if !slices.Contains(rule.goos, envGOOS) || !rule.match(key, rule.pattern) {
				continue
			}
			matched[i] = true
			if rule.includeKeys {
				matchedKeys[i][key] = struct{}{}
			}
		}
	}

	var warnings []string

	// emit warnings in the same order as envVarRules
	for i, rule := range envVarRules {
		if !matched[i] {
			continue
		}
		if !rule.includeKeys {
			warnings = append(warnings, rule.warning)
			continue
		}

		keys := make([]string, 0, len(matchedKeys[i]))
		// collect all matched keys for this rule
		for key := range matchedKeys[i] {
			keys = append(keys, key)
		}
		sort.Strings(keys)
		warnings = append(warnings, rule.warning+": "+strings.Join(keys, ", "))
	}

	return warnings
}

// Warnings lists what looks wrong with the last process of p, started by a
// source of type srcType, or by the one Detect finds when none is given. What
// is true of many healthy processes (running as root, a public port) is in
// Notes instead: a warning makes witr exit 1.
func Warnings(p []model.Process, restartCount int, srcType ...model.SourceType) []string {
	if len(p) == 0 {
		return nil
	}
	var st model.SourceType
	if len(srcType) > 0 {
		st = srcType[0]
	} else {
		st = Detect(p).Type
	}

	var w []string
	last := p[len(p)-1]

	// Warn on a service or container that has restarted many times.
	// restartCount is the real count from the service manager (e.g. systemd
	// NRestarts) or the container runtime, or 0 when unknown.
	if restartCount > 5 {
		what := "Service"
		if st == model.SourceContainer {
			what = "Container"
		}
		w = append(w, fmt.Sprintf("%s has restarted %d times", what, restartCount))
	}

	// Health warnings
	switch last.Health {
	case "zombie":
		w = append(w, "Process is a zombie (defunct)")
	case "stopped":
		// Windows suspends its own background apps, so there it's a note.
		if runtime.GOOS != "windows" {
			w = append(w, "Process is stopped (T state)")
		}
	}

	if Untraced(st) {
		if cut := parentExitedAt(p); cut >= 0 {
			w = append(w, orphanWarning(p, cut))
		} else {
			w = append(w, "No known supervisor or service manager detected")
		}
	} else if last.LeftWorkers > 0 {
		// The source still says where the server came from (its service or
		// container), but the server itself is gone.
		w = append(w, fmt.Sprintf("Original parent process has exited, leaving this process and %d more that share its socket", last.LeftWorkers))
	}

	// Installed software doesn't run from a temporary folder. A container's
	// path is inside its own filesystem, so the check doesn't apply there.
	if inTempDir(last.Exe) && last.ContainerID == "" {
		w = append(w, "Process is running an executable from a temporary directory: "+last.Exe)
	}

	// Warn if binary is deleted
	if last.ExeDeleted {
		w = append(w, "Process is running from a deleted binary (potential library injection or pending update)")
	}

	// Include warnings based on suspicious env variables
	w = append(w, envSuspiciousWarnings(last.Env)...)

	return w
}

// Notes lists facts about the last process of p, started by a source of type
// srcType, that are worth knowing and normal for many processes, as short
// phrases for one line.
func Notes(p []model.Process, srcType model.SourceType) []string {
	if len(p) == 0 {
		return nil
	}
	last := p[len(p)-1]
	var n []string

	if last.User == "root" {
		n = append(n, "running as root")
	} else {
		var elevated []string
		for _, cap := range last.Capabilities {
			if isDangerousCapability(cap) {
				elevated = append(elevated, cap)
			}
		}
		if len(elevated) > 0 {
			n = append(n, "elevated capabilities ("+strings.Join(elevated, ", ")+")")
		}
	}

	if IsPublicBind(last.Sockets) {
		n = append(n, AllInterfacesNote)
	}

	// A container's working directory is a path inside the container's own
	// filesystem (usually "/"), so this host-path check doesn't apply. sshd's
	// own processes for a session stay in "/", as the daemon does; only what
	// the login starts moves to the user's folder.
	if unusualWorkingDir(last.WorkingDir, srcType) && last.ContainerID == "" &&
		(last.WorkingDir != "/" || !isSSHDaemon(last.Command)) {
		n = append(n, "working directory "+last.WorkingDir)
	}

	switch last.Health {
	case "stopped":
		if runtime.GOOS == "windows" {
			n = append(n, "suspended (all its threads are paused)")
		}
	case "high-cpu":
		// Its CPU time since it started, not what it uses now.
		n = append(n, "over 2h of CPU time used")
	case "high-mem":
		n = append(n, "over 1 GB of memory in use")
	}

	// A zero start time means we couldn't read it (e.g. protected Windows
	// processes), not that the process is ancient.
	if !last.StartedAt.IsZero() && time.Since(last.StartedAt).Hours() > 90*24 {
		n = append(n, "running for over 90 days")
	}

	// Only when the runtime confirms no healthcheck is configured. Unknown
	// ("") covers snap/flatpak, unprobed runtimes and non-Linux.
	if last.ContainerHealthcheck == "absent" {
		n = append(n, noHealthcheckNote)
	}
	return n
}

const noHealthcheckNote = "no container healthcheck"
