//go:build fixtures

package main

import (
	"encoding/json"
	"path"
	"slices"
	"strconv"
	"strings"

	"github.com/pranshuparmar/witr/internal/app"
	"github.com/pranshuparmar/witr/internal/hint"
	"github.com/pranshuparmar/witr/internal/output"
	"github.com/pranshuparmar/witr/internal/target"
	"github.com/pranshuparmar/witr/pkg/model"
)

// lineOf is the command line after "witr".
func lineOf(args string) hint.Line {
	l := hint.Line{Args: strings.Fields(args), Commands: app.HintCommands(app.Root())}
	if cmd, _, err := app.Root().Find(l.Args); err == nil && cmd != app.Root() {
		l.Command = cmd.Name()
	}
	return l
}

// servicePorts is what an Ubuntu machine's /etc/services says of a few names,
// whatever the machine that makes the fixtures has there.
var servicePorts = map[string]int{"ftp": 21, "ssh": 22, "telnet": 23, "smtp": 25, "domain": 53, "http": 80, "https": 443, "mysql": 3306, "postgresql": 5432, "postgres": 5432}

// hintSystem is what app.hintSystem asks a real machine.
func (m *machine) hintSystem() hint.System {
	return hint.System{
		Processes: func() ([]target.Candidate, map[int]bool) {
			var out []target.Candidate
			for _, p := range m.w.Processes {
				out = append(out, target.Candidate{PID: p.PID, Names: []string{p.Command}, Cmdline: p.Cmdline})
			}
			skip, _ := m.callerChain()
			return out, skip
		},
		Services: func(alike func(string) bool) []target.Service {
			var out []target.Service
			for _, p := range m.w.Processes {
				if p.Source == nil || p.Source.Type != "systemd" {
					continue
				}
				name, ok := strings.CutSuffix(p.Source.Name, ".service")
				if ok && alike(name) && !slices.ContainsFunc(out, func(s target.Service) bool { return s.Name == name }) {
					out = append(out, target.Service{Name: name, PIDs: []int{m.unitMainPID(name)}})
				}
			}
			return out
		},
		Idle: func(alike func(string) bool) []string {
			var out []string
			for _, e := range m.w.Endings {
				if name := strings.TrimSuffix(e.Name, ".service"); e.Type == model.SourceSystemd && alike(name) {
					out = append(out, name)
				}
			}
			return out
		},
		PortUse: func(port int) string {
			if pids, err := m.resolvePort(port); err == nil {
				return m.byPID[pids[0]].Command + " (pid " + strconv.Itoa(pids[0]) + ") uses port " + strconv.Itoa(port)
			}
			if c := m.containerByPort(port); c != nil {
				return "container " + c.Name + " (" + c.Runtime + ") publishes port " + strconv.Itoa(port)
			}
			return ""
		},
		Containers: func() []hint.Container {
			var out []hint.Container
			for _, c := range m.w.Containers {
				out = append(out, hint.Container{Name: c.Name, Runtime: c.Runtime, State: c.State})
			}
			for _, e := range m.w.Endings {
				if c := e.Container; c != nil {
					state, _, _ := strings.Cut(c.Status, " ")
					out = append(out, hint.Container{Name: e.Name, Runtime: c.Runtime, State: state, Down: true})
				}
			}
			return out
		},
		PathKind: m.pathKind,
		PortOf:   func(service string) int { return servicePorts[service] },
		IsHere: func(host string) bool {
			short, _, _ := strings.Cut(m.w.Hostname, ".")
			return slices.Contains([]string{"localhost", "127.0.0.1", "::1", strings.ToLower(m.w.Hostname), strings.ToLower(short)}, strings.ToLower(host))
		},
	}
}

func (m *machine) pathKind(p string) string {
	abs := path.Clean(p)
	if !path.IsAbs(abs) {
		abs = path.Join(m.cwd, abs)
	}
	for _, folder := range []string{abs, abs + "/"} {
		if _, ok := m.w.FS[folder]; ok {
			return "folder"
		}
	}
	dir, base := path.Split(abs)
	for _, d := range []string{dir, strings.TrimSuffix(dir, "/")} {
		if slices.Contains(m.w.FS[d], base+"/") {
			return "folder"
		}
	}
	if _, err := m.resolveFile(abs); err == nil || m.fileExists(abs) {
		return "file"
	}
	return ""
}

// hints are command lines that name nothing, or too much, with what witr says
// they may have been meant as, for the playground's copy of internal/hint.
func hints(machines map[string]*machine) []byte {
	type golden struct {
		World string   `json:"world"`
		Line  string   `json:"line"`
		Want  []string `json:"want"`
	}
	var out []golden
	for _, c := range []struct {
		world, line string
		targets     []model.Target // the ones that fail, or fit several programs
	}{
		{"webbox", "ngnix", []model.Target{named("ngnix")}},
		{"webbox", "ngnix --short", []model.Target{named("ngnix")}},
		{"webbox", "all ngnix --summary", []model.Target{named("ngnix")}},
		{"webbox", "all psotgers rysnc --short", []model.Target{named("psotgers"), named("rysnc")}},
		{"webbox", "ngnix postgers --short", []model.Target{named("ngnix"), named("postgers")}},
		{"webbox", "pyhton3", []model.Target{named("pyhton3")}},
		{"webbox", "unatended-upgrade", []model.Target{named("unatended-upgrade")}},
		{"webbox", "nothing-like-it", []model.Target{named("nothing-like-it")}},
		{"webbox", "5432", []model.Target{named("5432")}},
		{"webbox", "8081", []model.Target{named("8081")}},
		{"webbox", ":5432 --tree", []model.Target{named(":5432")}},
		{"webbox", "localhost:5432", []model.Target{named("localhost:5432")}},
		{"webbox", "http://localhost:5432/", []model.Target{named("http://localhost:5432/")}},
		{"webbox", "http://webbox", []model.Target{named("http://webbox")}},
		{"webbox", "http://example.com:5432", []model.Target{named("http://example.com:5432")}},
		{"webbox", "14233", []model.Target{named("14233")}},
		{"webbox", "port 5432", []model.Target{named("port"), named("5432")}},
		{"webbox", "pid 14233 --short", []model.Target{named("pid"), named("14233")}},
		{"webbox", "process ngnix", []model.Target{named("process"), named("ngnix")}},
		{"webbox", "/var/lib/dpkg/lock", []model.Target{named("/var/lib/dpkg/lock")}},
		{"webbox", "/var/lib", []model.Target{named("/var/lib")}},
		{"webbox", "expense-manager-cache-1", []model.Target{named("expense-manager-cache-1")}},
		{"webbox", "--container expense-manager-cahce-1", []model.Target{cont("expense-manager-cahce-1")}},
		{"webbox", "--container ngnix", []model.Target{cont("ngnix")}},
		{"webbox", "--container cron", []model.Target{cont("cron")}},
		{"webbox", "--port ssh", []model.Target{port("ssh")}},
		{"webbox", "--port http", []model.Target{port("http")}},
		{"webbox", "--port :5432 --short", []model.Target{port(":5432")}},
		{"webbox", "all --port :5432 --short", []model.Target{port(":5432")}},
		{"webbox", "--port 1", []model.Target{port("1")}},
		{"webbox", "--pid nginx", []model.Target{pid("nginx")}},
		{"webbox", "--pid 5432", []model.Target{pid("5432")}},
		{"webbox", "all --pid sshd --tree", []model.Target{pid("sshd")}},
		{"webbox", "-port 5432", []model.Target{pid("ort"), named("5432")}},
		{"webbox", "-file /var/lib/dpkg/lock", []model.Target{file("ile"), named("/var/lib/dpkg/lock")}},
		{"webbox", "al", []model.Target{named("al")}},
		{"webbox", "-- ngnix", []model.Target{named("ngnix")}},
		{"webbox", "-i --port :5432", []model.Target{port(":5432")}},
		{"webbox", "-i nginx --port :5432", []model.Target{port(":5432")}},
		{"webbox", "all -pnginx --short --user root", []model.Target{pid("nginx")}},
		{"webbox", "all --pid 1,nginx --short --user root", []model.Target{pid("nginx")}},
		{"webbox", "-so postgres --tree", []model.Target{port("postgres")}},
		{"webbox", "--short -- :5432", []model.Target{named(":5432")}},
		{"webbox", "-sx ngnix", []model.Target{named("ngnix")}},
		{"webbox", "-x --pid python", []model.Target{pid("python")}},
		{"webbox", "nginx al --short", []model.Target{named("nginx"), named("al")}},
		{"webbox", "al nginx --short", []model.Target{named("al"), named("nginx")}},
		{"webbox", "-sp 1 al", []model.Target{named("al")}},
		{"webbox", "pid 14233 all", []model.Target{named("pid"), named("14233")}},
		{"webbox", "pid 14233 -xo help", []model.Target{named("pid"), named("14233")}},
		{"webbox", "--pid 1,nginx all --short", []model.Target{pid("nginx")}},
		{"webbox", "--port ssh all --user root", []model.Target{port("ssh")}},
		{"webbox", "all systmed", []model.Target{named("systmed")}},
		{"webbox", "all systmed --exact", []model.Target{named("systmed")}},
		{"webbox", "-xs=false --pid python", []model.Target{pid("python")}},
		{"webbox", "process help", []model.Target{named("process"), named("help")}},
		{"webbox", "unatended", []model.Target{named("unatended")}},
		// What ended under that name answers it, and only another way to read
		// the words follows.
		{"webbox", "certbot", []model.Target{named("certbot")}},
		{"webbox", "process certbot", []model.Target{named("process"), named("certbot")}},
		{"webbox", "1", []model.Target{named("1")}},
		{"webbox", "1 --short", []model.Target{named("1")}},
		// What isn't running, misspelt.
		{"webbox", "cerbtot", []model.Target{named("cerbtot")}},
		{"webbox", "certbt.service --verbose", []model.Target{named("certbt.service")}},
		{"webbox", "--pid certbot", []model.Target{pid("certbot")}},
		{"webbox", "--pid certbot --tree", []model.Target{pid("certbot")}},
		{"webbox", "all cerbtot", []model.Target{named("cerbtot")}},
		{"webbox", "expense-manager-wroker-1", []model.Target{named("expense-manager-wroker-1")}},
		{"webbox", "--container expense-manager-wroker-1", []model.Target{cont("expense-manager-wroker-1")}},
		{"webbox", "all --container expense-manager-wroker-1", []model.Target{cont("expense-manager-wroker-1")}},
		{"webbox", "expense-manager-cahce-1 -s", []model.Target{named("expense-manager-cahce-1")}},
		// The commands that take no names.
		{"webbox", "dwon", []model.Target{named("dwon")}},
		{"webbox", "dwon --short", []model.Target{named("dwon")}},
		{"webbox", "dwon --tree", []model.Target{named("dwon")}},
		{"webbox", "skil", []model.Target{named("skil")}},
		{"webbox", "skil nginx --short", []model.Target{named("skil"), named("nginx")}},
		{"webbox", "kill", []model.Target{named("kill")}},
		{"webbox", "mpc", []model.Target{named("mpc")}},
		// Services whose process is called something else.
		{"webbox", "postgresql@16-mian", []model.Target{named("postgresql@16-mian")}},
		{"webbox", "postgresql@16-mian.service --short", []model.Target{named("postgresql@16-mian.service")}},
		{"webbox", "pm2-depoly --exact", []model.Target{named("pm2-depoly")}},
		{"webbox", "all dokcer", []model.Target{named("dokcer")}},
		{"webbox", "conatinerd", []model.Target{named("conatinerd")}},
		{"webbox", "--container pm2-deploy", []model.Target{cont("pm2-deploy")}},
		{"webbox", "--pid postgresql@16-main all", []model.Target{pid("postgresql@16-main")}},
		{"webbox", "-ngnix", []model.Target{}},
		{"webbox", "-- -ngnix", []model.Target{named("-ngnix")}},
		// Two names that were meant as one option, in witr all too.
		{"webbox", "all port 5432", []model.Target{named("port"), named("5432")}},
		// Names that something only has as an argument.
		{"webbox", "5000", []model.Target{named("5000")}},
		{"webbox", "5000 --tree", []model.Target{named("5000")}},
		{"webbox", "port 5000", []model.Target{named("port"), named("5000")}},
		{"webbox", "5000 8000 --verbose", []model.Target{named("5000"), named("8000")}},
		{"webbox", "0", []model.Target{named("0")}},
		{"devbox", "gnome-terminal-sevrer", []model.Target{named("gnome-terminal-sevrer")}},
		{"devbox", "ndoe", []model.Target{named("ndoe")}},
		{"devbox", "3560", []model.Target{named("3560")}},
		{"devbox", "shop-web-1", []model.Target{named("shop-web-1")}},
		{"devbox", "5173 --short", []model.Target{named("5173")}},
		{"devbox", "projects", []model.Target{named("projects")}},
		{"devbox", "videos/out.mp4", []model.Target{named("videos/out.mp4")}},
	} {
		m := machines[c.world]
		l := lineOf(c.line)
		l.Several = len(c.targets) > 1 && l.Command == ""
		want := []string{}
		given := map[string]bool{} // text has a suggestion once
		for _, t := range c.targets {
			found := slices.DeleteFunc(m.hintsFor(l, t), func(h model.Suggestion) bool {
				line := strings.Join(h.Args, "\x00")
				seen := given[line]
				given[line] = true
				return seen
			})
			if len(found) > 0 {
				indent := ""
				if l.Command == "all" && target.Validate(t) == nil {
					indent = "    "
				}
				want = append(want, output.DidYouMean(found, indent))
			}
		}
		out = append(out, golden{c.world, "witr " + c.line, want})
	}
	b, err := json.MarshalIndent(out, "", " ")
	if err != nil {
		panic(err)
	}
	return append(b, '\n')
}

// hintsFor is what witr suggests for t: when nothing answers it, or several
// programs do.
func (m *machine) hintsFor(l hint.Line, t model.Target) []model.Suggestion {
	if target.Validate(t) != nil || t.Type == model.TargetFile || t.Type == model.TargetContainer {
		return hint.Failed(l, t, m.hintSystem())
	}
	if t.Type == model.TargetName {
		answers := target.Answers(m.findName(strings.TrimSpace(t.Value)))
		if l.Command == "all" && len(m.findName(t.Value)) > 0 {
			return nil
		}
		if len(answers) == 0 {
			// As app.explainEnding: what ended under that very name answers it.
			about := func(flags ...string) bool {
				return slices.ContainsFunc(l.Args, func(a string) bool { return slices.Contains(flags, a) })
			}
			if ended, named := m.find(t, about("--exact", "-x")); l.Command == "" && len(ended) > 0 && !about("--tree", "--env", "--warnings") {
				if about("--short") {
					return nil
				}
				if named {
					return hint.Unclear(l, t, m.hintSystem())
				}
			}
			return hint.Failed(l, t, m.hintSystem())
		}
		best, _ := target.Closest(target.GroupFound(answers, t.Value, m.processList(), func(pid int) string { return m.byPID[pid].Cmdline }))
		if len(best) > 1 {
			return hint.Unclear(l, t, m.hintSystem())
		}
		view := slices.ContainsFunc(l.Args, func(a string) bool { return slices.Contains([]string{"--env", "--short", "--tree", "--warnings"}, a) })
		if best[0].Fit == target.Argument && !view {
			return hint.NotAName(l, t, m.hintSystem())
		}
		return nil
	}
	if t.Type == model.TargetPID {
		if n, _ := strconv.Atoi(t.Value); m.byPID[n].PID != 0 {
			return nil
		}
		return hint.Failed(l, t, m.hintSystem())
	}
	if _, err := m.resolve(t, false); err != nil {
		return hint.Failed(l, t, m.hintSystem())
	}
	return nil
}
