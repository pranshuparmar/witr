//go:build !windows

package sysbin

import (
	"errors"
	"os/user"
	"slices"
	"strings"
	"testing"
)

// nameServices stands in for getent and id, knowing one user that only the
// system's name services have (LDAP, sssd), and records what was asked.
func nameServices(t *testing.T, files bool) *[]string {
	t.Helper()
	oldOutput, oldFiles := accountOutput, filesOnly
	t.Cleanup(func() { accountOutput, filesOnly = oldOutput, oldFiles })
	filesOnly = files
	var asked []string
	accountOutput = func(name string, args ...string) ([]byte, error) {
		asked = append(asked, name+" "+strings.Join(args, " "))
		switch strings.Join(append([]string{name}, args...), " ") {
		case "getent passwd witr-ldap-user", "getent passwd 1234567":
			return []byte("witr-ldap-user:*:1234567:1234500:LDAP User,,,:/home/witr-ldap-user:/bin/bash\n"), nil
		case "getent passwd witr-other":
			return []byte("someone-else:*:1234568:1234500::/home/someone-else:/bin/sh\n"), nil
		case "id -G witr-ldap-user":
			return []byte("1234500 5000 5001\n"), nil
		}
		return nil, errors.New("exit status 2")
	}
	return &asked
}

// Without cgo, os/user reads only /etc/passwd and /etc/group: a user known
// from LDAP or sssd is found through getent and id instead.
func TestLookupUserFromNameServices(t *testing.T) {
	nameServices(t, true)
	u, err := LookupUser("witr-ldap-user")
	if err != nil || u.Uid != "1234567" || u.Gid != "1234500" || u.HomeDir != "/home/witr-ldap-user" || u.Name != "LDAP User" {
		t.Fatalf("LookupUser = %+v, %v", u, err)
	}
	if u, err := LookupUserID("1234567"); err != nil || u.Username != "witr-ldap-user" {
		t.Errorf("LookupUserID = %+v, %v", u, err)
	}
	if ids, err := GroupIDs("witr-ldap-user"); err != nil || !slices.Equal(ids, []string{"1234500", "5000", "5001"}) {
		t.Errorf("GroupIDs = %v, %v", ids, err)
	}
	// A user no service knows stays unknown, for the "no such user" note.
	var unknown user.UnknownUserError
	if _, err := LookupUser("witr-no-such-user"); !errors.As(err, &unknown) {
		t.Errorf("unknown user: %v, want user.UnknownUserError", err)
	}
	// An answer for another user isn't taken.
	if u, err := LookupUser("witr-other"); err == nil {
		t.Errorf("took getent's entry for another user: %+v", u)
	}
}

// macOS's os/user already asks the system, and nothing that reads as an
// option or holds a field separator goes to getent.
func TestLookupUserAsksNameServicesOnlyWhenNeeded(t *testing.T) {
	asked := nameServices(t, false)
	if _, err := LookupUser("witr-ldap-user"); err == nil || len(*asked) > 0 {
		t.Errorf("asked %q where os/user asks the system itself", *asked)
	}
	asked = nameServices(t, true)
	for _, key := range []string{"-s", "--help", "a:b", "a\nb"} {
		_, _ = LookupUser(key)
		_, _ = GroupIDs(key)
	}
	if len(*asked) > 0 {
		t.Errorf("asked the name services %q", *asked)
	}
}

// Under sudo by a user only the name services know, witr still acts for that
// user, in the user's groups.
func TestSudoUserFromNameServices(t *testing.T) {
	nameServices(t, true)
	oldEUID := geteuid
	t.Cleanup(func() { geteuid = oldEUID })
	geteuid = func() int { return 0 }
	for k, v := range map[string]string{"SUDO_UID": "1234567", "SUDO_GID": "1234500", "SUDO_USER": "witr-ldap-user"} {
		t.Setenv(k, v)
	}
	a, ok := sudoUser()
	if !ok || a.home != "/home/witr-ldap-user" {
		t.Fatalf("sudoUser = %+v, %v; want the LDAP user", a, ok)
	}
	if got := groupsOf("witr-ldap-user", 1234500, "linux"); !slices.Equal(got, []uint32{1234500, 5000, 5001}) {
		t.Errorf("groups = %v", got)
	}
}
