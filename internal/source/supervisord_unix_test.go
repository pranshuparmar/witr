//go:build unix

package source

import (
	"io"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"

	procpkg "github.com/pranshuparmar/witr/internal/proc"
	"github.com/pranshuparmar/witr/pkg/model"
)

// supervisordProgram is a program as supervisord 4's getAllProcessInfo
// describes it.
func supervisordProgram(group, name, stdout, stderr string) string {
	member := func(k, v string) string {
		return "<member>\n<name>" + k + "</name>\n<value><string>" + v + "</string></value>\n</member>\n"
	}
	return "<value><struct>\n" + member("name", name) + member("group", group) +
		"<member>\n<name>pid</name>\n<value><int>320865</int></value>\n</member>\n" +
		member("logfile", stdout) + member("stdout_logfile", stdout) + member("stderr_logfile", stderr) + "</struct></value>\n"
}

func supervisordReply(programs ...string) string {
	return "<?xml version='1.0'?>\n<methodResponse>\n<params>\n<param>\n<value><array><data>\n" + strings.Join(programs, "") +
		"</data></array></value>\n</param>\n</params>\n</methodResponse>\n"
}

// serveSupervisord answers every connection to a socket with reply, and
// returns the socket's path.
func serveSupervisord(t *testing.T, reply string) string {
	t.Helper()
	// A socket's path is at most about 100 bytes, less than some test folders'.
	dir, err := os.MkdirTemp("", "witr")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	path := filepath.Join(dir, "s.sock")
	l, err := net.Listen("unix", path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = l.Close() })
	go func() {
		for {
			c, err := l.Accept()
			if err != nil {
				return
			}
			go func() {
				defer func() { _ = c.Close() }()
				buf := make([]byte, 4096)
				if n, _ := c.Read(buf); !strings.HasPrefix(string(buf[:n]), "POST /RPC2 HTTP/1.0\r\n") {
					return
				}
				_, _ = io.WriteString(c, reply)
			}()
		}
	}()
	return path
}

// supervisord is asked, over the socket the program's environment names,
// which logs it keeps; what it doesn't answer isn't known.
func TestKeptLogs(t *testing.T) {
	me := model.Process{PID: 5, User: procpkg.UserName(uint32(os.Geteuid()))}
	const ok = "HTTP/1.0 200 OK\r\nContent-Type: text/xml\r\n\r\n"
	path := serveSupervisord(t, ok+supervisordReply(
		supervisordProgram("both", "both", "/log/both.out", "/log/both.err"),
		supervisordProgram("web", "web_00", "/log/web.out", ""),
		supervisordProgram("quiet", "quiet", "", "")))
	for name, want := range map[string]programLogs{
		"both": {true, true}, "web:web_00": {true, false}, "quiet": {false, false},
	} {
		if got, known := keptLogs(me, "unix://"+path, name); !known || got != want {
			t.Errorf("%s: %+v, %v, want %+v", name, got, known, want)
		}
	}
	link := path + ".link"
	if err := os.Symlink(path, link); err != nil {
		t.Fatal(err)
	}
	refused := serveSupervisord(t, "HTTP/1.0 401 Unauthorized\r\n\r\n")
	fault := serveSupervisord(t, ok+"<?xml version='1.0'?><methodResponse><fault><value><struct></struct></value></fault></methodResponse>")
	for what, c := range map[string]struct {
		daemon    model.Process
		url, name string
	}{
		"a program it doesn't have":   {me, "unix://" + path, "other"},
		"another user's supervisord":  {model.Process{User: "someone-else"}, "unix://" + path, "both"},
		"a link to its socket":        {me, "unix://" + link, "both"},
		"supervisord over TCP":        {me, "http://127.0.0.1:9001", "both"},
		"no socket":                   {me, "unix://" + path + ".none", "both"},
		"a socket wanting a password": {me, "unix://" + refused, "both"},
		"a fault":                     {me, "unix://" + fault, "both"},
		"no URL":                      {me, "", "both"},
	} {
		if got, known := keptLogs(c.daemon, c.url, c.name); known {
			t.Errorf("%s: %+v, want nothing known", what, got)
		}
	}
}
