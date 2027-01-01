//go:build freebsd

package proc

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/pranshuparmar/witr/internal/batch"
)

// mariadbScript is the shape of the MariaDB port's rc.d script (10.11 to
// 11.8, ports' files/mysql-server.in).
const mariadbScript = `name="mysql"
: ${mysql_dbdir="/var/db/mysql"}
: ${mysql_rundir="/var/run/mysql"}
command="/usr/sbin/daemon"
procname="/usr/local/libexec/mariadbd"
if [ -n "$2" ]; then
	instance="$2"
	case "$mysql_instances" in
	"$2 "*|*" $2 "*|*" $2"|"$2")
		eval mysql_pidfile="\${mysql_${instance}_pidfile:-\"/var/run/mysql_${instance}/mysqld.pid\"}"
	;;
	esac
else
	if [ -n "${mysql_instances}" -a -n "$1" ]; then
		for instance in ${mysql_instances}; do
			if [ -z "$_enable" ]; then
				_var=mysql_enable
			else
				_var=mysql_${instance}_enable
			fi
		done
		exit 0
	else
		mysql_pidfile=${mysql_pidfile:-"/var/run/mysql/mysqld.pid"}
	fi
fi

pidfile=$mysql_pidfile

mysql_prestart()
{
	mysql_pidfile=/var/run/other.pid
}
`

// scriptPidfile is the pidfile that a script declares.
func scriptPidfile(script string) string {
	pidfile, _, _ := readScript(script).service()
	return pidfile
}

func TestScriptPidfile(t *testing.T) {
	old := hostname
	t.Cleanup(func() { hostname = old })
	hostname = func() (string, error) { return "witrhost", nil }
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
		// mysql-server names its pidfile after the host.
		{"name=\"mysql\"\n: ${mysql_dbdir=\"/var/db/mysql\"}\n: ${hostname:=`/bin/hostname`}\npidfile=${mysql_pidfile:-\"${mysql_dbdir}/${hostname}.pid\"}\n", "/var/db/mysql/witrhost.pid"},
		// MariaDB's is set in a branch, defaulting to itself; a function's
		// assignment and an instance's eval aren't it.
		{mariadbScript, "/var/run/mysql/mysqld.pid"},
		{"name=x\nif [ -n \"$2\" ]; then\n\tx_pidfile=/var/run/a.pid\nelse\n\tx_pidfile=/var/run/b.pid\nfi\npidfile=$x_pidfile\n", ""}, // branches disagree
		{"name=x\nif [ -n \"$1\" ]; then\n\tpidfile=/var/run/x.pid\nfi\n", "/var/run/x.pid"},
		{"name=x\nx_status() { echo up; }\nif [ -n \"$1\" ]; then\n\tpidfile=/var/run/x.pid\nfi\n", "/var/run/x.pid"}, // a one-line function
		{"name=x\nstart() { cd ${dir}\n\tpidfile=/var/run/x.pid\n}\n", ""},                                            // not closed on its line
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
		_, program, interp := readScript(c.script).service()
		if program != c.program || interp != c.interp {
			t.Errorf("service of %q = %q, %q; want %q, %q", c.script, program, interp, c.program, c.interp)
		}
	}
}

func TestScriptVar(t *testing.T) {
	for _, c := range []struct{ script, want string }{
		{"name=nginx\nrcvar=nginx_enable\n", "nginx_enable"},
		{"name=\"php-fpm\"\n", "php_fpm_enable"},
		{"name=web\nrcvar=\"${name}_on\"\n", "web_on"},
		{"name=web\nrcvar=\n", ""},
		{"# no name\n", ""},
		// OpenVPN's: a link to it with another name is another service.
		{"case \"$0\" in\n/etc/rc*)\n\tname=\"$_file\"\n\t;;\n*)\n\tname=\"$0\"\n\t;;\nesac\n\nname=\"${name##*/}\"\nrcvar=\"${name}_enable\"\n", "open_vpn_enable"},
		{"name=${0##*/}\n", "open_vpn_enable"},
	} {
		if got := scriptVar(c.script, "open-vpn"); got != c.want {
			t.Errorf("scriptVar(%q) = %q, want %q", c.script, got, c.want)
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
		// Scripts that set their title, which replaces every argument.
		12: {"perl", []string{"amavisd (master)"}},
		13: {"ruby33", []string{"ruby33: puma 6.4 (tcp://0.0.0.0:9292) [app]"}},
		14: {"perl", []string{"other: idle"}},
		15: {"sh", []string{"amavisd (master)"}},
		16: {"perl", []string{"perl"}},
		// daemon(8) names what it started, and as which PID.
		20: {"daemon", []string{"daemon: /usr/local/sbin/shopsrv[21]"}},
		21: {"sleep", []string{"/bin/sleep", "5000"}}, // the script ended in exec
		22: {"sh", []string{"/bin/sh", "/usr/local/sbin/shopsrv"}},
		23: {"daemon", []string{"daemon: /usr/local/bin/node[24]"}},
		24: {"other", []string{"other"}},
		25: {"fake", []string{"daemon: /usr/local/sbin/shopsrv[26]"}},
		26: {"sleep", []string{"sleep", "5"}},
	}
	parents := map[int]int{21: 20, 22: 20, 24: 23, 26: 25}
	old, oldJail, oldParent := processNames, processJail, processParent
	t.Cleanup(func() { processNames, processJail, processParent = old, oldJail, oldParent })
	processParent = func(pid int) int { return parents[pid] }
	processNames = func(pid int) (string, []string) { return procs[pid].comm, procs[pid].argv }
	processJail = func(int) (int, bool) { return 0, true }

	nginx := rcService{name: "nginx", program: "/usr/local/sbin/nginx"}
	svd := rcService{name: "sv", program: "/usr/local/bin/svd", interp: "/usr/local/bin/python3.11"}
	shop := rcService{name: "shop", program: "/usr/local/sbin/shopsrv", viaDaemon: true}
	amavisd := rcService{name: "amavisd", program: "/usr/local/sbin/amavisd", interp: "/usr/local/bin/perl"}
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
		{12, amavisd, true},
		{13, rcService{name: "app", rcName: "puma", program: "/usr/local/www/app/bin/server", interp: "/usr/local/bin/ruby33"}, true},
		{13, amavisd, false},
		{14, amavisd, false},
		{15, amavisd, false},
		{16, amavisd, false},
		{21, shop, true},
		{22, shop, false}, // another child of that daemon's
		{26, shop, false}, // only daemon(8) counts
		{21, rcService{name: "shop", program: "/usr/local/sbin/shopsrv"}, false}, // its script doesn't use daemon
		{21, rcService{name: "bill", program: "/usr/local/sbin/billsrv", viaDaemon: true}, false},
		{24, rcService{name: "app", program: "/usr/local/bin/node", viaDaemon: true}, false}, // node could run anything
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
		batch.Expire()
		if got := slices.Contains(RcServiceNames(), c.name); got != (c.want > 0) {
			t.Errorf("RcServiceNames with %q has %q: %v", c.content, c.name, got)
		}
	}
}

// A server started by hand under a service's name isn't
// the service when the service's pidfile says otherwise.
func TestRcPidfileDisowns(t *testing.T) {
	dir := t.TempDir()
	declared := filepath.Join(dir, "nginx.pid")
	oldLoad := loadRcScripts
	t.Cleanup(func() { loadRcScripts = oldLoad })
	nginx := rcService{name: "witr-nginx", program: "/usr/local/sbin/nginx"}
	bare := rcService{name: "witr-bare-test"} // declares no pidfile
	loadRcScripts = func() rcScripts {
		return rcScripts{byPidfile: map[string]rcService{declared: nginx}, byName: map[string]rcService{nginx.name: nginx, bare.name: bare}}
	}
	oldNames, oldJail := processNames, processJail
	t.Cleanup(func() { processNames, processJail = oldNames, oldJail })
	processJail = func(int) (int, bool) { return 0, true }
	processNames = func(pid int) (string, []string) {
		switch pid {
		case 4343:
			return "nginx", []string{"nginx: master process /usr/local/sbin/nginx"}
		case 4444:
			return "sh", []string{"/bin/sh"}
		}
		return "", nil
	}
	if RcPidfileDisowns(nginx.name, 4242) {
		t.Error("the declared pidfile is missing, which says nothing: a service can keep it elsewhere")
	}
	if RcPidfileDisowns(bare.name, 4242) {
		t.Error("no declared pidfile and no /var/run/<name>.pid: nothing says 4242 isn't the service")
	}
	if err := os.WriteFile(declared, []byte("4343\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if !RcPidfileDisowns(nginx.name, 4242) {
		t.Error("the pidfile names 4343, which runs nginx")
	}
	if RcPidfileDisowns(nginx.name, 4343) {
		t.Error("the pidfile names 4343 itself")
	}
	if err := os.WriteFile(declared, []byte("4444\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if RcPidfileDisowns(nginx.name, 4242) {
		t.Error("a stale pidfile naming a process that isn't nginx says nothing")
	}
}

// A program only one rc.d script starts is that service's, whatever the
// process is called; one that several start, or that a script runs under, is
// none's.
func TestRcServiceOf(t *testing.T) {
	old := loadRcScripts
	t.Cleanup(func() { loadRcScripts = old })
	loadRcScripts = func() rcScripts {
		return rcScripts{byName: map[string]rcService{
			"postfix": {name: "postfix", program: "/usr/local/libexec/postfix/master"},
			"one":     {name: "one", program: "/usr/sbin/daemon"},
			"two":     {name: "two", program: "/usr/sbin/daemon"},
			"script":  {name: "script", program: "/usr/local/bin/script", interp: "/usr/local/bin/perl"},
			"silent":  {name: "silent"},
		}}
	}
	for exe, want := range map[string]string{
		"/usr/local/libexec/postfix/master": "postfix",
		"/usr/sbin/daemon":                  "",
		"/usr/local/bin/script":             "",
		"/opt/master":                       "",
		"master":                            "",
		"":                                  "",
	} {
		if got := RcServiceOf(exe); got != want {
			t.Errorf("RcServiceOf(%q) = %q, want %q", exe, got, want)
		}
	}
}

// rc.subr names a service's jail after the script's name=, which isn't always
// its file's: mysql-server's is mysql, rwho's is rwhod.
func TestServiceJailName(t *testing.T) {
	old, oldNames, oldJail, oldName := loadRcScripts, processNames, processJail, jailName
	t.Cleanup(func() { loadRcScripts, processNames, processJail, jailName = old, oldNames, oldJail, oldName })
	svc := rcService{name: "rwho", rcName: scriptName("#!/bin/sh\nname=\"rwhod\"\nrcvar=rwhod_enable\n"), program: "/usr/sbin/rwhod"}
	loadRcScripts = func() rcScripts { return rcScripts{byName: map[string]rcService{"rwho": svc}} }
	if got := ServiceJail("rwho"); got != "svcj-rwhod" {
		t.Errorf("ServiceJail(rwho) = %q, want svcj-rwhod", got)
	}
	processNames = func(int) (string, []string) { return "rwhod", []string{"/usr/sbin/rwhod"} }
	processJail = func(int) (int, bool) { return 7, true }
	jailName = func(int) string { return "svcj-rwhod" }
	if !runsService(4242, svc) {
		t.Error("rwhod in its own service jail isn't credited to rwho")
	}
	// A name the shell works out isn't known: the file's stands.
	computed := rcService{name: "zope", rcName: scriptName("name=${0##*/}\n")}
	if got := computed.jailName(); got != "svcj-zope" {
		t.Errorf("a computed name= gives %q, want svcj-zope", got)
	}
}

func TestRcScripts(t *testing.T) {
	old := loadRcScripts
	t.Cleanup(func() { loadRcScripts = old })
	daemon := func(user, args string) rcService {
		vars := readScript("name=ghost\npidfile=/var/run/ghost.pid\ncommand=/usr/sbin/daemon\n" + user + "command_args=\"" + args + "\"\n")
		pidfile, program, _ := vars.service()
		return rcService{name: "ghost", program: program, pidfile: pidfile, user: vars.user(), daemon: vars.daemon(pidfile), viaDaemon: true}
	}
	for _, tt := range []struct {
		name          string
		svc           rcService
		program, user string
		args          string
	}{
		{"its own program", rcService{name: "webd", program: "/usr/local/sbin/webd"}, "/usr/local/sbin/webd", "", ""},
		{"daemon's", daemon("", "-f -p ${pidfile} /usr/local/bin/node /srv/a.js --x"), "/usr/local/bin/node", "root", "/srv/a.js --x"},
		{"daemon's, as a user", daemon("", "-u www -P ${pidfile} /usr/local/bin/ghostd"), "/usr/local/bin/ghostd", "www", ""},
		{"daemon's, as a user of rc.conf's", daemon("", "-u ${ghost_runas} -P ${pidfile} /usr/local/bin/ghostd"), "/usr/local/bin/ghostd", "", ""},
		{"daemon's, that rc.subr runs as a user", daemon("ghost_user=web\n", "-P ${pidfile} /usr/local/bin/ghostd"), "/usr/local/bin/ghostd", "web", ""},
		{"daemon's, as rc.conf's user or its own", daemon(": ${ghost_user:=\"web\"}\n", "-P ${pidfile} /usr/local/bin/ghostd"), "/usr/local/bin/ghostd", "web", ""},
		{"daemon's, as a user that the shell works out", daemon("ghost_user=$(id -un)\n", "-P ${pidfile} /usr/local/bin/ghostd"), "/usr/local/bin/ghostd", "", ""},
		{"daemon's, as a user of a branch", daemon("if x; then\n\tghost_user=web\nfi\n", "-P ${pidfile} /usr/local/bin/ghostd"), "/usr/local/bin/ghostd", "", ""},
		{"daemon's, as one of two users", daemon("ghost_user=web\nghost_user=www\n", "-P ${pidfile} /usr/local/bin/ghostd"), "/usr/local/bin/ghostd", "", ""},
		{"daemon's, with a user in a comment", daemon("# ghost_user=web\n", "-P ${pidfile} /usr/local/bin/ghostd"), "/usr/local/bin/ghostd", "root", ""},
		{"its own program, as a user", rcService{name: "webd", program: "/usr/local/sbin/webd", user: "web"}, "/usr/local/sbin/webd", "web", ""},
		{"its own program, which root may change", rcService{name: "webd", program: "/usr/local/sbin/webd", user: "root"}, "/usr/local/sbin/webd", "", ""},
		{"daemon's, unknown", daemon("", "-p ${pidfile} ${ghost_program}"), "/usr/sbin/daemon", "", ""},
	} {
		loadRcScripts = func() rcScripts { return rcScripts{byName: map[string]rcService{"x": tt.svc}} }
		got := RcScripts()[0]
		if got.Program != tt.program || got.User != tt.user || strings.Join(got.Args, " ") != tt.args {
			t.Errorf("%s: %q as %q with %q", tt.name, got.Program, got.User, got.Args)
		}
	}
}

func TestInJail(t *testing.T) {
	oldJail, oldName := processJail, jailName
	t.Cleanup(func() { processJail, jailName = oldJail, oldName })
	processJail = func(pid int) (int, bool) { return pid, pid < 9 } // PID 9's can't be read
	jailName = func(jid int) string { return map[int]string{3: "www", 4: "db"}[jid] }
	for _, c := range []struct {
		pid, jid int
		want     bool
	}{
		{0, 0, true}, {3, 3, true}, {3, 0, false}, {0, 3, false}, {3, 4, false},
		{3, 2, true}, // jail 2 is no more, and may be 3 now
		{0, 2, false}, {9, 0, true},
	} {
		if got := InJail(c.pid, c.jid); got != c.want {
			t.Errorf("InJail(%d, %d) = %v", c.pid, c.jid, got)
		}
	}
}

func TestCallsDaemon(t *testing.T) {
	for script, want := range map[string]bool{
		"command=\"/usr/sbin/daemon\"\nprocname=/usr/local/bin/x\n":               true,
		"start_cmd=go\ngo() { /usr/sbin/daemon -p $pidfile $command; }\n":         true,
		"command=/usr/local/sbin/nginx\n# not run by /usr/sbin/daemon\n":          false,
		"command=\"/usr/local/libexec/git-core/git-daemon\"\ncommand_args=\"\"\n": false,
	} {
		if got := callsDaemon(script); got != want {
			t.Errorf("%q: %v", script, got)
		}
	}
}

// service(8) is only asked about a name that a script may have.
func TestHasRcScript(t *testing.T) {
	oldDirs, oldConf := rcScriptDirs, rcConfFiles
	t.Cleanup(func() { rcScriptDirs, rcConfFiles = oldDirs, oldConf })
	dir := t.TempDir()
	conf := filepath.Join(dir, "rc.conf")
	rcScriptDirs, rcConfFiles = []string{filepath.Join(dir, "none"), dir}, []string{filepath.Join(dir, "none"), conf}
	for name, text := range map[string]string{"web": "#!/bin/sh\n", "rc.conf": "web_enable=\"YES\"\n"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if !HasRcScript("web") || HasRcScript("db") {
		t.Errorf("web %v, db %v; want true, false", HasRcScript("web"), HasRcScript("db"))
	}
	if err := os.WriteFile(conf, []byte("local_startup=\"/opt/rc.d\"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if !HasRcScript("db") {
		t.Error("rc.conf has scripts in other folders, of which db may be one")
	}
}
