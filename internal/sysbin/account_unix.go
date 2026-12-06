//go:build !windows

package sysbin

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os/exec"
	"os/user"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/pranshuparmar/witr/internal/batch"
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
	cmd := CommandContext(ctx, name, args...)
	// A child of the tool (a wrapper's) can hold the output open after the
	// tool is killed.
	cmd.WaitDelay = time.Second
	out, err := cmd.Output()
	if err != nil && ctx.Err() != nil {
		err = fmt.Errorf("%s didn't answer within %v", name, accountQueryTimeout)
	}
	return out, err
}

// accountTTL is how long getent's answer about a user is kept outside a witr
// all run, which keeps it for the whole run: --user is looked up as the
// filters are read and again for the run's notes, and a name server that
// doesn't answer mustn't be waited for twice.
const accountTTL = 10 * time.Second

var (
	passwdMu      sync.Mutex
	passwdAnswers = map[string]passwdAnswer{}
)

type passwdAnswer struct {
	u   *user.User
	err error
	at  time.Time
}

// LookupUser is user.Lookup, also finding a user the system knows only from
// its name services.
func LookupUser(name string) (*user.User, error) {
	u, err := user.Lookup(name)
	if !servicesKnow(err, name) {
		return u, err
	}
	found, servicesErr := getentPasswd(name)
	if servicesErr != nil {
		return nil, servicesErr
	}
	if found != nil && found.Username == name {
		return found, nil
	}
	return u, err
}

// LookupUserID is user.LookupId, also finding a user the system knows only
// from its name services. A record is taken only for the uid asked for: on
// macOS os/user reads the uid as a 32-bit uid_t, so one past 32 bits would
// name another user (2^32 root), as glibc's getent would too.
func LookupUserID(uid string) (*user.User, error) {
	u, err := user.LookupId(uid)
	if err == nil && !sameUID(u.Uid, uid) {
		return nil, unknownUID(uid)
	}
	if !servicesKnow(err, uid) {
		return u, err
	}
	found, servicesErr := getentPasswd(uid)
	if servicesErr != nil {
		return nil, servicesErr
	}
	if found != nil && sameUID(found.Uid, uid) {
		return found, nil
	}
	return u, err
}

// sameUID reports whether a record's uid is the uid asked for, compared as
// the 32-bit numbers uids are.
func sameUID(record, asked string) bool {
	a, err1 := strconv.ParseUint(record, 10, 32)
	b, err2 := strconv.ParseUint(asked, 10, 32)
	return err1 == nil && err2 == nil && a == b
}

// unknownUID is the error for a uid no user can have: os/user's own error
// for an unknown uid, or the parse error where an int can't hold it.
func unknownUID(uid string) error {
	n, err := strconv.Atoi(uid)
	if err != nil {
		return err
	}
	return user.UnknownUserIdError(n)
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

// getentPasswd is the passwd entry getent gives for key, a name or uid: nil
// when no name service has one, a *NameServicesError when they couldn't be
// asked. Answers are kept for accountTTL.
func getentPasswd(key string) (*user.User, error) {
	passwdMu.Lock()
	a, ok := passwdAnswers[key]
	passwdMu.Unlock()
	if ok && batch.Fresh(time.Since(a.at), accountTTL) {
		return a.u, a.err
	}
	u, err := askPasswd(key)
	passwdMu.Lock()
	passwdAnswers[key] = passwdAnswer{u, err, time.Now()}
	passwdMu.Unlock()
	return u, err
}

func askPasswd(key string) (*user.User, error) {
	out, err := accountOutput("getent", "passwd", key)
	if err != nil {
		if noEntry(err) {
			return nil, nil
		}
		return nil, &NameServicesError{Key: key, Err: err}
	}
	line, _, _ := strings.Cut(string(out), "\n")
	f := strings.Split(line, ":")
	if len(f) != 7 || f[0] == "" {
		return nil, nil
	}
	for _, id := range f[2:4] {
		if _, err := strconv.ParseUint(id, 10, 32); err != nil {
			return nil, nil
		}
	}
	gecos, _, _ := strings.Cut(f[4], ",")
	return &user.User{Username: f[0], Uid: f[2], Gid: f[3], Name: gecos, HomeDir: f[5]}, nil
}

// noEntry reports whether getent's failure (err) says no name service has
// the key: its exit status 2, or no getent at all, which leaves os/user's
// files as the answer. Anything else (no answer in time, a refused program)
// says nothing about the user.
func noEntry(err error) bool {
	var exit interface{ ExitCode() int }
	if errors.As(err, &exit) {
		return exit.ExitCode() == 2
	}
	return errors.Is(err, exec.ErrNotFound) || errors.Is(err, fs.ErrNotExist)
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
