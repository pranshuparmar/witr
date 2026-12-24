package app

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/pranshuparmar/witr/internal/output"
	"github.com/pranshuparmar/witr/pkg/model"
)

func sampleResult() model.Result {
	return model.Result{
		Process:  model.Process{PID: 1234, Command: "nginx", Cmdline: "nginx -g daemon off;"},
		Ancestry: []model.Process{{PID: 1, Command: "systemd"}, {PID: 1234, Command: "nginx"}},
		Source:   model.Source{Type: model.SourceSystemd, Name: "nginx.service"},
		Warnings: []string{"Process is running as root"},
	}
}

// An untraceable cause gets its own exit code in every output mode, on
// Windows too.
func TestRenderResultExitCodes(t *testing.T) {
	t.Parallel()
	untraced := sampleResult()
	untraced.Source = model.Source{Type: model.SourceUnknown}
	wantUntraced := ExitCauseUnknown
	clean := sampleResult()
	clean.Warnings = nil

	for _, f := range []appFlags{{}, {short: true}, {tree: true}, {warn: true}, {json: true}} {
		var b bytes.Buffer
		var jr []string
		if got := renderResult(&b, untraced, f, false, &jr); got != wantUntraced {
			t.Errorf("%+v: untraced exit = %d, want %d", f, got, wantUntraced)
		}
		if got := renderResult(&b, sampleResult(), f, false, &jr); got != ExitWarnings {
			t.Errorf("%+v: warnings exit = %d, want %d", f, got, ExitWarnings)
		}
		if got := renderResult(&b, clean, f, false, &jr); got != ExitOK {
			t.Errorf("%+v: clean exit = %d, want %d", f, got, ExitOK)
		}
	}
}

// TestRenderResultDispatch pins the output-mode routing in renderResult: which
// renderer each flag selects, and that multi-target JSON accumulates into the
// shared slice instead of writing to the output stream.
func TestRenderResultDispatch(t *testing.T) {
	t.Parallel()
	res := sampleResult()

	// Standard (no flags) writes a human report containing the process name.
	var std bytes.Buffer
	var jr []string
	renderResult(&std, res, appFlags{}, false, &jr)
	if !strings.Contains(std.String(), "nginx") {
		t.Errorf("standard output missing process name:\n%s", std.String())
	}

	// JSON single-target writes serialized output containing the PID.
	var js bytes.Buffer
	renderResult(&js, res, appFlags{json: true}, false, &jr)
	if !strings.Contains(js.String(), "1234") {
		t.Errorf("json output missing pid:\n%s", js.String())
	}

	// JSON multi-target accumulates into jsonResults and does not write to outw.
	jr = nil
	var jm bytes.Buffer
	renderResult(&jm, res, appFlags{json: true}, true, &jr)
	if len(jr) != 1 {
		t.Errorf("multi-target json: got %d accumulated results, want 1", len(jr))
	}
	if jm.Len() != 0 {
		t.Errorf("multi-target json must not write to outw, got: %s", jm.String())
	}

	// Each non-JSON mode produces some output.
	modes := map[string]appFlags{
		"short":    {short: true},
		"tree":     {tree: true},
		"warnings": {warn: true},
	}
	for name, f := range modes {
		var b bytes.Buffer
		renderResult(&b, res, f, false, &jr)
		if b.Len() == 0 {
			t.Errorf("%s mode produced no output", name)
		}
	}
}

// A container reached through a port renders in every mode; a note, when given,
// names the host processes publishing it.
func TestRenderContainerMatch(t *testing.T) {
	t.Parallel()
	match := &model.ContainerMatch{Runtime: "docker", ID: "5d9581a8eafb0000", Name: "web", Image: "nginx:stable-alpine", State: "running", Health: "healthy", Ports: "0.0.0.0:8080->80/tcp"}
	tgt := model.Target{Type: model.TargetPort, Value: "8080"}
	note := "Published on the host by docker-proxy (pid 42); the container's own processes are not visible from here."
	render := func(flags appFlags, note string) (int, string) {
		var buf bytes.Buffer
		var jr []string
		code := renderContainerMatch(&buf, output.NewPrinter(&buf), tgt, "port 8080", match, flags, false, &jr, note)
		return code, buf.String()
	}

	for _, f := range []appFlags{{}, {verbose: true}, {short: true}, {tree: true}, {warn: true}, {json: true}} {
		if code, out := render(f, note); code != ExitOK || !strings.Contains(out, "web") {
			t.Errorf("%+v: exit %d, output %q", f, code, out)
		}
	}
	if _, out := render(appFlags{}, note); !strings.Contains(out, "Container   : web") || !strings.Contains(out, "Note        : "+note) {
		t.Errorf("with a note:\n%s", out)
	}
	if _, out := render(appFlags{}, ""); strings.Contains(out, "docker-proxy") || !strings.Contains(out, "Container   : web") {
		t.Errorf("without a note:\n%s", out)
	}
	var d struct{ ContainerName, Note string }
	if _, out := render(appFlags{json: true}, note); json.Unmarshal([]byte(out), &d) != nil || d.ContainerName != "web" || d.Note != note {
		t.Errorf("json with a note: %s", out)
	}
	if _, out := render(appFlags{json: true}, ""); json.Unmarshal([]byte(out), &d) != nil || !strings.Contains(d.Note, "not visible") {
		t.Errorf("json without a note: %s", out)
	}

	// A missing healthcheck is a note. The container's own warnings make it
	// exit 1, as a process's do.
	match.Health = ""
	if code, out := render(appFlags{}, ""); code != ExitOK || !strings.Contains(out, "Notes       : no container healthcheck\n") {
		t.Errorf("no healthcheck: exit %d, want %d and the note; output %q", code, ExitOK, out)
	}
	match.RestartCount = 6
	for _, f := range []appFlags{{}, {short: true}, {warn: true}, {json: true}} {
		if code, out := render(f, ""); code != ExitWarnings {
			t.Errorf("restarted 6 times, %+v: exit %d, want %d; output %q", f, code, ExitWarnings, out)
		}
	}
}
