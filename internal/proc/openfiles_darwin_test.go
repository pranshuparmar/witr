//go:build darwin

package proc

import (
	"os"
	"path/filepath"
	"testing"
)

// The open-files list runs lsof in witr's locale: under cron's or ssh's C
// locale, a non-ASCII path still reads as itself, not as \xc3\xa9 escapes.
func TestListAllOpenFilesNonASCIIPathInCLocale(t *testing.T) {
	t.Setenv("LANG", "")
	t.Setenv("LC_ALL", "C")
	t.Setenv("LC_CTYPE", "C")
	name := filepath.Join(t.TempDir(), "Résumé-witre2e.txt")
	f, err := os.Create(name)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	real, err := filepath.EvalSymlinks(name) // /var is /private/var
	if err != nil {
		t.Fatal(err)
	}
	for _, lf := range ListAllOpenFiles() {
		if lf.PID == os.Getpid() && (lf.Path == real || lf.Path == name) {
			return
		}
	}
	t.Errorf("%s, held by this test, isn't in the open-files list under the C locale", real)
}
