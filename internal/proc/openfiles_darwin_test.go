//go:build darwin

package proc

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/pranshuparmar/witr/pkg/model"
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

// lsof's field output names the process in full, spaces included, and gives
// each file's access mode; sockets, pipes and /dev/null aren't files a user
// asks about.
func TestParseLsofOpenFiles(t *testing.T) {
	out := "p501\ncwitre2e open long name\nfcwd\na \ntDIR\nn/Users/u\nf3\nau\ntREG\nn/Users/u/open file.dat\nf4\nar\ntREG\nn/dev/null\nf5\nau\ntIPv4\nn127.0.0.1:80\n" +
		"p1\nclaunchd\nftxt\na \ntREG\nn/sbin/launchd\nf9\naw\ntREG\nn/var/log/x.log\n"
	got := parseLsofOpenFiles(out)
	want := []model.LockedFile{
		{PID: 501, Process: "witre2e open long name", Path: "/Users/u", Type: "OPEN"},
		{PID: 501, Process: "witre2e open long name", Path: "/Users/u/open file.dat", Type: "OPEN", Mode: "RW"},
		{PID: 1, Process: "launchd", Path: "/sbin/launchd", Type: "OPEN"},
		{PID: 1, Process: "launchd", Path: "/var/log/x.log", Type: "OPEN", Mode: "W"},
	}
	if len(got) != len(want) {
		t.Fatalf("got %d files, want %d: %+v", len(got), len(want), got)
	}
	for i := range want {
		if *got[i] != want[i] {
			t.Errorf("file %d = %+v, want %+v", i, *got[i], want[i])
		}
	}
}
