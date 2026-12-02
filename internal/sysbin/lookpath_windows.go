//go:build windows

package sysbin

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"golang.org/x/sys/windows"

	"github.com/pranshuparmar/witr/internal/batch"
)

// lookupTTL is how long an answer is kept outside a witr all run, which keeps
// its answers throughout. The TUI notices a tool installed while it runs.
const lookupTTL = 10 * time.Second

type lookup struct {
	path string
	err  error
	at   time.Time
}

var (
	lookupsMu sync.Mutex
	lookups   = map[string]lookup{}
)

// lookPath is exec.LookPath, sped up for the container tools witr asks about,
// most of which aren't installed on Windows. exec.LookPath tries every PATHEXT
// extension in every PATH folder, about a tenth of a second for a name that
// isn't there, and one container lookup asks about seven tools, some twice.
// So a missing name is ruled out with one directory query per folder, and each
// answer is kept for a while; a name that may be there gets exec.LookPath's
// own answer.
func lookPath(name string) (string, error) {
	key := name + "\x00" + os.Getenv("PATH") + "\x00" + os.Getenv("PATHEXT")
	lookupsMu.Lock()
	e, ok := lookups[key]
	lookupsMu.Unlock()
	if ok && batch.Fresh(time.Since(e.at), lookupTTL) {
		return e.path, e.err
	}

	e = lookup{at: time.Now()}
	if absent(name) {
		e.err = &exec.Error{Name: name, Err: exec.ErrNotFound}
	} else {
		e.path, e.err = exec.LookPath(name)
	}
	lookupsMu.Lock()
	lookups[key] = e
	lookupsMu.Unlock()
	return e.path, e.err
}

// absent reports whether exec.LookPath is sure not to find name: no folder it
// searches (the current one, then PATH's) holds a file named name plus an
// extension. It answers only for a plain name, and anything it can't rule out
// counts as possibly there.
func absent(name string) bool {
	if strings.ContainsAny(name, `:\/.`) || !triesExtensions() {
		return false
	}
	dirs := filepath.SplitList(os.Getenv("PATH"))
	if _, ok := os.LookupEnv("NoDefaultCurrentDirectoryInExePath"); !ok {
		dirs = append([]string{"."}, dirs...)
	}
	for _, dir := range dirs {
		if dir != "" && mayMatch(filepath.Join(dir, name)+".*") {
			return false
		}
	}
	return true
}

// triesExtensions reports whether exec.LookPath adds PATHEXT's extensions to a
// plain name: it does unless PATHEXT is set but lists none, when it tries the
// bare name instead.
func triesExtensions() bool {
	x := os.Getenv("PATHEXT")
	return x == "" || strings.Trim(x, ";") != ""
}

// mayMatch reports whether a file matches pattern. A failure other than
// finding nothing counts as a match.
func mayMatch(pattern string) bool {
	p, err := windows.UTF16PtrFromString(pattern)
	if err != nil {
		return true
	}
	var data windows.Win32finddata
	h, err := windows.FindFirstFile(p, &data)
	if err != nil {
		return !errors.Is(err, windows.ERROR_FILE_NOT_FOUND) && !errors.Is(err, windows.ERROR_PATH_NOT_FOUND)
	}
	_ = windows.FindClose(h)
	return true
}
