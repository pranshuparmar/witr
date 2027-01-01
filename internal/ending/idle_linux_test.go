package ending

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/pranshuparmar/witr/internal/source"
)

func TestIdleUnit(t *testing.T) {
	for _, tt := range []struct {
		load, active, sub string
		idle, failed      bool
	}{
		{"loaded", "active", "running", false, false},
		{"loaded", "active", "exited", false, false}, // a oneshot that did its work
		{"loaded", "activating", "start", false, false},
		{"loaded", "activating", "auto-restart", true, true},
		{"loaded", "inactive", "dead", true, false},
		{"loaded", "failed", "failed", true, true},
		{"not-found", "inactive", "dead", false, false}, // only named by another unit
		{"masked", "inactive", "dead", false, false},
		{"not-found", "failed", "failed", true, true}, // its file was removed since
		{"bad-setting", "inactive", "dead", true, true},
	} {
		idle, failed := idleUnit(source.Unit{Load: tt.load, Active: tt.active, Sub: tt.sub})
		if idle != tt.idle || failed != tt.failed {
			t.Errorf("%s %s %s: idle %v, failed %v", tt.load, tt.active, tt.sub, idle, failed)
		}
	}
}

func TestServicesIn(t *testing.T) {
	etc, lib := t.TempDir(), t.TempDir()
	for _, f := range []string{etc + "/system/orders.service", etc + "/system/orders.timer", etc + "/user/mine.service", lib + "/system/getty@.service",
		lib + "/system/orders.service", lib + "/system/billing.service", lib + "/system/orders.service.d/limits.conf", lib + "/system/x.service/y"} {
		if err := os.MkdirAll(filepath.Dir(f), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(f, nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if got := servicesIn(etc+"/system", lib+"/system", "/nowhere"); !slices.Equal(got, []string{"billing.service", "orders.service"}) {
		t.Errorf("servicesIn = %q", got)
	}
}
