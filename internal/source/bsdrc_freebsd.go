//go:build freebsd

package source

import (
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/pranshuparmar/witr/internal/batch"
	"github.com/pranshuparmar/witr/internal/proc"
	"github.com/pranshuparmar/witr/pkg/model"
)

var (
	etcShells batch.Cached[map[string]bool]
	// rcPidfileDisowns and rcServiceOf are proc.RcPidfileDisowns and
	// proc.RcServiceOf; variables for tests.
	rcPidfileDisowns = proc.RcPidfileDisowns
	rcServiceOf      = proc.RcServiceOf
)

// loadShellsFromEtc reads /etc/shells and returns a map of valid shells
func loadShellsFromEtc() map[string]bool {
	shells := make(map[string]bool)

	// Fallback list in case /etc/shells is not readable
	fallback := []string{"sh", "bash", "zsh", "csh", "tcsh", "ksh", "fish", "dash"}
	for _, s := range fallback {
		shells[s] = true
	}

	data, err := os.ReadFile("/etc/shells")
	if err != nil {
		return shells
	}

	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		shellName := filepath.Base(line)
		shells[shellName] = true
	}

	return shells
}

func getShells() map[string]bool {
	return etcShells.Get(10*time.Second, loadShellsFromEtc)
}

// detectBsdRc credits the process to an rc.d service. Its source names no
// logs: services log through syslog to a file of its configuration's
// (postfix to maillog, dnsmasq to daemon.log) or to their own, rarely to
// /var/log/messages; the Logs line names the file their stdout or stderr
// writes to, when one does (OutputLogs).
func detectBsdRc(ancestry []model.Process) *model.Source {
	// Priority 1: Check for explicit service detection via /var/run/*.pid
	for _, p := range ancestry {
		if p.Service != "" {
			src := &model.Source{
				Type: model.SourceBsdRc,
				Name: p.Service,
				Details: map[string]string{
					"service": p.Service,
				},
			}

			if path := resolveRcScript(p.Service); path != "" {
				src.UnitFile = path
				src.Description = readRcDescription(path)
			}

			return src
		}
	}

	// Priority 2: a direct child of init with no shell above the target, whose
	// name is an rc.d script's, or whose program only one rc.d script starts,
	// unless the service's pidfile says it isn't its process (a server started
	// by hand under the service's name). What it started (nginx's workers,
	// inetd's programs) is the service's too, as with a pidfile. Anything else
	// adopted by init (a nohup'd job, a daemon whose starter exited) is left
	// to detectInit: without a script there's no service to name. In a jail,
	// which hides init, the chain starts at init's child.
	ancestry = withInit(ancestry)
	if len(ancestry) >= 2 {
		shells := getShells()
		for _, p := range ancestry[:len(ancestry)-1] {
			if shells[filepath.Base(p.Command)] {
				return nil
			}
		}

		if top := ancestry[1]; top.PPID == 1 {
			path := resolveRcScript(top.Command)
			if path == "" && !startsAnything(top.Command) {
				path = resolveRcScript(rcServiceOf(top.Exe))
			}
			if path != "" && !rcPidfileDisowns(filepath.Base(path), top.PID) {
				return &model.Source{
					Type:        model.SourceBsdRc,
					Name:        filepath.Base(path),
					UnitFile:    path,
					Description: readRcDescription(path),
				}
			}
		}
	}

	return nil
}

// startsAnything reports whether a program runs whatever it's told to, so
// that an rc.d script starting it doesn't make it that service's: daemon(8),
// a shell, a language's runtime.
func startsAnything(command string) bool {
	name := toolName(command)
	return name == "daemon" || name == "env" || name == "su" || isRuntime(name) || isShell(name) || getShells()[name]
}

func readRcDescription(path string) string {
	if path == "" {
		return ""
	}
	f, err := os.Open(path)
	if err != nil {
		return ""
	}
	defer f.Close()

	// Simple heuristic: look for "# description:" or similar
	buf := make([]byte, 2048)
	n, err := f.Read(buf)
	if err != nil && n == 0 {
		return ""
	}
	content := string(buf[:n])
	lines := strings.Split(content, "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		lower := strings.ToLower(line)
		if strings.HasPrefix(lower, "# description:") {
			return strings.TrimSpace(line[14:]) // len("# description:") is 14
		}
		if strings.HasPrefix(lower, "# desc:") {
			return strings.TrimSpace(line[7:])
		}
	}
	return ""
}

// rcDirs are where the base system and ports keep rc.d scripts.
var rcDirs = []string{"/etc/rc.d", "/usr/local/etc/rc.d"}

// resolveRcScript returns the rc.d script for serviceName, or "". Script
// names are shell variable names (${name}_enable), so a program named with
// "-" runs from a script named with "_" (local-unbound from local_unbound,
// php-fpm from php_fpm).
func resolveRcScript(serviceName string) string {
	if serviceName == "" || strings.ContainsAny(serviceName, "/\x00") {
		return ""
	}
	names := []string{serviceName}
	if u := strings.ReplaceAll(serviceName, "-", "_"); u != serviceName {
		names = append(names, u)
	}
	for _, n := range names {
		for _, dir := range rcDirs {
			path := dir + "/" + n
			if fi, err := os.Stat(path); err == nil && fi.Mode().IsRegular() {
				return path
			}
		}
	}
	return ""
}
