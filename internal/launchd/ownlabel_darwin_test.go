package launchd

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestOwnLabel(t *testing.T) {
	dir := t.TempDir()
	long := "com.example." + strings.Repeat("x", 80)
	for _, binary := range []bool{false, true} {
		for file, label := range map[string]string{
			"ssh": "com.example.sshd", "com.example.web": "com.example.web.reloaded", "short": "short", "com.example.db": "com.example.db", long: long,
		} {
			path := filepath.Join(dir, file+".plist")
			// Its own name is also what it runs, and its port's.
			text := `<?xml version="1.0" encoding="UTF-8"?><plist version="1.0"><dict><key>Bonjour</key><array><string>` + file + `</string></array>
	<key>Label</key>
	<string>` + label + `</string><key>Sockets</key><dict><key>SockServiceName</key><string>` + file + `</string></dict></dict></plist>`
			if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
				t.Fatal(err)
			}
			if binary {
				if err := exec.Command("/usr/bin/plutil", "-convert", "binary1", path).Run(); err != nil {
					t.Fatal(err)
				}
			}
			if got := (JobPlist{Path: path, Label: file}).OwnLabel(); got != label {
				t.Errorf("%s.plist, binary %v: %s, want %s", file, binary, got, label)
			}
			// Without a program for each: a word like "apple" fits hundreds.
			data, _ := os.ReadFile(path)
			if got := xmlLabel(data) + binaryLabel(data); got != label {
				t.Errorf("%s.plist, binary %v: read %q, want %q", file, binary, got, label)
			}
			for n := range data { // whatever is in the file, it's only read
				_ = binaryLabel(data[:n])
				broken := bytes.Clone(data)
				broken[n] ^= 0xff
				_ = binaryLabel(broken)
			}
		}
	}
	if got := (JobPlist{Path: filepath.Join(dir, "none.plist"), Label: "none"}).OwnLabel(); got != "none" {
		t.Errorf("no file: %s", got)
	}
	for text, want := range map[string]string{
		"<!-- <key>Label</key><string>old</string> --><key>Program</key>": "",
		"<key>Label</key><string>a&amp;b</string>":                        "", // plutil reads it
		"<key>Label</key><dict/><string>x</string>":                       "",
		"<key>A</key><string>Label</string>":                              "",
	} {
		if got := xmlLabel([]byte(text)); got != want {
			t.Errorf("%s: %q", text, got)
		}
	}
}
