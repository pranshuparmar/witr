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
		{"python3 -Wignore -X utf8 /usr/bin/supervisord", "/usr/bin/supervisord", false},
		{"python3 -W ignore -m supervisor.supervisord -n", "supervisor.supervisord", true},
		{"node -r dotenv/config --enable-source-maps /srv/app.js", "/srv/app.js", false},
		{"node --require=dotenv/config /srv/app.js", "/srv/app.js", false},
		{"nodejs --env-file .env /srv/app.js", "/srv/app.js", false},
		{"ruby -I lib -r bundler/setup /usr/bin/god", "/usr/bin/god", false},
		{"perl -I /opt/lib -W /opt/run.pl", "/opt/run.pl", false}, // its -W takes no value
		{"sh -m /opt/run.sh", "/opt/run.sh", false},               // job control, not a module
		{"python3", "", false},
		{"python3 -m", "", false},
		{"python3 -W", "", false},
		{"python3 -W ignore", "", false},
	} {
		words := strings.Fields(tc.cmdline)
		i, module, ok := ScriptArg(words[0], words[1:])
		got := ""
		if ok {
			got = words[1+i]
		}
		if got != tc.want || ok && module != tc.module {
			t.Errorf("ScriptArg(%q) = %q (module %v), want %q (module %v)", tc.cmdline, got, module, tc.want, tc.module)
		}
	}
}
