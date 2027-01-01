package output

import (
	"strings"
	"testing"

	"github.com/pranshuparmar/witr/pkg/model"
)

func TestExcerpt(t *testing.T) {
	long := strings.Repeat("a", 200)
	for _, tc := range []struct{ line, word, want string }{
		{"grep nginx", "nginx", "grep nginx"},
		{"grep NGINX", "nginx", "grep NGINX"},
		{long + "node" + long, "node", "…" + long[:40] + "node" + long[:60] + "…"},
		{"node" + long, "node", "node" + long[:60] + "…"},
		{strings.Repeat("日", 50) + "node", "node", "…" + strings.Repeat("日", 40) + "node"},
		{"a\x1b[31m\nnode", "node", SanitizeTerminalLine("a\x1b[31m\nnode")},
		{"no such word", "node", "no such word"},
	} {
		if got := Excerpt(tc.line, tc.word); got != tc.want {
			t.Errorf("Excerpt(%.20q…, %q) = %q, want %q", tc.line, tc.word, got, tc.want)
		}
	}
}

// The report says how a name matched only when the process isn't called that,
// and names at most five programs it fits less closely.
func TestMatchedLines(t *testing.T) {
	render := func(r model.Result, color bool) string {
		r.Process = model.Process{PID: 5, Command: "java"}
		r.Ancestry = []model.Process{r.Process}
		var b strings.Builder
		RenderStandard(&b, r, color, false)
		return b.String()
	}
	if out := render(model.Result{MatchedBy: "name"}, false); strings.Contains(out, "Matched") || strings.Contains(out, "Near") {
		t.Errorf("by name:\n%s", out)
	}
	var near []model.NearMatch
	for pid := 11; pid <= 17; pid++ {
		near = append(near, model.NearMatch{PID: pid, Command: "sshd", MatchedBy: "name-word"})
	}
	out := render(model.Result{MatchedBy: "argument", MatchedArgument: "/opt/shop.jar", NearMatches: near}, false)
	for _, want := range []string{
		"\nMatched     : by /opt/shop.jar on its command line\n",
		"\nNear matches: sshd (pid 11), sshd (pid 12), sshd (pid 13), sshd (pid 14), sshd (pid 15), and 2 more\n",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q:\n%s", want, out)
		}
	}
	long := strings.Repeat("/opt/lib.jar:", 5000) + "/srv/shop.jar:" + strings.Repeat("/opt/lib.jar:", 5000)
	out = render(model.Result{Target: model.Target{Type: model.TargetName, Value: "shop"}, MatchedBy: "argument", MatchedArgument: long}, false)
	_, matched, _ := strings.Cut(out, "\nMatched     : by …")
	if matched, _, _ = strings.Cut(matched, "\n"); len(matched) > 200 || !strings.Contains(matched, "/srv/shop.jar:") {
		t.Errorf("a long argument: %q", matched)
	}
	if out := render(model.Result{MatchedBy: "argument"}, false); !strings.Contains(out, "\nMatched     : by its program's path\n") {
		t.Errorf("by its path:\n%s", out)
	}
	if out := render(model.Result{MatchedBy: "app"}, false); !strings.Contains(out, "\nMatched     : by the name of the app it's part of\n") {
		t.Errorf("by its app:\n%s", out)
	}
	if out := render(model.Result{MatchedBy: "container"}, true); !strings.Contains(out, "Matched"+string(ColorReset)+"     : by its container's name\n") {
		t.Errorf("by container:\n%s", out)
	}
}
