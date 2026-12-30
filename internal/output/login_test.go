package output

import (
	"testing"

	"github.com/pranshuparmar/witr/pkg/model"
)

func TestLoginText(t *testing.T) {
	login := func(edit func(*model.SSHLogin)) *model.SSHLogin {
		l := &model.SSHLogin{User: "deploy", Address: "203.0.113.5", Port: 54136, Evidence: model.LoginSocket}
		edit(l)
		return l
	}
	key := func(l *model.SSHLogin) { l.Method, l.KeyType, l.Fingerprint = "publickey", "ED25519", "SHA256:abc" }
	const who = "deploy from 203.0.113.5 port 54136"
	for _, c := range []struct {
		login *model.SSHLogin
		want  string
	}{
		{login(func(*model.SSHLogin) {}), who},
		{login(func(l *model.SSHLogin) { l.User, l.Port = "", 0 }), "from 203.0.113.5"},
		{login(key), who + ", with key ED25519 SHA256:abc"},
		{login(func(l *model.SSHLogin) { key(l); l.KeyComment = "alice@laptop" }), who + ", with key ED25519 SHA256:abc (alice@laptop)"},
		{login(func(l *model.SSHLogin) { key(l); l.CertificateID, l.Authority = "ci@corp", "RSA SHA256:ca" }), who + `, with certificate "ci@corp", signed by RSA SHA256:ca`},
		{login(func(l *model.SSHLogin) { l.Method = "password" }), who + ", with a password"},
		{login(func(l *model.SSHLogin) { l.Method = "keyboard-interactive/pam" }), who + ", by keyboard-interactive/pam"},
		// The key is the client computer's, not the user's.
		{login(func(l *model.SSHLogin) { key(l); l.Method = "hostbased" }), who + ", by hostbased"},
		{login(func(l *model.SSHLogin) { l.Evidence = model.LoginEnvironment }), who + " (only its environment says so)"},
	} {
		if got := loginText(c.login); got != c.want {
			t.Errorf("got  %s\nwant %s", got, c.want)
		}
	}
}
