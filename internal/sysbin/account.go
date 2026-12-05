package sysbin

import "fmt"

// NameServicesError says the system's name services couldn't be asked about
// a user: getent failed or didn't answer in time. Unlike
// user.UnknownUserError, it leaves open whether the user exists.
type NameServicesError struct {
	Key string
	Err error
}

func (e *NameServicesError) Error() string {
	return fmt.Sprintf("can't ask the system's name services about user %q: %v", e.Key, e.Err)
}

func (e *NameServicesError) Unwrap() error { return e.Err }
