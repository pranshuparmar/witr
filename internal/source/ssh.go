package source

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/pranshuparmar/witr/pkg/model"
)

// isSSHDaemon reports whether command names the SSH server: its listener, or
// the per-connection process, whose title reads "sshd: alice@pts/3" (on
// OpenSSH 9.8 and later, sshd-session).
func isSSHDaemon(command string) bool {
	fields := strings.Fields(command)
	if len(fields) == 0 {
		return false
	}
	switch strings.ToLower(strings.TrimSuffix(filepath.Base(fields[0]), ":")) {
	case "sshd", "sshd.exe", "sshd-session", "sshd-session.exe", "sshd-auth", "sshd-auth.exe":
		return true
	}
	return false
}

func detectSSH(ancestry []model.Process) *model.Source {
	if len(ancestry) < 2 {
		return nil
	}

	// Look for sshd in the ancestry chain (excluding the target itself)
	hasSSHD := false
	for i := 0; i < len(ancestry)-1; i++ {
		if isSSHDaemon(ancestry[i].Command) {
			hasSSHD = true
			break
		}
	}
	if !hasSSHD {
		return nil
	}

	// Extract SSH connection details from environment variables.
	// Check all processes in the chain (target first, then ancestors) because
	// su/sudo create clean login shells that don't inherit SSH_* vars.
	var remoteIP, envIP, tty string

	for i := len(ancestry) - 1; i >= 0 && (envIP == "" || tty == ""); i-- {
		if i < len(ancestry)-1 && isSSHDaemon(ancestry[i].Command) {
			break // what is above belongs to the login that started this sshd
		}
		needIP := envIP == ""
		for _, entry := range ancestry[i].Env {
			key, val, ok := strings.Cut(entry, "=")
			if !ok {
				continue
			}
			switch key {
			case "SSH_CLIENT":
				if needIP {
					if fields := strings.Fields(val); len(fields) >= 1 {
						envIP = fields[0]
					}
				}
			case "SSH_CONNECTION":
				if envIP == "" {
					if fields := strings.Fields(val); len(fields) >= 1 {
						envIP = fields[0]
					}
				}
			case "SSH_TTY":
				if tty == "" {
					tty = val
				}
			}
		}
	}

	// Anybody can set these, so the connection that the system's sshd holds
	// comes first, unless it may be a port forward's.
	if c, ok := nearestSSHConnection(ancestry[:len(ancestry)-1]); ok {
		if s := readSession(ancestry, c, false); !s.guess {
			remoteIP = s.login.Address
		}
	}
	if remoteIP == "" {
		remoteIP = envIP
	}

	// The environment isn't always readable: macOS hides that of its own
	// programs (/bin/zsh) from every other process. The connection itself
	// is held by sshd's per-session process, the user's own, whose title also
	// names the terminal ("sshd-session: alice@ttys003", or "@notty").
	if remoteIP == "" {
		remoteIP = sshPeer(ancestry[:len(ancestry)-1])
	}
	if tty == "" {
		tty = sshTitleTTY(ancestry[:len(ancestry)-1])
	}

	user := sshLoginUser(ancestry)
	desc := "SSH session"
	if remoteIP != "" {
		if tty != "" {
			desc = fmt.Sprintf("SSH session from %s (%s@%s)", remoteIP, user, strings.TrimPrefix(tty, "/dev/"))
		} else if user != "" {
			desc = fmt.Sprintf("SSH session from %s (%s)", remoteIP, user)
		} else {
			desc = fmt.Sprintf("SSH session from %s", remoteIP)
		}
	}

	return &model.Source{
		Type:        model.SourceSSH,
		Name:        "sshd",
		Description: desc,
	}
}

// sshLoginUser is the user who logged in: the one the title of the system's
// sshd names, or else the owner of the first process the session started below
// sshd (the login shell, or the sudo of "ssh host sudo ..."), not the target's,
// which su or sudo may have changed. The target's user when that one is unknown.
func sshLoginUser(ancestry []model.Process) string {
	last := len(ancestry) - 1
	if u := titledSSHUser(ancestry[:last]); u != "" {
		return u
	}
	for i := last - 1; i >= 0; i-- {
		if isSSHDaemon(ancestry[i].Command) {
			if u := ancestry[i+1].User; u != "" {
				return u
			}
			break
		}
	}
	return ancestry[last].User
}

// nearestSSHDs returns the sshd processes of the session that the end of chain
// belongs to: the last ones in a row. An sshd further up, with other processes
// between, is the one of the login that started these.
func nearestSSHDs(chain []model.Process) []model.Process {
	end := len(chain)
	for end > 0 && !isSSHDaemon(chain[end-1].Command) {
		end--
	}
	first := end
	for first > 0 && isSSHDaemon(chain[first-1].Command) {
		first--
	}
	return chain[first:end]
}

// sshPeer returns the client's address from the connection an sshd process
// in chain holds, the nearest one first: an established TCP socket with a
// remote end. A session's sshd also holds the connections its port forwards
// open (ssh -L) and accept (ssh -R), so the client's is the one on a port
// another sshd in chain listens on (the server's), else the one on the
// lowest local port: a forward's own end is on a port the system picked, or
// on the forwarded one. "" when none is visible (another user's sshd without
// root).
func sshPeer(chain []model.Process) string {
	chain = nearestSSHDs(chain)
	for i := len(chain) - 1; i >= 0; i-- {
		served := map[int]bool{}
		for j, p := range chain {
			if j == i {
				continue
			}
			for _, s := range p.Sockets {
				if isTCP(s) && s.State == "LISTEN" {
					served[s.Port] = true
				}
			}
		}
		var peer *model.Socket
		for j, s := range chain[i].Sockets {
			if !isTCP(s) || s.State != "ESTABLISHED" || s.RemoteAddress == "" {
				continue
			}
			if served[s.Port] {
				return s.RemoteAddress
			}
			if peer == nil || s.Port < peer.Port {
				peer = &chain[i].Sockets[j]
			}
		}
		if peer != nil {
			return peer.RemoteAddress
		}
	}
	return ""
}

// isTCP reports whether s is a TCP socket: IPv6 ones are TCP6 on some systems.
func isTCP(s model.Socket) bool { return strings.HasPrefix(s.Protocol, "TCP") }

// sshTitleTTY returns the terminal an sshd process in chain names in its
// title ("sshd: alice@pts/3", "sshd-session: alice@ttys003"), or "" for a
// session without one ("@notty"). Any program can call itself sshd, so where
// the system's serves the connection, only its own title counts.
func sshTitleTTY(chain []model.Process) string {
	if c, ok := nearestSSHConnection(chain); ok {
		chain = chain[c.first : c.last+1]
	}
	chain = nearestSSHDs(chain)
	for i := len(chain) - 1; i >= 0; i-- {
		if chain[i].Cmdline == "" {
			continue
		}
		if m := titleTerminal.FindStringSubmatch(sshTitle(chain[i])); m != nil && m[2] != "" {
			return m[1]
		}
	}
	return ""
}
