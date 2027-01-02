package proc

import (
	"strings"
	"testing"
)

func TestScriptArg(t *testing.T) {
	for _, tc := range []struct {
		cmdline, want string
		module        bool
	}{
		{"python3 /usr/bin/supervisord -n", "/usr/bin/supervisord", false},
		{"python3 -u /usr/bin/supervisord -n", "/usr/bin/supervisord", false},
		{"python3 -W ignore /usr/bin/supervisord -n", "/usr/bin/supervisord", false},
		{"python3 -uW ignore /usr/bin/supervisord -n", "/usr/bin/supervisord", false},
		{"python3 -uX utf8 /usr/bin/supervisord", "/usr/bin/supervisord", false},
		{"python3 -Q old /srv/app.py", "/srv/app.py", false},
		{"python3 -uQ old /srv/app.py", "/srv/app.py", false},
		{"python3 -Wignore -X utf8 /usr/bin/supervisord", "/usr/bin/supervisord", false},
		{"python3 -W ignore -m supervisor.supervisord -n", "supervisor.supervisord", true},
		{"python3 -- -script.py", "-script.py", false},
		{"python3 -- -m foo.py", "-m", false},
		{"python3 -- -", "", false},
		{"node -r dotenv/config --enable-source-maps /srv/app.js", "/srv/app.js", false},
		{"node --require=dotenv/config /srv/app.js", "/srv/app.js", false},
		{"nodejs --env-file .env /srv/app.js", "/srv/app.js", false},
		{"node -e console.log(1) /srv/app.js", "", false},
		{"node -p 1+1 /srv/app.js", "", false},
		{"node --eval console.log(1) /srv/app.js", "", false},
		{"node --print=1+1 /srv/app.js", "", false},
		{"ruby -I lib -r bundler/setup /usr/bin/god", "/usr/bin/god", false},
		{"ruby -wI lib /usr/bin/god", "/usr/bin/god", false},
		{"ruby -rdate /usr/bin/god", "/usr/bin/god", false},
		{"ruby -e puts(1) /usr/bin/god", "", false},
		{"ruby -we puts(1)", "", false},
		{"perl -I /opt/lib -W /opt/run.pl", "/opt/run.pl", false}, // its -W takes no value
		{"perl -wI /opt/lib /opt/run.pl", "/opt/run.pl", false},
		{"perl -MStorable /opt/run.pl", "/opt/run.pl", false},
		{"perl -e sleep(60) /opt/run.pl", "", false},
		{"perl -pe s/a/b/ /opt/run.pl", "", false},
		{"perl -E say(1)", "", false},
		{"sh -m /opt/run.sh", "/opt/run.sh", false}, // job control, not a module
		{"sh -- -run.sh", "-run.sh", false},
		{"python3 -mhttp.server 8000", "http.server", true},
		{"python3 -um http.server", "http.server", true},
		{"python3 -Wm /srv/app.py", "/srv/app.py", false}, // -W's value
		{"python3 -Bc print() /srv/app.py", "", false},
		{"python3 - /srv/app.py", "", false}, // the program comes from standard input
		{"node - /srv/app.js", "", false},
		{"python3", "", false},
		{"python3 -m", "", false},
		{"python3 -Im", "", false},
		{"python3 -W", "", false},
		{"python3 -W ignore", "", false},
	} {
		words := strings.Fields(tc.cmdline)
		got, module, ok := ScriptArg(words[0], words[1:])
		if ok != (tc.want != "") || got != tc.want || ok && module != tc.module {
			t.Errorf("ScriptArg(%q) = %q (module %v), want %q (module %v)", tc.cmdline, got, module, tc.want, tc.module)
		}
	}
}

func TestCommandProgram(t *testing.T) {
	for cmd, want := range map[string]string{
		"/usr/sbin/inetd -wW -C 60":                               "inetd",
		"/usr/bin/python3 /usr/bin/supervisord -n -c /etc/s.conf": "supervisord",
		"python3 -u /usr/local/bin/circusd circus.ini":            "circusd",
		"python3 -W ignore /usr/bin/supervisord -n":               "supervisord",
		"python3 -uW ignore /usr/bin/supervisord -n":              "supervisord",
		"ruby -e 'sleep 60'":                                      "ruby",
		"perl -E 'say 1'":                                         "perl",
		"/usr/sbin/nginx -g daemon off;":                          "nginx",
		"python3":                                                 "python3",
		"python3 -m supervisor.supervisord -n":                    "supervisord",
		"python3 -msupervisor.supervisord -n":                     "supervisord",
		"/opt/homebrew/Frameworks/Python.framework/Versions/3.14/Resources/Python.app/Contents/MacOS/Python /opt/homebrew/bin/supervisord -n": "supervisord",
		"": "",
	} {
		if got := CommandProgram(cmd); got != want {
			t.Errorf("CommandProgram(%q) = %q, want %q", cmd, got, want)
		}
	}
}

func TestRunsAnything(t *testing.T) {
	for program, want := range map[string]bool{
		"/usr/local/bin/python3.11": true, "node": true, "NODE.EXE": true, `C:\Program Files\nodejs\node.exe`: true, "Python": true, "java": true, "sh": true, "beam.smp": true,
		"mksh": true, "/usr/bin/nu": true, "nu.exe": true, "elvish": true, "xonsh": true, "pwsh": true, "xonsh --no-rc": true, "xonsh /home/u/a.xsh": true,
		"nginx": false, "nunc": false, "nodemon": false, "/usr/sbin/shutdown": false, "python-app": false, "": false, "xonshify": false, "node exporter": false,
	} {
		if got := RunsAnything(program); got != want {
			t.Errorf("RunsAnything(%q) = %v, want %v", program, got, want)
		}
	}
}
