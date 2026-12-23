//go:build linux || darwin || freebsd || windows

package target

import (
	"slices"
	"strings"
	"testing"

	"github.com/pranshuparmar/witr/pkg/model"
)

func TestResolveWithExactFlag(t *testing.T) {
	tests := []struct {
		name  string
		exact bool
	}{
		{
			name:  "fuzzy matching",
			exact: false,
		},
		{
			name:  "exact matching",
			exact: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			target := model.Target{
				Type:  model.TargetName,
				Value: "test",
			}

			_, err := Resolve(target, tt.exact)

			if err == nil {
				t.Log("Resolve returned successfully (may have found matches)")
			} else {
				t.Logf("Resolve returned error: %v", err)
			}
		})
	}
}

func TestResolvePIDWithExactFlag(t *testing.T) {
	tests := []struct {
		name  string
		exact bool
		pid   string
	}{
		{"exact flag true", true, "1"},
		{"exact flag false", false, "1"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			target := model.Target{
				Type:  model.TargetPID,
				Value: tt.pid,
			}

			pids, err := Resolve(target, tt.exact)
			if err != nil {
				t.Fatalf("Resolve failed: %v", err)
			}

			if len(pids) != 1 {
				t.Fatalf("expected 1 PID, got %d", len(pids))
			}

			if pids[0] != 1 {
				t.Fatalf("expected PID 1, got %d", pids[0])
			}
		})
	}
}

func TestMatchesExactToken(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		cmdline string
		needle  string
		want    bool
	}{
		{
			name:    "matches a path segment in the executable arg",
			cmdline: "/usr/bin/nginx -g daemon off",
			needle:  "nginx",
			want:    true,
		},
		{
			name:    "matches path component (snap pattern)",
			cmdline: "/snap/core24/1349/bin/python",
			needle:  "core24",
			want:    true,
		},
		{
			name:    "does not match substring of a token",
			cmdline: "/usr/local/bin/foo-bar",
			needle:  "foo",
			want:    false,
		},
		{
			name:    "matches a bare argument",
			cmdline: "node server.js production",
			needle:  "node",
			want:    true,
		},
		{
			name:    "matches across backslash-separated paths (Windows-style)",
			cmdline: `C:\Program Files\App\bin.exe`,
			needle:  "App",
			want:    true,
		},
		{
			name:    "does not match partial filename",
			cmdline: "/usr/bin/python3",
			needle:  "python",
			want:    false,
		},
		{
			name:    "matches file basename with extension",
			cmdline: `C:\Program Files\App\witr.exe`,
			needle:  "witr.exe",
			want:    true,
		},
		{
			name:    "empty cmdline never matches",
			cmdline: "",
			needle:  "nginx",
			want:    false,
		},
		{
			name:    "empty name never matches an absolute path",
			cmdline: "/usr/bin/foo",
			needle:  "",
			want:    false,
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := MatchesExactToken(tt.cmdline, tt.needle); got != tt.want {
				t.Errorf("MatchesExactToken(%q, %q) = %v, want %v", tt.cmdline, tt.needle, got, tt.want)
			}
		})
	}
}

// A file's path is taken as given, but one that is only spaces is empty, as
// for every other target.
func TestValidateBlankFile(t *testing.T) {
	for _, value := range []string{"", " ", "\t "} {
		if err := Validate(model.Target{Type: model.TargetFile, Value: value}); err == nil || err.Error() != "invalid file: must not be empty" {
			t.Errorf("Validate(file %q) = %v, want the empty-file error", value, err)
		}
	}
	for _, value := range []string{" held", "held ", "/tmp/a b"} {
		if err := Validate(model.Target{Type: model.TargetFile, Value: value}); err != nil {
			t.Errorf("Validate(file %q) = %v, want nil", value, err)
		}
	}
}

func TestResolveRejectsEmptyName(t *testing.T) {
	for _, value := range []string{"", " ", "\t"} {
		for _, exact := range []bool{false, true} {
			pids, err := Resolve(model.Target{Type: model.TargetName, Value: value}, exact)
			if err == nil || !strings.Contains(err.Error(), "must not be empty") {
				t.Errorf("Resolve(name %q, exact=%v) = %v, %v; want the empty-name error", value, exact, pids, err)
			}
			if len(pids) != 0 {
				t.Errorf("Resolve(name %q, exact=%v) returned PIDs %v", value, exact, pids)
			}
		}
	}
}

func TestResolvePortWithExactFlag(t *testing.T) {
	tests := []struct {
		name  string
		exact bool
		port  string
	}{
		{"exact flag true", true, "22"},
		{"exact flag false", false, "22"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			target := model.Target{
				Type:  model.TargetPort,
				Value: tt.port,
			}

			_, err := Resolve(target, tt.exact)

			if err == nil {
				t.Log("Resolve returned successfully (may have found matches)")
			} else {
				t.Logf("Resolve returned error: %v", err)
			}
		})
	}
}

// A socket's owner is the holder no other holder started: a forking server's
// master, not the workers that inherit its listener, whatever their PIDs.
// Sockets of their own (SO_REUSEPORT) stay separate owners.
func TestSocketOwners(t *testing.T) {
	parents := map[int]int{100: 1, 101: 100, 102: 100, 23: 22251, 24: 22251, 22251: 1, 300: 1, 301: 300, 302: 301, 400: 1, 401: 1}
	parentOf := func(pid int) int { return parents[pid] }
	tests := []struct {
		name string
		in   map[string][]int
		want []int
	}{
		{"one process on IPv4 and IPv6", map[string][]int{"a": {100}, "b": {100}}, []int{100}},
		{"master and workers share the listener", map[string][]int{"a": {102, 100, 101}}, []int{100}},
		{"workers with lower PIDs after a wrap", map[string][]int{"a": {23, 24, 22251}}, []int{22251}},
		{"a worker's worker", map[string][]int{"a": {302, 300}}, []int{300}},
		// Each one here, for witr all; GroupOwners makes them one answer.
		{"workers alone, the master exited or closed it", map[string][]int{"a": {101, 102}}, []int{101, 102}},
		{"SO_REUSEPORT: a socket each", map[string][]int{"a": {400}, "b": {401}}, []int{400, 401}},
		{"nothing", map[string][]int{"a": {}}, nil},
	}
	for _, tt := range tests {
		if got := socketOwners(tt.in, parentOf); !slices.Equal(got, tt.want) {
			t.Errorf("%s: socketOwners = %v, want %v", tt.name, got, tt.want)
		}
	}
	loop := func(pid int) int { return map[int]int{5: 6, 6: 5}[pid] }
	if got := socketOwners(map[string][]int{"a": {5, 7}}, loop); !slices.Equal(got, []int{5, 7}) {
		t.Errorf("a parent loop: socketOwners = %v", got)
	}
}

// A manager that hands its socket to the program it starts (inetd,
// supervisord's fcgi-program) leaves the answer to that program; alone on
// the socket, it stays.
func TestDropPassers(t *testing.T) {
	passes := func(pid int) bool { return pid == 10 }
	holders := map[string][]int{"tcp *:9000": {10, 11}, "tcp *:9001": {10}}
	dropPassers(holders, passes)
	if got := holders["tcp *:9000"]; len(got) != 1 || got[0] != 11 {
		t.Errorf("shared socket holders = %v, want [11]", got)
	}
	if got := holders["tcp *:9001"]; len(got) != 1 || got[0] != 10 {
		t.Errorf("manager's own socket holders = %v, want [10]", got)
	}
}

func TestCommandProgram(t *testing.T) {
	for cmd, want := range map[string]string{
		"/usr/sbin/inetd -wW -C 60":                               "inetd",
		"/usr/bin/python3 /usr/bin/supervisord -n -c /etc/s.conf": "supervisord",
		"python3 -u /usr/local/bin/circusd circus.ini":            "circusd",
		"python3 -W ignore /usr/bin/supervisord -n":               "supervisord",
		"/usr/sbin/nginx -g daemon off;":                          "nginx",
		"python3":                                                 "python3",
		"python3 -m supervisor.supervisord -n":                    "supervisord",
		"/opt/homebrew/Frameworks/Python.framework/Versions/3.14/Resources/Python.app/Contents/MacOS/Python /opt/homebrew/bin/supervisord -n": "supervisord",
		"": "",
	} {
		if got := commandProgram(cmd); got != want {
			t.Errorf("commandProgram(%q) = %q, want %q", cmd, got, want)
		}
	}
}
