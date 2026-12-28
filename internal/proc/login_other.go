//go:build !linux && !freebsd

package proc

// loginUser is "": macOS leaves the login name out of what it says about a
// process, and Windows has none apart from the account it runs as, elevated
// or not.
func loginUser(int, string) string { return "" }
