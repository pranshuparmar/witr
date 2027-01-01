package source

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/pranshuparmar/witr/internal/systemzone"
)

func TestParseAccepted(t *testing.T) {
	for _, c := range []struct {
		msg  string
		want *loginRecord
	}{
		{"Accepted publickey for deploy from 10.0.2.2 port 54136 ssh2: ED25519 SHA256:JTCS+/k",
			&loginRecord{method: "publickey", user: "deploy", address: "10.0.2.2", port: 54136, keyType: "ED25519", fingerprint: "SHA256:JTCS+/k"}},
		{"Accepted password for deploy from 2001:db8::1 port 22022 ssh2\n", &loginRecord{method: "password", user: "deploy", address: "2001:db8::1", port: 22022}},
		{"Accepted keyboard-interactive/pam for bob from 10.0.0.1 port 5 ssh2", &loginRecord{method: "keyboard-interactive/pam", user: "bob", address: "10.0.0.1", port: 5}},
		{`Accepted publickey for CORP\ann lee from 10.0.0.1 port 5 ssh2: RSA MD5:aa:bb`, &loginRecord{method: "publickey", user: `CORP\ann lee`, address: "10.0.0.1", port: 5, keyType: "RSA", fingerprint: "MD5:aa:bb"}},
		{"Accepted publickey for ci from 10.0.0.1 port 5 ssh2: ED25519-CERT SHA256:key ID ci@corp (serial 7) CA RSA SHA256:ca",
			&loginRecord{method: "publickey", user: "ci", address: "10.0.0.1", port: 5, keyType: "ED25519-CERT", fingerprint: "SHA256:key", certID: "ci@corp", authority: "RSA SHA256:ca"}},
		{"Accepted publickey for ci from 10.0.0.1 port 5 ssh2: ED25519-CERT ID x from 9.9.9.9 port 1 ssh2: RSA SHA256:f (serial 7) CA RSA SHA256:ca",
			&loginRecord{method: "publickey", user: "ci", address: "10.0.0.1", port: 5, keyType: "ED25519-CERT", certID: "x from 9.9.9.9 port 1 ssh2: RSA SHA256:f", authority: "RSA SHA256:ca"}},
		{"Failed password for deploy from 10.0.2.2 port 54136 ssh2", nil},
		{"Accepted publickey for deploy from 10.0.2.2 port 99999 ssh2", nil},
		{"pam_unix(sshd:session): Accepted publickey for a from b port 1 ssh2", nil},
		{"", nil},
	} {
		got := parseAccepted(c.msg)
		if (got == nil) != (c.want == nil) || got != nil && *got != *c.want {
			t.Errorf("%q:\n got %+v\nwant %+v", c.msg, got, c.want)
		}
	}
}

func TestFindAccepted(t *testing.T) {
	zone := systemzone.Location()
	started := time.Now().Add(-time.Hour).Truncate(time.Second)
	at := func(d time.Duration) string { return started.Add(d).In(zone).Format(time.Stamp) }
	real := at(time.Second) + " web sshd-session[901]: Accepted publickey for deploy from 10.0.2.2 port 54136 ssh2: ED25519 SHA256:abc\n"
	before := at(-time.Hour) + " web kernel: hello\n"

	for _, c := range []struct {
		name, log string
		method    string
	}{
		{"sshd's line", before + real, "publickey"},
		{"RFC 3339 times", started.Add(-time.Hour).Format(time.RFC3339Nano) + " web x: y\n" +
			started.Add(time.Second).Format(time.RFC3339Nano) + " web sshd[901]: Accepted password for deploy from 10.0.2.2 port 54136 ssh2\n", "password"},
		{"the same line twice", before + real + real, "publickey"},
		{"another process's", before + at(0) + " web sshd[9011]: Accepted password for deploy from 10.0.2.2 port 54136 ssh2\n", ""},
		{"another program's", before + at(0) + " web logger[901]: Accepted password for deploy from 10.0.2.2 port 54136 ssh2\n", ""},
		{"an earlier process with this PID", at(-3*time.Hour) + " web x: y\n" + at(-2*time.Hour) + " web sshd[901]: Accepted password for deploy from 10.0.2.2 port 54136 ssh2\n", ""},
		{"a line that quotes sshd's", before + at(0) + " web sshd[950]: Invalid user x sshd[901]: Accepted password for deploy from 10.0.2.2 port 54136 ssh2\n", ""},
		{"a forged line about another login beside sshd's", before + real + at(2*time.Second) + " web sshd[901]: Accepted publickey for deploy from 10.0.2.2 port 1 ssh2: ED25519 SHA256:forged\n", "publickey"},
		// Any user can have a line written, so two that differ say nothing.
		{"a forged line beside sshd's", before + real + at(2*time.Second) + " web sshd[901]: Accepted publickey for deploy from 10.0.2.2 port 54136 ssh2: ED25519 SHA256:forged\n", ""},
		// And one alone counts only in a log that would have sshd's too.
		{"a log that begins after the login", real, ""},
	} {
		r := findAccepted([]byte(c.log), 901, started, func(r *loginRecord) bool { return r.port == 54136 })
		method := ""
		if r != nil {
			method = r.method
		}
		if method != c.method {
			t.Errorf("%s: method %q, want %q", c.name, method, c.method)
		}
	}
}

func TestKeyComment(t *testing.T) {
	// Two throwaway keys and their fingerprints, as ssh-keygen -l prints them.
	const (
		key  = "AAAAC3NzaC1lZDI1NTE5AAAAIOMqqnkVzrm0SdG6UOoqKLsabgH5C9okWi0dh2l9GKJl"
		sha  = "SHA256:+DiY3wvvV6TuJJhbpZisF/zLDA0zPMSvHdkr4UvCOqU"
		both = `command="echo ssh-ed25519 AAAA",no-pty ssh-ed25519 ` + key + " deploy@laptop of Ann\n"
	)
	home := t.TempDir()
	stubLogin(t, nil, nil, home)
	if got := keyComment("deploy", sha); got != "" {
		t.Errorf("no file: %q", got)
	}
	if err := os.Mkdir(filepath.Join(home, ".ssh"), 0o700); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(home, ".ssh", "authorized_keys")
	write := func(s string) {
		t.Helper()
		if err := os.WriteFile(file, []byte(s), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write("# comment\n\nssh-rsa AAAAB3NzaC1yc2EAAAADAQABAAAAgQC7 other\n#ssh-ed25519 " + key + " commented out\n" + both)
	if got := keyComment("deploy", sha); got != "deploy@laptop of Ann" {
		t.Errorf("comment = %q", got)
	}
	if got := keyComment("deploy", "SHA256:other"); got != "" {
		t.Errorf("another key's comment: %q", got)
	}
	write("no-pty\tssh-ed25519\t" + key + "\tdeploy@desk of\tAnn\n")
	if got := keyComment("deploy", sha); got != "deploy@desk of\tAnn" {
		t.Errorf("with tabs: %q", got)
	}
	write("ssh-ed25519 " + key + "\n")
	if got := keyComment("deploy", sha); got != "" {
		t.Errorf("a key without a comment: %q", got)
	}
	write(both)
	link := t.TempDir()
	if err := os.Symlink(filepath.Join(home, ".ssh"), filepath.Join(link, ".ssh")); err != nil {
		t.Skip(err)
	}
	stubLogin(t, nil, nil, link)
	if got := keyComment("deploy", sha); got != "" {
		t.Errorf("through a link to another's folder: %q", got)
	}
}

// Only the log that holds sshd's messages is read: another may have a line
// that a user wrote, and lack sshd's own.
func TestFileLoginRecordReadsOneLog(t *testing.T) {
	old := authLogs
	t.Cleanup(func() { authLogs = old })
	dir := t.TempDir()
	started := time.Now().Add(-time.Hour)
	line := func(d time.Duration, text string) string {
		return started.Add(d).In(systemzone.Location()).Format(time.Stamp) + " web " + text + "\n"
	}
	secure, messages := filepath.Join(dir, "secure"), filepath.Join(dir, "messages")
	authLogs = []string{filepath.Join(dir, "auth.log"), secure, messages}
	forged := line(-time.Hour, "x: y") + line(time.Second, "sshd[901]: Accepted publickey for deploy from 10.0.2.2 port 54136 ssh2: ED25519 SHA256:forged")
	if err := os.WriteFile(messages, []byte(forged), 0o600); err != nil {
		t.Fatal(err)
	}
	any := func(*loginRecord) bool { return true }
	if r := fileLoginRecord(901, started, any); r == nil {
		t.Error("the only log there is wasn't read")
	}
	if err := os.WriteFile(secure, []byte(line(-time.Hour, "x: y")), 0o600); err != nil {
		t.Fatal(err)
	}
	if r := fileLoginRecord(901, started, any); r != nil {
		t.Errorf("another log's line was taken: %+v", r)
	}
}

// The home folder may be on another user's disk that doesn't answer.
func TestKeyCommentLooksFirst(t *testing.T) {
	home := t.TempDir()
	stubLogin(t, nil, nil, home)
	defer func(f func(string) bool) { mayLook = f }(mayLook)
	var asked []string
	mayLook = func(path string) bool { asked = append(asked, path); return false }
	if got := keyComment("deploy", "SHA256:x"); got != "" || len(asked) != 1 || asked[0] != filepath.Join(home, ".ssh") {
		t.Errorf("got %q after asking about %q", got, asked)
	}
}
