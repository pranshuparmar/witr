//go:build darwin || freebsd || linux

package proc

import (
	"os"
	"path/filepath"
)

// socketMatcher tells which Unix-domain sockets are bound to one file: a
// server's listening socket, and the connections it accepted, which carry
// its name. A client's socket names no file of its own.
//
// The kernel keeps a socket's name as the process passed it to bind(2), so
// a relative one is taken from the process's working directory now: one
// that changed directory after binding is missed. A name is compared as a
// file, so any spelling of the path (through a symbolic link, say) finds it;
// a socket file hard-linked under another name, or renamed after binding,
// is missed.
type socketMatcher struct {
	target os.FileInfo     // nil for a file witr may not look at (MayLook)
	names  map[string]bool // that one's paths
	bases  map[string]bool // the file's own name, and its name behind links
	seen   map[string]bool // paths already compared, and whether they matched
}

func newSocketMatcher(path string) (*socketMatcher, error) {
	there, theirs, err := OnOthersMount(path)
	if err != nil {
		return nil, err
	}
	if theirs {
		return &socketMatcher{
			names: map[string]bool{path: true, there: true},
			bases: map[string]bool{filepath.Base(path): true, filepath.Base(there): true},
		}, nil
	}
	fi, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	m := &socketMatcher{target: fi, bases: map[string]bool{filepath.Base(path): true}, seen: make(map[string]bool)}
	if real, err := filepath.EvalSymlinks(path); err == nil {
		m.bases[filepath.Base(real)] = true
	}
	return m, nil
}

// boundTo reports whether a socket bound to name is the file. cwd gives the
// process's working directory, "" when it can't be read; it's asked only
// for a relative name. Names of other files aren't looked up, which keeps
// witr off other file systems (a network one can hang).
func (m *socketMatcher) boundTo(name string, cwd func() string) bool {
	if !m.named(name) {
		return false
	}
	if !filepath.IsAbs(name) {
		dir := cwd()
		if dir == "" {
			return false
		}
		name = filepath.Join(dir, name)
	}
	if m.target == nil {
		return m.names[name]
	}
	if !MayLook(name) {
		return false // the file is somewhere else
	}
	ok, done := m.seen[name]
	if !done {
		fi, err := os.Stat(name)
		ok = err == nil && os.SameFile(fi, m.target)
		m.seen[name] = ok
	}
	return ok
}

// named reports whether a socket bound to name may be the file: whether
// name ends in the file's own name.
func (m *socketMatcher) named(name string) bool {
	return name != "" && m.bases[filepath.Base(name)]
}
