package source

import (
	"errors"
	"io/fs"
	"os"
	"regexp"
	"slices"
	"strings"

	procpkg "github.com/pranshuparmar/witr/internal/proc"
	"github.com/pranshuparmar/witr/pkg/model"
)

// sshConnection is the part of a chain that serves one SSH connection: first
// and last are sshd's own processes for it. The first is the one that lets the
// user in. It starts the second one for a login other than root's: the user's
// own.
type sshConnection struct{ first, last int }

// programMode is the mode of the file that p runs. A variable for tests.
var programMode = func(p model.Process) (fs.FileMode, error) {
	if !mayLook(p.Exe) {
		return 0, fs.ErrNotExist // a program on another user's disk isn't the system's
	}
	// The running file itself, renamed or deleted since as it may be, unless
	// the process has ended since.
	if mode, err := procpkg.ExeMode(p.PID); !errors.Is(err, fs.ErrNotExist) {
		return mode, err
	}
	if p.Exe == "" || p.ExeDeleted {
		return 0, fs.ErrNotExist
	}
	fi, err := os.Stat(p.Exe)
	if err != nil {
		return 0, err
	}
	return fi.Mode(), nil
}

// isSystemSSHD reports whether p, which is called sshd, is the system's own:
// root runs it, and not because the program is setuid, as su or sudo under the
// name of sshd would be.
func isSystemSSHD(p model.Process) bool {
	if p.User != "root" {
		return false
	}
	mode, err := programMode(p)
	if err != nil {
		return errors.Is(err, fs.ErrPermission) // another user's, seen without root
	}
	return mode&fs.ModeSetuid == 0
}

// titledSSHUser is the user the system's sshd names in its title, for the
// connection the last process of ancestry comes from; "" when none does, as on
// Windows.
func titledSSHUser(ancestry []model.Process) string {
	c, ok := nearestSSHConnection(ancestry)
	if !ok {
		return ""
	}
	for _, p := range ancestry[c.first : c.last+1] {
		if u := sshTitleUser(sshTitle(p)); u != "" {
			return u
		}
	}
	return ""
}

// nearestSSHConnection finds the SSH connection the last process of ancestry
// comes from. Any user can run a program called sshd, with any title, so only
// one whose first process is the system's counts: those further up are looked
// at instead.
func nearestSSHConnection(ancestry []model.Process) (sshConnection, bool) {
	for i := len(ancestry) - 1; i >= 0; i-- {
		if !isSSHDaemon(ancestry[i].Command) {
			continue
		}
		c := sshConnection{first: i, last: i}
		for c.first > 0 && isSSHDaemon(ancestry[c.first-1].Command) && !startsSSHD(ancestry, c.first, c.last) {
			c.first--
		}
		i = c.first
		if isSSHListener(ancestry[c.first], c.first < c.last) {
			c.first++
		}
		if c.first > c.last || !isSystemSSHD(ancestry[c.first]) {
			continue
		}
		// What is called sshd below these two is something the user started.
		if title := sshTitle(ancestry[c.first]); sshTitleUser(title) != "" && !strings.Contains(title, "[") {
			c.last = c.first
		} else {
			c.last = min(c.last, c.first+1)
		}
		return c, true
	}
	return sshConnection{}, false
}

// startsSSHD reports whether ancestry[i], one of several sshd processes in a
// row that end at last, is a listener, so that the ones above it are another
// connection's: that of whoever started it.
func startsSSHD(ancestry []model.Process, i, last int) bool {
	title := sshTitle(ancestry[i])
	return strings.Contains(title, "[listener]") || title == "" && i < last && sshTitle(ancestry[i+1]) != ""
}

// isSSHListener reports whether sshd process p waits for connections rather
// than serving one. serves is whether it started another sshd in the chain.
func isSSHListener(p model.Process, serves bool) bool {
	title := sshTitle(p)
	if title != "" {
		return strings.Contains(title, "[listener]")
	}
	// Without a title it shows its command line. One that serves a connection
	// was started by the listener with an option of their own.
	if f := strings.Fields(p.Cmdline); len(f) > 0 && !serves {
		serves = !slices.ContainsFunc(f, func(a string) bool { return a == "-R" || a == "-y" || a == "-z" })
	}
	return serves || slices.ContainsFunc(p.Sockets, func(s model.Socket) bool { return isTCP(s) && s.State == "LISTEN" })
}

// sshTitle is what an sshd process says about itself in its title: "alice
// [priv]", "alice@pts/3", or "/usr/sbin/sshd -D [listener] 0 of 10-100
// startups". It is "" for one that shows its command line instead, as older
// listeners and Windows' do.
func sshTitle(p model.Process) string {
	line := p.Cmdline
	if line == "" {
		line = p.Command
	}
	name, title, ok := strings.Cut(line, ": ")
	if !ok || strings.ContainsAny(name, " \t") || !isSSHDaemon(name) {
		return ""
	}
	return strings.TrimSpace(title)
}

// sshTitleUser is the user an sshd process's title names once the user is let
// in. Before that, the title may name whoever is trying to.
func sshTitleUser(title string) string {
	if user, ok := strings.CutSuffix(title, " [postauth]"); ok {
		return user
	}
	if strings.Contains(title, "[") {
		return ""
	}
	if m := titleTerminal.FindStringIndex(title); m != nil {
		return title[:m[0]]
	}
	return title
}

// titleTerminal matches what follows the user in the title of a login that
// runs something: "alice@pts/3,pts/4", "alice@notty", "alice@internal-sftp".
// One that only forwards, as through a jump host, is just "alice", or
// "alice@corp.com" where users are called so.
var titleTerminal = regexp.MustCompile(`@(notty|internal-sftp|(pts/|tty)[\w/,]*)$`)
