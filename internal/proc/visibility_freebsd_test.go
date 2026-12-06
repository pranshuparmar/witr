//go:build freebsd

package proc

import (
	"errors"
	"os"
	"testing"
)

// see_other_uids and see_other_gids hide other users' processes; see_jail_proc
// hides the processes in jails, so it counts only while a jail runs.
func TestOthersHiddenSetting(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root sees every process")
	}
	oldSysctl, oldJails := sysctlUint32, jailsRun
	t.Cleanup(func() { sysctlUint32, jailsRun = oldSysctl, oldJails })
	for _, tc := range []struct {
		zero  string
		jails bool
		want  string
	}{
		{"", true, ""},
		{"security.bsd.see_other_uids", false, "security.bsd.see_other_uids"},
		{"security.bsd.see_other_gids", false, "security.bsd.see_other_gids"},
		{jailProcSetting, true, jailProcSetting},
		{jailProcSetting, false, ""},
	} {
		sysctlUint32 = func(name string) (uint32, error) {
			if name == tc.zero {
				return 0, nil
			}
			if name == jailProcSetting && tc.zero == "" {
				return 0, errors.New("no such sysctl")
			}
			return 1, nil
		}
		jailsRun = func() bool { return tc.jails }
		if got := OthersHiddenSetting(); got != tc.want {
			t.Errorf("%s=0, jails %v: %q, want %q", tc.zero, tc.jails, got, tc.want)
		}
	}
}
