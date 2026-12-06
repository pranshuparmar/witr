// Package snapshot holds what `witr all` decides from finished analyses: which
// processes match its filters, how they group by source (--summary), and the
// one tree they form (--summary --tree). It reads nothing from the system, so
// the playground's fixtures run the same code.
package snapshot

import (
	"slices"
	"strings"
	"time"

	"github.com/pranshuparmar/witr/pkg/model"
)

// Filter holds the filters checked on each analysis. Repeated values of one
// filter match any of them; different filters must all match.
type Filter struct {
	Users     []string           // owner names; a Windows name matches with or without its domain
	Sources   []model.SourceType // what started the process
	Since     time.Time          // started at or after
	Listening bool               // has a listening socket
	Parents   []int              // started by one of these, directly or through others
	Warnings  bool               // has warnings
}

// Match reports whether r passes every filter.
func (f Filter) Match(r model.Result) bool {
	p := r.Process
	switch {
	case len(f.Users) > 0 && !matchUser(f.Users, p.User):
		return false
	case len(f.Sources) > 0 && !slices.Contains(f.Sources, r.Source.Type):
		return false
	case !f.Since.IsZero() && (p.StartedAt.IsZero() || p.StartedAt.Before(f.Since)):
		return false
	case f.Listening && !Listening(p):
		return false
	case len(f.Parents) > 0 && !startedBy(r, f.Parents):
		return false
	case f.Warnings && len(r.Warnings) == 0:
		return false
	}
	return true
}

// UnknownUser is what a process's owner reads as when it couldn't be read; it
// never matches a --user filter.
const UnknownUser = "unknown"

// UserIs reports whether a process owned by user matches the --user value u.
func UserIs(u, user string) bool { return matchUser([]string{u}, user) }

func matchUser(users []string, user string) bool {
	if user == "" || user == UnknownUser {
		return false
	}
	_, short, _ := strings.Cut(user, `\`)
	for _, u := range users {
		if strings.EqualFold(u, user) || (short != "" && strings.EqualFold(u, short)) {
			return true
		}
	}
	return false
}

// Listening reports whether p accepts connections or datagrams: a TCP
// listener, or a bound UDP socket with no fixed peer.
func Listening(p model.Process) bool {
	return slices.ContainsFunc(p.Sockets, model.Socket.Listening)
}

// startedBy reports whether one of parents appears above the process in its
// ancestry.
func startedBy(r model.Result, parents []int) bool {
	for _, p := range r.Ancestry[:max(len(r.Ancestry)-1, 0)] {
		if slices.Contains(parents, p.PID) {
			return true
		}
	}
	return false
}
