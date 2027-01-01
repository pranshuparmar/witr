package launchd

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/pranshuparmar/witr/internal/batch"
)

// Many plists are read with one call, each as if it were read alone, and one
// that can't be read costs a few more, not one for each of the others.
func TestReadPlists(t *testing.T) {
	dir := t.TempDir()
	var paths []string
	for i, comment := range []string{"a", "ends &lt;/plist&gt;\n&lt;?xml here", "b", "broken", "c", "d", "e", "f"} {
		path := filepath.Join(dir, strings.Repeat("p", i+1)+".plist")
		text := `<?xml version="1.0" encoding="UTF-8"?><plist version="1.0"><dict><key>Label</key><string>job` + path + `</string><key>Comment</key><string>` + comment + `</string></dict></plist>`
		if comment == "broken" {
			text = text[:len(text)/2]
		}
		if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
		if comment == "b" {
			if err := exec.Command("/usr/bin/plutil", "-convert", "binary1", path).Run(); err != nil {
				t.Fatal(err)
			}
		}
		paths = append(paths, path)
	}
	calls, run := 0, plistXML
	plistXML = func(paths ...string) ([]byte, error) { calls++; return run(paths...) }
	t.Cleanup(func() { plistXML, plists = run, newCache[parsedPlist]() })

	defer batch.Begin()()
	for _, tc := range []struct {
		paths []string
		calls int
	}{{slices.Delete(slices.Clone(paths), 3, 4), 1}, {paths, 5}} {
		plists, calls = newCache[parsedPlist](), 0
		readPlists(tc.paths)
		if calls != tc.calls {
			t.Errorf("%d files took %d calls, want %d", len(tc.paths), calls, tc.calls)
		}
		for _, path := range tc.paths {
			want, wantErr := ParsePlist(path)
			got := plists.get(path, func() parsedPlist {
				if path != paths[3] && path != paths[2] {
					t.Errorf("%s wasn't kept", path)
				}
				info, err := ParsePlist(path)
				return parsedPlist{info, err}
			})
			if (got.err == nil) != (wantErr == nil) || wantErr == nil && (got.info.Label != want.Label || got.info.Comment != want.Comment || got.info.PlistPath != path) {
				t.Errorf("%s: %+v, %v; alone %+v, %v", path, got.info, got.err, want, wantErr)
			}
		}
	}
}

// A process that launchd didn't start is no job, and launchctl isn't asked
// about it.
func TestLaunchdsChild(t *testing.T) {
	asked := false
	saved := blameCommand
	blameCommand = func(int) ([]byte, error) { asked = true; return []byte("gui/501/com.example.job\n"), nil }
	t.Cleanup(func() { blameCommand = saved; resetState() })
	c := exec.Command("/bin/sh", "-c", "read wait")
	in, err := c.StdinPipe() // open until the test is over
	if err != nil {
		t.Fatal(err)
	}
	if err := c.Start(); err != nil {
		t.Fatal(err)
	}
	if label, _, err := GetServiceLabel(c.Process.Pid); err == nil || asked {
		t.Errorf("a child of this test is %q; asked launchctl: %v", label, asked)
	}
	_ = in.Close()
	_ = c.Wait()
}
