//go:build darwin

package proc

import (
	"errors"
	"strconv"
	"strings"

	"github.com/pranshuparmar/witr/pkg/model"
)

// ListAllOpenFiles uses `lsof` to enumerate open files across all processes.
// Kernel-internal entries (sockets, pipes, kqueue, etc.) are filtered out so
// the result roughly resembles "files a user would recognize on disk". This
// can take a noticeable beat on busy systems. When lsof doesn't answer, LockNote
// says so too.
func ListAllOpenFiles() []*model.LockedFile {
	// lsof may exit non-zero when it can't read one of the processes it
	// scans (permission denied, process exiting mid-scan, etc.) while still
	// emitting valid rows on stdout for the rest; salvage stdout when present.
	// In witr's locale (toolCommand), so lsof doesn't escape non-ASCII paths
	// under cron's or ssh's C locale. Field output (-F) with +c 0 gives the
	// whole process name: lsof's columns cut it to 9 characters and escape
	// its spaces.
	out, err := Lsof("-l", "-n", "-P", "+c", "0", "-F", "pcfatn")
	if errors.Is(err, ErrLsofSilent) {
		setLockNote(strings.TrimSpace(err.Error() + ", so files that are open but not locked are missing. " + LockNote()))
	}
	if err != nil && len(out) == 0 {
		return nil
	}
	return parseLsofOpenFiles(string(out))
}

// parseLsofOpenFiles reads lsof's field output: a p (PID) line starts each
// process and is followed by its c (command) line, then each file starts with
// an f (descriptor) line followed by its a (access), t (type) and n (name)
// lines.
func parseLsofOpenFiles(out string) []*model.LockedFile {
	var files []*model.LockedFile
	var pid int
	var command string
	var file struct {
		started           bool
		access, typ, name string
	}
	flush := func() {
		if file.started && pid > 0 && lsofTypeIsFile(file.typ) && isInterestingDarwinPath(file.name) {
			files = append(files, &model.LockedFile{
				PID:     pid,
				Process: command,
				Path:    file.name,
				Type:    "OPEN",
				Mode:    lsofAccessMode(file.access),
			})
		}
		file.started, file.access, file.typ, file.name = false, "", "", ""
	}
	for _, line := range strings.Split(out, "\n") {
		if line == "" {
			continue
		}
		v := line[1:]
		switch line[0] {
		case 'p':
			flush()
			pid, command = 0, ""
			if n, err := strconv.Atoi(v); err == nil {
				pid = n
			}
		case 'c':
			command = v
		case 'f':
			flush()
			file.started = true
		case 'a':
			file.access = v
		case 't':
			file.typ = v
		case 'n':
			file.name = v
		}
	}
	flush()
	return files
}

// lsofTypeIsFile keeps regular files and directories; drops sockets, pipes,
// kqueue, character/block devices, and other kernel-internal handle types.
func lsofTypeIsFile(t string) bool {
	switch t {
	case "REG", "DIR":
		return true
	}
	return false
}

// isInterestingDarwinPath drops paths that are almost never useful when a
// user is asking "who has this file open?".
func isInterestingDarwinPath(p string) bool {
	if p == "" || p == "/dev/null" {
		return false
	}
	if strings.HasPrefix(p, "/dev/tty") || strings.HasPrefix(p, "/dev/ttys") {
		return false
	}
	return true
}

// lsofAccessMode turns lsof's access field into R, W or RW, or "" when the
// descriptor's mode is unknown.
func lsofAccessMode(a string) string {
	switch strings.TrimSpace(a) {
	case "r":
		return "R"
	case "w":
		return "W"
	case "u":
		return "RW"
	}
	return ""
}
