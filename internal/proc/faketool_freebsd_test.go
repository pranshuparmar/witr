package proc

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/pranshuparmar/witr/internal/sysbin"
)

// fakeTool has witr run script in place of the system's tool name.
func fakeTool(t *testing.T, name, script string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	old, had := sysbin.Locations[name]
	sysbin.Locations[name] = path
	t.Cleanup(func() {
		if had {
			sysbin.Locations[name] = old
		} else {
			delete(sysbin.Locations, name)
		}
	})
}
