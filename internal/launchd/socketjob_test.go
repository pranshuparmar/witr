//go:build darwin

package launchd

import (
	"slices"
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
