package app

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
)

// sudoProgram is what to run witr as under sudo: arg0, the word it was run as,
// when sudo finds this same witr by it, else its full path. sudo looks a bare
// name up in folders of its own (secure_path), so it misses a witr in
// ~/go/bin, or finds an older one the system's packages installed.
func sudoProgram(arg0 string) string {
	folders := sudoFolders()
	self, err := os.Executable()
	if err != nil || folders == nil || strings.ContainsRune(arg0, filepath.Separator) {
		return arg0
	}
	return programForSudo(arg0, self, folders)
}

func programForSudo(name, self string, folders []string) string {
	if _, err := os.Stat(self); err != nil {
		return name // replaced since it started, as by an upgrade
	}
	bySudo := ""
	for _, dir := range folders {
		if found, err := exec.LookPath(filepath.Join(dir, name)); err == nil {
			bySudo = found
			break
		}
	}
	byShell, err := exec.LookPath(name)
	if err != nil {
		byShell = ""
	}
	switch {
	// What the shell found can be a wrapper that runs witr, such as a snap's.
	case sameFile(bySudo, self), sameFile(bySudo, byShell):
		return name
	// It reads better than the file a link there leads to.
	case sameFile(byShell, self):
		return byShell
	}
	return self
}

func sameFile(a, b string) bool {
	ai, err := os.Stat(a)
	if err != nil {
		return false
	}
	bi, err := os.Stat(b)
	return err == nil && os.SameFile(ai, bi)
}

// sudoFolders are the folders sudo looks for programs in, as it's packaged:
// only root can read what a machine's own configuration sets. nil means the
// user's PATH, which macOS's and NixOS's sudo go by.
func sudoFolders() []string {
	switch runtime.GOOS {
	case "linux":
		release, _ := os.ReadFile("/etc/os-release")
		return linuxSudoFolders(string(release))
	case "freebsd":
		return slices.Concat(localFolders, systemFolders)
	}
	return nil
}

var (
	localFolders  = []string{"/usr/local/sbin", "/usr/local/bin"}
	systemFolders = []string{"/usr/sbin", "/usr/bin", "/sbin", "/bin"}
)

// linuxSudoFolders is sudoFolders for the distribution release, the content
// of /etc/os-release, describes. RHEL and what's built from it leave
// /usr/local out.
func linuxSudoFolders(release string) []string {
	var ids []string
	for line := range strings.Lines(release) {
		if key, value, _ := strings.Cut(strings.TrimSpace(line), "="); key == "ID" || key == "ID_LIKE" {
			ids = append(ids, strings.Fields(strings.Trim(value, `"'`))...)
		}
	}
	is := func(id string) bool { return slices.Contains(ids, id) }
	switch {
	case is("nixos"):
		return nil
	case is("rhel"), is("centos"), is("ol"):
		return systemFolders
	}
	return slices.Concat(localFolders, systemFolders, []string{"/snap/bin", "/var/lib/snapd/snap/bin"})
}
