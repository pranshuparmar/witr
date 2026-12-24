package output

import (
	"bytes"
	"strings"
	"testing"

	"github.com/pranshuparmar/witr/pkg/model"
)

func TestRenderWarnings(t *testing.T) {
	r := model.Result{
		Process:  model.Process{PID: 1234, Command: "nginx"},
		Ancestry: []model.Process{{PID: 1, Command: "systemd"}, {PID: 1234, Command: "nginx"}},
		Warnings: []string{"Process is running as root"},
	}

	for _, color := range []bool{false, true} {
		var buf bytes.Buffer
		RenderWarnings(&buf, r, color)
		out := buf.String()
		if !strings.Contains(out, "Warnings") || !strings.Contains(out, "running as root") {
			t.Errorf("color=%v: warnings-only render wrong:\n%s", color, out)
		}
	}

	t.Run("no warnings", func(t *testing.T) {
		r2 := r
		r2.Warnings = nil
		var buf bytes.Buffer
		RenderWarnings(&buf, r2, false)
		if !strings.Contains(buf.String(), "No warnings.") {
			t.Errorf("expected the no-warnings message; got:\n%s", buf.String())
		}
	})
}

func TestFormatContainerLine(t *testing.T) {
	match := &model.ContainerMatch{Runtime: "docker", ID: "abc123def456", Name: "web", Image: "nginx:latest"}
	line := FormatContainerLine(match)
	if line == "" || !strings.Contains(line, "web") {
		t.Errorf("FormatContainerLine = %q, want a non-empty line naming the container", line)
	}
}

// A process's Container line has the container's ID, as the line for -c does,
// once.
func TestContainerLine(t *testing.T) {
	const id = "3af45d27900a4b1fd46ecdcd3a2cbbb5cb7d9d8bcd2b7a1c1c1ad3a4ac1a5f01"
	for _, c := range []struct{ container, id, runtime, want string }{
		{"docker: web", id, "docker", "docker: web (id 3af45d27900a)"},
		{"docker: shop/web (shop-web-1)", id, "docker", "docker: shop/web (shop-web-1, id 3af45d27900a)"},
		{"docker (3af45d27900a)", id, "docker", "docker (3af45d27900a)"},
		{"podman: web (id 3af45d27900a) [healthy]", id, "podman", "podman: web (id 3af45d27900a) [healthy]"},
		{"jail: web5", "5", "jail", "jail: web5 (id 5)"},
		{"jail (5)", "5", "jail", "jail (5)"},
		{"incus: web", "web", "lxc", "incus: web"},
		{"lxc", "lxc", "lxc", "lxc"},
		{"snap: firefox", "", "", "snap: firefox"},
		{"", "", "", ""},
	} {
		p := model.Process{Container: c.container, ContainerID: c.id, ContainerRuntime: c.runtime}
		if got := containerLine(p); got != c.want {
			t.Errorf("containerLine(%q, %.12s) = %q, want %q", c.container, c.id, got, c.want)
		}
	}
}

func TestFormatDetailLabel(t *testing.T) {
	// A known key maps to its padded display label.
	if got := formatDetailLabel("type"); !strings.Contains(got, "Type") {
		t.Errorf("formatDetailLabel(\"type\") = %q, want it to contain \"Type\"", got)
	}
	// An unknown key is padded and passed through verbatim.
	if got := formatDetailLabel("custom-key"); !strings.Contains(got, "custom-key") {
		t.Errorf("formatDetailLabel(\"custom-key\") = %q, want it to contain the key", got)
	}
}

// Notes are one line: after the sockets in the report, after the warnings in
// --warnings, whether or not there are warnings.
func TestRenderNotes(t *testing.T) {
	p := model.Process{PID: 7, Command: "sshd", Cmdline: "sshd -D", Sockets: []model.Socket{{Protocol: "TCP", Address: "0.0.0.0", Port: 22, State: "LISTEN"}}}
	r := model.Result{Process: p, Ancestry: []model.Process{p}, Notes: []string{"running as root", "listening\non all interfaces"}}
	line := `Notes       : running as root, listening\non all interfaces` + "\n"

	var report, only, colored bytes.Buffer
	RenderStandard(&report, r, false, false)
	if !strings.HasSuffix(report.String(), "(TCP | LISTENING)\n\n"+line) {
		t.Errorf("report should end with the sockets and the notes:\n%s", report.String())
	}
	RenderWarnings(&only, r, false)
	if !strings.HasSuffix(only.String(), "Warnings    : No warnings.\n"+line) {
		t.Errorf("--warnings without a warning:\n%s", only.String())
	}
	r.Warnings = []string{"Process is a zombie (defunct)"}
	report.Reset()
	only.Reset()
	RenderStandard(&report, r, false, false)
	if !strings.HasSuffix(report.String(), "\n\n"+line+"\nWarnings    :\n  • Process is a zombie (defunct)\n") {
		t.Errorf("report should give the notes before the warnings:\n%s", report.String())
	}
	RenderWarnings(&only, r, false)
	if !strings.HasSuffix(only.String(), "  • Process is a zombie (defunct)\n"+line) {
		t.Errorf("--warnings with a warning:\n%s", only.String())
	}
	RenderWarnings(&colored, r, true)
	if !strings.Contains(colored.String(), string(ColorDimYellow)+"Notes"+string(ColorReset)+"       : running") {
		t.Errorf("colored notes:\n%q", colored.String())
	}
}
