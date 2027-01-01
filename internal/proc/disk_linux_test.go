package proc

import (
	"os"
	"path/filepath"
	"testing"
)

func useTestTool(t *testing.T, path string) {
	t.Setenv("PATH", filepath.Dir(path)+":"+os.Getenv("PATH"))
}
