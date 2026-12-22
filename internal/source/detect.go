package source

import (
	"fmt"
	"path"
	"path/filepath"
	"runtime"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/pranshuparmar/witr/pkg/model"
)

var suspiciousDirs = map[string]bool{"/": true, "/tmp": true, "/var/tmp": true}

// serviceManagers start jobs in "/" unless told otherwise (systemd's,
// launchd's and supervisord's default working directory), as daemons chdir
// to it by convention, so "/" is no warning sign for what they run.
var serviceManagers = map[model.SourceType]bool{
	model.SourceSystemd: true, model.SourceLaunchd: true, model.SourceBsdRc: true,
	model.SourceInit: true, model.SourceWindowsService: true, model.SourceSupervisor: true,
}

// programDirs is systemd's default PATH, where a unit finds a program named
// without its folder (env node).
var programDirs = []string{"/usr/local/sbin", "/usr/local/bin", "/usr/sbin", "/usr/bin", "/sbin", "/bin"}

// maxProgramWords bounds how many words of a command line namesProgram reads.
const maxProgramWords = 100

// namesProgram reports whether a word of the command line cmd (its program
// and arguments, and the words in each, as a shell's -c script has them)
// names the executable exe: by its file name, or as a path or command name
// that leads to that file.
func namesProgram(cmd []string, exe string) bool {
	name, words := path.Base(exe), 0
	// Nix's binary wrappers exec the program they wrap, .<name>-wrapped,
	// as their own process.
	if n, ok := strings.CutPrefix(name, "."); ok {
		if n, ok := strings.CutSuffix(n, "-wrapped"); ok && n != "" {
			name = n
		}
	}
	for _, arg := range cmd {
		for _, word := range strings.Fields(arg) {
			if words++; words > maxProgramWords {
				return false
			}
			word = strings.Trim(word, `'"`)
			if word != "" && (path.Base(word) == name || leadsTo(word, exe)) {
				return true
			}
		}
	}
	return false
}

// leadsTo reports whether word, an absolute path or a command name found in
// programDirs, is the file exe once links are followed. A variable for tests.
var leadsTo = func(word, exe string) bool {
	var paths []string
	switch {
	case strings.HasPrefix(word, "/"):
		paths = []string{word}
	case !strings.Contains(word, "/"):
		for _, dir := range programDirs {
			paths = append(paths, dir+"/"+word)
		}
	}
	for _, p := range paths {
		if real, err := filepath.EvalSymlinks(p); err == nil && real == exe {
			return true
		}
	}
	return false
}

// isDaemon8 reports whether p is FreeBSD's daemon(8).
func isDaemon8(p model.Process) bool {
	return p.Command == "daemon" && (p.Exe == "" || p.Exe == "/usr/sbin/daemon")
}

// suspiciousWorkingDir reports whether dir is a working directory to warn
// about for a process started by st. macOS's /tmp and /var/tmp are links to
// /private/tmp and /private/var/tmp, which is what a process there reports.
func suspiciousWorkingDir(dir string, st model.SourceType) bool {
	dir = strings.TrimPrefix(dir, "/private")
	if dir == "" {
		return false
	}
	return suspiciousDirs[dir] && (dir != "/" || !serviceManagers[st])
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
	case src.Type == model.SourceInit:
		// Without a richer service manager, daemons are routinely adopted by
		// init, so keep init as the source but say it only adopted the process.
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

// orphanDescription explains an unknown source whose chain was cut where the
// process that started the target exited, or one of its ancestors: then it
// names that ancestor. With nothing above the cut (Windows doesn't reparent
// orphans), nothing adopted it either.
func orphanDescription(ancestry []model.Process, cut int) string {
	own := cut == len(ancestry)-1
	name := procName(ancestry[cut])
	switch {
	case cut > 0 && own:
		return orphanedDescription
	case cut > 0:
		return fmt.Sprintf("The process that started %s has exited; what remains above %s only adopted it", name, ancestry[cut].Command)
	case ancestry[0].PPID > 0 && own:
		return fmt.Sprintf("The process that started it (pid %d) has exited", ancestry[0].PPID)
	case ancestry[0].PPID > 0:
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

// parentExitedAt returns the index of the last process in the chain whose
// parent has exited, or -1 when the chain is intact.
func parentExitedAt(ancestry []model.Process) int {
	for i := len(ancestry) - 1; i >= 0; i-- {
		if ancestry[i].ParentExited {
			return i
		}
	}
	return -1
}

// RootWarning is the warning for a process running as root.
const RootWarning = "Process is running as root"

// AllInterfacesWarning is the warning for a socket listening on every
// interface.
const AllInterfacesWarning = "Process is listening on all interfaces"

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

// Warnings lists what is worth a look about the last process of p, started
// by a source of type srcType, or by the one Detect finds when none is given.
func Warnings(p []model.Process, restartCount int, srcType ...model.SourceType) []string {
	if len(p) == 0 {
		return nil
	}
	var src model.Source
	if len(srcType) > 0 {
		src.Type = srcType[0]
	} else {
		src = Detect(p)
	}
	return WarningsFor(p, restartCount, src)
}

// WarningsFor is Warnings for the source detected for p, which also says
// what a service manager started the process as (Source.Starts).
func WarningsFor(p []model.Process, restartCount int, src model.Source) []string {
	if len(p) == 0 {
		return nil
	}

	var w []string
	st := src.Type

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
		if runtime.GOOS == "windows" {
			w = append(w, "Process is suspended (all its threads are paused)")
		} else {
			w = append(w, "Process is stopped (T state)")
		}
	case "high-cpu":
		// Its CPU time since it started, not what it uses now.
		w = append(w, "Process has used over 2h of CPU time")
	case "high-mem":
		w = append(w, "Process is using high memory (>1GB RSS)")
	}

	if IsPublicBind(last.Sockets) {
		// All interfaces, not public: on a machine with only private
		// addresses, binding them all exposes nothing to the internet.
		w = append(w, AllInterfacesWarning)
	}

	if last.User == "root" {
		w = append(w, RootWarning)
	} else if len(last.Capabilities) > 0 {
		var dangerous []string
		for _, cap := range last.Capabilities {
			if isDangerousCapability(cap) {
				dangerous = append(dangerous, cap)
			}
		}
		if len(dangerous) > 0 {
			w = append(w, "Process has dangerous capabilities: "+strings.Join(dangerous, ", "))
		}
	}

	if Untraced(st) {
		if cut := parentExitedAt(p); cut >= 0 {
			w = append(w, orphanWarning(p, cut))
		} else {
			w = append(w, "No known supervisor or service manager detected")
		}
	}

	// Warn if process is very old (>90 days). A zero start time means we
	// couldn't read it (e.g. protected Windows processes), not that the process
	// is ancient — skip the warning rather than emit a false positive.
	if !last.StartedAt.IsZero() && time.Since(last.StartedAt).Hours() > 90*24 {
		w = append(w, "Process has been running for over 90 days")
	}

	// A container's working directory is a path inside the container's own
	// filesystem (usually "/"), so this host-path check doesn't apply.
	if suspiciousWorkingDir(last.WorkingDir, st) && last.ContainerID == "" {
		w = append(w, "Process is running from a suspicious working directory: "+last.WorkingDir)
	}
	// The same holds for its executable's path.
	if inTempDir(last.Exe) && last.ContainerID == "" {
		w = append(w, "Process is running an executable from a temporary directory: "+last.Exe)
	}

	// Warn only when the runtime confirms no healthcheck is configured. Unknown
	// ("") — snap/flatpak, unprobed runtimes, non-Linux — does not warn.
	if last.ContainerHealthcheck == "absent" {
		w = append(w, "Container has no healthcheck configured")
	}

	// Warn when the process a systemd unit started runs a program the unit's
	// command line doesn't name. A service's name often differs from its
	// program's (agetty in serial-getty@ttyS0, master in postfix@-, node in
	// an app's unit), so names aren't compared; nor is anything when the unit
	// runs a script, or forks its daemon, whose program it can't name.
	if st == model.SourceSystemd && len(src.Starts) > 0 && last.Exe != "" && !namesProgram(src.Starts, last.Exe) {
		w = append(w, fmt.Sprintf("Service runs a program its unit doesn't start: %s, not %s", last.Exe, src.Starts[0]))
	}

	// Warn if binary is deleted
	if last.ExeDeleted {
		w = append(w, "Process is running from a deleted binary (potential library injection or pending update)")
	}

	// Include warnings based on suspicious env variables
	w = append(w, envSuspiciousWarnings(last.Env)...)

	return w
}
