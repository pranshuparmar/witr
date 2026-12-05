//go:build linux || darwin || freebsd

package proc

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/pranshuparmar/witr/internal/batch"
)

// A batch run asks each runtime for its containers once and inspects them
// all in one call, however many containers its processes run in.
func TestContainerLookupsSharedPerRuntime(t *testing.T) {
	asUser(t)
	dir := t.TempDir()
	log := filepath.Join(dir, "calls")
	a, b := strings.Repeat("a", 64), strings.Repeat("b", 64)
	sep := listFieldSep
	row := func(id, name string) string {
		return strings.Join([]string{id, name, "alpine", "sleep", "running", "Up", "", "", "", "", ""}, sep)
	}
	script := "#!/bin/sh\necho \"$1\" >> " + log + "\n" +
		"case \"$1\" in\n" +
		"ps) printf '%s\\n%s\\n' '" + row(a, "one") + "' '" + row(b, "two") + "' ;;\n" +
		"inspect) echo '{\"Id\":\"" + a + "\",\"Name\":\"/one\",\"RestartCount\":2}'; echo '{\"Id\":\"" + b + "\",\"Name\":\"/two\",\"RestartCount\":0}' ;;\n" +
		"esac\n"
	if err := os.WriteFile(filepath.Join(dir, "podman"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))

	end := batch.Begin()
	defer end()
	// Finding containers by name or port, before the processes are explained,
	// uses the same listing.
	listed := podmanRuntime{}.List()
	if again, err := listRuntimeContainers("podman"); len(listed) != 2 || len(again) != 2 || err != nil {
		t.Fatalf("listing = %+v", listed)
	}
	listed[0].Name = "changed"
	if again := (podmanRuntime{}).List(); again[0].Name != "one" {
		t.Error("each caller should get its own copy of the run's listing")
	}
	for range 3 {
		for _, id := range []string{a, b} {
			c, _ := ContainerDetails(id, "podman", nil)
			if c == nil || c.ID != id {
				t.Fatalf("container %s not found: %+v", id[:4], c)
			}
			if name := dockerLikeContainerName(id, "podman"); name == "" {
				t.Errorf("no name for %s", id[:4])
			}
		}
	}
	if c, _ := ContainerDetails(a, "podman", nil); c.RestartCount != 2 {
		t.Errorf("inspect details not applied: %+v", c)
	}
	data, _ := os.ReadFile(log)
	if calls := strings.Fields(string(data)); strings.Join(calls, " ") != "ps inspect" {
		t.Errorf("runtime calls = %v, want one ps and one inspect", calls)
	}
}
