//go:build !windows

package proc

// SystemUser is the name of the user the system's own services run as.
func SystemUser() string { return UserName(0) }
