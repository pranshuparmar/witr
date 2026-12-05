//go:build windows

package sysbin

import "os/user"

// LookupUser is user.Lookup, which on Windows asks the system itself.
func LookupUser(name string) (*user.User, error) { return user.Lookup(name) }

// LookupUserID is user.LookupId, which on Windows asks the system itself.
func LookupUserID(uid string) (*user.User, error) { return user.LookupId(uid) }
