package source

import (
	"io/fs"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/pranshuparmar/witr/internal/batch"
	"github.com/pranshuparmar/witr/pkg/model"
)

// stubLogin keeps a test off this machine's connections, logs and keys.
func stubLogin(t *testing.T, conns []model.Socket, rec *loginRecord, home string) {
	t.Helper()
	oldConns, oldLog, oldHome, oldSees := systemConnections, loginLog, homeOf, seesAll
	t.Cleanup(func() { systemConnections, loginLog, homeOf, seesAll = oldConns, oldLog, oldHome, oldSees })
	stubPrograms(t)
	seesAll = false
	systemConnections = func() []model.Socket { return conns }
	loginLog = func(_ int, _ time.Time, fits func(*loginRecord) bool) *loginRecord {
		if rec == nil || !fits(rec) {
			return nil
		}
		return rec
	}
	homeOf = func(string) string { return home }
}

// stubPrograms has root run the system's sshd, and tells programs by their
// path: su's and sudo's are setuid.
func stubPrograms(t *testing.T) {
	t.Helper()
	oldMode, oldUser := programMode, systemUser
	t.Cleanup(func() { programMode, systemUser = oldMode, oldUser })
	systemUser = func() string { return "root" }
	programMode = func(p model.Process) (fs.FileMode, error) {
		switch p.Exe {
		case "":
			return 0, fs.ErrPermission
		case "gone":
			return 0, fs.ErrNotExist
		case "/usr/bin/su":
			return 0o755 | fs.ModeSetuid, nil
		}
		return 0o755, nil
	}
}

func tcp(local string, port int, remote string, remotePort int) model.Socket {
	return model.Socket{Protocol: "TCP", State: "ESTABLISHED", Address: local, Port: port, RemoteAddress: remote, RemotePort: remotePort}
}

func TestLogin(t *testing.T) {
	start := time.Date(2026, 12, 25, 10, 0, 0, 0, time.UTC)
	client := tcp("192.0.2.10", 22, "203.0.113.5", 54136)
	forward := tcp("192.0.2.10", 40100, "10.0.0.5", 5432)
	listener := model.Process{PID: 900, Command: "sshd", User: "root", Cmdline: "sshd: /usr/sbin/sshd -D [listener] 0 of 10-100 startups",
		Sockets: []model.Socket{{Protocol: "TCP", State: "LISTEN", Port: 22, Address: "0.0.0.0"}}}
	monitor := model.Process{PID: 901, Command: "sshd-session", User: "root", Cmdline: "sshd-session: deploy [priv]", StartedAt: start, Sockets: []model.Socket{client}}
	own := model.Process{PID: 902, Command: "sshd-session", User: "deploy", Cmdline: "sshd-session: deploy@notty"}
	shell := model.Process{PID: 903, Command: "bash", User: "deploy"}
	without := func(p model.Process) model.Process { p.Sockets = nil; return p }
	withEnv := func(p model.Process, env ...string) model.Process { p.Env = env; return p }
	const says = "SSH_CONNECTION=203.0.113.5 54136 192.0.2.10 22"
	bySocket := &model.SSHLogin{PID: 901, User: "deploy", Address: "203.0.113.5", Port: 54136, LocalAddress: "192.0.2.10", LocalPort: 22, Evidence: model.LoginSocket}
	fake := func(pid int, title string, socks ...model.Socket) model.Process {
		return model.Process{PID: pid, Command: "sshd", User: "mallory", Cmdline: "sshd: " + title, Sockets: socks}
	}

	tests := []struct {
		name     string
		ancestry []model.Process
		conns    []model.Socket
		want     *model.SSHLogin
	}{
		{"sshd's own process holds the connection", []model.Process{{PID: 1, Command: "systemd"}, listener, monitor, own, shell}, nil,
			&model.SSHLogin{PID: 901, User: "deploy", Address: "203.0.113.5", Port: 54136, LocalAddress: "192.0.2.10", LocalPort: 22, Evidence: model.LoginSocket}},
		{"the kernel outweighs what the environment claims", []model.Process{listener, monitor, own, withEnv(shell, "SSH_CONNECTION=8.8.8.8 1 192.0.2.10 22")}, nil,
			&model.SSHLogin{PID: 901, User: "deploy", Address: "203.0.113.5", Port: 54136, LocalAddress: "192.0.2.10", LocalPort: 22, Evidence: model.LoginSocket}},
		{"hidden from us, but the system has the connection the environment names", []model.Process{without(listener), without(monitor), own, withEnv(shell, says)}, []model.Socket{tcp("::ffff:192.0.2.10", 22, "::ffff:203.0.113.5", 54136)},
			&model.SSHLogin{PID: 901, User: "deploy", Address: "203.0.113.5", Port: 54136, LocalAddress: "192.0.2.10", LocalPort: 22, Evidence: model.LoginConnection}},
		{"only the environment says so", []model.Process{without(listener), without(monitor), own, withEnv(shell, says)}, []model.Socket{tcp("192.0.2.10", 22, "203.0.113.5", 54137)},
			&model.SSHLogin{PID: 901, User: "deploy", Address: "203.0.113.5", Port: 54136, LocalAddress: "192.0.2.10", LocalPort: 22, Evidence: model.LoginEnvironment}},
		{"a variable that isn't a connection", []model.Process{without(listener), without(monitor), own, withEnv(shell, "SSH_CONNECTION=evil 1 2 3")}, nil, nil},
		{"root's login: one sshd holds its forward's connection too", []model.Process{listener,
			{PID: 901, Command: "sshd", User: "root", Cmdline: "sshd: root@pts/0", StartedAt: start, Sockets: []model.Socket{forward, client}}, {PID: 903, Command: "bash", User: "root"}}, nil,
			&model.SSHLogin{PID: 901, User: "root", Address: "203.0.113.5", Port: 54136, LocalAddress: "192.0.2.10", LocalPort: 22, Evidence: model.LoginSocket}},
		{"two connections and nothing to tell them apart", []model.Process{
			{PID: 901, Command: "sshd", User: "root", Cmdline: "sshd: root@pts/0", StartedAt: start, Sockets: []model.Socket{forward, client}}, {PID: 903, Command: "bash", User: "root"}}, nil, nil},
		{"the target serves the login", []model.Process{listener, monitor, own}, nil,
			&model.SSHLogin{PID: 901, User: "deploy", Address: "203.0.113.5", Port: 54136, LocalAddress: "192.0.2.10", LocalPort: 22, Evidence: model.LoginSocket}},
		{"a login that only forwards", []model.Process{listener, {PID: 901, Command: "sshd", User: "root", Cmdline: "sshd: root", StartedAt: start, Sockets: []model.Socket{client}}}, nil,
			&model.SSHLogin{PID: 901, User: "root", Address: "203.0.113.5", Port: 54136, LocalAddress: "192.0.2.10", LocalPort: 22, Evidence: model.LoginSocket}},
		{"someone is still trying to get in", []model.Process{listener, monitor}, nil, nil},
		{"the listener", []model.Process{{PID: 1, Command: "systemd"}, listener}, nil, nil},
		{"what sshd isn't part of", []model.Process{{PID: 1, Command: "systemd"}, shell}, nil, nil},
		{"a session in a session: the nearest", []model.Process{listener, monitor, own, shell,
			{PID: 910, Command: "sshd", User: "root", Cmdline: "sshd: sshd -f mine [listener] 0 of 10-100 startups"},
			{PID: 911, Command: "sshd", User: "root", Cmdline: "sshd: deploy@pts/9", Sockets: []model.Socket{tcp("192.0.2.10", 2222, "198.51.100.1", 1000)}}, {PID: 912, Command: "sh", User: "deploy"}}, nil,
			&model.SSHLogin{PID: 911, User: "deploy", Address: "198.51.100.1", Port: 1000, LocalAddress: "192.0.2.10", LocalPort: 2222, Evidence: model.LoginSocket}},
		{"what runs is another user's: ssh server sudo sleep", []model.Process{listener, monitor, own, {PID: 903, Command: "sudo", User: "root"}, {PID: 904, Command: "sleep", User: "root"}}, nil, bySocket},
		{"a helper that sshd runs before anyone is let in", []model.Process{listener, monitor, {PID: 905, Command: "ldap-keys", User: "nobody"}}, nil, nil},
		{"a session that only has a port forward left", []model.Process{listener, {PID: 901, Command: "sshd", User: "root", Cmdline: "sshd: root@notty", Sockets: []model.Socket{forward}}, {PID: 903, Command: "sh", User: "root"}}, nil, nil},
		{"the only connection, which the environment says is a forward", []model.Process{
			{PID: 901, Command: "sshd", User: "root", Cmdline: "sshd: root@notty", Sockets: []model.Socket{forward}}, withEnv(model.Process{PID: 903, Command: "sh", User: "root"}, says)}, []model.Socket{client},
			&model.SSHLogin{PID: 901, User: "root", Address: "203.0.113.5", Port: 54136, LocalAddress: "192.0.2.10", LocalPort: 22, Evidence: model.LoginEnvironment}},
		{"an sshd started in a login, still in the foreground", []model.Process{listener, {PID: 901, Command: "sshd", User: "root", Cmdline: "sshd: root@notty", Sockets: []model.Socket{client}},
			{PID: 910, Command: "sshd", User: "root", Cmdline: "/usr/sbin/sshd -D -p 2222"}, {PID: 911, Command: "sshd", User: "root", Cmdline: "sshd: bob@pts/1", Sockets: []model.Socket{tcp("192.0.2.10", 2222, "198.51.100.1", 1000)}}}, nil,
			&model.SSHLogin{PID: 911, User: "bob", Address: "198.51.100.1", Port: 1000, LocalAddress: "192.0.2.10", LocalPort: 2222, Evidence: model.LoginSocket}},
		{"the login it was started in", []model.Process{listener, monitor, own, shell, {PID: 910, Command: "sshd", User: "root", Cmdline: "sshd: /usr/sbin/sshd [listener] 0 of 10-100 startups"}}, nil, bySocket},
		// Any user can run a program that is called sshd.
		{"a user's own sshd, with another's connection in the environment", []model.Process{{PID: 1, Command: "systemd"}, fake(800, "alice@pts/0"), withEnv(shell, says)}, []model.Socket{client}, nil},
		{"a user's own sshd, with a connection it made itself", []model.Process{{PID: 1, Command: "systemd"}, fake(800, "alice@pts/0", tcp("192.0.2.10", 50000, "203.0.113.5", 22)), shell}, nil, nil},
		{"one below a login doesn't hide it", []model.Process{listener, monitor, own, shell, fake(800, "alice@pts/0", tcp("192.0.2.10", 50000, "9.9.9.9", 22)), {PID: 801, Command: "sh", User: "mallory"}}, nil, bySocket},
		{"nor does one the login was replaced by", []model.Process{listener, monitor, own, fake(800, "alice@pts/0 [listener]", tcp("192.0.2.10", 50000, "9.9.9.9", 22)), fake(801, "alice@pts/0", forward), {PID: 802, Command: "sh", User: "mallory"}}, nil, bySocket},
		{"su under the name of sshd", []model.Process{{PID: 1, Command: "systemd"}, {PID: 800, Command: "sshd", User: "root", Exe: "/usr/bin/su", Cmdline: "sshd: alice@pts/0", Sockets: []model.Socket{client}}, shell}, nil, nil},
		{"sudo, of which only the file is left", []model.Process{{PID: 1, Command: "systemd"}, {PID: 800, Command: "sshd", User: "root", Exe: "gone", Cmdline: "sshd: alice@pts/0", Sockets: []model.Socket{client}}, shell}, nil, nil},
		{"the program of the system's", []model.Process{listener, {PID: 901, Command: "sshd", User: "root", Exe: "/usr/lib/openssh/sshd-session", Cmdline: "sshd-session: deploy [priv]", Sockets: []model.Socket{client}}, own}, nil, bySocket},
		{"a program that an upgrade renamed", []model.Process{listener, {PID: 901, Command: "sshd", User: "root", Exe: "/usr/sbin/sshd.bak", Cmdline: "sshd: deploy [priv]", Sockets: []model.Socket{client}}, own}, nil, bySocket},
		{"no listener: another connection in the environment is a lie", []model.Process{{PID: 1, Command: "launchd"}, monitor, own, withEnv(shell, "SSH_CONNECTION=8.8.8.8 1 192.0.2.10 22")}, nil, bySocket},
		{"Windows: no titles", []model.Process{{PID: 4, Command: "services.exe"}, {PID: 900, Command: "sshd.exe", User: "root", Cmdline: "sshd.exe"},
			{PID: 901, Command: "sshd.exe", User: "root", Cmdline: `"sshd.exe" -R`, Sockets: []model.Socket{client}}, {PID: 902, Command: "sshd.exe", Cmdline: `"sshd.exe" -z`}, {PID: 903, Command: "cmd.exe", User: `HOST\alice`}}, nil,
			&model.SSHLogin{PID: 901, User: `HOST\alice`, Address: "203.0.113.5", Port: 54136, LocalAddress: "192.0.2.10", LocalPort: 22, Evidence: model.LoginSocket}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if runtime.GOOS == "windows" && (strings.HasPrefix(tt.name, "sudo,") || strings.HasPrefix(tt.name, "su ")) {
				t.Skip("no program there runs as somebody else than who starts it")
			}
			stubLogin(t, tt.conns, nil, "")
			got := Login(tt.ancestry, true)
			if got != nil {
				got.ConnectedAt = time.Time{}
			}
			if (got == nil) != (tt.want == nil) || got != nil && *got != *tt.want {
				t.Errorf("Login = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestLoginFromTheLog(t *testing.T) {
	start := time.Date(2026, 12, 25, 10, 0, 0, 0, time.UTC)
	rec := &loginRecord{method: "publickey", user: "deploy", address: "203.0.113.5", port: 54136, keyType: "ED25519", fingerprint: "SHA256:abc"}
	chain := func(socks ...model.Socket) []model.Process {
		return []model.Process{
			{PID: 901, Command: "sshd", User: "root", Cmdline: "sshd: deploy [priv]", StartedAt: start, Sockets: socks},
			{PID: 902, Command: "sshd", User: "deploy", Cmdline: "sshd: deploy@notty"},
			{PID: 903, Command: "bash", User: "deploy"},
		}
	}
	client := tcp("192.0.2.10", 22, "203.0.113.5", 54136)

	stubLogin(t, nil, rec, t.TempDir())
	if l := Login(chain(client), true); l == nil || l.Method != "publickey" || l.Fingerprint != "SHA256:abc" || l.Evidence != model.LoginSocket {
		t.Errorf("a line that fits: %+v", l)
	}
	if l := Login(chain(client), false); l == nil || l.Method != "" {
		t.Errorf("without the log: %+v", l)
	}
	if l := Login(chain(tcp("192.0.2.10", 22, "203.0.113.5", 54999)), true); l == nil || l.Method != "" {
		t.Errorf("a line about another connection was taken: %+v", l)
	}

	// Without root, but in a group that may read the log.
	stubLogin(t, []model.Socket{client}, rec, t.TempDir())
	if l := Login(chain(), true); l == nil || l.Evidence != model.LoginLog || l.Port != 54136 || l.LocalPort != 22 {
		t.Errorf("the log alone: %+v", l)
	}
	// It outweighs an environment that says something else.
	stubLogin(t, nil, rec, t.TempDir())
	forged := chain()
	forged[2].Env = []string{"SSH_CONNECTION=8.8.8.8 1 192.0.2.10 22"}
	if l := Login(forged, true); l == nil || l.Evidence != model.LoginLog || l.Address != "203.0.113.5" {
		t.Errorf("the log and an environment that disagree: %+v", l)
	}
	other := *rec
	other.user = "mallory"
	stubLogin(t, nil, &other, t.TempDir())
	if l := Login(chain(client), true); l == nil || l.Method != "" || l.User != "deploy" {
		t.Errorf("a line about another user was taken: %+v", l)
	}
}

// Root would see it if sshd held the connection that the environment names.
func TestLoginAsRoot(t *testing.T) {
	stubLogin(t, []model.Socket{tcp("192.0.2.10", 22, "203.0.113.5", 54136)}, nil, "")
	seesAll = true
	l := Login([]model.Process{
		{PID: 901, Command: "sshd", User: "root", Cmdline: "sshd: deploy [priv]"}, {PID: 902, Command: "sshd", User: "deploy", Cmdline: "sshd: deploy@pts/0"},
		{PID: 903, Command: "bash", User: "deploy", Env: []string{"SSH_CONNECTION=203.0.113.5 54136 192.0.2.10 22"}}}, false)
	if l == nil || l.Evidence != model.LoginEnvironment {
		t.Errorf("got %+v", l)
	}
}

// Among several connections that sshd holds, the environment says which.
func TestLoginAmongForwards(t *testing.T) {
	stubLogin(t, nil, nil, "")
	seesAll = true
	l := Login([]model.Process{
		{PID: 901, Command: "sshd", User: "root", Cmdline: "sshd: root@pts/0", Sockets: []model.Socket{tcp("192.0.2.10", 40100, "10.0.0.5", 5432), tcp("192.0.2.10", 22, "203.0.113.5", 54136)}},
		{PID: 903, Command: "bash", User: "root", Env: []string{"SSH_CONNECTION=203.0.113.5 54136 192.0.2.10 22"}}}, false)
	if l == nil || l.Evidence != model.LoginConnection || l.Address != "203.0.113.5" {
		t.Errorf("got %+v", l)
	}
}

// In a run over every process, one process's answer isn't another's.
func TestLoginInARun(t *testing.T) {
	defer batch.Begin()()
	client := tcp("192.0.2.10", 22, "203.0.113.5", 54136)
	stubLogin(t, []model.Socket{client}, nil, "")
	monitor := model.Process{PID: 901, Command: "sshd-session", User: "root", Cmdline: "sshd-session: deploy [priv]", Sockets: []model.Socket{client}}
	own := model.Process{PID: 902, Command: "sshd-session", User: "deploy", Cmdline: "sshd-session: deploy@pts/0"}
	if l := Login([]model.Process{monitor}, false); l != nil {
		t.Errorf("sshd's first process alone doesn't show that anyone is in: %+v", l)
	}
	if l := Login([]model.Process{monitor, own}, false); l == nil || l.User != "deploy" {
		t.Errorf("the user's own sshd: %+v", l)
	}

	monitor.PID, monitor.Sockets, own.PID = 911, nil, 912
	hidden := model.Process{PID: 913, Command: "zsh", User: "deploy"}
	node := model.Process{PID: 914, Command: "node", User: "deploy", Env: []string{"SSH_CONNECTION=203.0.113.5 54136 192.0.2.10 22"}}
	if l := Login([]model.Process{monitor, own, hidden}, false); l != nil {
		t.Errorf("an environment that can't be read: %+v", l)
	}
	if l := Login([]model.Process{monitor, own, hidden, node}, false); l == nil || l.Port != 54136 {
		t.Errorf("one that can, below it: %+v", l)
	}
}

func TestSSHTitleUser(t *testing.T) {
	for title, want := range map[string]string{
		"alice@pts/0": "alice", "alice@pts/0,pts/3": "alice", "alice@ttys003": "alice", "alice@notty": "alice", "alice@internal-sftp": "alice",
		"alice": "alice", "alice@corp.com": "alice@corp.com", "alice@corp.com@notty": "alice@corp.com",
		"alice [priv]": "", "alice [net]": "", "unknown [preauth]": "", "/usr/sbin/sshd -D [listener] 0 of 10-100 startups": "",
	} {
		if got := sshTitleUser(title); got != want {
			t.Errorf("%q names %q, want %q", title, got, want)
		}
	}
}

// The description names the address sshd's connection has, whatever the
// session's environment claims.
func TestDetectSSHPrefersTheConnection(t *testing.T) {
	stubLogin(t, nil, nil, "")
	src := detectSSH([]model.Process{
		{PID: 901, Command: "sshd", User: "root", Cmdline: "sshd: deploy [priv]", Sockets: []model.Socket{tcp("192.0.2.10", 22, "203.0.113.5", 54136)}},
		{PID: 903, Command: "bash", User: "deploy", Env: []string{"SSH_CLIENT=8.8.8.8 1 22"}},
	})
	if want := "SSH session from 203.0.113.5 (deploy)"; src == nil || src.Description != want {
		t.Errorf("got %+v, want %q", src, want)
	}
}

func TestSameAddress(t *testing.T) {
	for _, c := range []struct {
		a, b string
		want bool
	}{
		{"10.0.0.1", "10.0.0.1", true}, {"10.0.0.1", "::ffff:10.0.0.1", true}, {"fe80::1%en0", "fe80::1%eth0", true},
		{"2001:db8::1", "2001:db8:0::1", true}, {"10.0.0.1", "10.0.0.2", false}, {"", "", false}, {"host", "host", false},
	} {
		if got := sameAddress(c.a, c.b); got != c.want {
			t.Errorf("sameAddress(%q, %q) = %v", c.a, c.b, got)
		}
	}
}

// The user who logged in is the one the system's sshd names, also when sudo is
// the first thing the login runs, and never one that a program only called
// sshd names.
func TestSSHLoginUserFromTitle(t *testing.T) {
	stubPrograms(t)
	sshd := func(user, title, exe string) model.Process {
		return model.Process{Command: "sshd-session", User: user, Cmdline: "sshd-session: " + title, Exe: exe}
	}
	run := func(command, user string) model.Process { return model.Process{Command: command, User: user} }
	listener := model.Process{Command: "sshd", User: "root", Cmdline: "sshd: /usr/sbin/sshd -D [listener] 0 of 10-100 startups"}
	monitor, own := sshd("root", "alice [priv]", ""), sshd("alice", "alice@notty", "")
	sudo, top, sh := run("sudo", "root"), run("top", "root"), run("sh", "mallory")

	tests := []struct {
		name     string
		ancestry []model.Process
		want     string
	}{
		{"ssh server sudo top", []model.Process{listener, monitor, own, sudo, top}, "alice"},
		{"an older listener, without a title", []model.Process{{Command: "sshd", User: "root", Cmdline: "/usr/sbin/sshd -D"}, monitor, own, sudo, top}, "alice"},
		{"the program's file can be read", []model.Process{listener, sshd("root", "alice [priv]", "/usr/lib/openssh/sshd-session"), own, sudo, top}, "alice"},
		{"on a terminal", []model.Process{listener, monitor, sshd("alice", "alice@pts/3", ""), sudo, top}, "alice"},
		{"macOS", []model.Process{sshd("root", "alice [postauth]", ""), sshd("alice", "alice@ttys001", ""), sudo, top}, "alice"},
		{"root's login has one process", []model.Process{listener, sshd("root", "root@pts/0", ""), run("bash", "root"), top}, "root"},
		{"nobody is let in yet", []model.Process{listener, monitor, run("ldap-keys", "nobody"), run("x", "nobody")}, "nobody"},
		{"a user's own sshd", []model.Process{sshd("mallory", "root@pts/0", ""), sh, sh}, "mallory"},
		{"one below a login", []model.Process{listener, monitor, own, run("sh", "alice"), sshd("alice", "root@pts/0", ""), sh, sh}, "alice"},
		{"su under the name of sshd", []model.Process{sshd("root", "root@pts/0", "/usr/bin/su"), sh, sh}, "mallory"},
		{"one whose file is gone", []model.Process{sshd("root", "root@pts/0", "gone"), sh, sh}, "mallory"},
	}
	for _, tt := range tests {
		if runtime.GOOS == "windows" && (tt.name == "su under the name of sshd" || tt.name == "one whose file is gone") {
			continue // no program there runs as somebody else than who starts it
		}
		if got := sshLoginUser(append([]model.Process{run("systemd", "root")}, tt.ancestry...)); got != tt.want {
			t.Errorf("%s: got %q, want %q", tt.name, got, tt.want)
		}
	}
}

// On macOS launchd listens, so no process in the chain shows sshd's port, and
// root's process is "alice [postauth]". Anybody can set SSH_CONNECTION.
func TestLoginWithoutListener(t *testing.T) {
	client, forward := tcp("192.0.2.10", 22, "203.0.113.5", 54136), tcp("192.0.2.10", 50000, "198.51.100.9", 443)
	const its, madeUp = "SSH_CONNECTION=203.0.113.5 54136 192.0.2.10 22", "SSH_CONNECTION=203.0.113.9 4444 198.51.100.7 22"
	chain := func(title string, held []model.Socket, ownTitle string, own []model.Socket, env string) []model.Process {
		return []model.Process{
			{PID: 1, Command: "launchd", User: "root"},
			{PID: 901, Command: "sshd-session", User: "root", Cmdline: "sshd-session: " + title, Sockets: held},
			{PID: 902, Command: "sshd-session", User: "alice", Cmdline: "sshd-session: " + ownTitle, Sockets: own},
			{PID: 903, Command: "sleep", User: "alice", Env: []string{env}},
		}
	}
	sees := []model.Socket{client}
	for _, tt := range []struct {
		name     string
		ancestry []model.Process
		address  string
		evidence model.LoginEvidence
	}{
		{"as root", chain("alice [postauth]", sees, "alice@ttys001", sees, its), "203.0.113.5", model.LoginSocket},
		{"as root, made up", chain("alice [postauth]", sees, "alice@ttys001", sees, madeUp), "203.0.113.5", model.LoginSocket},
		{"as root on other systems, made up", chain("alice [priv]", sees, "alice@pts/0", sees, madeUp), "203.0.113.5", model.LoginSocket},
		// Root's process is closed to others, and the user's may show a forward
		// only, whatever its title.
		{"without root", chain("alice [postauth]", nil, "alice@ttys001", sees, its), "203.0.113.5", model.LoginSocket},
		{"without root, made up", chain("alice [postauth]", nil, "alice@ttys001", sees, madeUp), "203.0.113.9", model.LoginEnvironment},
		{"without root, a forward", chain("alice [priv]", nil, "alice [postauth]", []model.Socket{forward}, its), "203.0.113.5", model.LoginEnvironment},
		// Root's login has one process, whose title names no such part.
		{"root's login, as root, made up", slices.Delete(chain("root@ttys001", sees, "", nil, madeUp), 2, 3), "203.0.113.5", model.LoginSocket},
		{"root's login, without root, made up", slices.Delete(chain("root@ttys001", sees, "", nil, madeUp), 2, 3), "203.0.113.9", model.LoginEnvironment},
	} {
		stubLogin(t, []model.Socket{client, forward}, nil, t.TempDir())
		seesAll = strings.Contains(tt.name, "as root")
		if l := Login(tt.ancestry, false); l == nil || l.Address != tt.address || l.Evidence != tt.evidence {
			t.Errorf("%s: got %+v, want %s by %s", tt.name, l, tt.address, tt.evidence)
		}
	}
}
