//go:build !windows

package app

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// The hint keeps the word witr was run as while sudo finds the same witr by
// it, and gives the path otherwise.
func TestProgramForSudo(t *testing.T) {
	root := t.TempDir()
	add := func(dir, content string, mode os.FileMode) string {
		t.Helper()
		if err := os.MkdirAll(filepath.Join(root, dir), 0o755); err != nil {
			t.Fatal(err)
		}
		path := filepath.Join(root, dir, "witr")
		if err := os.WriteFile(path, []byte(content), mode); err != nil {
			t.Fatal(err)
		}
		return path
	}
	home := add("home/go/bin", "new", 0o755)
	system := add("usr/bin", "old", 0o755)
	add("notes", "text", 0o644)
	store := add("store", "new", 0o755)
	for _, dir := range []string{"linked", "brew/bin"} {
		if err := os.MkdirAll(filepath.Join(root, dir), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(store, filepath.Join(root, dir, "witr")); err != nil {
			t.Fatal(err)
		}
	}

	tests := []struct {
		name             string
		self, path, want string
		folders          []string
	}{
		{"in a folder sudo searches", system, "usr/bin", "witr", []string{"sbin", "usr/bin"}},
		{"linked from one", store, "linked", "witr", []string{"linked"}},
		{"in the user's own folder", home, "home/go/bin", home, []string{"sbin", "usr/lib"}},
		{"sudo would find an older one", home, "home/go/bin", home, []string{"usr/bin"}},
		{"another one first", system, "usr/bin", system, []string{"home/go/bin", "usr/bin"}},
		{"a file sudo can't run", system, "usr/bin", "witr", []string{"notes", "usr/bin"}},
		{"found through a link", store, "brew/bin", filepath.Join(root, "brew/bin/witr"), []string{"usr/bin"}},
		{"a wrapper both find", store, "usr/bin", "witr", []string{"usr/bin"}},
		{"no longer on PATH", home, "sbin", home, []string{"usr/bin"}},
		{"replaced since it started", filepath.Join(root, "gone"), "usr/bin", "witr", []string{"usr/bin"}},
	}
	for _, tt := range tests {
		t.Setenv("PATH", filepath.Join(root, tt.path))
		var folders []string
		for _, dir := range tt.folders {
			folders = append(folders, filepath.Join(root, dir))
		}
		if got := programForSudo("witr", tt.self, folders); got != tt.want {
			t.Errorf("%s: %q, want %q", tt.name, got, tt.want)
		}
	}
}

func TestSudoProgramKeepsPaths(t *testing.T) {
	for _, arg0 := range []string{"./witr", "/opt/witr/witr", "bin/witr"} {
		if got := sudoProgram(arg0); got != arg0 {
			t.Errorf("sudoProgram(%q) = %q, want it as typed", arg0, got)
		}
	}
}

func TestLinuxSudoFolders(t *testing.T) {
	tests := []struct {
		name, release    string
		usersPATH, local bool
	}{
		{"Debian", "PRETTY_NAME=\"Debian GNU/Linux 13\"\nID=debian\n", false, true},
		{"Ubuntu", "ID=ubuntu\nID_LIKE=debian\n", false, true},
		{"Fedora", "ID=fedora\n", false, true},
		{"Amazon Linux", "ID=\"amzn\"\nID_LIKE=\"fedora\"\n", false, true},
		{"RHEL", "ID=\"rhel\"\nID_LIKE=\"fedora\"\n", false, false},
		{"AlmaLinux", "ID=\"almalinux\"\nID_LIKE=\"rhel centos fedora\"\n", false, false},
		{"Oracle Linux", "ID=\"ol\"\nID_LIKE=\"fedora\"\n", false, false},
		{"NixOS", "ID=nixos\n", true, false},
		{"none", "", false, true},
	}
	for _, tt := range tests {
		got := linuxSudoFolders(tt.release)
		if (got == nil) != tt.usersPATH || slices.Contains(got, "/usr/local/bin") != tt.local {
			t.Errorf("%s: %q", tt.name, got)
		}
	}
}
