package target

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/pranshuparmar/witr/pkg/model"
)

func TestGroupMatches(t *testing.T) {
	type proc struct {
		pid, ppid int
		command   string
		cmdline   string
	}
	tests := []struct {
		name  string
		query string // "" for a file
		procs []proc
		pids  []int
		want  string // "top[under under] top"
	}{
		{"a server and its workers", "nginx",
			[]proc{{1, 0, "systemd", ""}, {10, 1, "nginx", ""}, {11, 10, "nginx", ""}, {12, 10, "nginx", ""}},
			[]int{10, 11, 12}, "10[11 12]"},
		{"a server that is PID 1, as in a container", "nginx",
			[]proc{{1, 0, "nginx", ""}, {7, 1, "nginx", ""}},
			[]int{1, 7}, "1[7]"},
		{"a worker listed before the server", "nginx",
			[]proc{{20, 1, "nginx", ""}, {11, 20, "nginx", ""}},
			[]int{11, 20}, "20[11]"},
		{"through one another (Chrome's zygote)", "chrome",
			[]proc{{10, 1, "chrome", ""}, {11, 10, "chrome", ""}, {12, 11, "chrome", ""}, {13, 12, "chrome", ""}},
			[]int{10, 11, 12, 13}, "10[11 12 13]"},
		{"two servers", "nginx",
			[]proc{{10, 1, "nginx", ""}, {11, 10, "nginx", ""}, {20, 1, "nginx", ""}, {21, 20, "nginx", ""}},
			[]int{10, 11, 20, 21}, "10[11] 20[21]"},
		{"a server's sessions and a client", "ssh",
			[]proc{{711, 1, "sshd", ""}, {800, 711, "sshd", ""}, {801, 800, "sshd", ""}, {802, 801, "bash", ""}, {803, 802, "ssh", ""}},
			[]int{711, 800, 801, 803}, "711[800 801] 803"},
		{"an init system's services aren't part of it", "systemd",
			[]proc{{1, 0, "systemd", ""}, {50, 1, "systemd-journald", ""}, {60, 1, "systemd", ""}, {61, 60, "systemd-xdg", ""}},
			[]int{1, 50, 60, 61}, "1 50 60 61"},
		{"kernel threads aren't part of kthreadd", "k",
			[]proc{{2, 0, "kthreadd", ""}, {3, 2, "ksoftirqd/0", ""}},
			[]int{2, 3}, "2 3"},
		{"a shell started from a shell", "bash",
			[]proc{{10, 1, "bash", "-bash"}, {11, 10, "bash", "bash"}},
			[]int{10, 11}, "10 11"},
		{"a script typed in a terminal the program hosts", "python3",
			[]proc{{10, 1, "python3", "python3 -m jupyterlab"}, {11, 10, "bash", "bash"}, {12, 11, "python3", "python3 train.py"}},
			[]int{10, 12}, "10 12"},
		{"apps under a process manager in the same language", "python3",
			[]proc{{10, 1, "python3", "/usr/bin/python3 /usr/bin/supervisord -n"}, {11, 10, "python3", "python3 a.py"}, {12, 10, "python3", "python3 b.py"}},
			[]int{10, 11, 12}, "10 11 12"},
		{"apps under pm2 on Windows", "node",
			[]proc{{10, 1, "node.exe", `node.exe C:\npm\node_modules\pm2\lib\Daemon.js`}, {11, 10, "node.exe", "node.exe a.js"}},
			[]int{10, 11}, "10 11"},
		{"a shell that only carries the name (npm run dev)", "devserver",
			[]proc{{10, 1, "npm run dev", ""}, {11, 10, "sh", "sh -c devserver --port 3000"}, {12, 11, "node", "node /app/devserver --port 3000"}},
			[]int{11, 12}, "12"},
		{"wrappers that carry the name", "app.py",
			[]proc{{10, 1, "sudo", "sudo env X=1 python3 app.py"}, {11, 10, "sudo", "sudo env X=1 python3 app.py"}, {12, 11, "python3", "python3 app.py"}},
			[]int{10, 11, 12}, "12"},
		{"a program that starts its worker through sh -c", "devserver",
			[]proc{{10, 1, "node", "node devserver"}, {11, 10, "sh", "sh -c 'node devserver --worker'"}, {12, 11, "node", "node devserver --worker"}},
			[]int{10, 11, 12}, "10[12]"},
		{"a script and its subshell", "backup.sh",
			[]proc{{10, 1, "bash", "bash -e /opt/backup.sh"}, {11, 10, "bash", "bash -e /opt/backup.sh"}, {12, 10, "rsync", "rsync --log-file=/var/log/backup.sh.log a b"}},
			[]int{10, 11, 12}, "10[11 12]"},
		{"a script given the name as an argument", "devserver",
			[]proc{{10, 1, "bash", "bash run.sh devserver"}, {11, 10, "node", "node devserver"}},
			[]int{10, 11}, "11"},
		{"a batch file", "deploy",
			[]proc{{10, 1, "cmd.exe", "cmd.exe /c deploy.bat"}, {11, 10, "robocopy.exe", "robocopy.exe deploy out"}},
			[]int{10, 11}, "10[11]"},
		{"a shell that matched alone stays", "devserver",
			[]proc{{10, 1, "sh", "sh -c 'devserver; true'"}, {20, 1, "node", "node devserver"}},
			[]int{10, 20}, "10 20"},
		{"a wrapper told to run the match", "app.py",
			[]proc{{10, 1, "flock", "flock /tmp/lock python3 app.py"}, {11, 10, "python3", "python3 app.py"}, {12, 11, "python3", "python3 app.py"}, {13, 11, "python3", "python3 app.py"}},
			[]int{10, 11, 12, 13}, "11[12 13]"},
		{"wrappers one inside another", "app.py",
			[]proc{{10, 1, "strace", "strace -f flock /l python3 app.py"}, {11, 10, "flock", "flock /l python3 app.py"}, {12, 11, "python3", "python3 app.py"}},
			[]int{10, 11, 12}, "12"},
		{"a wrapper given a script by its path", "app.py",
			[]proc{{10, 1, "strace", "strace /srv/app.py"}, {11, 10, "python3", "python3 /srv/app.py"}},
			[]int{10, 11}, "11"},
		{"a runner that picks the interpreter itself", "app.py",
			[]proc{{10, 1, "uv", "uv run app.py"}, {11, 10, "python3", "/srv/.venv/bin/python3 app.py"}},
			[]int{10, 11}, "11"},
		{"a runner in the script's own language", "app.js",
			[]proc{{10, 1, "node", "node /usr/bin/nodemon app.js"}, {11, 10, "node", "/usr/bin/node app.js"}},
			[]int{10, 11}, "11"},
		{"a command given as one argument", "app.py",
			[]proc{{10, 1, "unshare", "unshare -r sh -c python3 app.py"}, {11, 10, "python3", "python3 app.py"}},
			[]int{10, 11}, "11"},
		{"a wrapper looked up by its own name", "flock",
			[]proc{{10, 1, "flock", "flock /tmp/flock.lock python3 app.py"}, {11, 10, "python3", "python3 app.py /tmp/flock.lock"}},
			[]int{10, 11}, "10[11]"},
		{"a container's monitor", "myapp",
			[]proc{{10, 1, "conmon", "/usr/bin/conmon -c 2095 -n myapp --exit-dir /run"}, {11, 10, "sh", "sh /myapp.sh"}},
			[]int{10, 11}, "11"},
		{"daemon(8), whose title is the name it was given", "myapp",
			[]proc{{10, 1, "daemon", "daemon: myapp[11] (daemon)"}, {11, 10, "python3", "python3 /srv/myapp.py"}},
			[]int{10, 11}, "11"},
		{"tmux's server, named after its first session", "myapp",
			[]proc{{10, 1, "tmux: server", "tmux new-session -d -s myapp"}, {11, 10, "python3", "python3 myapp.py"}, {12, 10, "node", "node myapp.js"}},
			[]int{10, 11, 12}, "11 12"},
		{"a container whose program doesn't hold its name", "web",
			[]proc{{10, 1, "conmon", "/usr/bin/conmon -c 2095 -u 2095 -n web --exit-dir /run"}, {11, 10, "nginx", "nginx: master process"}, {12, 11, "nginx", "nginx: worker process"}},
			[]int{10}, "11"},
		{"a container with programs podman exec started", "web",
			[]proc{{10, 1, "conmon", "conmon -c 2095 -u 2095 -n web"}, {11, 10, "sleep", "sleep 45"}, {20, 1, "conmon", "conmon -c 2095 -u aa58 -n web -e"}, {21, 20, "sh", "sh"}},
			[]int{10, 20}, "11"},
		{"two containers of one name", "web",
			[]proc{{10, 1, "conmon", "conmon -c 2095 -u 2095 -n web-1"}, {11, 10, "nginx", "nginx"}, {20, 1, "conmon", "conmon -c 77 -u 77 -n web-2"}, {21, 20, "nginx", "nginx"}},
			[]int{10, 20}, "11 21"},
		{"a container that is stopping", "web",
			[]proc{{10, 1, "conmon", "conmon -c 2095 -u 2095 -n web"}},
			[]int{10}, "10"},
		{"conmon found by another part of its command line", "podman",
			[]proc{{10, 1, "conmon", "conmon -c 2095 -u 2095 -n web --exit-command /usr/bin/podman"}, {11, 10, "nginx", "nginx"}},
			[]int{10}, "10"},
		{"conmon looked up by its own name", "conmon",
			[]proc{{10, 1, "conmon", "conmon -c 2095 -u 2095 -n web"}, {11, 10, "nginx", "nginx"}},
			[]int{10}, "10"},
		{"npx, which npm calls itself after", "vite",
			[]proc{{10, 1, "npm exec vite", "npm exec vite"}, {11, 10, "sh", "sh -c vite"}, {12, 11, "node", "node /app/node_modules/.bin/vite"}, {13, 12, "esbuild", "/app/node_modules/vite/esbuild --service"}},
			[]int{10, 11, 12, 13}, "12[13]"},
		{"npx on Windows", "vite",
			[]proc{{10, 1, "node.exe", `C:\nodejs\node.exe C:\nodejs\node_modules\npm\bin\npx-cli.js vite`}, {11, 10, "cmd.exe", `C:\WINDOWS\system32\cmd.exe /d /s /c vite`}, {12, 11, "node.exe", `node C:\app\node_modules\vite\bin\vite.js`}},
			[]int{10, 11, 12}, "12"},
		{"npm looked up by its own name", "npm",
			[]proc{{10, 1, "npm exec vite", "npm exec vite"}, {11, 10, "sh", "sh -c /root/.npm/_npx/1a/node_modules/.bin/vite"}, {12, 11, "node", "node /root/.npm/_npx/1a/node_modules/.bin/vite"}},
			[]int{10, 11, 12}, "10[12]"},
		{"npm on Windows, looked up by its own name", "npm",
			[]proc{{10, 1, "node.exe", `node.exe C:\nodejs\node_modules\npm\bin\npm-cli.js exec vite`}, {11, 10, "node.exe", `node C:\npm-cache\_npx\1a\vite.js`}},
			[]int{10, 11}, "10[11]"},
		{"a server whose name isn't the one looked up", "shop.ini",
			[]proc{{10, 1, "uwsgi", "uwsgi --ini shop.ini"}, {11, 10, "uwsgi", "uwsgi --ini shop.ini"}, {12, 10, "uwsgi", "uwsgi --ini shop.ini"}},
			[]int{10, 11, 12}, "10[11 12]"},
		{"a server and its one worker, by another path", "manage.py",
			[]proc{{10, 1, "python", "python manage.py runserver"}, {11, 10, "python3", "/usr/bin/python3.12 manage.py runserver"}},
			[]int{10, 11}, "10[11]"},
		{"a worker that isn't given its master's options", "app.py",
			[]proc{{10, 1, "python3", "python3 -W ignore app.py"}, {11, 10, "python3", "python3 app.py"}},
			[]int{10, 11}, "10[11]"},
		{"a program that starts several others", "shop",
			[]proc{{10, 1, "launcher", "launcher --dir /srv/shop run web.py"}, {11, 10, "python3", "python3 web.py /srv/shop"}, {12, 10, "node", "node /srv/shop/api.js"}},
			[]int{10, 11, 12}, "10[11 12]"},
		{"a file's holders", "",
			[]proc{{10, 1, "nginx", ""}, {11, 10, "nginx", ""}, {30, 1, "tail", ""}},
			[]int{10, 11, 30}, "10[11] 30"},
		{"a file a shell passed on", "",
			[]proc{{10, 1, "bash", "bash backup.sh"}, {11, 10, "rsync", ""}},
			[]int{10, 11}, "10 11"},
		{"a process no longer listed", "nginx",
			[]proc{{10, 1, "nginx", ""}},
			[]int{10, 99}, "10 99"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var list []model.Process
			cmdlines := map[int]string{}
			for _, p := range tt.procs {
				list = append(list, model.Process{PID: p.pid, PPID: p.ppid, Command: p.command})
				cmdlines[p.pid] = p.cmdline
			}
			got := GroupMatches(tt.pids, tt.query, list, func(pid int) string { return cmdlines[pid] })
			if s := groupsText(got); s != tt.want {
				t.Errorf("GroupMatches(%v, %q) = %s, want %s", tt.pids, tt.query, s, tt.want)
			}
		})
	}
}

func groupsText(groups []Match) string {
	var parts []string
	for _, g := range groups {
		s := fmt.Sprint(g.Process.PID)
		if len(g.Under) > 0 {
			var under []string
			for _, p := range g.Under {
				under = append(under, fmt.Sprint(p.PID))
			}
			s += "[" + strings.Join(under, " ") + "]"
		}
		parts = append(parts, s)
	}
	return strings.Join(parts, " ")
}

// Windows keeps an exited parent's PID, which a newer process can have.
func TestGroupOwners(t *testing.T) {
	list := []model.Process{
		{PID: 1, Command: "init"},
		{PID: 11, PPID: 1, Command: "nginx"}, {PID: 12, PPID: 1, Command: "nginx"}, {PID: 13, PPID: 1, Command: "nginx"},
		{PID: 20, PPID: 1, Command: "sleep"},
		{PID: 30, PPID: 1, Command: "master"}, {PID: 31, PPID: 30, Command: "nginx"}, {PID: 32, PPID: 30, Command: "nginx"},
	}
	tests := []struct {
		name    string
		pids    []int
		holders map[string][]int
		want    string
	}{
		{"workers whose master exited", []int{11, 12, 13}, map[string][]int{"a": {13, 11, 12}}, "11[12 13]"},
		{"the same on IPv4 and IPv6", []int{11, 12}, map[string][]int{"a": {11, 12}, "b": {11, 12}}, "11[12]"},
		{"a master that closed its own copy", []int{31, 32}, map[string][]int{"a": {31, 32}}, "31[32]"},
		{"a socket each (SO_REUSEPORT)", []int{11, 12}, map[string][]int{"a": {11}, "b": {12}}, "11 12"},
		{"another program left with the socket", []int{11, 12, 20}, map[string][]int{"a": {11, 12, 20}}, "11[12] 20"},
		{"different parents", []int{11, 31}, map[string][]int{"a": {11, 31}}, "11 31"},
		{"one that exited meanwhile", []int{11, 99}, map[string][]int{"a": {11, 99}}, "11 99"},
		{"sockets that couldn't be read again", []int{11, 12}, nil, "11 12"},
	}
	for _, tt := range tests {
		groups := GroupOwners(tt.pids, tt.holders, list)
		if got := groupsText(groups); got != tt.want {
			t.Errorf("%s: %s, want %s", tt.name, got, tt.want)
		}
		for _, g := range groups {
			if g.SharesSocket != (len(g.Under) > 0) {
				t.Errorf("%s: SharesSocket = %v with %d under", tt.name, g.SharesSocket, len(g.Under))
			}
		}
	}
}

func TestGroupMatchesReusedParent(t *testing.T) {
	at := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	list := []model.Process{
		{PID: 10, PPID: 1, Command: "chrome.exe", StartedAt: at.Add(time.Hour)},
		{PID: 11, PPID: 10, Command: "chrome.exe", StartedAt: at},
		{PID: 12, PPID: 10, Command: "chrome.exe", StartedAt: at.Add(2 * time.Hour)},
	}
	got := groupsText(GroupMatches([]int{10, 11, 12}, "chrome", list, func(int) string { return "" }))
	if got != "10[12] 11" {
		t.Errorf("got %s, want 10[12] 11", got)
	}
}

func TestStillRunning(t *testing.T) {
	list := []model.Process{{PID: 10}, {PID: 11}}
	gone := func(pid int) bool { return pid == 12 }
	if got := stillRunning([]int{10, 12, 13}, list, gone); !slices.Equal(got, []int{10, 13}) {
		t.Errorf("got %v, want the exited 12 left out", got)
	}
	if got := stillRunning([]int{12}, list, gone); !slices.Equal(got, []int{12}) {
		t.Errorf("got %v, want 12 kept when nothing else is left", got)
	}
}

func TestShellScript(t *testing.T) {
	tests := []struct{ shell, cmdline, want string }{
		{"bash", "bash", ""},
		{"bash", "bash /opt/run.sh -c x", "/opt/run.sh"},
		{"bash", "bash -euo pipefail run.sh", "run.sh"},
		{"bash", "bash -o pipefail run.sh", "run.sh"},
		{"bash", "bash --norc run.sh", "run.sh"},
		{"sh", "sh -c run.sh", ""},
		{"bash", "bash -s -- run.sh", ""}, // curl … | bash -s
		{"bash", "bash -es run.sh", ""},
		{"zsh", "zsh -lc run.sh", ""},
		{"powershell", "powershell -NoProfile -File run.ps1", "run.ps1"},
		{"powershell", "powershell -Command run.ps1", ""},
		{"cmd", "cmd /d /s /c devserver --port 1", ""},
		{"cmd", "cmd /c run.bat now", "run.bat"},
		{"sudo", "sudo run.sh", ""},
	}
	for _, tt := range tests {
		if got := shellScript(tt.shell, tt.cmdline); got != tt.want {
			t.Errorf("shellScript(%q, %q) = %q, want %q", tt.shell, tt.cmdline, got, tt.want)
		}
	}
}

// A name's matches are sorted with the closest first, and a match goes under
// one that started it only when the name fits that one as closely.
func TestGroupFound(t *testing.T) {
	list := []model.Process{
		{PID: 1, Command: "launchd"},
		{PID: 10, PPID: 1, Command: "GitHub Desktop"},
		{PID: 11, PPID: 10, Command: "GitHub Desktop Helper"},
		{PID: 12, PPID: 10, Command: "git"},
		{PID: 13, PPID: 12, Command: "git-remote-https"},
		{PID: 20, PPID: 1, Command: "Code"},
		{PID: 21, PPID: 20, Command: "Code Helper"},
		{PID: 30, PPID: 1, Command: "conmon"},
		{PID: 31, PPID: 30, Command: "sleep"},
		{PID: 40, PPID: 1, Command: "conmon"},
		{PID: 41, PPID: 40, Command: "java"},
		{PID: 50, PPID: 1, Command: "conmon"}, // podman exec
		{PID: 51, PPID: 50, Command: "vim"},
		{PID: 60, PPID: 1, Command: "tail"},
	}
	cmdlines := map[int]string{30: "conmon -c 2095 -u 2095 -n web", 31: "sleep 45", 40: "conmon -c 3f1a -u 3f1a -n shop", 41: "java -jar /shop.jar",
		50: "conmon -c 3f1a -u 77aa -n shop --exec-attach", 51: "vim /shop.conf", 60: "tail -f /var/log/shop.log"}
	cmdline := func(pid int) string { return cmdlines[pid] }
	for _, tc := range []struct {
		query        string
		found        []Found
		best, others string
	}{
		{"git", []Found{{12, IsName}, {10, NameWord}, {11, NameWord}, {13, NameWord}}, "12[13]", "10[11]"},
		{"code", []Found{{20, IsName}, {21, NameWord}}, "20[21]", ""},
		{"git", []Found{{10, NameWord}, {11, NameWord}, {13, NameWord}}, "10[11] 13", ""},
		{"web", []Found{{30, Container}}, "31", ""},
		// A container's program stays the closest though an argument fits too.
		{"shop", []Found{{40, Container}, {50, Container}, {41, Argument}, {51, Argument}, {60, Argument}}, "41", "51 60"},
		// With nothing but a program that carries the name, that one is it.
		{"shop", []Found{{50, Container}}, "50", ""},
	} {
		best, others := Closest(GroupFound(tc.found, tc.query, list, cmdline))
		if got := groupsText(best); got != tc.best {
			t.Errorf("%s: best %s, want %s", tc.query, got, tc.best)
		}
		if got := groupsText(others); got != tc.others {
			t.Errorf("%s: others %s, want %s", tc.query, got, tc.others)
		}
	}
}
