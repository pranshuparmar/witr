//go:build freebsd

package proc

import (
	"os"
	"path/filepath"
	"testing"
)

func TestScriptPidfile(t *testing.T) {
	for _, c := range []struct{ script, want string }{
		{"name=nginx\npidfile=\"/var/run/${name}.pid\"\n", "/var/run/nginx.pid"},
		{"name=\"supervisord\"\npidfile=\"/var/run/supervisor/${name}.pid\"\n", "/var/run/supervisor/supervisord.pid"},
		{"name=sendmail\npidfile=${sendmail_pidfile:-/var/run/${name}.pid}\n", "/var/run/sendmail.pid"},
		{"name=rarpd\n: ${rarpd_pidfile:=\"/var/run/rarpd.pid\"}\npidfile=\"${rarpd_pidfile}\"\n", "/var/run/rarpd.pid"},
		{"name=ntpd\n_ntp_default_dir=\"/var/db/ntp\"\npidfile=\"${_ntp_default_dir}/${name}.pid\"\n", "/var/db/ntp/ntpd.pid"},
		{"name=x\npidfile=$name.pid\n", ""}, // relative
		{"name=dhclient\npidfile=\"/var/run/dhclient/${name}.${ifn}.pid\"\n", ""},
		{"name=lu\npidfile=${local_unbound_pidfile}\n", ""},
		{"name=x\nstart() {\n\tpidfile=\"/var/run/x.pid\"\n}\n", ""}, // only in a function
		{"name=x\n", ""},
	} {
		if got := scriptPidfile(c.script); got != c.want {
			t.Errorf("scriptPidfile(%q) = %q, want %q", c.script, got, c.want)
		}
	}
}

// B14 in the FreeBSD regression: a service is found through the pidfile its
// script declares, named after the script; a pidfile no script owns names
// none.
func TestReadRcServicePIDs(t *testing.T) {
	dir := t.TempDir()
	write := func(p, s string) {
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(s), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write(dir+"/run/sub/svc.pid", "4242\n")
	write(dir+"/run/stale.pid", "4343\n")
	s := rcScripts{byPidfile: map[string]string{dir + "/run/sub/svc.pid": "witre2e_svc"}, names: map[string]bool{"witre2e_svc": true}}
	got := readRcServicePIDs(s)
	if got[4242] != "witre2e_svc" || got[4343] != "" {
		t.Errorf("readRcServicePIDs = %v", got)
	}
	if readPidfile(dir+"/run") != 0 || readPidfile(dir+"/none") != 0 {
		t.Error("readPidfile read a folder or a missing file")
	}
}
