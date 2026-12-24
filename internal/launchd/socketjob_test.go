//go:build darwin

package launchd

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
)

// `launchctl print gui/501/<label>` on macOS 27 for a socket-activated agent
// that hasn't started yet.
const sampleSocketPrint = `gui/501/com.example.echo = {
	active count = 0
	path = /Users/someone/Library/LaunchAgents/com.example.echo.plist
	type = LaunchAgent
	state = not running

	program = /usr/local/bin/echo-server
	arguments = {
		/usr/local/bin/echo-server
		--inetd
	}

	default environment = {
		PATH => /usr/bin:/bin:/usr/sbin:/sbin
	}

	domain = gui/501 [100014]
	runs = 0
	last exit code = (never exited)

	sockets = {
		"Listener" = {
			type = stream
			node name = 127.0.0.1
			service name = 18096

			sockets = {
				42 (no bytes to read)
			}

			active = 0
			passive = 1
			bonjour = 0
		}
		"Admin" = {
			type = dgram
			service name = tftp

			sockets = {
				43 (no bytes to read)
			}
		}
		"Control" = {
			type = stream
			path = /private/var/run/com.example.echo.sock

			sockets = {
				44 (no bytes to read)
			}
		}
	}

	endpoints = {
		"com.example.echo.xpc" = {
			port = 0x1a03
			active = 0
		}
	}

	spawn type = daemon (3)
	properties = inferred program
}
`

// A job with no program line runs its first argument, as sshd's does; its
// socket names its service.
const sampleNamedSocketPrint = `system/com.openssh.sshd = {
	active count = 0
	path = /System/Library/LaunchDaemons/ssh.plist
	type = LaunchDaemon
	state = not running

	arguments = {
		/usr/libexec/sshd-keygen-wrapper
	}

	sockets = {
		"Listeners" = {
			type = stream
			service name = ssh

			sockets = {
				3 (no bytes to read)
				4 (no bytes to read)
			}
		}
	}
}
`

func TestParseSocketPrint(t *testing.T) {
	socks, program := parseSocketPrint(sampleSocketPrint)
	want := []jobSocket{{"18096", "stream"}, {"tftp", "dgram"}, {"", "stream"}}
	if !slices.Equal(socks, want) {
		t.Errorf("sockets = %v, want %v", socks, want)
	}
	if program != "/usr/local/bin/echo-server" {
		t.Errorf("program = %q", program)
	}

	socks, program = parseSocketPrint(sampleNamedSocketPrint)
	if !slices.Equal(socks, []jobSocket{{"ssh", "stream"}}) {
		t.Errorf("named sockets = %v", socks)
	}
	if program != "/usr/libexec/sshd-keygen-wrapper" {
		t.Errorf("program from arguments = %q", program)
	}

	if socks, _ := parseSocketPrint("system/com.example.plain = {\n\tstate = running\n\tprogram = /bin/sleep\n}\n"); len(socks) != 0 {
		t.Errorf("a job with no sockets block gave %v", socks)
	}
}

// The job's own path, not a unix socket's, is its plist.
func TestParseJobPrintSocketJob(t *testing.T) {
	if f := parseJobPrint(sampleSocketPrint); f.plist != "/Users/someone/Library/LaunchAgents/com.example.echo.plist" {
		t.Errorf("plist = %q", f.plist)
	}
}

// A socket's service is a port number or a name from /etc/services, looked
// up for its type: TCP for stream, UDP for dgram.
func TestJobSocketPort(t *testing.T) {
	for _, c := range []struct {
		s    jobSocket
		want int
	}{
		{jobSocket{"18096", "stream"}, 18096},
		{jobSocket{"ssh", "stream"}, 22},
		{jobSocket{"tftp", "dgram"}, 69},
		{jobSocket{"no-such-service-witr", "stream"}, 0},
		{jobSocket{"", ""}, 0},
	} {
		if got := c.s.port(); got != c.want {
			t.Errorf("%+v.port() = %d, want %d", c.s, got, c.want)
		}
	}
}

// withLaunchd has `launchctl print` answer from printed, one text for each
// domain and job, and the usual plist folder be dir. It returns what was
// asked.
func withLaunchd(t *testing.T, dir string, printed map[string]string) func() []string {
	t.Helper()
	oldPrint, oldFolders := launchctlPrint, plistFolders
	t.Cleanup(func() { launchctlPrint, plistFolders = oldPrint, oldFolders })
	oldDomains := printedDomains
	t.Cleanup(func() { printedDomains = oldDomains })
	printedDomains = newCache[[]domainJob]()
	plistFolders = func() []plistFolder { return []plistFolder{{dir, []string{"system"}}} }
	var mu sync.Mutex
	var asked []string
	launchctlPrint = func(target string) (string, error) {
		mu.Lock()
		defer mu.Unlock()
		asked = append(asked, target)
		if out, ok := printed[target]; ok {
			return out, nil
		}
		return "", errors.New("exit status 113")
	}
	return func() []string {
		mu.Lock()
		defer mu.Unlock()
		return slices.Sorted(slices.Values(asked))
	}
}

// socketJobPrint is `launchctl print` for a job with a socket on port, loaded
// from plist.
func socketJobPrint(label, plist, port string) string {
	return "system/" + label + " = {\n\tpath = " + plist + "\n\ttype = LaunchDaemon\n\tstate = not running\n\n\tprogram = /bin/cat\n" +
		"\tsockets = {\n\t\t\"Listeners\" = {\n\t\t\ttype = stream\n\t\t\tservice name = " + port + "\n\t\t}\n\t}\n}\n"
}

// A socket job loaded from outside the usual folders is found by asking
// launchd about the jobs no plist there is named after, only when none of
// the folders' own has the port.
func TestFindSocketJobLoadedElsewhere(t *testing.T) {
	dir, other := t.TempDir(), t.TempDir()
	for name, text := range map[string]string{"com.example.usual.plist": "SockServiceName", "com.example.plain.plist": "no sockets"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	plist := filepath.Join(other, "com.example.elsewhere.plist")
	if err := os.WriteFile(plist, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	printed := map[string]string{
		"system": "system = {\n\tservices = {\n\t\t     0      -     com.example.usual\n\t\t     0      -     com.example.plain\n" +
			"\t\t     -      0     com.example.elsewhere\n\t\t   812      -     com.example.other\n\t\t     0      -     com.example.twin\n\t}\n}\n",
		"system/com.example.usual":     socketJobPrint("com.example.usual", filepath.Join(dir, "com.example.usual.plist"), "18001"),
		"system/com.example.elsewhere": socketJobPrint("com.example.elsewhere", plist, "18002"),
		"system/com.example.other":     "system/com.example.other = {\n\tstate = running\n}\n",
		"system/com.example.twin":      socketJobPrint("com.example.twin", "(submitted by someone.1)", "18003"),
	}
	asked := withLaunchd(t, dir, printed)
	if job := findSocketJob(18001); job == nil || job.Info.Label != "com.example.usual" {
		t.Errorf("a job in the usual folder: %+v", job)
	}
	if got := asked(); !slices.Equal(got, []string{"system/com.example.usual"}) {
		t.Errorf("asked %v for a job in the usual folder, want it alone", got)
	}

	asked = withLaunchd(t, dir, printed)
	job := findSocketJob(18002)
	if job == nil || job.Info.Label != "com.example.elsewhere" || job.Info.PlistPath != plist || job.Program != "/bin/cat" || job.Info.Domain != "system" {
		t.Fatalf("a job loaded from elsewhere: %+v", job)
	}
	if slices.Contains(asked(), "system/com.example.plain") {
		t.Errorf("asked about a job whose plist in the usual folder declares no sockets: %v", asked())
	}
	if job := findSocketJob(18003); job == nil || job.Info.Label != "com.example.twin" || job.Info.PlistPath != "" {
		t.Errorf("a job with no plist file: %+v", job)
	}
	if job := findSocketJob(18004); job != nil {
		t.Errorf("a port no job has: %+v", job)
	}
	printed["system/com.example.other"] = strings.Replace(printed["system/com.example.twin"], "twin", "other", 1)
	if job := findSocketJob(18003); job != nil {
		t.Errorf("two jobs with the port: %+v, want neither", job)
	}
}
