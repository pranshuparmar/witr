//go:build !windows

package sysbin

import (
	"context"
	"errors"
	"os/user"
	"runtime"
	"strconv"
	"strings"
	"time"
)

// filesOnly is whether os/user reads only /etc/passwd and /etc/group, as it
// does without cgo everywhere but macOS, which asks the system library. A
// user the system knows from elsewhere (LDAP, sssd, NIS) is then looked up
// with getent and id, which go through the system's name services. A
// variable for tests.
var filesOnly = runtime.GOOS != "darwin"

// accountQueryTimeout bounds each getent or id call: a directory server that
// doesn't answer mustn't hold witr up.
const accountQueryTimeout = 5 * time.Second

// accountOutput runs an account tool (getent, id). A variable for tests.
var accountOutput = func(name string, args ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), accountQueryTimeout)
	defer cancel()
	return CommandContext(ctx, name, args...).Output()
}

// LookupUser is user.Lookup, also finding a user the system knows only from
// its name services.
func LookupUser(name string) (*user.User, error) {
	u, err := user.Lookup(name)
	if !servicesKnow(err, name) {
		return u, err
	}
	if found, ok := getentPasswd(name); ok && found.Username == name {
		return found, nil
	}
	return u, err
}

// LookupUserID is user.LookupId, also finding a user the system knows only
// from its name services.
func LookupUserID(uid string) (*user.User, error) {
	u, err := user.LookupId(uid)
	if !servicesKnow(err, uid) {
		return u, err
	}
	if found, ok := getentPasswd(uid); ok && found.Uid == uid {
		return found, nil
	}
	return u, err
}

// servicesKnow reports whether the system's name services may know the user
// key that os/user's files didn't (err).
func servicesKnow(err error, key string) bool {
	var name user.UnknownUserError
	var id user.UnknownUserIdError
	return filesOnly && (errors.As(err, &name) || errors.As(err, &id)) && plainKey(key)
}

// plainKey reports whether key can be handed to getent or id as a user: not
// empty, not read as an option, and on one line of one field.
func plainKey(key string) bool {
	return key != "" && !strings.HasPrefix(key, "-") && !strings.ContainsAny(key, ":\n")
}

// getentPasswd is the passwd entry getent gives for key, a name or uid.
func getentPasswd(key string) (*user.User, bool) {
	out, err := accountOutput("getent", "passwd", key)
	if err != nil {
		return nil, false
	}
	line, _, _ := strings.Cut(string(out), "\n")
	f := strings.Split(line, ":")
	if len(f) != 7 || f[0] == "" {
		return nil, false
	}
	for _, id := range f[2:4] {
		if _, err := strconv.ParseUint(id, 10, 32); err != nil {
			return nil, false
		}
	}
	gecos, _, _ := strings.Cut(f[4], ",")
	return &user.User{Username: f[0], Uid: f[2], Gid: f[3], Name: gecos, HomeDir: f[5]}, true
}

// GroupIDs lists the IDs of the groups the user name belongs to, from the
// system's name services (id -G) when os/user's files don't know the user.
func GroupIDs(name string) ([]string, error) {
	u, err := user.Lookup(name)
	if err == nil {
		return u.GroupIds()
	}
	if !servicesKnow(err, name) {
		return nil, err
	}
	out, idErr := accountOutput("id", "-G", name)
	if idErr != nil {
		return nil, err
	}
	ids := strings.Fields(string(out))
	for _, id := range ids {
		if _, err := strconv.ParseUint(id, 10, 32); err != nil {
			return nil, err
		}
	}
	if len(ids) == 0 {
		return nil, err
	}
	return ids, nil
}
