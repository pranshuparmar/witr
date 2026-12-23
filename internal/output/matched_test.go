package output

import (
	"strings"
	"testing"

	"github.com/pranshuparmar/witr/pkg/model"
)

func TestAlsoMatched(t *testing.T) {
	named := func(names ...string) []model.ProcessMatch {
		var ms []model.ProcessMatch
		for i, n := range names {
			ms = append(ms, model.ProcessMatch{PID: 11 + i, Command: n})
		}
		return ms
	}
	many := named(strings.Fields(strings.Repeat("chrome ", 12))...)
	tests := []struct {
		under       []model.ProcessMatch
		line, entry string
	}{
		{nil, "", ""},
		{named("nginx"), "1 nginx process under it (pid 11)", ", and 1 under it (pid 11)"},
		{named("nginx", "nginx"), "2 nginx processes under it (pid 11, 12)", ", and 2 under it (pid 11, 12)"},
		{named("code", "code-tunnel"), "2 processes under it (pid 11, 12)", ", and 2 under it (pid 11, 12)"},
		{named(""), "1 process under it (pid 11)", ", and 1 under it (pid 11)"},
		{named("a\nb"), `1 a\nb process under it (pid 11)`, ", and 1 under it (pid 11)"},
		{many, "12 chrome processes under it (pid 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, and 2 more)", ", and 12 under it (pid 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, and 2 more)"},
	}
	for _, tt := range tests {
		if got := AlsoMatched(tt.under); got != tt.line {
			t.Errorf("AlsoMatched = %q, want %q", got, tt.line)
		}
		if got := UnderMatch(tt.under); got != tt.entry {
			t.Errorf("UnderMatch = %q, want %q", got, tt.entry)
		}
	}
}

// The line follows the Process line in the views that have one.
func TestAlsoMatchedLine(t *testing.T) {
	p := model.Process{PID: 10, Command: "nginx", Cmdline: "nginx: master"}
	r := model.Result{Process: p, Ancestry: []model.Process{p}, AlsoMatched: []model.ProcessMatch{{PID: 11, Command: "nginx"}}}
	views := map[string]func(*strings.Builder, bool){
		"report":     func(b *strings.Builder, color bool) { RenderStandard(b, r, color, false) },
		"--warnings": func(b *strings.Builder, color bool) { RenderWarnings(b, r, color) },
		"--env":      func(b *strings.Builder, color bool) { RenderEnvOnly(b, r, color) },
	}
	for name, view := range views {
		var plain, color strings.Builder
		view(&plain, false)
		view(&color, true)
		if want := "Process     : nginx (pid 10)\nAlso matched: 1 nginx process under it (pid 11)\n"; !strings.Contains(plain.String(), want) {
			t.Errorf("%s: want %q in:\n%s", name, want, plain.String())
		}
		if want := string(ColorBlue) + "Also matched" + string(ColorReset) + ": 1 nginx process"; !strings.Contains(color.String(), want) {
			t.Errorf("%s in color: want %q in:\n%q", name, want, color.String())
		}
	}
	var short strings.Builder
	RenderShort(&short, r, false)
	if got := short.String(); got != "nginx (pid 10)\n" {
		t.Errorf("--short = %q, want the chain alone", got)
	}
}
