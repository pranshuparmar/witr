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

func TestScriptServiceProgram(t *testing.T) {
	for _, c := range []struct{ script, program, interp string }{
		{"name=nginx\ncommand=\"/usr/local/sbin/nginx\"\n", "/usr/local/sbin/nginx", ""},
		{"name=sshd\ncommand=\"/usr/sbin/${name}\"\n", "/usr/sbin/sshd", ""},
		{"name=x\ncommand=/usr/sbin/daemon\nprocname=\"/usr/local/bin/${name}\"\n", "/usr/local/bin/x", ""},
		{"name=sv\ncommand=\"/usr/local/bin/${name}d\"\ncommand_interpreter=\"/usr/local/bin/python3.11\"\n", "/usr/local/bin/svd", "/usr/local/bin/python3.11"},
		{"name=x\ncommand=${x_program}\n", "", ""}, // from rc.conf, no default
		{"name=x\n", "", ""},
	} {
		_, program, interp := scriptService(c.script)
		if program != c.program || interp != c.interp {
			t.Errorf("scriptService(%q) = %q, %q; want %q, %q", c.script, program, interp, c.program, c.interp)
		}
	}
}

// A pidfile names its service only while its PID runs what the script
// starts, as rc.subr's check_pidfile asks.
func TestRunsService(t *testing.T) {
	type proc struct {
		comm string
		argv []string
	}
	procs := map[int]proc{
		1:  {"nginx", []string{"nginx: master process /usr/local/sbin/nginx"}},
		2:  {"sshd", []string{"/usr/sbin/sshd"}},
		3:  {"sh", []string{"/bin/sh", "/home/u/x.sh"}}, // a reused PID
		4:  {"python3.11", []string{"/usr/local/bin/python3.11", "/usr/local/bin/svd", "-c", "/etc/svd.conf"}},
		5:  {"python3.11", []string{"/usr/local/bin/python3.11", "/usr/local/bin/other"}},
		6:  {"postgres", []string{"/usr/local/bin/postgres", "-D", "/var/db/postgres/data17"}},
		7:  {"averyveryverylongna", nil}, // arguments unreadable: comm only, cut at 19
		8:  {"zfsd", []string{"[zfsd]"}},
		9:  {"x", []string{"(x)"}},
		10: {"", nil}, // gone
		11: {"nginx", []string{"/usr/local/sbin/nginx-debug"}},
	}
	old, oldJail := processNames, processJail
	t.Cleanup(func() { processNames, processJail = old, oldJail })
	processNames = func(pid int) (string, []string) { return procs[pid].comm, procs[pid].argv }
	processJail = func(int) (int, bool) { return 0, true }

	nginx := rcService{name: "nginx", program: "/usr/local/sbin/nginx"}
	svd := rcService{name: "sv", program: "/usr/local/bin/svd", interp: "/usr/local/bin/python3.11"}
	for _, c := range []struct {
		pid  int
		svc  rcService
		want bool
	}{
		{1, nginx, true},
		{3, nginx, false},
		{10, nginx, false},
		{11, nginx, false},
		{2, rcService{name: "sshd", program: "/usr/sbin/sshd"}, true},
		{2, rcService{name: "sshd"}, true}, // no program: the script's name
		{3, rcService{name: "sshd"}, false},
		{4, svd, true},
		{5, svd, false},
		{1, svd, false},
		{6, rcService{name: "postgresql", program: "/usr/local/bin/postgres"}, true},
		{7, rcService{name: "x", program: "/usr/local/bin/averyveryverylongname"}, true},
		{7, rcService{name: "x", program: "/usr/local/bin/averyveryverylongnb"}, false},
		{8, rcService{name: "zfsd", program: "/usr/sbin/zfsd"}, true},
		{9, rcService{name: "x", program: "/usr/local/bin/x"}, true},
	} {
		if got := runsService(c.pid, c.svc); got != c.want {
			t.Errorf("runsService(%d %q, %+v) = %v, want %v", c.pid, procs[c.pid].argv, c.svc, got, c.want)
		}
	}
}

// check_pidfile counts only a process in rc.subr's own jail (JID 0 as ps shows
// it), or one in a jailed service's own jail, svcj-<name>: a jailed nginx
// whose PID is in the host's pidfile isn't the host's nginx.
func TestRunsServiceOnlyInItsJail(t *testing.T) {
	oldNames, oldJail, oldName := processNames, processJail, jailName
	t.Cleanup(func() { processNames, processJail, jailName = oldNames, oldJail, oldName })
	processNames = func(int) (string, []string) { return "nginx", []string{"/usr/local/sbin/nginx"} }
	jids := map[int]int{1: 0, 2: 7, 3: 8} // PID 4's can't be read
	processJail = func(pid int) (int, bool) { jid, ok := jids[pid]; return jid, ok }
	jailName = func(jid int) string { return map[int]string{7: "www", 8: "svcj-nginx"}[jid] }

	nginx := rcService{name: "nginx", program: "/usr/local/sbin/nginx"}
	for _, c := range []struct {
		pid  int
		svc  rcService
		want bool
	}{
		{1, nginx, true},
		{2, nginx, false},
		{3, nginx, true},
		{3, rcService{name: "web", program: "/usr/local/sbin/nginx"}, false},
		{4, nginx, true},
	} {
		if got := runsService(c.pid, c.svc); got != c.want {
			t.Errorf("runsService(%d in JID %d, %s) = %v, want %v", c.pid, jids[c.pid], c.svc.name, got, c.want)
		}
	}
}

// B14 in the FreeBSD regression: a service is found through the pidfile its
// script declares, named after the script; a pidfile no script owns names
// none, nor does one whose PID runs something else.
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
	write(dir+"/run/reused.pid", "4444\n")
	old := processNames
	t.Cleanup(func() { processNames = old })
	processNames = func(pid int) (string, []string) {
		if pid == 4444 {
			return "sh", []string{"/bin/sh"}
		}
		return "witre2e_svcd", []string{"/usr/local/sbin/witre2e_svcd"}
	}
	svc := rcService{name: "witre2e_svc", program: "/usr/local/sbin/witre2e_svcd"}
	s := rcScripts{
		byPidfile: map[string]rcService{dir + "/run/sub/svc.pid": svc, dir + "/run/reused.pid": svc},
		byName:    map[string]rcService{"witre2e_svc": svc},
	}
	got := readRcServicePIDs(s)
	if got[4242] != "witre2e_svc" || got[4343] != "" || got[4444] != "" {
		t.Errorf("readRcServicePIDs = %v", got)
	}
	if readPidfile(dir+"/run") != 0 || readPidfile(dir+"/none") != 0 {
		t.Error("readPidfile read a folder or a missing file")
	}
}

// B7 in the staging review: `witr <name>` trusted /var/run/<name>.pid for any
// name, so a stale one named whatever has its PID now. Only a script's
// pidfile whose PID runs what the script starts names the service.
func TestRcServicePID(t *testing.T) {
	dir := t.TempDir()
	pidfile := filepath.Join(dir, "witsvc.pid")
	oldLoad, oldNames := loadRcScripts, processNames
	t.Cleanup(func() { loadRcScripts, processNames = oldLoad, oldNames })
	svc := rcService{name: "witrsvc-test", program: "/usr/local/bin/witsvc"}
	loadRcScripts = func() rcScripts {
		return rcScripts{byPidfile: map[string]rcService{pidfile: svc}, byName: map[string]rcService{svc.name: svc}}
	}
	argv := map[int][]string{4242: {"/usr/local/bin/witsvc", "-d"}, 4343: {"sleep", "300"}}
	processNames = func(pid int) (string, []string) { return "", argv[pid] }
	for _, c := range []struct {
		name, content string
		want          int
	}{
		{svc.name, "4242\n", 4242},
		{svc.name, "4343\n", 0}, // stale: the PID runs something else
		{"witrsvc-none", "4242\n", 0},
	} {
		if err := os.WriteFile(pidfile, []byte(c.content), 0o644); err != nil {
			t.Fatal(err)
		}
		if got := RcServicePID(c.name); got != c.want {
			t.Errorf("RcServicePID(%q) with %q = %d, want %d", c.name, c.content, got, c.want)
		}
	}
}
