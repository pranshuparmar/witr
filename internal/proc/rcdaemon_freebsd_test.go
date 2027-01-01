//go:build freebsd

package proc

import (
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"golang.org/x/sys/unix"
)

// What a script has daemon(8) run, in the ways the ports' scripts write it.
func TestScriptDaemon(t *testing.T) {
	const head = "name=app\n: ${app_user:=\"www\"}\n: ${app_config:=/etc/app.conf}\npidfile=\"/var/run/${name}.pid\"\ncommand=/usr/sbin/daemon\n"
	w := func(text string) rcWord { return rcWord{text, true} }
	v := func(text string) rcWord { return rcWord{text, false} }
	for _, c := range []struct {
		script, pidfile string
		runs            []rcWord
	}{
		{head + "command_args=\"-r -P $pidfile /usr/bin/nc -lk 0.0.0.0 8088\"\n", "/var/run/app.pid",
			[]rcWord{w("/usr/bin/nc"), w("-lk"), w("0.0.0.0"), w("8088")}},
		// Options run together, one with its value attached; a value of a variable's.
		{head + "command_args=\"-cfrP${pidfile} -u ${app_user} /usr/local/bin/app -c ${app_config}\"\n", "/var/run/app.pid",
			[]rcWord{w("/usr/local/bin/app"), w("-c"), v("/etc/app.conf")}},
		{head + "command_args=\"--restart --supervisor-pidfile=${pidfile} --title app -- /usr/local/bin/app\"\n", "/var/run/app.pid",
			[]rcWord{w("/usr/local/bin/app")}},
		// Several lines, quotes, options only rc.conf knows, and env.
		{head + "command_args=\"-t \\\"${name}: a server\\\" ${app_log_flags} -P ${pidfile} \\\n\t-T ${app_tag} \\\n\t/usr/bin/env A=1 ${app_env} B=\\\"x y\\\" \\\n\t/usr/local/bin/python3.11 '/opt/my app/main.py' ${app_args} > /dev/null 2>&1\"\n", "/var/run/app.pid",
			[]rcWord{w("/usr/local/bin/python3.11"), w("/opt/my app/main.py"), {}}},
		// A variable that holds several words.
		{head + "run=\"/usr/local/bin/app serve\"\ncommand_args=\"-p ${pidfile} ${run}\"\n", "", []rcWord{v("/usr/local/bin/app"), v("serve")}},
		// The program isn't known: only a name, only rc.conf's, or another option of env's.
		{head + "command_args=\"-P ${pidfile} app serve\"\n", "/var/run/app.pid", nil},
		{head + "command_args=\"-P ${pidfile} ${app_program} serve\"\n", "/var/run/app.pid", nil},
		{head + "command_args=\"-P ${pidfile} /usr/bin/env -C /tmp /usr/local/bin/app\"\n", "/var/run/app.pid", nil},
		{head + "command_args=\"-f -P\"\n", "", nil},
		// The program's arguments alone, as rc_flags has daemon's and the program.
		{head + "command_args=\"--config ${app_config} --data /var/db/app\"\n", "", nil},
		{head + "command_args=\"-fz /usr/local/bin/app\"\n", "", nil},
		{head, "", nil},
		{"name=app\ncommand=/usr/local/bin/app\ncommand_args=\"-P /var/run/app.pid /usr/bin/nc\"\n", "", nil}, // not daemon
	} {
		got := readScript(c.script).daemon(scriptPidfile(c.script))
		if got.supervisor != c.pidfile || !slices.Equal(got.command, c.runs) {
			t.Errorf("daemon of %q = %+v; want %q, %+v", c.script, got, c.pidfile, c.runs)
		}
	}
}

// Whether the program daemon(8) runs writes the service's pidfile itself.
func TestNotDaemonsPidfile(t *testing.T) {
	const head = "name=app\npidfile=/var/run/app.pid\nprocname=/usr/local/bin/app\ncommand=/usr/sbin/daemon\n"
	for args, want := range map[string]bool{
		"-r -f /usr/local/bin/app -pidfile ${pidfile}":                                                          true,
		"-r -P /var/run/other.pid /usr/local/bin/app --pidfile ${pidfile}":                                      true,
		"-u www -r /usr/local/bin/app -p ${pidfile} -P x":                                                       true, // the program's own options
		"-r -P ${pidfile} /usr/local/bin/app":                                                                   false,
		"-fp ${pidfile} /usr/local/bin/app":                                                                     false,
		"-frp${pidfile} /usr/local/bin/app":                                                                     false,
		"--child-pidfile=/var/run/../run/app.pid /usr/local/bin/app":                                            false,
		"-P /var/run/other.pid --child-pidfile ${pidfile} /usr/local/bin/app":                                   false,
		"-r ${app_daemon_flags} /usr/local/bin/app -pidfile ${pidfile}":                                         false, // -p may be among them
		"-r -p ${app_child} /usr/local/bin/app":                                                                 false,
		"-r ${app_program} -pidfile ${pidfile}":                                                                 false,
		"-r -f /usr/local/bin/app\"\n: ${app_flags:=-p /var/run/app.pid}\nx=\"":                                 false,
		"\"\nstart_cmd=app_start\napp_start()\n{\n\t/usr/sbin/daemon -p ${pidfile} /usr/local/bin/app\n}\nx=\"": false,
	} {
		script := head + "command_args=\"" + args + "\"\n"
		if got := readScript(script).daemon(scriptPidfile(script)).notDaemons("/var/run/app.pid"); got != want {
			t.Errorf("%q: notDaemons = %v, want %v", args, got, want)
		}
	}
	// The options are put together elsewhere in the script.
	const own = head + "command_args=\"-r /usr/local/bin/app -pidfile ${pidfile}\"\n"
	for _, more := range []string{
		"app_precmd()\n{\n\trc_flags=\"-p ${pidfile} ${rc_flags}\"\n}\n",
		"app_precmd() { app_flags=\"-p ${pidfile}\"; }\n",
		"if [ -n \"$x\" ]; then\n\tcommand_args=\"-p ${pidfile} /usr/local/bin/app\"\nfi\n",
		"command_args=\"-p ${pidfile} ${command_args}\"\n",
		"eval \"command_args=\\\"\\${app_${x}_args}\\\"\"\n",
		"start_cmd=app_start\n",
		"rc_flags=\"-p ${pidfile}\"\n",
	} {
		if readScript(own + more).daemon("/var/run/app.pid").notDaemons("/var/run/app.pid") {
			t.Errorf("notDaemons with %q", more)
		}
	}
	if !readScript(own + "# rc_flags=\"-p\"\n: ${app_flags:=\"\"}\nload_rc_config $name\n").daemon("/var/run/app.pid").notDaemons("/var/run/app.pid") {
		t.Error("a comment or empty flags change nothing")
	}
	if (daemonArgs{}).notDaemons("/var/run/app.pid") {
		t.Error("a script that doesn't run daemon says nothing")
	}
}

// A line that a backslash continues is one line, a comment never.
func TestScriptLines(t *testing.T) {
	got := slices.Collect(scriptLines("a=\"1 \\\n  2\"\n# c \\\nb=3\\\\\nd \\\n"))
	if want := []string{`a="1   2"`, `# c \`, `b=3\\`, "d "}; !slices.Equal(got, want) {
		t.Errorf("scriptLines = %q, want %q", got, want)
	}
}

// daemon(8)'s pidfiles are only their owner's to read, so to anyone else a
// service it runs came from init. Whose file it is, what daemon started and
// what the script has it start tell which process the file names, or nothing.
func TestDaemonServices(t *testing.T) {
	oldTable, oldNames, oldExe, oldJail := processTable, processNames, processExe, processJail
	oldLocks, oldListed, oldParent := readLockTable, locksListed, processParent
	t.Cleanup(func() {
		processTable, processNames, processExe, processJail = oldTable, oldNames, oldExe, oldJail
		readLockTable, locksListed, processParent = oldLocks, oldListed, oldParent
	})
	processParent = func(pid int) int { return pid / 100 * 100 }
	processExe = func(int) string { return "" }
	processJail = func(pid int) (int, bool) { return 0, true }
	readLockTable = func() ([]byte, error) { return nil, unix.ENOENT } // before 13.2; TestInUse has the locks

	const daemon = "/usr/sbin/daemon"
	at := func(name string) string { return "/var/run/" + name + ".pid" }
	viaP := func(name, args string) hiddenPidfile { // daemon -P, the program only in the arguments
		svc := rcService{name: name, program: daemon}
		svc.daemon = daemonCommand("-r -P "+at(name)+" "+args, nil)
		return hiddenPidfile{path: at(name), svc: svc}
	}
	proc := func(name, program, args string) hiddenPidfile { // daemon -p, with procname
		svc := rcService{name: name, program: program, viaDaemon: true}
		svc.daemon = daemonCommand("-p "+at(name)+" "+args, nil)
		return hiddenPidfile{path: at(name), svc: svc}
	}
	viaChild := func(name, args string) hiddenPidfile { // daemon -p, without procname
		svc := rcService{name: name, program: daemon, pidfile: at(name), viaDaemon: true}
		svc.daemon = daemonCommand("-f -p "+at(name)+" "+args, nil)
		return hiddenPidfile{path: at(name), svc: svc}
	}
	owned := func(f hiddenPidfile, uid uint32) hiddenPidfile { f.owner = uid; return f }

	type running struct {
		uid   uint32
		title string
		argv  []string
	}
	const nc, python, app = "/usr/bin/nc", "/usr/local/bin/python3.11", "/usr/local/bin/app"
	shop := viaP("shop", nc+" -lk 0.0.0.0 8088")
	own := func(name, program string) hiddenPidfile { // the program writes the pidfile
		svc := rcService{name: name, program: program}
		svc.daemon = daemonCommand("-r "+program+" -pidfile "+at(name), nil)
		return hiddenPidfile{path: at(name), svc: svc}
	}
	piped := proc("app", app, app)
	piped.svc.daemon = daemonCommand("-p "+at("app")+" "+app+" --pid-file=${pidfile}", map[string]string{"pidfile": at("app")})
	for _, c := range []struct {
		name  string
		files []hiddenPidfile
		runs  []running // the nth is daemon 100n, its child 100n+1
		want  map[int]string
	}{
		{"-P names daemon", []hiddenPidfile{shop}, []running{{0, nc, []string{nc, "-lk", "0.0.0.0", "8088"}}}, map[int]string{100: "shop"}},
		{"-p names its child", []hiddenPidfile{proc("app", app, app+" serve")}, []running{{0, "a title", []string{app, "serve", "--more"}}}, map[int]string{101: "app"}},
		{"-p, the program only in the arguments", []hiddenPidfile{viaChild("app", "/usr/local/libexec/app.sh")}, []running{{0, "/usr/local/libexec/app.sh", []string{"/bin/sh", "/usr/local/libexec/app.sh"}}}, map[int]string{101: "app"}},
		{"-p, an interpreter and its script only in the arguments", []hiddenPidfile{viaChild("app", "/bin/sh /usr/local/libexec/app.sh")}, []running{{0, "/bin/sh", []string{"/bin/sh", "/usr/local/libexec/app.sh"}}}, map[int]string{101: "app"}},
		{"-p, that interpreter with another script", []hiddenPidfile{viaChild("app", "/bin/sh /usr/local/libexec/app.sh")}, []running{{0, "/bin/sh", []string{"/bin/sh", "/root/other.sh"}}}, nil},
		{"-p names a script that became another program", []hiddenPidfile{proc("app", app, app)}, []running{{0, app, []string{"/bin/sleep", "60"}}}, map[int]string{101: "app"}},
		{"what became another program was another's", []hiddenPidfile{proc("app", app, app)}, []running{{0, "/usr/local/bin/other", []string{"/bin/sleep", "60"}}}, nil},
		{"-p, daemon has the title the script gives it", []hiddenPidfile{viaChild("app", "-t 'my app' "+app+" serve")}, []running{{0, "my app", []string{app, "serve"}}}, map[int]string{101: "app"}},
		{"-p, that title, and a script that became another program", []hiddenPidfile{viaChild("app", "--title=my-app /usr/local/libexec/app.sh")}, []running{{0, "my-app", []string{"/bin/sleep", "60"}}}, map[int]string{101: "app"}},
		{"-p, a title that only rc.conf knows", []hiddenPidfile{viaChild("app", "-t ${app_title} "+app)}, []running{{0, "x", []string{app}}}, map[int]string{101: "app"}},
		{"-p, another title and another program", []hiddenPidfile{viaChild("app", "-t my-app "+app)}, []running{{0, "other", []string{"/bin/sleep", "60"}}}, nil},
		{"the file is another user's", []hiddenPidfile{shop}, []running{{1001, nc, []string{nc, "-lk", "0.0.0.0", "8088"}}}, nil},
		{"a service with a user of its own", []hiddenPidfile{owned(proc("app", app, app), 469)}, []running{{469, "app", []string{app}}}, map[int]string{101: "app"}},
		{"other arguments than the script's", []hiddenPidfile{shop}, []running{{0, nc, []string{nc, "-lk", "9999"}}}, nil},
		{"another program", []hiddenPidfile{shop}, []running{{0, "/bin/sleep", []string{"/bin/sleep", "60"}}}, nil},
		{"two copies: either could be it", []hiddenPidfile{proc("app", app, app)}, []running{{0, app, []string{app}}, {0, app, []string{app, "-x"}}}, nil},
		{"another service's copy has other arguments", []hiddenPidfile{proc("app", app, app+" -c /etc/a.conf")},
			[]running{{0, "a", []string{app, "-c", "/etc/b.conf"}}, {0, "b", []string{app, "-c", "/etc/a.conf"}}}, map[int]string{201: "app"}},
		{"one program, two services", []hiddenPidfile{shop, viaP("bar", nc+" -lk 0.0.0.0 9999")},
			[]running{{0, nc, []string{nc, "-lk", "0.0.0.0", "9999"}}, {0, nc, []string{nc, "-lk", "0.0.0.0", "8088"}}}, map[int]string{100: "bar", 200: "shop"}},
		{"a program that writes the pidfile", []hiddenPidfile{own("app", app)}, []running{{0, app, []string{app, "-pidfile", at("app")}}, {0, app, []string{app, "-pidfile", "/tmp/x"}}}, map[int]string{101: "app"}},
		{"a program that runs as root, its pidfile another user's", []hiddenPidfile{owned(own("app", app), 80)}, []running{{0, app, []string{app, "-pidfile", at("app")}}}, map[int]string{101: "app"}},
		{"two that were told one pidfile", []hiddenPidfile{own("app", app)}, []running{{0, app, []string{app, "-pidfile", at("app")}}, {0, app, []string{app, "-pidfile", at("app")}}}, nil},
		{"a copy of that program", []hiddenPidfile{own("app", app)}, []running{{0, app, []string{app, "-pidfile", "/tmp/x"}}}, nil},
		{"told apart by the pidfile, which a variable holds", []hiddenPidfile{piped}, []running{{0, app, []string{app, "--pid-file=/tmp/x"}}, {0, app, []string{app, "--pid-file=" + at("app")}}}, map[int]string{201: "app"}},
		{"two services that can't be told apart", []hiddenPidfile{proc("a", app, app), proc("b", app, app)}, []running{{0, app, []string{app}}}, nil},
		{"an interpreter with the script's program", []hiddenPidfile{viaP("web", python+" /opt/web.py --port 80")},
			[]running{{0, python, []string{python, "/opt/web.py", "--port", "80"}}}, map[int]string{100: "web"}},
		{"an interpreter with another program", []hiddenPidfile{viaP("web", python+" $web_program"), proc("node", "/usr/local/bin/node", "/usr/local/bin/node $x")},
			[]running{{0, python, []string{python, "/opt/other.py"}}, {0, "node", []string{"/usr/local/bin/node", "/opt/x.js"}}}, nil},
		{"a script run by its path", []hiddenPidfile{viaP("wrap", "/usr/local/libexec/wrap")}, []running{{0, "a title", []string{"/bin/sh", "/usr/local/libexec/wrap"}}}, map[int]string{100: "wrap"}},
		// The child named itself, or became another program: daemon's title still says what it was told.
		{"a child with a title", []hiddenPidfile{viaP("uni", "/usr/local/bin/gunicorn app:web")}, []running{{0, "/usr/local/bin/gunicorn", []string{"gunicorn: master [app:web]"}}}, map[int]string{100: "uni"}},
		{"no title of daemon's own, and a child that says nothing", []hiddenPidfile{viaP("uni", "/usr/local/bin/gunicorn app:web")}, []running{{0, "uni", []string{"gunicorn: master"}}}, nil},
		{"-P isn't the service's pidfile", []hiddenPidfile{{path: "/var/run/x.pid", svc: shop.svc}}, []running{{0, nc, []string{nc, "-lk", "0.0.0.0", "8088"}}}, nil},
	} {
		var table []tableEntry
		argvs := map[int][]string{}
		for i, r := range c.runs {
			d := 100 * (i + 1)
			table = append(table, tableEntry{d, 1, r.uid, "daemon"}, tableEntry{d + 1, d, r.uid, "child"})
			title := r.title
			argvs[d], argvs[d+1] = []string{"daemon: " + title + "[" + strconv.Itoa(d+1) + "]"}, r.argv
		}
		processTable = func() ([]tableEntry, error) { return table, nil }
		processNames = func(pid int) (string, []string) {
			if pid%100 == 0 {
				return "daemon", argvs[pid]
			}
			return "", argvs[pid]
		}
		if got := daemonServices(c.files); !maps.Equal(got, c.want) {
			t.Errorf("%s: daemonServices = %v, want %v", c.name, got, c.want)
		}
	}

	// A daemon that something else started, one adopted by nobody, isn't a
	// service's; nor is one whose program just exited.
	processNames = func(pid int) (string, []string) {
		return "", map[int][]string{100: {"daemon: " + nc + "[101]"}, 101: {nc, "-lk", "0.0.0.0", "8088"}}[pid]
	}
	for _, table := range [][]tableEntry{
		{{100, 50, 0, "daemon"}, {101, 100, 0, "nc"}},
		{{100, 1, 0, "daemon"}},
		{{100, 1, 0, "other"}, {101, 100, 0, "nc"}},
	} {
		processTable = func() ([]tableEntry, error) { return table, nil }
		if got := daemonServices([]hiddenPidfile{shop}); len(got) != 0 {
			t.Errorf("daemonServices with %v = %v, want none", table, got)
		}
	}
}

// The pidfile can name the program a service's script started: the script is
// the service's then too, when init or daemon(8) runs it.
func TestServiceScripts(t *testing.T) {
	oldNames, oldParent := processNames, processParent
	t.Cleanup(func() { processNames, processParent = oldNames, oldParent })
	type process struct {
		ppid int
		comm string
	}
	for _, c := range []struct {
		name  string
		runs  map[int]process
		named map[int]string
		want  map[int]string
	}{
		{"init holds it", map[int]process{10: {1, "sh"}, 11: {10, "mysqld"}}, map[int]string{11: "mysql-server"}, map[int]string{10: "mysql-server"}},
		{"daemon(8) restarts it", map[int]process{9: {1, "daemon"}, 10: {9, "python3.11"}, 11: {10, "app"}}, map[int]string{11: "app"}, map[int]string{10: "app"}},
		{"it started two processes of one service", map[int]process{10: {1, "sh"}, 11: {10, "a"}, 12: {10, "b"}}, map[int]string{11: "app", 12: "app"}, map[int]string{10: "app"}},
		{"it started two services", map[int]process{10: {1, "sh"}, 11: {10, "a"}, 12: {10, "b"}}, map[int]string{11: "a", 12: "b"}, map[int]string{10: ""}},
		{"a shell in a terminal", map[int]process{8: {1, "login"}, 9: {8, "sh"}, 10: {9, "sh"}, 11: {10, "app"}}, map[int]string{11: "app"}, nil},
		{"daemon(8) run from a terminal", map[int]process{8: {5, "sh"}, 9: {8, "daemon"}, 10: {9, "sh"}, 11: {10, "app"}}, map[int]string{11: "app"}, nil},
		{"not a script", map[int]process{10: {1, "launcher"}, 11: {10, "app"}}, map[int]string{11: "app"}, nil},
		{"init's own child", map[int]process{1: {0, "init"}, 11: {1, "app"}}, map[int]string{11: "app"}, nil},
	} {
		processParent = func(pid int) int { return c.runs[pid].ppid }
		processNames = func(pid int) (string, []string) { return c.runs[pid].comm, nil }
		if got := serviceScripts(c.named); !maps.Equal(got, c.want) {
			t.Errorf("%s: serviceScripts = %v, want %v", c.name, got, c.want)
		}
	}

	// The script has the service's name, but the pidfile's process is the one
	// a lookup of the service finds.
	defer func() { rcServiceByID, rcScriptByID = nil, nil }()
	rcServiceMu.Lock()
	rcServiceByID, rcScriptByID, rcServiceAt = map[int]string{11: "app"}, map[int]string{10: "app"}, time.Now()
	rcServiceMu.Unlock()
	if a, b := detectRcService(10), detectRcService(11); a != "app" || b != "app" {
		t.Errorf("detectRcService = %q for the script, %q for its program; want app", a, b)
	}
	if got := hiddenServicePID("app", 0); got != 11 {
		t.Errorf("the service's process = %d, want 11", got)
	}
}

// Where the program writes the pidfile, the process is the one that was told
// it, whatever became of the daemon(8) that started it: MySQL's is a script
// by then, which runs the server.
func TestPidfileWriters(t *testing.T) {
	oldNames, oldJail := processNames, processJail
	t.Cleanup(func() { processNames, processJail = oldNames, oldJail })
	processJail = func(pid int) (int, bool) { return 0, true }

	const mysqld, safe, path, uid = "/usr/local/libexec/mysqld", "/usr/local/bin/mysqld_safe", "/var/db/mysql/host.pid", 88
	svc := rcService{name: "mysql-server", rcName: "mysql", program: mysqld}
	svc.daemon = daemonCommand("-c -f "+safe+" --datadir=${db} --pid-file=${pidfile}", map[string]string{"pidfile": path})
	script := []string{"/bin/sh", safe, "--pid-file=" + path}
	server := []string{mysqld, "--datadir=/var/db/mysql", "--pid-file=" + path}
	type running struct {
		pid, ppid int
		uid       uint32
		argv      []string
	}
	for _, c := range []struct {
		name string
		runs []running
		want []int
	}{
		{"the script's server", []running{{10, 1, uid, script}, {11, 10, uid, server}}, []int{11}},
		{"the script runs as root", []running{{10, 1, 0, script}, {11, 10, uid, server}}, []int{11}},
		{"the script was killed", []running{{11, 1, uid, server}}, []int{11}},
		{"the server's own processes", []running{{11, 1, 0, server}, {12, 11, uid, server}, {13, 11, uid, server}}, []int{11}},
		{"the script alone", []running{{10, 1, uid, script}}, nil},
		{"another pidfile", []running{{11, 1, uid, []string{mysqld, "--pid-file=/tmp/x.pid"}}}, nil},
		{"a pidfile of the same name elsewhere", []running{{11, 1, uid, []string{mysqld, "--pid-file=/copy" + path}}}, nil},
		{"a pidfile as an argument of its own", []running{{11, 1, uid, []string{mysqld, "--pid-file", path}}}, []int{11}},
		{"another user's copy, who can't write there", []running{{11, 1, 1001, server}}, nil},
		{"another program told the file", []running{{11, 1, uid, []string{"/bin/cat", path}}}, nil},
		{"two that say so", []running{{11, 1, uid, server}, {21, 1, uid, server}}, []int{11, 21}},
	} {
		var table []tableEntry
		argvs := map[int][]string{}
		for _, r := range c.runs {
			table, argvs[r.pid] = append(table, tableEntry{r.pid, r.ppid, r.uid, filepath.Base(r.argv[0])}), r.argv
		}
		processNames = func(pid int) (string, []string) { return "", argvs[pid] }
		got := hiddenPidfile{path: path, owner: uid, svc: svc}.writers(table)
		slices.Sort(got)
		if !slices.Equal(got, c.want) {
			t.Errorf("%s: writers = %v, want %v", c.name, got, c.want)
		}
	}
}

// A pidfile no daemon(8) has locked is left over from an earlier run, and
// names nothing, where the lock table lists every lock on it.
func TestInUse(t *testing.T) {
	oldLocks, oldListed := readLockTable, locksListed
	t.Cleanup(func() { readLockTable, locksListed = oldLocks, oldListed })
	files := []hiddenPidfile{{path: "/var/run/a.pid", key: fileKey{1, 10}}, {path: "/var/run/b.pid", key: fileKey{1, 20}}}
	flock := func(dev, ino uint64) []byte { return lockfRecord(klockfTypeFlock, rwWrite, -1, dev, ino, "") }
	for _, c := range []struct {
		name   string
		locks  []byte
		err    error
		listed bool
		want   string
	}{
		{"both locked", slices.Concat(flock(1, 20), flock(1, 10)), nil, true, "/var/run/a.pid /var/run/b.pid"},
		{"one left over", flock(1, 20), nil, true, "/var/run/b.pid"},
		{"none locked", nil, nil, true, ""},
		{"locks on other files", slices.Concat(flock(2, 10), flock(1, 30)), nil, true, ""},
		{"an fcntl lock isn't daemon's", lockfRecord(klockfTypePID, rwWrite, 100, 1, 10, ""), nil, true, ""},
		{"a file system whose locks aren't all listed", flock(1, 20), nil, false, "/var/run/a.pid /var/run/b.pid"},
		{"no lock table", nil, unix.ENOENT, true, "/var/run/a.pid /var/run/b.pid"},
	} {
		readLockTable = func() ([]byte, error) { return c.locks, c.err }
		locksListed = func(string) bool { return c.listed }
		var got []string
		for _, f := range inUse(files) {
			got = append(got, f.path)
		}
		if s := strings.Join(got, " "); s != c.want {
			t.Errorf("%s: %q, want %q", c.name, s, c.want)
		}
	}
	// b's script shows that its program writes the file, which locks nothing.
	readLockTable = func() ([]byte, error) { return nil, nil }
	locksListed = func(string) bool { return true }
	own := slices.Clone(files)
	own[1].svc.daemon = daemonCommand("-r /usr/local/bin/b -pidfile /var/run/b.pid", nil)
	if got := inUse(own); len(got) != 1 || got[0].path != "/var/run/b.pid" {
		t.Errorf("a pidfile the program writes itself: inUse = %+v, want b's", got)
	}
	if len(files) != 2 || files[0].path != "/var/run/a.pid" {
		t.Errorf("inUse changed the files it was given: %+v", files)
	}
}

// The kernel lists a flock lock under the device and inode that stat gives,
// wherever locksListed says it lists them all.
func TestLocksListed(t *testing.T) {
	path := filepath.Join(t.TempDir(), "x.pid")
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if _, err := readLockTable(); err != nil {
		t.Skip("no kern.lockf (FreeBSD before 13.2)")
	}
	var st unix.Stat_t
	if err := unix.Lstat(path, &st); err != nil {
		t.Fatal(err)
	}
	files := []hiddenPidfile{{path: path, key: fileKey{st.Dev, st.Ino}}}
	if got, want := len(inUse(files)) == 0, locksListed(path); got != want {
		t.Errorf("not locked: left over = %v, want %v", got, want)
	}
	if err := unix.Flock(int(f.Fd()), unix.LOCK_EX); err != nil {
		t.Fatal(err)
	}
	if len(inUse(files)) != 1 {
		t.Error("a locked file is in use")
	}
	if !jailHidesLocks() && !locksListed("/") {
		t.Error("outside a jail the locks on / are listed")
	}
	if locksListed(filepath.Join(t.TempDir(), "missing")) {
		t.Error("nothing is known of a missing file")
	}
}

// Only a file that's there and closed to witr's user is hidden, and
// `witr <service>` finds its process then too.
func TestHiddenPidfile(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root reads every pidfile")
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "witsvc.pid")
	const copied = 300 // a copy of the service's program, started by hand
	svc := rcService{name: "witrsvc-hidden", program: "/usr/local/bin/witsvc"}
	if _, ok := hidden(path, svc); ok {
		t.Error("a missing pidfile isn't hidden")
	}
	if err := os.WriteFile(path, []byte("101"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, ok := hidden(path, svc); ok {
		t.Error("a pidfile witr can read isn't hidden")
	}
	pidfile, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer pidfile.Close()
	if err := unix.Flock(int(pidfile.Fd()), unix.LOCK_EX); err != nil { // as daemon does
		t.Fatal(err)
	}
	if err := os.Chmod(path, 0); err != nil {
		t.Fatal(err)
	}
	f, ok := hidden(path, svc)
	if !ok || f.owner != uint32(os.Geteuid()) {
		t.Errorf("hidden = %+v, %v; want uid %d", f, ok, os.Geteuid())
	}

	oldLoad, oldTable, oldNames, oldExe, oldJail := loadRcScripts, processTable, processNames, processExe, processJail
	t.Cleanup(func() {
		loadRcScripts, processTable, processNames, processExe, processJail = oldLoad, oldTable, oldNames, oldExe, oldJail
		rcServiceByID = nil
	})
	loadRcScripts = func() rcScripts {
		return rcScripts{byPidfile: map[string]rcService{path: svc}, byName: map[string]rcService{svc.name: svc}}
	}
	processJail = func(int) (int, bool) { return 0, true }
	processExe = func(int) string { return "" }
	uid := uint32(os.Geteuid())
	processTable = func() ([]tableEntry, error) {
		return []tableEntry{{100, 1, uid, "daemon"}, {101, 100, uid, "witsvc"}}, nil
	}
	processNames = func(pid int) (string, []string) {
		return "", map[int][]string{100: {"daemon: witsvc[101]"}, 101: {"/usr/local/bin/witsvc"}, copied: {"/usr/local/bin/witsvc"}}[pid]
	}
	rcServiceByID = nil
	if got := RcServicePID(svc.name); got != 101 {
		t.Errorf("RcServicePID = %d, want 101", got)
	}
	if got := detectRcService(101); got != svc.name {
		t.Errorf("detectRcService(101) = %q, want %q", got, svc.name)
	}
	if RcPidfileDisowns(svc.name, 101) {
		t.Error("101 is the service's process")
	}
	if !RcPidfileDisowns(svc.name, copied) {
		t.Error("the service runs as 101, so a copy beside it isn't the service")
	}

	// The daemon is gone without removing its file, and 101 is a copy's.
	if err := unix.Flock(int(pidfile.Fd()), unix.LOCK_UN); err != nil {
		t.Fatal(err)
	}
	if _, err := readLockTable(); err != nil || !locksListed(path) {
		return // witr can't tell here: TestInUse
	}
	rcServiceByID = nil
	if got := RcServicePID(svc.name); got != 0 {
		t.Errorf("RcServicePID with a pidfile left over = %d, want 0", got)
	}
	if got := detectRcService(101); got != "" {
		t.Errorf("detectRcService(101) with a pidfile left over = %q, want none", got)
	}
	if RcPidfileDisowns(svc.name, copied) {
		t.Error("a pidfile left over says nothing")
	}
}

// A pidfile in a folder closed to witr's user is hidden when the script shows
// that the service's program writes it; whose the folder is counts then.
func TestHiddenInClosedFolder(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("no folder is closed to root")
	}
	dir := filepath.Join(t.TempDir(), "db")
	path := filepath.Join(dir, "run", "app.pid")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	own := rcService{name: "app", program: "/usr/local/bin/app"}
	own.daemon = daemonCommand("-f /usr/local/bin/app -pidfile "+path, nil)
	byDaemon := own
	byDaemon.daemon = daemonCommand("-f -p "+path+" /usr/local/bin/app", nil)
	if _, ok := hidden(path, own); ok {
		t.Error("a missing pidfile in an open folder isn't hidden")
	}
	if err := os.Chmod(dir, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := os.Chmod(dir, 0o755); err != nil {
			t.Error(err)
		}
	})
	if f, ok := hidden(path, own); !ok || f.owner != uint32(os.Geteuid()) {
		t.Errorf("hidden = %+v, %v; want uid %d", f, ok, os.Geteuid())
	}
	if files := inUse([]hiddenPidfile{{path: path, svc: own}}); len(files) != 1 {
		t.Error("no lock is needed on a file the program writes")
	}
	if _, ok := hidden(path, byDaemon); ok {
		t.Error("daemon's lock on a file in a closed folder can't be seen, so the file says nothing")
	}
}

// ki_uid and ki_ppid are where the table reads them.
func TestKernelTableOwnRow(t *testing.T) {
	table, err := kernelTable()
	if err != nil {
		t.Fatal(err)
	}
	i := slices.IndexFunc(table, func(p tableEntry) bool { return p.pid == os.Getpid() })
	if i < 0 || table[i].ppid != os.Getppid() || table[i].uid != uint32(os.Geteuid()) {
		t.Fatalf("this process isn't in the table as it is: %+v", table[max(i, 0)])
	}
}
