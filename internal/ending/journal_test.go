package ending

import (
	"testing"
	"time"
)

func TestParseJournalValues(t *testing.T) {
	es := parseJournal([]byte(`{"MESSAGE":[104,105,27,91,109],"_PID":"7","__REALTIME_TIMESTAMP":"1798134045413969"}
not json
{"MESSAGE":["first","second"],"_PID":"8"}
{"MESSAGE":null,"_PID":"9"}
`))
	if len(es) != 3 {
		t.Fatalf("%d entries, want 3", len(es))
	}
	if es[0].message != "hi\x1b[m" || es[0].pid() != 7 || es[0].at.UnixMicro() != 1798134045413969 {
		t.Errorf("a message in bytes: %+v", es[0])
	}
	if es[1].message != "first" || es[2].message != "" {
		t.Errorf("a repeated and an unreadable field: %q, %q", es[1].message, es[2].message)
	}
}

func TestParseOOMKills(t *testing.T) {
	ks := parseOOMKills(journalFile(t, "kernel"))
	if len(ks) != 2 {
		t.Fatalf("%d kills, want 2", len(ks))
	}
	if k := ks[1]; k.pid != 5432 || k.name != "python3" || k.rss != 61184<<10 || k.uid != "0" || k.group != "/system.slice/demo-oom.service" || k.limit != k.group {
		t.Errorf("%+v", k)
	}
	// The whole machine out of memory; an older kernel's line, without a cgroup.
	ks = parseOOMKills([]entry{
		{message: "oom-kill:constraint=CONSTRAINT_NONE,nodemask=(null),cpuset=/,mems_allowed=0,global_oom,task_memcg=/user.slice/a,b.scope,task=Web Content,pid=12,uid=1000"},
		{message: "Out of memory: Killed process 12 (Web Content) total-vm:1kB, anon-rss:2048kB, file-rss:0kB, shmem-rss:0kB, UID:1000 pgtables:1kB oom_score_adj:0"},
		{message: "Out of memory: Killed process 13 (old (one)) total-vm:1kB, anon-rss:4kB"},
	})
	if len(ks) != 2 || ks[0].limit != "" || ks[0].group != "/user.slice/a,b.scope" || ks[0].name != "Web Content" || ks[1].name != "old (one)" || ks[1].group != "" {
		t.Errorf("%+v", ks)
	}
	if got := ks[0].reason(); got != "the system ran out of memory" {
		t.Error(got)
	}
}

func TestParseFaults(t *testing.T) {
	fs := parseFaults([]entry{
		{message: "app[812]: segfault at 0 ip 000055d0c0de sp 00007ffd error 4 in app[55d0c0d000+1000] likely on CPU 1 (core 1, socket 0)"},
		{message: "my app[813]: segfault at 7f00dead ip 000055d0c0de sp 00007ffd error 6"},
		{message: "traps: calc[814] trap divide error ip:55d0 sp:7ffd error:0 in calc[55d0+1000]"},
		{message: "traps: bad[815] general protection fault ip:55d0 sp:7ffd error:0"},
		{message: "eth0: link up"},
	})
	want := []fault{
		{pid: 812, name: "app", signal: "SIGSEGV", detail: "it used a null pointer, in app"},
		{pid: 813, name: "my app", signal: "SIGSEGV", detail: "it used memory it may not, at 0x7f00dead"},
		{pid: 814, name: "calc", signal: "SIGFPE", detail: "it divided by zero"},
		{pid: 815, name: "bad", signal: "SIGSEGV", detail: "general protection fault"},
	}
	if len(fs) != len(want) {
		t.Fatalf("%d faults, want %d", len(fs), len(want))
	}
	for i, f := range fs {
		if f != want[i] {
			t.Errorf("got %+v\nwant %+v", f, want[i])
		}
	}
}

func TestCrashHandlers(t *testing.T) {
	log := []byte(`INFO: apport (pid 5447) 2026-12-24 18:07:54,009: called for global pid 5430, signal 11, core limit 0, dump mode 1
INFO: apport (pid 5447) 2026-12-24 18:07:54,009: executable: /usr/bin/dash (command line "/bin/sh -c sleep\ 1;\ kill\ -SEGV\ $$")
INFO: apport (pid 5447) 2026-12-24 18:07:54,193: wrote report /var/crash/_usr_bin_dash.0.crash
`)
	fs := parseApportLog(log)
	if len(fs) != 1 || fs[0].pid != 5430 || fs[0].signal != "SIGSEGV" || fs[0].name != "dash" || fs[0].cmdline != "/bin/sh -c sleep 1; kill -SEGV $$" {
		t.Errorf("Apport's log: %+v", fs)
	}
	f, ok := parseApport([]byte("ProblemType: Crash\nDate: Thu Dec 24 18:07:54 2026\nDependencies:\n dash 0.5\nExecutablePath: /usr/bin/dash\nSignal: 11\nCoreDump: base64\n H4sI\n"))
	if !ok || f.exe != "/usr/bin/dash" || f.signal != "SIGSEGV" || f.at.Day() != 24 {
		t.Errorf("Apport's report: %v %+v", ok, f)
	}
	if _, ok := parseApport([]byte("ProblemType: Package\nExecutablePath: /usr/bin/apt\nSignal: 11\n")); ok {
		t.Error("a report about a package is taken for a crash")
	}

	dump := entry{id: msgCoredump, fields: map[string]string{"_SYSTEMD_UNIT": "systemd-coredump@1-2-0.service", "COREDUMP_PID": "812",
		"COREDUMP_COMM": "app", "COREDUMP_SIGNAL": "6", "COREDUMP_UNIT": "web.service", "COREDUMP_TIMESTAMP": "1798134045413969"}}
	forged := entry{id: msgCoredump, fields: map[string]string{"_SYSTEMD_UNIT": "session-1.scope", "COREDUMP_PID": "1"}}
	cs := parseCoredumps([]entry{forged, dump})
	if len(cs) != 1 || cs[0].pid != 812 || cs[0].signal != "SIGABRT" || cs[0].unit != "web.service" || !cs[0].fromCoredumpctl {
		t.Errorf("systemd-coredump: %+v", cs)
	}

	// The same crash from two places is one, with what each knows.
	at := cs[0].at
	m := mergeFaults([]fault{{pid: 812, at: at.Add(-time.Second), detail: "it used a null pointer"}, {pid: 9, at: at.Add(-time.Hour)}}, cs)
	if len(m) != 2 || m[1].pid != 812 || m[1].detail == "" || m[1].name != "app" {
		t.Errorf("merged: %+v", m)
	}
}

func TestParseRequest(t *testing.T) {
	x := subject{service: "nginx.service", program: "nginx", pid: 812}
	tests := []struct{ command, want string }{
		{"/usr/bin/systemctl stop nginx", "systemctl stop nginx"},
		{"/usr/bin/systemctl --no-block restart nginx.service redis", "systemctl restart nginx.service"},
		{"/usr/bin/systemctl status nginx", ""},
		{"/usr/bin/systemctl stop redis", ""},
		{"/usr/sbin/service nginx stop", "service nginx stop"},
		{"/usr/sbin/service nginx status", ""},
		{"/bin/kill -9 812", "kill -9 812"},
		{"/bin/kill 8120", ""},
		{"/bin/kill -s KILL 812", "kill -KILL 812"},
		{"/bin/kill -HUP 812", ""},
		{"/bin/kill -s SIGUSR1 812", ""},
		{"/bin/kill -1 812", ""},
		{"/bin/kill -0 812", ""},
		{"/usr/bin/pkill -f nginx", "pkill nginx"},
		{"/usr/bin/pkill -KILL nginx", "pkill -KILL nginx"},
		{"/usr/bin/mysql --password=secret nginx", ""},
		{"nginx", ""},
		{"", ""},
	}
	for _, tt := range tests {
		if got, _, _ := parseRequest(tt.command, x); got != tt.want {
			t.Errorf("parseRequest(%q) = %q, want %q", tt.command, got, tt.want)
		}
	}
	if _, _, ok := parseRequest("systemctl stop .service", subject{}); ok {
		t.Error("a command about nothing in particular matches")
	}

	user, cmd, ok := parseSudo("   alice : TTY=pts/0 ; PWD=/home/alice ; USER=root ; COMMAND=/usr/bin/systemctl stop nginx")
	if !ok || user != "alice" || cmd != "/usr/bin/systemctl stop nginx" {
		t.Errorf("sudo: %q %q %v", user, cmd, ok)
	}
	if _, _, ok := parseSudo("pam_unix(sudo:session): session closed for user root"); ok {
		t.Error("PAM's line is taken for a command")
	}
	for _, l := range []string{
		"mallory : user NOT in sudoers ; TTY=pts/1 ; PWD=/home/mallory ; USER=root ; COMMAND=/usr/bin/systemctl stop nginx",
		"mallory : 3 incorrect password attempts ; TTY=pts/1 ; PWD=/ ; USER=root ; COMMAND=/usr/bin/systemctl stop nginx",
		"mallory : command not allowed ; TTY=pts/1 ; PWD=/ ; USER=root ; COMMAND=/usr/bin/systemctl stop nginx",
		"mallory : a password is required ; PWD=/ ; USER=root ; COMMAND=/usr/sbin/service nginx stop",
	} {
		if _, _, ok := parseSudo(l); ok {
			t.Errorf("a refused command is taken for one that ran: %s", l)
		}
	}
	if _, _, ok := parsePolkit("Operator of unix-session:2 FAILED to authenticate to gain authorization for action org.freedesktop.systemd1.manage-units for system-bus-name::1.73 [systemctl stop nginx] (owned by unix-user:mallory)"); ok {
		t.Error("a refused request is taken for one that polkit let through")
	}
	user, cmd, ok = parsePolkit("Operator of unix-session:2 successfully authenticated as unix-user:alice to gain TEMPORARY authorization for action org.freedesktop.systemd1.manage-units for system-bus-name::1.73 [systemctl stop nginx] (owned by unix-user:alice)")
	if !ok || user != "alice" || cmd != "systemctl stop nginx" {
		t.Errorf("polkit: %q %q %v", user, cmd, ok)
	}
}

func TestParseKmsg(t *testing.T) {
	booted := time.Date(2026, 12, 24, 10, 0, 0, 0, time.UTC)
	e, ok := parseKmsg("3,900,5000000,-;Out of memory: Killed process 5 (x)\n SUBSYSTEM=mem\n", booted)
	if !ok || e.message != "Out of memory: Killed process 5 (x)" || !e.at.Equal(booted.Add(5*time.Second)) {
		t.Errorf("%v %+v", ok, e)
	}
	if _, ok := parseKmsg("14,901,5000001,-;Out of memory: Killed process 5 (x)", booted); ok {
		t.Error("a program's line in the kernel's buffer is taken for the kernel's")
	}
	if _, ok := parseKmsg("junk", booted); ok {
		t.Error("junk is taken for a record")
	}
}
