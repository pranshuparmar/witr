//go:build darwin || freebsd

package proc

import (
	"testing"

	"github.com/pranshuparmar/witr/internal/sysbin"
)

func useTestTool(t *testing.T, path string) {
	old := sysbin.Locations["test"]
	sysbin.Locations["test"] = path
	t.Cleanup(func() { sysbin.Locations["test"] = old })
}
