package source

import (
	"io/fs"
	"testing"

	"github.com/pranshuparmar/witr/pkg/model"
)

func TestDetectSSH(t *testing.T) {
	sshd := model.Process{PID: 900, Command: "sshd: alice@pts/3"}
	tests := []struct {
		name     string
		ancestry []model.Process
		want     string // "" for no SSH source
	}{
		{"not under sshd", []model.Process{{PID: 1, Command: "systemd"}, {PID: 5, Command: "bash"}}, ""},
		{"the target itself is sshd", []model.Process{{PID: 1, Command: "systemd"}, {PID: 900, Command: "sshd"}}, ""},
		{"client, tty and user on the target", []model.Process{
			{PID: 1, Command: "systemd"}, sshd,
			{PID: 950, Command: "vim", User: "alice", Env: []string{"SSH_CLIENT=203.0.113.5 50000 22", "SSH_TTY=/dev/pts/3"}},
		}, "SSH session from 203.0.113.5 (alice@pts/3)"},
		{"connection only, no tty", []model.Process{
			{PID: 1, Command: "systemd"}, {PID: 900, Command: "/usr/sbin/sshd"},
			{PID: 950, Command: "rsync", User: "bob", Env: []string{"SSH_CONNECTION=198.51.100.7 40000 10.0.0.2 22"}},
		}, "SSH session from 198.51.100.7 (bob)"},
		{"variables on an ancestor (sudo -i): the login's user", []model.Process{
			{PID: 1, Command: "systemd"}, sshd,
			{PID: 920, Command: "bash", User: "alice", Env: []string{"SSH_CLIENT=203.0.113.9 50001 22", "SSH_TTY=/dev/pts/4"}},
			{PID: 930, Command: "sudo", User: "root"},
			{PID: 950, Command: "top", User: "root"},
		}, "SSH session from 203.0.113.9 (alice@pts/4)"},
		{"su to another user: the login's user", []model.Process{
			{PID: 1, Command: "init"}, {PID: 880, Command: "sshd", User: "root"},
			{PID: 890, Command: "sshd-session", User: "root", Cmdline: "sshd-session: root@pts/0"},
			{PID: 920, Command: "sh", User: "root", Env: []string{"SSH_CLIENT=10.0.2.2 50002 22"}},
			{PID: 930, Command: "su", User: "root"},
			{PID: 940, Command: "sh", User: "witre2e-user"},
			{PID: 950, Command: "python3.12", User: "witre2e-user"},
		}, "SSH session from 10.0.2.2 (root@pts/0)"},
		{"login shell's user unknown: the target's", []model.Process{
			{PID: 1, Command: "systemd"}, sshd,
			{PID: 920, Command: "bash", Env: []string{"SSH_CLIENT=203.0.113.9 50001 22"}},
			{PID: 950, Command: "top", User: "carol"},
		}, "SSH session from 203.0.113.9 (carol)"},
		{"no user known", []model.Process{
			{PID: 1, Command: "systemd"}, sshd,
			{PID: 950, Command: "x", Env: []string{"SSH_CONNECTION=192.0.2.1 1 192.0.2.2 22"}},
		}, "SSH session from 192.0.2.1"},
		{"no variables in reach", []model.Process{{PID: 1, Command: "systemd"}, sshd, {PID: 950, Command: "x"}}, "SSH session"},
		// macOS hides /bin/zsh's environment; sshd's session process holds the
		// connection and names the terminal in its title.
		{"variables hidden: the connection of sshd's session process", []model.Process{
			{PID: 1, Command: "launchd"},
			{PID: 890, Command: "sshd-session: alice [postauth]", Cmdline: "sshd-session: alice [postauth]"},
			{PID: 900, Command: "sshd-session", Cmdline: "sshd-session: alice@ttys003", Sockets: []model.Socket{
				{Protocol: "TCP", State: "ESTABLISHED", Port: 22, Address: "192.0.2.10", RemoteAddress: "203.0.113.5", RemotePort: 50000},
			}},
			{PID: 950, Command: "zsh", User: "alice"},
		}, "SSH session from 203.0.113.5 (alice@ttys003)"},
		{"variables hidden, no terminal", []model.Process{
			{PID: 1, Command: "launchd"},
			{PID: 900, Command: "sshd-session", Cmdline: "sshd-session: alice@notty", Sockets: []model.Socket{
				{Protocol: "TCP", State: "LISTEN", Port: 22}, {Protocol: "TCP", State: "ESTABLISHED", Port: 22, RemoteAddress: "127.0.0.1", RemotePort: 65127},
			}},
			{PID: 950, Command: "zsh", User: "alice"},
		}, "SSH session from 127.0.0.1 (alice)"},
		{"an empty sshd title", []model.Process{{PID: 1, Command: "launchd"}, {PID: 900, Command: "sshd", Cmdline: "sshd: "}, {PID: 950, Command: "x"}}, "SSH session"},
		{"OpenSSH 9.8 session process", []model.Process{{PID: 1, Command: "systemd"}, {PID: 900, Command: "sshd-session"}, {PID: 950, Command: "x"}}, "SSH session"},
		{"a name that only starts with sshd", []model.Process{{PID: 1, Command: "systemd"}, {PID: 900, Command: "sshdump"}, {PID: 950, Command: "x"}}, ""},
		{"Windows OpenSSH", []model.Process{
			{PID: 4, Command: "services.exe"}, {PID: 900, Command: "sshd.exe"},
			{PID: 950, Command: "pwsh.exe", User: `HOST\alice`, Env: []string{"SSH_CLIENT=10.0.0.9 50000 22"}},
		}, `SSH session from 10.0.0.9 (HOST\alice)`},
		{"SSH_TTY on ancestor when target has SSH_CLIENT only", []model.Process{
			{PID: 1, Command: "systemd"}, sshd,
			{PID: 920, Command: "bash", User: "alice", Env: []string{"SSH_CLIENT=10.0.0.1 50000 22", "SSH_TTY=/dev/pts/7"}},
			{PID: 950, Command: "vim", User: "alice", Env: []string{"SSH_CLIENT=203.0.113.5 50000 22"}},
		}, "SSH session from 203.0.113.5 (alice@pts/7)"},
		{"no terminal, below an sshd started in another login", []model.Process{
			{PID: 1, Command: "systemd"}, sshd,
			{PID: 920, Command: "bash", User: "root", Env: []string{"SSH_CLIENT=10.0.0.1 50000 22", "SSH_TTY=/dev/pts/7"}},
			{PID: 930, Command: "sshd", User: "root"},
			{PID: 950, Command: "rsync", User: "alice", Env: []string{"SSH_CLIENT=203.0.113.5 50000 2222"}},
		}, "SSH session from 203.0.113.5 (alice)"},
		// alice started an sshd as root and bob logged in through it: to her,
		// bob's environment and connection are out of sight, and her own
		// login's aren't his.
		{"out of sight, below an sshd started in another login", []model.Process{
			{PID: 1, Command: "systemd"},
			{PID: 900, Command: "sshd-session", Cmdline: "sshd-session: alice@pts/7", User: "alice", Sockets: []model.Socket{
				{Protocol: "TCP", State: "ESTABLISHED", Port: 22, RemoteAddress: "10.0.0.1", RemotePort: 50000},
			}},
			{PID: 920, Command: "bash", User: "alice", Env: []string{"SSH_CLIENT=10.0.0.1 50000 22", "SSH_TTY=/dev/pts/7"}},
			{PID: 930, Command: "sshd", User: "root"},
			{PID: 940, Command: "sshd-session", Cmdline: "sshd-session: bob@pts/8", User: "bob"},
			{PID: 950, Command: "vim", User: "bob"},
		}, "SSH session"},
		{"no terminal, below alice's own sshd, all variables hidden", []model.Process{
			{PID: 1, Command: "launchd"},
			{PID: 900, Command: "sshd-session", Cmdline: "sshd-session: alice@ttys004", User: "alice", Sockets: []model.Socket{
				{Protocol: "TCP", State: "ESTABLISHED", Port: 22091, RemoteAddress: "203.0.113.5", RemotePort: 50000},
			}},
			{PID: 920, Command: "zsh", User: "alice"},
			{PID: 930, Command: "sshd", Cmdline: "sshd: /usr/sbin/sshd -D [listener] 0 of 10-100 startups", User: "alice"},
			{PID: 940, Command: "sshd-session", Cmdline: "sshd-session: alice@notty", User: "alice", Sockets: []model.Socket{
				{Protocol: "TCP", State: "ESTABLISHED", Port: 22092, RemoteAddress: "127.0.0.1", RemotePort: 50001},
			}},
			{PID: 950, Command: "zsh", User: "alice"},
		}, "SSH session from 127.0.0.1 (alice)"},
	}
	for _, tt := range tests {
		src := detectSSH(tt.ancestry)
		switch {
		case tt.want == "" && src != nil:
			t.Errorf("%s: got %+v, want no SSH source", tt.name, *src)
		case tt.want != "" && src == nil:
			t.Errorf("%s: no SSH source, want %q", tt.name, tt.want)
		case src != nil && (src.Type != model.SourceSSH || src.Name != "sshd" || src.Description != tt.want):
			t.Errorf("%s: got %+v, want description %q", tt.name, *src, tt.want)
		}
	}
}

// A session's sshd also holds its port forwards' connections; the client's is
// the one on the server's port (another sshd's listener), else on the lowest
// local port, whichever order the sockets come in.
// The terminal comes from the connection's own sshd: a program the user calls
// sshd, further down, can claim any.
func TestSSHTerminalOfConnection(t *testing.T) {
	client := []model.Socket{{Port: 22, Protocol: "TCP", State: "ESTABLISHED", RemoteAddress: "10.0.2.2", RemotePort: 5000}}
	sshd := func(user, title string) model.Process {
		return model.Process{Command: "sshd-session", User: user, Cmdline: "sshd-session: " + title, Sockets: client}
	}
	sh, fake := model.Process{Command: "sh", User: "alice"}, model.Process{Command: "sshd-session", User: "alice", Cmdline: "sshd-session: root@pts/0"}
	oldMode, oldUser := programMode, systemUser
	defer func() { programMode, systemUser = oldMode, oldUser }()
	programMode = func(model.Process) (fs.FileMode, error) { return 0, fs.ErrPermission }
	systemUser = func() string { return "root" }
	for _, tc := range []struct {
		name  string
		chain []model.Process
		want  string
	}{
		{"a login without one", []model.Process{sshd("root", "alice [priv]"), sshd("alice", "alice@notty"), sh, fake, sh}, "SSH session from 10.0.2.2 (alice)"},
		{"a login with one", []model.Process{sshd("root", "alice [priv]"), sshd("alice", "alice@pts/3"), sh, fake, sh}, "SSH session from 10.0.2.2 (alice@pts/3)"},
		{"a name with an @, without one", []model.Process{sshd("root", "w2.a@corp.com [priv]"), sshd("w2.a@corp.com", "w2.a@corp.com@notty"), sh, sh}, "SSH session from 10.0.2.2 (w2.a@corp.com)"},
		{"a name with an @, with two", []model.Process{sshd("root", "w2.a@corp.com [priv]"), sshd("w2.a@corp.com", "w2.a@corp.com@pts/3,pts/4"), sh, sh}, "SSH session from 10.0.2.2 (w2.a@corp.com@pts/3,pts/4)"},
		{"a name with an @, only forwarding", []model.Process{sshd("root", "w2.a@corp.com [priv]"), sshd("w2.a@corp.com", "w2.a@corp.com"), sh, sh}, "SSH session from 10.0.2.2 (w2.a@corp.com)"},
		{"sftp, a login without one", []model.Process{sshd("root", "alice [priv]"), sshd("alice", "alice@internal-sftp"), sh, sh}, "SSH session from 10.0.2.2 (alice)"},
		{"the user's own server", []model.Process{sshd("alice", "alice@ttys003"), sh, sh}, "SSH session from 10.0.2.2 (alice@ttys003)"},
	} {
		if got := detectSSH(tc.chain); got == nil || got.Description != tc.want {
			t.Errorf("%s: %+v, want %q", tc.name, got, tc.want)
		}
	}
}

func TestSSHPeer(t *testing.T) {
	client := model.Socket{Protocol: "TCP", State: "ESTABLISHED", Port: 22, RemoteAddress: "203.0.113.7", RemotePort: 51000}
	forwardL := model.Socket{Protocol: "TCP", State: "ESTABLISHED", Port: 54012, RemoteAddress: "10.0.0.5", RemotePort: 5432}
	session := func(socks ...model.Socket) model.Process {
		return model.Process{PID: 900, Command: "sshd-session", Sockets: socks}
	}
	cases := []struct {
		name  string
		chain []model.Process
		want  string
	}{
		{"client first", []model.Process{session(client, forwardL)}, "203.0.113.7"},
		{"forward first", []model.Process{session(forwardL, client)}, "203.0.113.7"},
		{"nothing visible", []model.Process{session()}, ""},
		{"over IPv6", []model.Process{session(model.Socket{Protocol: "TCP6", State: "ESTABLISHED", Port: 22, RemoteAddress: "2001:db8::7", RemotePort: 51000})}, "2001:db8::7"},
		{"no sshd", []model.Process{{Command: "bash", Sockets: []model.Socket{client}}}, ""},
		// The server listens on 2222; an ssh -R connection the session
		// accepted is on port 80, lower than the client's.
		{"server's port", []model.Process{
			{PID: 800, Command: "sshd", Sockets: []model.Socket{{Protocol: "TCP", State: "LISTEN", Port: 2222}}},
			session(
				model.Socket{Protocol: "TCP", State: "ESTABLISHED", Port: 80, RemoteAddress: "127.0.0.1", RemotePort: 50100},
				model.Socket{Protocol: "TCP", State: "ESTABLISHED", Port: 2222, RemoteAddress: "198.51.100.9", RemotePort: 50200},
			),
		}, "198.51.100.9"},
	}
	for _, c := range cases {
		if got := sshPeer(c.chain); got != c.want {
			t.Errorf("%s: sshPeer = %q, want %q", c.name, got, c.want)
		}
	}
}

// OpenSSH 9.8 runs each connection in sshd-session (sshd-session.exe on
// Windows): the login is the first process below it, not sshd-session itself.
func TestSSHLoginUserSessionProcess(t *testing.T) {
	for _, session := range []string{"sshd-session", "sshd-session.exe", "sshd-session: alice@pts/0"} {
		ancestry := []model.Process{
			{PID: 10, Command: "sshd.exe", User: "SYSTEM"},
			{PID: 11, Command: session, User: "SYSTEM"},
			{PID: 12, Command: "pwsh.exe", User: "alice"},
			{PID: 13, Command: "node.exe", User: "alice"},
		}
		if got := sshLoginUser(ancestry); got != "alice" {
			t.Errorf("%s: sshLoginUser = %q, want alice", session, got)
		}
	}
}
