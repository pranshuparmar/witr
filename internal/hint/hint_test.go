package hint

import (
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/pranshuparmar/witr/internal/target"
	"github.com/pranshuparmar/witr/pkg/model"
)

var (
	bools  = []Flag{{Name: "short", Shorthand: "s", Bool: true}, {Name: "tree", Shorthand: "t", Bool: true}, {Name: "json", Bool: true}, {Name: "exact", Shorthand: "x", Bool: true}, {Name: "env", Bool: true}, {Name: "verbose", Bool: true}, {Name: "warnings", Bool: true}}
	values = []Flag{{Name: "pid", Shorthand: "p", List: true}, {Name: "port", Shorthand: "o", List: true}, {Name: "file", Shorthand: "f"}, {Name: "container", Shorthand: "c", List: true}}
	witr   = Command{Flags: append(append([]Flag{{Name: "interactive", Shorthand: "i", Bool: true}}, bools...), values...)}
	down   = Command{Name: "down", Short: "Explain what isn't running", Flags: []Flag{{Name: "exact", Shorthand: "x", Bool: true}, {Name: "short", Shorthand: "s", Bool: true}, {Name: "json", Bool: true}, {Name: "verbose", Bool: true}, {Name: "since"}}}
	mcp    = Command{Name: "mcp", Short: "Let an AI app ask witr", NoNames: true, Flags: []Flag{{Name: "help", Shorthand: "h", Bool: true}}}
	skill  = Command{Name: "skill", Short: "Print the guide", NoNames: true, Flags: []Flag{{Name: "help", Shorthand: "h", Bool: true}}}
	all    = Command{Name: "all", Short: "Explain every running process", Flags: append(append([]Flag{{Name: "user", Shorthand: "u", List: true}, {Name: "summary", Bool: true}, {Name: "listening", Bool: true}, {Name: "since"}}, bools...), values...)}
)

// machine is a made-up machine: postgres on port 5432, two nginx, a script
// and a macOS app.
func machine() System {
	return System{
		Processes: func() ([]target.Candidate, map[int]bool) {
			return []target.Candidate{
				{PID: 1, Names: []string{"systemd"}},
				{PID: 812, Names: []string{"nginx"}, Cmdline: "nginx: master process nginx"},
				{PID: 813, Names: []string{"nginx"}, Cmdline: "nginx: worker process"},
				{PID: 900, Names: []string{"postgres"}, Cmdline: "postgres -D /data"},
				{PID: 901, Names: []string{"python3.12"}, Cmdline: "python3.12 /srv/collector.py"},
				{PID: 902, Names: []string{"Google Chrome Helper"}},
				{PID: 903, Names: []string{"code"}},
				{PID: 904, Names: []string{"-dashed"}},
				{PID: 905, Names: []string{"help"}},
				{PID: 906, Names: []string{"FindMyWidget"}},
				{PID: 907, Names: []string{"findmylocated"}},
				{PID: 908, Names: []string{"find-my-friends"}},
				{PID: 990, Names: []string{"witr"}},
			}, map[int]bool{990: true}
		},
		PortUse: func(port int) string {
			if port == 5432 {
				return "postgres (pid 900) uses port 5432"
			}
			return ""
		},
		Containers: func() []Container {
			return []Container{{"checkout", "docker", "running", false}, {"old", "podman", "Exited", true}, {"orders-db", "docker", "exited", true}, {"orders-dc", "docker", "running", false}, {"Billing", "docker", "exited", true}}
		},
		Idle: func(alike func(string) bool) []string {
			return slices.DeleteFunc([]string{"orders", "billing", "nginx", "nginy"}, func(s string) bool { return !alike(s) })
		},
		PathKind: func(path string) string {
			return map[string]string{"/etc/hosts": "file", "app.log": "file", "/srv": "folder", "docs": "folder"}[path]
		},
		Services: func(alike func(string) bool) []target.Service {
			return slices.DeleteFunc([]target.Service{
				{Name: "nginx", PIDs: []int{812}}, {Name: "checkout-api", PIDs: []int{901}}, {Name: "com.example.tasks", PIDs: []int{906, 907}}, {Name: "late", PIDs: []int{7777}},
			}, func(s target.Service) bool { return !alike(s.Name) })
		},
		PortOf: func(service string) int { return map[string]int{"http": 80, "postgresql": 5432, "nginx": 99}[service] },
		IsHere: func(host string) bool { return host == "localhost" || host == "::1" || host == "webbox" },
	}
}

func line(cmdline string) Line {
	l := Line{Args: strings.Fields(cmdline), Commands: []Command{witr, all, down, mcp, skill}}
	if i := l.commandAt(); i >= 0 && isCommand(l, l.Args[i]) {
		l.Command = l.Args[i]
	}
	return l
}

func isCommand(l Line, word string) bool {
	_, ok := l.command(word)
	return ok
}

func told(hints []model.Suggestion) string {
	var out []string
	for _, h := range hints {
		s := strings.Join(h.Args, " ")
		if h.Reason != "" {
			s += " | " + h.Reason
		}
		out = append(out, s)
	}
	return strings.Join(out, "\n")
}

func TestFailed(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ line, typ, value, want string }{
		// Numbers and addresses given as a name.
		{"5432", "name", "5432", "--port 5432 | postgres (pid 900) uses port 5432"},
		{"900", "name", "900", "--pid 900 | process 900 is postgres"},
		{"77", "name", "77", ""},
		{"99999999", "name", "99999999", ""},
		{":5432 --json", "name", ":5432", "--port 5432 --json | postgres (pid 900) uses port 5432"},
		{"all :5432 --summary", "name", ":5432", "all --port 5432 --summary | postgres (pid 900) uses port 5432"},
		{"localhost:5432", "name", "localhost:5432", "--port 5432 | postgres (pid 900) uses port 5432"},
		{"[::1]:5432", "name", "[::1]:5432", "--port 5432 | postgres (pid 900) uses port 5432"},
		{"0.0.0.0:5432", "name", "0.0.0.0:5432", "--port 5432 | postgres (pid 900) uses port 5432"},
		{"http://webbox:5432/login", "name", "http://webbox:5432/login", "--port 5432 | postgres (pid 900) uses port 5432"},
		{"example.com:5432", "name", "example.com:5432", ""},
		{"https://example.com", "name", "https://example.com", ""},
		{"localhost:3000", "name", "localhost:3000", ""}, // nothing uses it
		{":", "name", ":", ""},
		// Paths.
		{"/etc/hosts", "name", "/etc/hosts", "--file /etc/hosts | that file exists"},
		{"app.log", "name", "app.log", "--file app.log | that file exists"},
		{"/srv", "name", "/srv", "--file /srv | that folder exists"},
		{"docs", "name", "docs", ""},
		// witr down explains what has a name and isn't running.
		{"down ngnix", "name", "ngnix", "down nginx | that service isn't running"},
		{"down ordesr-db", "name", "ordesr-db", "down orders-db | container orders-db (docker, exited)"},
		{"down postgers --short", "name", "postgers", "down postgres --short | postgres (pid 900) is running"},
		{"down chekout", "name", "chekout", ""}, // the container runs
		{"down checkout", "name", "checkout", "--container checkout | container checkout (docker, running)"},
		{"down port 5432", "name", "port", "--port 5432 | postgres (pid 900) uses port 5432"},
		{"down 5432", "name", "5432", "--port 5432 | postgres (pid 900) uses port 5432"},
		{"down localhost:5432 --json", "name", "localhost:5432", "--port 5432 --json | postgres (pid 900) uses port 5432"},
		{"down 5432 --since 1h", "name", "5432", ""}, // witr itself has no --since
		{"down service nginx", "name", "service", "down nginx"},
		{"dwon certbot", "name", "dwon", "down certbot | explain what isn't running"},
		// Words that say what the next one is.
		{"port 5432 --short", "name", "port", "--port 5432 --short | postgres (pid 900) uses port 5432"},
		{"port 8", "name", "port", "--port 8"},
		{"port 5432", "name", "5432", "--port 5432 | postgres (pid 900) uses port 5432"},
		{"process ngnix", "name", "ngnix", "process nginx | 2 processes have that name"},
		{"pid 900", "name", "pid", "--pid 900 | process 900 is postgres"},
		{"container web", "name", "container", "--container web"},
		{"process nginx", "name", "process", "nginx"},
		{"port nginx", "name", "port", ""},
		// Mistyped names.
		{"ngnix --tree", "name", "ngnix", "nginx --tree | 2 processes have that name"},
		{"postgers", "name", "postgers", "postgres | postgres (pid 900) is running"},
		{"POSTGERS", "name", "POSTGERS", "postgres | postgres (pid 900) is running"},
		{"colector.py", "name", "colector.py", "collector.py | python3.12 (pid 901) is running"},
		{"chrmoe", "name", "chrmoe", "Chrome | Google Chrome Helper (pid 902) is running"},
		{"pyhton", "name", "pyhton", "python | python3.12 (pid 901) is running"},
		{"node", "name", "node", ""}, // not code
		{"wirt", "name", "wirt", ""}, // witr itself never is
		{"-- dahsed", "name", "dahsed", "-- dashed | -dashed (pid 904) is running"},
		// Running services whose process is called something else.
		{"chekcout-api", "name", "chekcout-api", "checkout-api | python3.12 (pid 901) runs as that service"},
		{"chekcout-api.service -s", "name", "chekcout-api.service", "checkout-api -s | python3.12 (pid 901) runs as that service"},
		{"com.example.taks", "name", "com.example.taks", "com.example.tasks | 2 processes run as that service"},
		{"com.example.tasks", "pid", "com.example.tasks", "com.example.tasks | 2 processes run as that service"},
		{"--port checkout-api", "port", "checkout-api", "checkout-api | python3.12 (pid 901) runs as that service"},
		{"--exact chekcout-api", "name", "chekcout-api", "--exact checkout-api | python3.12 (pid 901) runs as that service"},
		{"laet", "name", "laet", "late | process 7777 runs as that service"}, // started since the list was made
		{"checkout", "name", "checkout", "--container checkout | container checkout (docker, running)"},
		{"old", "name", "old", "--container old | container old (podman, exited)"},
		// Services that aren't running, and stopped containers.
		{"ordres", "name", "ordres", "orders | that service isn't running"},
		{"ordres.service --json", "name", "ordres.service", "orders --json | that service isn't running"},
		{"order-db", "name", "order-db", "--container orders-db | container orders-db (docker, exited)"},
		{"orders-db", "name", "orders-db", "--container orders-db | container orders-db (docker, exited)"}, // not orders-dc
		{"--container order-db", "container", "order-db", "--container orders-db | container orders-db (docker, exited)"},
		{"checkuot -s", "name", "checkuot", "--container checkout -s | container checkout (docker, running)"},
		{"--pid orders", "pid", "orders", "orders | that service isn't running"},
		{"--port orders", "port", "orders", "orders | that service isn't running"},
		{"biling", "name", "biling", "billing | that service isn't running"}, // the container has the same name
		{"ngnix", "name", "ngnix", "nginx | 2 processes have that name"},     // that runs, so its idle namesake isn't said twice
		{"ngniy", "name", "ngniy", "nginy | that service isn't running"},     // closer than nginx
		// Not for what only explains what runs.
		{"ordres --tree", "name", "ordres", ""},
		{"all ordres", "name", "ordres", ""},
		{"all old", "name", "old", ""},
		{"--pid orders --warnings", "pid", "orders", ""},
		{"all checkuot", "name", "checkuot", "all --container checkout | container checkout (docker, running)"},
		// The names of commands.
		{"al", "name", "al", "all | explain every running process"},
		{"ALL --json", "name", "ALL", "all --json | explain every running process"},
		{"ps", "name", "ps", "all | explain every running process"},
		{"nginx al", "name", "al", ""},
		{"-i al", "name", "al", ""}, // witr all has no -i
		{"-sp 900 al", "name", "al", "all -sp 900 | explain every running process"},
		// A command that isn't the first word stays the command.
		{"--pid ngnix all --short", "name", "x", ""},
		{"--pid nginx,900 all --short", "pid", "nginx", "all --pid 900 nginx --short | 2 processes have that name"},
		{"--summary -- all :5432", "name", ":5432", "all --summary --port 5432 | postgres (pid 900) uses port 5432"},
		{"--pid nginx all --summary", "pid", "nginx", "all nginx --summary | 2 processes have that name"},
		{"--port :5432 all --user root", "port", ":5432", "all --port 5432 --user root | postgres (pid 900) uses port 5432"},
		// Values of the wrong kind.
		{"--port http", "port", "http", "--port 80 | http is port 80"},
		{"--port=:5432", "port", ":5432", "--port 5432 | postgres (pid 900) uses port 5432"},
		{"--port postgres", "port", "postgres", "postgres | process 900 has that name"},
		{"-o nginx", "port", "nginx", "--port 99 | nginx is port 99\nnginx | 2 processes have that name"},
		{"--port 900", "port", "900", ""},
		{"--port 99999", "port", "99999", ""},
		{"--pid nginx --json", "pid", "nginx", "nginx --json | 2 processes have that name"},
		{"--pid 5432", "pid", "5432", "--port 5432 | postgres (pid 900) uses port 5432"},
		{"all --pid nginx --short", "pid", "nginx", "all nginx --short | 2 processes have that name"},
		{"--container chekout", "container", "chekout", "--container checkout | container checkout (docker, running)"},
		{"--container nginx", "container", "nginx", "nginx | 2 processes have that name"},
		{"--pid 1,nginx", "pid", "nginx", "--pid 1 nginx | 2 processes have that name"},
		// Options stay, however they are written.
		{"all -pnginx --short --user root", "pid", "nginx", "all nginx --short --user root | 2 processes have that name"},
		{"all --pid 1,nginx,900 --short --user root", "pid", "nginx", "all --pid 1,900 nginx --short --user root | 2 processes have that name"},
		{"all --pid=1,nginx -s", "pid", "nginx", "all --pid 1 nginx -s | 2 processes have that name"},
		{"all -u root,admin ngnix", "name", "ngnix", "all -u root,admin nginx | 2 processes have that name"},
		{"-pnginx --json", "pid", "nginx", "nginx --json | 2 processes have that name"},
		{"-p=nginx --json", "pid", "nginx", "nginx --json | 2 processes have that name"},
		{"-so postgres --json", "port", "postgres", "-s postgres --json | process 900 has that name"},
		{"-sopostgres", "port", "postgres", "-s postgres | process 900 has that name"},
		{"-st ngnix", "name", "ngnix", "-st nginx | 2 processes have that name"},
		{"--short -- :5432", "name", ":5432", "--short --port 5432 | postgres (pid 900) uses port 5432"},
		{"--short -- :5432 nginx", "name", ":5432", "--short --port 5432 -- nginx | postgres (pid 900) uses port 5432"},
		{"--port nginx -- -dashed", "port", "nginx", "--port 99 -- -dashed | nginx is port 99\nnginx -- -dashed | 2 processes have that name"},
		{"all all --pid postgres", "pid", "postgres", "all all postgres | process 900 has that name"},
		{"all --pid 1,ngnix --since", "name", "ngnix", "all nginx | 2 processes have that name"}, // --since has no value
		// Whole names only.
		{"-x ngnix", "name", "ngnix", "-x nginx | 2 processes have that name"},
		{"-x chrmoe", "name", "chrmoe", ""},
		{"-sx pyhton", "name", "pyhton", ""},
		{"-x pyhton3.12", "name", "pyhton3.12", "-x python3.12 | python3.12 (pid 901) is running"},
		{"-x --pid python", "pid", "python", ""},
		{"--exact --pid postgres", "pid", "postgres", "--exact postgres | process 900 has that name"},
		{"--exact=F --pid python", "pid", "python", "--exact=F python | process 901 has that name"},
		{"-xs=false --pid python", "pid", "python", ""}, // only -s is off
		{"-sx=false --pid python", "pid", "python", "-sx=false python | process 901 has that name"},
		{"--exact --exact=0 --pid python", "pid", "python", "--exact --exact=0 python | process 901 has that name"},
		{"--exact=false --pid python", "pid", "python", "--exact=false python | process 901 has that name"},
		// Words of names, and names that are commands.
		{"fnid", "name", "fnid", "Find | 2 processes have that word in their name"},
		{"widegt", "name", "widegt", "Widget | FindMyWidget (pid 906) is running"},
		{"hlep --short", "name", "hlep", "--short -- help | help (pid 905) is running"},
		{"--pid help", "pid", "help", "-- help | process 905 has that name"},
		{"process help", "name", "process", "-- help"},
		{"all hlep", "name", "hlep", "all help | 2 processes match that name"},
		// One dash for two.
		{"-port 80", "pid", "ort", "--port 80"},
		{"all -port 80", "pid", "ort", "all --port 80"},
		{"-file /x", "file", "ile", "--file /x"},
		{"-pabc", "pid", "abc", ""},
		{"--pid ort", "pid", "ort", ""},
	} {
		got := told(Failed(line(tc.line), model.Target{Type: model.TargetType(tc.typ), Value: tc.value}, machine()))
		if got != tc.want {
			t.Errorf("witr %s: %s %q\n got: %s\nwant: %s", tc.line, tc.typ, tc.value, got, tc.want)
		}
	}
}

// On macOS a job goes by the last part of its label, which no process has here.
func TestFailedJob(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("launchd's labels")
	}
	for cmdline, want := range map[string]string{
		"taks":           "tasks | 2 processes run as that service",
		"--exact taks":   "--exact tasks | 2 processes run as that service",
		"--port tasks":   "tasks | 2 processes run as that service",
		"--port example": "",
	} {
		l := line(cmdline)
		typ := model.TargetName
		if strings.HasPrefix(cmdline, "--port") {
			typ = model.TargetPort
		}
		if got := told(Failed(l, model.Target{Type: typ, Value: l.Args[len(l.Args)-1]}, machine())); got != want {
			t.Errorf("witr %s: %q, want %q", cmdline, got, want)
		}
	}
}

// A list may have spaces after its commas.
func TestFailedInAList(t *testing.T) {
	t.Parallel()
	l := line("all --pid x --short")
	l.Args[2] = "900, nginx"
	want := "all --pid 900 nginx --short | 2 processes have that name"
	if got := told(Failed(l, model.Target{Type: model.TargetPID, Value: "nginx"}, machine())); got != want {
		t.Errorf("witr %q\n got: %s\nwant: %s", l.Args, got, want)
	}
}

// With several targets each has its own answer, so its suggestion is about
// that target alone.
func TestFailedAmongSeveral(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ line, typ, value, want string }{
		{"postgres --json ngnix --pid 1", "name", "ngnix", "--json nginx | 2 processes have that name"},
		{"ngnix postgers -s", "name", "postgers", "-s postgres | postgres (pid 900) is running"},
		{"postgres 5432", "name", "5432", "--port 5432 | postgres (pid 900) uses port 5432"},
		{"port 5432", "name", "port", "--port 5432 | postgres (pid 900) uses port 5432"},
		{"nginx --pid postgres", "pid", "postgres", "postgres | process 900 has that name"},
		{"nginx -- -dahsed", "name", "-dahsed", "-- dashed | -dashed (pid 904) is running"},
		{"-sx ngnix postgres", "name", "ngnix", "-sx nginx | 2 processes have that name"},
		{"-sp 1 ngnix", "name", "ngnix", "-s nginx | 2 processes have that name"},
		{"--json -- :5432 nginx", "name", ":5432", "--json --port 5432 | postgres (pid 900) uses port 5432"},
		// A command comes first, and takes the others with it.
		{"nginx al --short", "name", "al", ""},
		{"al nginx --short", "name", "al", "all nginx --short | explain every running process"},
		// A name that would come first and is also a command's goes after --.
		{"pid 900 all", "name", "pid", "--pid 900 -- all | process 900 is postgres"},
		{"port 5432 help -s", "name", "5432", "--port 5432 -s -- help | postgres (pid 900) uses port 5432"},
		{"-sp 1 al", "name", "al", "all -sp 1 | explain every running process"},
		{"pid 900 -xo help", "name", "pid", "--pid 900 -x -o help | process 900 is postgres"},
		{"process help -s all", "name", "process", "-s -- all help"},
		{"-- all nginxx", "name", "nginxx", "nginx | 2 processes have that name"},
	} {
		l := line(tc.line)
		l.Several = true
		got := told(Failed(l, model.Target{Type: model.TargetType(tc.typ), Value: tc.value}, machine()))
		if got != tc.want {
			t.Errorf("witr %s: %s %q\n got: %s\nwant: %s", tc.line, tc.typ, tc.value, got, tc.want)
		}
	}
}

func TestUnclear(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ line, value, want string }{
		{"5432", "5432", "--port 5432 | postgres (pid 900) uses port 5432"},
		{"port 80", "port", "--port 80"},
		{"port 80", "80", "--port 80"},
		{"postgres", "postgres", ""},
		{"ngnix", "ngnix", ""},
	} {
		if got := told(Unclear(line(tc.line), model.Target{Type: model.TargetName, Value: tc.value}, machine())); got != tc.want {
			t.Errorf("witr %s: %q\n got: %s\nwant: %s", tc.line, tc.value, got, tc.want)
		}
	}
	// What only an argument has is a port or a PID, or nothing.
	for _, tc := range []struct{ line, value, want string }{
		{"5432", "5432", "--port 5432 | postgres (pid 900) uses port 5432"},
		{"pid 1", "pid", "--pid 1 | process 1 is systemd"},
		{"pid 1", "1", "--pid 1 | process 1 is systemd"},
		{"file /etc/hosts", "file", "--file /etc/hosts"},
		{"service nginx", "service", ""},
		{"process", "process", ""},
		{"77", "77", ""},
	} {
		if got := told(NotAName(line(tc.line), model.Target{Type: model.TargetName, Value: tc.value}, machine())); got != tc.want {
			t.Errorf("an argument of witr %s: %q\n got: %s\nwant: %s", tc.line, tc.value, got, tc.want)
		}
	}
}

func TestBadFlag(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ line, flag, want string }{
		{"--prot 80 --json", "prot", "--port 80 --json"},
		{"--prt=80", "prt", "--port=80"},
		{"--PID 1", "PID", "--pid 1"},
		// A port and a PID are numbers.
		{"all --sort memory", "sort", "all --short memory"},
		{"--prt nginx", "prt", ""},
		{"--prt=http", "prt", ""},
		{"--prt 80,443", "prt", "--port 80,443"},
		{"--prt 80,http", "prt", ""},
		{"--prt 99999", "prt", ""},
		{"--pdi 1,", "pdi", ""},
		{"--pod web", "pod", ""},
		{"--prt", "prt", "--port"},
		{"--prt --json", "prt", "--port --json"},
		{"--verbos --pid 1", "verbos", "--verbose --pid 1"},
		{"--inter", "inter", "--interactive"},
		{"--bogus", "bogus", ""},
		{"-z", "z", ""},
		// A flag of the other command.
		{"--summary", "summary", "all --summary"},
		{"nginx --user root", "user", "all nginx --user root"},
		{"-u root", "u", "all -u root"},
		{"al --summary", "summary", "all --summary"},
		{"-sp 5432 ALL --since 1h", "since", "all -sp 5432 --since 1h"},
		{"--pid 1 all --interactive", "interactive", "--pid 1 --interactive"},
		{"all help --interactive", "interactive", "--interactive -- help"},
		{"nginx --summry", "summry", "all nginx --summary"},
		{"--lisening --user=root", "lisening", "all --listening --user=root"},
		{"-i --summary", "summary", ""}, // witr all has no -i
		{"all --interactive", "interactive", "--interactive"},
		{"all nginx --interactve", "interactve", "nginx --interactive"},
		{"all --summary --interactive", "interactive", ""},
		// A command as a flag, and flags for what needs none.
		{"--all --json", "all", "all --json | explain every running process"},
		{"--name nginx", "name", "nginx"},
		{"-n nginx --json", "n", "nginx --json"},
		{"-n all", "n", "-- all"},
		{"--name help --json", "name", "--json -- help"},
		{"--process", "process", ""},
		{"-json --pid 1", "j", "--json --pid 1"},
		{"--json -- -json", "j", ""},
		// The commands that aren't about what runs leave only for what says
		// which process is meant.
		{"down --pid 5 --short", "pid", "--pid 5 --short"},
		{"down --prot 80", "prot", "--port 80"},
		{"down --shrt", "shrt", "down --short"},
		{"down --summary", "summary", ""},
		{"down --tree", "tree", ""},
		{"down --name nginx", "name", "down nginx"},
		{"skill --json", "json", ""},
		{"mcp --port 80", "port", "--port 80"},
		{"--exact mcp", "exact", "--exact -- mcp | a process called mcp"},
		{"skill -x", "x", "-x -- skill | a process called skill"},
		{"nginx --since 1h", "since", "all nginx --since 1h"},
		{"dwon --since 1h", "since", "down --since 1h"},
		{"dwon nginx --since 1h", "since", "down nginx --since 1h"},
	} {
		if got := told(BadFlag(line(tc.line), tc.flag)); got != tc.want {
			t.Errorf("witr %s\n got: %s\nwant: %s", tc.line, got, tc.want)
		}
	}
}

func TestValue(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ given, want string }{{"systmd", "systemd"}, {"SHEL", "shell"}, {"magic", ""}, {"docker", ""}, {"bcd", ""}} {
		if got := Value(tc.given, []string{"systemd", "shell", "launchd", "abcd", "bcde", "shell"}, target.Near); got != tc.want {
			t.Errorf("Value(%q) = %q, want %q", tc.given, got, tc.want)
		}
	}
}
