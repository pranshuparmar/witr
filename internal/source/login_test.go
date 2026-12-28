package source

import (
	"io/fs"
	"testing"

	"github.com/pranshuparmar/witr/pkg/model"
)

// The user who logged in is the one the system's sshd names, also when sudo is
// the first thing the login runs, and never one that a program only called
// sshd names.
func TestSSHLoginUserFromTitle(t *testing.T) {
	old := programMode
	t.Cleanup(func() { programMode = old })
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
		{"macOS: after the login", []model.Process{sshd("root", "alice [priv]", ""), sshd("alice", "alice [postauth]", ""), sudo, top}, "alice"},
		{"root's login has one process", []model.Process{listener, sshd("root", "root@pts/0", ""), run("bash", "root"), top}, "root"},
		{"nobody is let in yet", []model.Process{listener, monitor, run("ldap-keys", "nobody"), run("x", "nobody")}, "nobody"},
		{"a user's own sshd", []model.Process{sshd("mallory", "root@pts/0", ""), sh, sh}, "mallory"},
		{"one below a login", []model.Process{listener, monitor, own, run("sh", "alice"), sshd("alice", "root@pts/0", ""), sh, sh}, "alice"},
		{"su under the name of sshd", []model.Process{sshd("root", "root@pts/0", "/usr/bin/su"), sh, sh}, "mallory"},
		{"one whose file is gone", []model.Process{sshd("root", "root@pts/0", "gone"), sh, sh}, "mallory"},
	}
	for _, tt := range tests {
		if got := sshLoginUser(append([]model.Process{run("systemd", "root")}, tt.ancestry...)); got != tt.want {
			t.Errorf("%s: got %q, want %q", tt.name, got, tt.want)
		}
	}
}
