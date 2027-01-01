package app

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// Where a program calls methods by name or number, the linker can't tell which
// ones, and keeps every method of every type in the binary. text/template does
// that, and cobra uses it when it's given a template.
func TestLinkerLeavesOutUnusedMethods(t *testing.T) {
	if testing.Short() {
		t.Skip("builds the witr binary; skipped under -short")
	}
	if found := methodCallers(t, "../../cmd/witr"); len(found) > 0 {
		t.Errorf("methods are called by name or number here, so witr holds every unused method (about 2 MB):\n%s", strings.Join(found, "\n"))
	}

	// A program that does it, to see that the linker still tells.
	file := filepath.Join(t.TempDir(), "main.go")
	const code = `package main

import (
	"os"
	"reflect"
)

func main() { reflect.ValueOf(os.Stdout).MethodByName(os.Args[0]) }
`
	if err := os.WriteFile(file, []byte(code), 0o600); err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(methodCallers(t, file), "main.main") {
		t.Error("the linker doesn't mark a function that calls methods by name; look for what replaced <ReflectMethod> in its -dumpdep output")
	}
}

// methodCallers links pkg and returns the functions in it that call methods by
// name or number.
func methodCallers(t *testing.T, pkg string) []string {
	t.Helper()
	// Each line is "from -> to", with marks after the names.
	out, err := exec.Command("go", "build", "-ldflags=-dumpdep", "-o", filepath.Join(t.TempDir(), "out"), pkg).CombinedOutput()
	if err != nil {
		t.Fatalf("build %s: %v\n%s", pkg, err, out[max(0, len(out)-2000):])
	}
	var found []string
	for line := range strings.Lines(string(out)) {
		from, _, _ := strings.Cut(line, " -> ")
		if name, marks, ok := strings.Cut(from, " <"); ok && strings.Contains(marks, "ReflectMethod>") {
			found = append(found, name)
		}
	}
	slices.Sort(found)
	return slices.Compact(found)
}
