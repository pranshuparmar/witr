//go:build windows

package sysbin

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/sys/windows"
)

func resetLookups(t *testing.T) {
	t.Helper()
	clear := func() {
		lookupsMu.Lock()
		lookups = map[string]lookup{}
		lookupsMu.Unlock()
	}
	clear()
	t.Cleanup(clear)
}

func touch(t *testing.T, path string) {
	t.Helper()
	if err := os.WriteFile(path, nil, 0o755); err != nil {
		t.Fatal(err)
	}
}

// lookPath gives exec.LookPath's answer, path and error, whichever way it
// gets there.
func TestLookPathAgreesWithExec(t *testing.T) {
	bin, cwd, other := t.TempDir(), t.TempDir(), t.TempDir()
	touch(t, filepath.Join(bin, "witre2e-exe.exe"))
	touch(t, filepath.Join(bin, "witre2e-bat.bat"))
	touch(t, filepath.Join(bin, "witre2e-noext"))
	touch(t, filepath.Join(bin, "witre2e-other.txt"))
	if err := os.Mkdir(filepath.Join(bin, "witre2e-dir.exe"), 0o755); err != nil {
		t.Fatal(err)
	}
	touch(t, filepath.Join(cwd, "witre2e-dot.exe"))
	touch(t, filepath.Join(other, "witre2e-rel.exe"))
	t.Chdir(cwd)

	names := []string{"witre2e-exe", "witre2e-bat", "witre2e-noext", "witre2e-other", "witre2e-dir",
		"witre2e-dot", "witre2e-rel", "witre2e-missing", "witre2e-exe.exe", "witre2e-bat.BAT", filepath.Join(bin, "witre2e-exe")}
	rel, err := filepath.Rel(cwd, other)
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name          string
		path, pathext string
		noDot         bool
	}{
		{name: "default", path: bin + ";" + filepath.Join(bin, "missing"), pathext: ".COM;.EXE;.BAT;.CMD"},
		{name: "quoted and empty entries", path: `"` + bin + `";;`, pathext: ".EXE;.BAT"},
		{name: "relative entry", path: rel + ";" + bin, pathext: ".EXE"},
		{name: "no current directory", path: bin, pathext: ".EXE", noDot: true},
		{name: "PATHEXT unset", path: bin},
		{name: "PATHEXT without dots", path: bin, pathext: "exe;bat"},
		{name: "PATHEXT lists nothing", path: bin, pathext: ";;"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Setenv("PATH", c.path)
			t.Setenv("PATHEXT", c.pathext)
			if c.pathext == "" {
				if err := os.Unsetenv("PATHEXT"); err != nil {
					t.Fatal(err)
				}
			}
			t.Setenv("NoDefaultCurrentDirectoryInExePath", "")
			if !c.noDot {
				if err := os.Unsetenv("NoDefaultCurrentDirectoryInExePath"); err != nil {
					t.Fatal(err)
				}
			}
			for _, name := range names {
				resetLookups(t)
				want, wantErr := exec.LookPath(name)
				got, gotErr := lookPath(name)
				if got != want || (gotErr == nil) != (wantErr == nil) ||
					errors.Is(gotErr, exec.ErrNotFound) != errors.Is(wantErr, exec.ErrNotFound) ||
					errors.Is(gotErr, exec.ErrDot) != errors.Is(wantErr, exec.ErrDot) {
					t.Errorf("lookPath(%q) = %q, %v; exec.LookPath = %q, %v", name, got, gotErr, want, wantErr)
				}
			}
		})
	}
}

func TestAbsent(t *testing.T) {
	bin := t.TempDir()
	touch(t, filepath.Join(bin, "witre2e-here.exe"))
	t.Chdir(t.TempDir())
	t.Setenv("PATH", filepath.Join(bin, "missing")+";"+bin)
	t.Setenv("PATHEXT", ".COM;.EXE")

	if absent("witre2e-here") {
		t.Error("absent: a name PATH holds")
	}
	if !absent("witre2e-gone") {
		t.Error("not absent: a name nothing holds")
	}
	for _, name := range []string{"witre2e-gone.exe", `x\witre2e-gone`, "c:witre2e-gone"} {
		if absent(name) {
			t.Errorf("absent(%q): only plain names are ruled out", name)
		}
	}
	t.Setenv("PATHEXT", ";")
	if absent("witre2e-gone") {
		t.Error("absent with a PATHEXT that lists nothing, where exec tries the bare name")
	}
}

// setDACL replaces path's permissions with sddl's, not inheriting any.
func setDACL(t *testing.T, path, sddl string) {
	t.Helper()
	sd, err := windows.SecurityDescriptorFromString(sddl)
	if err != nil {
		t.Fatal(err)
	}
	dacl, _, err := sd.DACL()
	if err != nil {
		t.Fatal(err)
	}
	err = windows.SetNamedSecurityInfo(path, windows.SE_FILE_OBJECT,
		windows.DACL_SECURITY_INFORMATION|windows.PROTECTED_DACL_SECURITY_INFORMATION, nil, nil, dacl, nil)
	if err != nil {
		t.Fatal(err)
	}
}

// A folder that can be passed through but not listed fails the directory
// query, yet exec.LookPath finds a program in it, so it mustn't count as
// holding nothing.
func TestLookPathInFolderThatCantBeListed(t *testing.T) {
	resetLookups(t)
	bin := t.TempDir()
	exe := filepath.Join(bin, "witre2e-unlisted.exe")
	touch(t, exe)
	// Everyone: all rights but listing on the folder, all rights on what's in it.
	setDACL(t, bin, "D:P(A;;0x1F01FE;;;WD)(A;OICIIO;FA;;;WD)")
	t.Cleanup(func() { setDACL(t, bin, "D:P(A;OICI;FA;;;WD)") })
	t.Chdir(t.TempDir())
	t.Setenv("PATH", bin)
	t.Setenv("PATHEXT", ".EXE")

	p, err := windows.UTF16PtrFromString(filepath.Join(bin, "witre2e-unlisted.*"))
	if err != nil {
		t.Fatal(err)
	}
	var data windows.Win32finddata
	if h, err := windows.FindFirstFile(p, &data); err == nil {
		_ = windows.FindClose(h)
		t.Skip("this account lists the folder anyway (CI runners can); TestMayMatch covers the failure")
	} else if !errors.Is(err, windows.ERROR_ACCESS_DENIED) {
		t.Fatalf("listing the folder: %v; want access denied", err)
	}

	if absent("witre2e-unlisted") {
		t.Error("absent: a folder that can't be listed counted as holding nothing")
	}
	want, wantErr := exec.LookPath("witre2e-unlisted")
	if wantErr != nil || want != exe {
		t.Fatalf("exec.LookPath = %q, %v; want %q", want, wantErr, exe)
	}
	if got, err := lookPath("witre2e-unlisted"); err != nil || got != want {
		t.Errorf("lookPath = %q, %v; want %q", got, err, want)
	}
}

// Only finding nothing rules a folder out: any other failure, or a pattern
// too long for the query, counts as a possible match.
func TestMayMatch(t *testing.T) {
	var queried []string
	var fail error
	findFirstFile = func(name *uint16, _ *windows.Win32finddata) (windows.Handle, error) {
		queried = append(queried, windows.UTF16PtrToString(name))
		return windows.InvalidHandle, fail
	}
	t.Cleanup(func() { findFirstFile = windows.FindFirstFile })

	short := `C:\tools\witre2e.*`
	cases := []struct {
		name string
		err  error
		want bool
	}{
		{"found", nil, true},
		{"nothing matches", windows.ERROR_FILE_NOT_FOUND, false},
		{"no such folder", windows.ERROR_PATH_NOT_FOUND, false},
		{"can't be listed", windows.ERROR_ACCESS_DENIED, true},
		{"name too long", windows.ERROR_FILENAME_EXCED_RANGE, true},
	}
	for _, c := range cases {
		fail = c.err
		if got := mayMatch(short); got != c.want {
			t.Errorf("%s: mayMatch = %v, want %v", c.name, got, c.want)
		}
	}

	// A pattern n characters long.
	pattern := func(n int) string {
		return `C:\` + strings.Repeat("d", n-len(`C:\`)-len(`\witre2e.*`)) + `\witre2e.*`
	}
	fail = windows.ERROR_PATH_NOT_FOUND
	for _, c := range []struct {
		n       int
		want    bool
		queries int
	}{{longPath - 1, false, 1}, {longPath, true, 0}, {longPath + 100, true, 0}} {
		queried = nil
		if got := mayMatch(pattern(c.n)); got != c.want || len(queried) != c.queries {
			t.Errorf("a pattern of %d characters: mayMatch = %v after %d queries; want %v after %d", c.n, got, len(queried), c.want, c.queries)
		}
	}
}

// An answer is kept for the PATH it was found with.
func TestLookPathKeepsAnswers(t *testing.T) {
	resetLookups(t)
	bin := t.TempDir()
	exe := filepath.Join(bin, "witre2e-kept.exe")
	touch(t, exe)
	t.Chdir(t.TempDir())
	t.Setenv("PATH", bin)
	t.Setenv("PATHEXT", ".EXE")

	if p, err := lookPath("witre2e-kept"); err != nil || p != exe {
		t.Fatalf("lookPath = %q, %v; want %q", p, err, exe)
	}
	if err := os.Remove(exe); err != nil {
		t.Fatal(err)
	}
	if p, err := lookPath("witre2e-kept"); err != nil || p != exe {
		t.Errorf("second lookPath = %q, %v; want the kept %q", p, err, exe)
	}
	t.Setenv("PATH", bin+";")
	if _, err := lookPath("witre2e-kept"); !errors.Is(err, exec.ErrNotFound) {
		t.Errorf("lookPath under another PATH = %v; want ErrNotFound", err)
	}
}

func TestToolAndAvailable(t *testing.T) {
	resetLookups(t)
	bin := t.TempDir()
	exe := filepath.Join(bin, "witre2e-tool.exe")
	touch(t, exe)
	t.Chdir(t.TempDir())
	t.Setenv("PATH", bin)
	t.Setenv("PATHEXT", ".EXE")

	if !Available("witre2e-tool") || Available("witre2e-none") {
		t.Errorf("Available: tool %v, none %v", Available("witre2e-tool"), Available("witre2e-none"))
	}
	cmd := Tool(context.Background(), "witre2e-tool", "ps", "--all")
	if cmd.Err != nil || cmd.Path != exe || len(cmd.Args) != 3 || cmd.Args[0] != "witre2e-tool" || cmd.Args[2] != "--all" {
		t.Errorf("Tool = Path %q, Args %q, Err %v", cmd.Path, cmd.Args, cmd.Err)
	}
	missing := Tool(context.Background(), "witre2e-none", "ps")
	if err := missing.Run(); !errors.Is(err, exec.ErrNotFound) {
		t.Errorf("Tool of a missing name ran: %v", err)
	}
}
