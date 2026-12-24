package source

import (
	"testing"

	"github.com/pranshuparmar/witr/pkg/model"
)

// PID 1 named init (FreeBSD, SysV-init Linux) is the init system, not a
// supervisor above every daemon (B12 in the FreeBSD regression).
func TestPID1InitIsNotASupervisor(t *testing.T) {
	chain := []model.Process{{PID: 1, Command: "init"}, {PID: 700, PPID: 1, Command: "witre2e-daemon"}}
	if src := detectSupervisor(chain); src != nil {
		t.Errorf("detectSupervisor = %+v, want nil for PID 1's own name", src)
	}
	if src := detect(chain); src.Type == model.SourceSupervisor {
		t.Errorf("detect = %+v, want init's answer, not a supervisor", src)
	}
	// An init that isn't PID 1 (a container's) still counts.
	inner := []model.Process{{PID: 1, Command: "witre2e-root"}, {PID: 40, PPID: 1, Command: "init"}, {PID: 41, PPID: 40, Command: "app"}}
	if src := detectSupervisor(inner); src == nil || src.Name != "init" {
		t.Errorf("detectSupervisor = %+v, want supervisor init for a non-PID-1 init", src)
	}
}

// A jailed process's source is its jail (B13).
func TestJailedProcessIsContainer(t *testing.T) {
	chain := []model.Process{{PID: 1, Command: "init"}, {PID: 90, PPID: 1, Command: "sleep", ContainerRuntime: "jail", ContainerID: "3", Container: "jail: web"}}
	src := detectContainer(chain)
	if src == nil || src.Type != model.SourceContainer || src.Name != "jail" {
		t.Errorf("detectContainer = %+v, want container jail", src)
	}
}

// A service jail (svcj-<name>) is where the rc.d service <name> runs its
// program: the service is the source, the jail stays on the Container line.
func TestServiceJailIsTheService(t *testing.T) {
	redis := model.Process{PID: 90, PPID: 1, Command: "redis-server", Service: "redis", ContainerRuntime: "jail", ContainerID: "4", Container: "jail: svcj-redis"}
	chain := []model.Process{{PID: 1, Command: "init"}, redis}
	if src := detectContainer(chain); src != nil {
		t.Errorf("detectContainer = %+v, want none for a service jail", src)
	}
	child := model.Process{PID: 91, PPID: 90, Command: "sh", ContainerRuntime: "jail", ContainerID: "4", Container: "jail: svcj-redis"}
	if src := detectContainer(append(chain, child)); src != nil {
		t.Errorf("detectContainer = %+v, want none for the service's child", src)
	}
	// Another service's jail, or no service: the jail is the source.
	other := redis
	other.Service = "memcached"
	if src := detectContainer([]model.Process{chain[0], other}); src == nil || src.Name != "jail" {
		t.Errorf("detectContainer = %+v, want the jail", src)
	}
}

// A supervisor is named by a process's program (its command line's first
// word, or an interpreter's script), not by any word of its command line: a
// file or folder named after one isn't it.
func TestSupervisorByCommand(t *testing.T) {
	for _, tc := range []struct {
		cmdline, command, want string
	}{
		{"/usr/bin/python3 /usr/bin/supervisord -n -c /etc/supervisord.conf", "python3", "supervisord"},
		{"/usr/bin/python3 -W ignore /usr/bin/supervisord -n", "python3", "supervisord"},
		{"gunicorn: master [app:app]", "gunicorn", "gunicorn"},
		{"python3.12: gunicorn: master [app:app] (python3.12)", "python3.12", "gunicorn"},
		{"/usr/bin/runsv sshd", "runsv", "runit"},
		{"tail -f /var/log/supervisor", "tail", ""},
		{"daemon -f tail -F /tmp/witraudit/supervisor", "daemon", ""},
		{"vim /etc/god/forever", "vim", ""},
		{"/usr/bin/python3 /srv/app.py --supervisor monit", "python3", ""},
	} {
		p := model.Process{PID: 50, Command: tc.command, Cmdline: tc.cmdline}
		if got := supervisorByCommand(p, false); got != tc.want {
			t.Errorf("supervisorByCommand(%q) = %q, want %q", tc.cmdline, got, tc.want)
		}
	}
	chain := []model.Process{{PID: 1, Command: "init"}, {PID: 50, PPID: 1, Command: "tail", Cmdline: "tail -f /var/log/supervisor"}}
	if src := detectSupervisor(chain); src != nil {
		t.Errorf("detectSupervisor(tail -f /var/log/supervisor) = %+v, want none", src)
	}
}

// A supervisor, app server or cron daemon isn't what started itself, nor is
// a worker supervised by its own name once its master is gone.
func TestSupervisorIsNotItsOwn(t *testing.T) {
	for _, p := range []model.Process{
		{Command: "gunicorn", Cmdline: "/usr/bin/python3 /usr/bin/gunicorn -D app:app"},
		{Command: "python3.12", Cmdline: "python3.12: gunicorn: worker [app:app]"},
		{Command: "uwsgi", Cmdline: "uwsgi --ini shop.ini"},
		{Command: "supervisord", Cmdline: "/usr/bin/python3 /usr/bin/supervisord"},
		{Command: "crond", Cmdline: "crond -b"},
	} {
		p.PID, p.PPID = 50, 1
		for _, chain := range [][]model.Process{{p}, {{PID: 1, Command: "init"}, p}} {
			if src := detectSupervisor(chain); src != nil {
				t.Errorf("%s: supervisor %q, want none", p.Cmdline, src.Name)
			}
			if src := detectCron(chain); src != nil {
				t.Errorf("%s: cron, want none", p.Cmdline)
			}
		}
	}
	job := []model.Process{{PID: 1, Command: "init"}, {PID: 50, PPID: 1, Command: "crond"}, {PID: 51, PPID: 50, Command: "job"}}
	if src := detectCron(job); src == nil {
		t.Error("a cron job: no source, want cron")
	}
}

// tini, docker-init and the like as PID 1 adopt a daemon as any init does,
// which is no reason for a warning. The workers of a killed server are.
func TestAdoptedByInitSupervisor(t *testing.T) {
	master := model.Process{PID: 50, PPID: 1, Command: "gunicorn", Cmdline: "gunicorn: master [app:app]", ParentExited: true}
	worker := model.Process{PID: 51, PPID: 50, Command: "gunicorn", Cmdline: "gunicorn: worker [app:app]"}
	left := worker
	left.PPID, left.ParentExited, left.LeftWorkers = 1, true, 2
	for _, tt := range []struct {
		name  string
		chain []model.Process
		want  model.SourceType
		desc  string
	}{
		{"a daemon below tini", []model.Process{{PID: 1, Command: "tini"}, master}, model.SourceSupervisor, adoptedByInitDescription},
		{"its worker", []model.Process{{PID: 1, Command: "tini"}, master, worker}, model.SourceSupervisor, ""},
		{"a daemon's worker below init", []model.Process{{PID: 1, Command: "init"}, master, worker}, model.SourceSupervisor, ""},
		{"a killed server's worker", []model.Process{{PID: 1, Command: "tini"}, left}, model.SourceUnknown, orphanedDescription},
		// A process manager knows what it started; this isn't it.
		{"an orphan below supervisord", []model.Process{{PID: 1, Command: "supervisord"}, master}, model.SourceUnknown, orphanedDescription},
	} {
		src := detectSupervisor(tt.chain)
		if src == nil {
			t.Errorf("%s: no supervisor", tt.name)
			continue
		}
		if got := forOrphan(*src, tt.chain); got.Type != tt.want || got.Description != tt.desc {
			t.Errorf("%s: source = %s (%q), want %s (%q)", tt.name, got.Type, got.Description, tt.want, tt.desc)
		}
	}
}
