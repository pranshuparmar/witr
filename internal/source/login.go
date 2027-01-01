package source

import (
	"errors"
	"io/fs"
	"net/netip"
	"os"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/pranshuparmar/witr/internal/batch"
	procpkg "github.com/pranshuparmar/witr/internal/proc"
	"github.com/pranshuparmar/witr/pkg/model"
)

// sshConnection is the part of a chain that serves one SSH connection.
type sshConnection struct {
	// first and last are sshd's own processes for the connection. The first is
	// the one that lets the user in, and that sshd's log names. It starts the
	// second one for a login other than root's: the user's own.
	first, last int
	// ports are what the listener that started them listens on, where that is
	// known.
	ports []int
}

// systemUser is the user the system's sshd runs as: root, or SYSTEM on
// Windows. A variable for tests, and to try witr with an sshd of one's own.
var systemUser = procpkg.SystemUser

// programMode is the mode of the file that p runs. A variable for tests.
var programMode = func(p model.Process) (fs.FileMode, error) {
	if !mayLook(p.Exe) {
		return 0, fs.ErrNotExist // a program on another user's disk isn't the system's
	}
	// The running file itself, renamed or deleted since as it may be, unless
	// the process has ended since. FreeBSD keeps another user's from witr, but
	// not its path.
	mode, err := procpkg.ExeMode(p.PID)
	byPath := p.Exe != "" && !p.ExeDeleted && (errors.Is(err, fs.ErrNotExist) || errors.Is(err, fs.ErrPermission))
	if err == nil || !byPath {
		return mode, err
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
	if p.User == "" || p.User != systemUser() {
		return false
	}
	if runtime.GOOS == "windows" {
		return true // no program there runs as somebody else than who starts it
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
// comes from, or serves itself. Any user can run a program called sshd, with
// any title, so only one whose first process is the system's counts: those
// further up are looked at instead.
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
			for _, s := range ancestry[c.first].Sockets {
				if isTCP(s) && s.State == "LISTEN" {
					c.ports = append(c.ports, s.Port)
				}
			}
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

// monitorTitle matches the title of root's process that let a user in, which
// macOS calls "alice [postauth]" and other systems "alice [priv]".
var monitorTitle = regexp.MustCompile(`\[(priv|postauth)\]$`)

// loginLog reads what sshd's own log says about the login a connection's
// process let in, of the lines that fit. A variable for tests.
var loginLog = readLoginLog

// systemConnections lists the established TCP connections. A variable for
// tests.
var systemConnections = procpkg.Connections

// seesAll is whether witr sees which process holds a connection, whoever's it
// is. A variable for tests.
var seesAll = os.Geteuid() == 0

// sshSession is what sshd's processes and its log say about a login, before
// any environment is asked.
type sshSession struct {
	login model.SSHLogin
	// in is whether they show that the user was let in: before that, sshd may
	// already run a helper, such as AuthorizedKeysCommand.
	in bool
	// titled is whether sshd's processes say what they do, as everywhere but
	// on Windows.
	titled bool
	// guess is set for a connection that may be a port forward's: the only one
	// sshd holds, with nothing to say which port it listens on.
	guess bool
	// held are the connections that sshd's processes hold. readable is whether
	// the system shows them.
	held     []model.Socket
	readable bool
}

// sessions and keyComments last for a run that explains many processes, which
// share their logins.
var (
	sessions    batch.Memo[sessionKey, sshSession]
	keyComments batch.Memo[[2]string, string]
)

type sessionKey struct {
	pid, last int
	started   time.Time
	log       bool
}

// Login describes the SSH login the last process of ancestry comes from, or
// serves itself: nil without one. The connection is the one sshd's own
// process holds, as the kernel tells it; the environment, which anybody can
// set, counts only where that can't be read, and Evidence says so. How the
// user logged in comes from sshd's log, which withLog false leaves out.
func Login(ancestry []model.Process, withLog bool) *model.SSHLogin {
	c, ok := nearestSSHConnection(ancestry)
	if !ok {
		return nil
	}
	key := sessionKey{pid: ancestry[c.first].PID, last: ancestry[c.last].PID, started: ancestry[c.first].StartedAt, log: withLog}
	s := sessions.Get(key, func() sshSession { return readSession(ancestry, c, withLog) })
	return s.loginOf(ancestry[c.last+1:])
}

func readSession(ancestry []model.Process, c sshConnection, withLog bool) sshSession {
	first := ancestry[c.first]
	s := sshSession{login: model.SSHLogin{PID: first.PID, ConnectedAt: first.StartedAt}, readable: seesAll}
	l := &s.login
	for _, p := range ancestry[c.first : c.last+1] {
		title := sshTitle(p)
		s.titled = s.titled || title != ""
		s.held = append(s.held, connections(p)...)
		s.readable = s.readable || slices.ContainsFunc(p.Sockets, isTCP)
		if user := sshTitleUser(title); user != "" && l.User == "" {
			l.User, s.in = user, true
		}
	}
	if conn, by := clientSocket(ancestry, c); conn != nil {
		setEnds(l, *conn)
		// It may be a forward's where witr doesn't see all that sshd holds.
		// Forwards are the user's own sshd's, not of the one that let them in.
		letIn := by.PID == first.PID && monitorTitle.MatchString(sshTitle(by))
		l.Evidence, s.guess = model.LoginSocket, len(c.ports) == 0 && !seesAll && !letIn
	}
	if withLog && first.PID > 0 && !first.StartedAt.IsZero() {
		if r := loginLog(first.PID, first.StartedAt, func(r *loginRecord) bool { return r.fits(l) }); r != nil {
			r.addTo(l)
			s.in, s.guess = true, false
			if l.Fingerprint != "" {
				l.KeyComment = keyComments.Get([2]string{l.User, l.Fingerprint}, func() string { return keyComment(l.User, l.Fingerprint) })
			}
		}
	}
	return s
}

// loginOf is the login as a process that comes from it sees it: below are the
// processes from sshd down to it.
func (s sshSession) loginOf(below []model.Process) *model.SSHLogin {
	l := s.login
	env := environmentConnection(below)
	if s.guess && env != nil && !sameConnection(*env, model.Socket{Address: l.LocalAddress, Port: l.LocalPort, RemoteAddress: l.Address, RemotePort: l.Port}) {
		l.Address, l.Port, l.LocalAddress, l.LocalPort, l.Evidence = "", 0, "", 0, ""
	}
	switch {
	case l.Address == "" && env != nil:
		setEnds(&l, *env)
		l.Evidence, s.in = model.LoginEnvironment, true
		conns := s.held
		if !s.readable {
			conns = systemConnections()
		}
		if slices.ContainsFunc(conns, func(k model.Socket) bool { return sameConnection(k, *env) }) {
			l.Evidence = model.LoginConnection
		}
	case l.LocalAddress == "" && l.Address != "":
		conns := systemConnections()
		if i := slices.IndexFunc(conns, func(k model.Socket) bool { return k.RemotePort == l.Port && sameAddress(k.RemoteAddress, l.Address) }); i >= 0 {
			setEnds(&l, conns[i])
		}
	}
	if len(below) > 0 {
		s.in = s.in || !s.titled
		if l.User == "" {
			l.User = below[0].User
		}
	}
	if !s.in || l.Address == "" {
		return nil
	}
	return &l
}

// setEnds takes the connection's two ends from this machine's socket.
func setEnds(l *model.SSHLogin, s model.Socket) {
	l.Address, l.Port = plainAddress(s.RemoteAddress), s.RemotePort
	l.LocalAddress, l.LocalPort = plainAddress(s.Address), s.Port
}

// clientSocket is the connection to the client that the sshd processes of c
// hold, and the process that holds it. An sshd process also holds the
// connections its port forwards open and accept, so it is the one on a port
// the listener listens on. Where that isn't known it is the only one, and nil
// when there are several.
func clientSocket(ancestry []model.Process, c sshConnection) (*model.Socket, model.Process) {
	for _, p := range ancestry[c.first : c.last+1] {
		held := slices.DeleteFunc(connections(p), func(s model.Socket) bool { return len(c.ports) > 0 && !slices.Contains(c.ports, s.Port) })
		if len(held) == 1 {
			return &held[0], p
		}
	}
	return nil, model.Process{}
}

// connections are the established TCP connections p holds, each once.
func connections(p model.Process) (held []model.Socket) {
	for _, s := range p.Sockets {
		if isTCP(s) && s.State == "ESTABLISHED" && s.RemotePort != 0 &&
			!slices.ContainsFunc(held, func(h model.Socket) bool { return sameConnection(h, s) }) {
			held = append(held, s)
		}
	}
	return held
}

// environmentConnection is the connection sshd's variables name in the first
// of procs that has them: what sshd started, then what that started.
// SSH_CONNECTION reads "<client address> <port> <server address> <port>".
func environmentConnection(procs []model.Process) *model.Socket {
	for _, p := range procs {
		f := strings.Fields(envValue(p.Env, "SSH_CONNECTION"))
		if len(f) != 4 {
			continue
		}
		clientPort, err1 := strconv.ParseUint(f[1], 10, 16)
		serverPort, err2 := strconv.ParseUint(f[3], 10, 16)
		_, err3 := netip.ParseAddr(f[0])
		_, err4 := netip.ParseAddr(f[2])
		if errors.Join(err1, err2, err3, err4) == nil {
			return &model.Socket{Protocol: "TCP", State: "ESTABLISHED", RemoteAddress: f[0], RemotePort: int(clientPort), Address: f[2], Port: int(serverPort)}
		}
	}
	return nil
}

// sameConnection reports whether a and b are the same end of one connection.
func sameConnection(a, b model.Socket) bool {
	return a.Port == b.Port && a.RemotePort == b.RemotePort &&
		sameAddress(a.Address, b.Address) && sameAddress(a.RemoteAddress, b.RemoteAddress)
}

// sameAddress reports whether a and b are the same IP address. An IPv4
// address may be written as an IPv6 one (::ffff:10.0.0.1), and a link-local
// one with or without its interface.
func sameAddress(a, b string) bool {
	x, err1 := netip.ParseAddr(a)
	y, err2 := netip.ParseAddr(b)
	return err1 == nil && err2 == nil && x.Unmap().WithZone("") == y.Unmap().WithZone("")
}

// plainAddress writes an IPv4 address the short way.
func plainAddress(a string) string {
	if ip, err := netip.ParseAddr(a); err == nil {
		return ip.Unmap().String()
	}
	return a
}
