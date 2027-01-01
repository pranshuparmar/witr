package output

import (
	"strings"
	"testing"

	"github.com/pranshuparmar/witr/pkg/model"
)

// chainOf is a chain from "name" or "name|command line" entries, with PIDs
// from the map; "?" before one says that its parent exited.
func chainOf(entries ...any) []model.Process {
	var out []model.Process
	for i := 0; i < len(entries); i += 2 {
		name, cmdline, _ := strings.Cut(entries[i].(string), "|")
		name, orphan := strings.CutPrefix(name, "?")
		p := model.Process{PID: entries[i+1].(int), Command: name, Cmdline: cmdline, ParentExited: orphan}
		if i > 0 {
			p.PPID = out[len(out)-1].PID
		}
		out = append(out, p)
	}
	return out
}

func TestPrintMentions(t *testing.T) {
	mention := func(argument string, chain ...any) Listed { return Mention(chainOf(chain...), "node", argument) }
	fuse := "ro,nodev,allow_other"
	for _, tc := range []struct {
		name string
		list []Listed
		want string
	}{
		{"one, with what is around the word",
			[]Listed{mention("/app/node_modules/x", "init", 1, "x|/app/node_modules/x --watch", 7)},
			"1 process mentions it on its command line:\n" +
				"  init (pid 1) → x (pid 7)\n" +
				"    /app/node_modules/x --watch\n"},
		{"alike, on one line with every PID",
			[]Listed{
				mention(fuse, "init", 1, "fuse|fuse a -o "+fuse, 11), mention(fuse, "init", 1, "fuse|fuse b -o "+fuse, 12),
				mention(fuse, "init", 1, "fuse|fuse c -o "+fuse, 13)},
			"3 processes mention it on their command lines:\n" +
				"  init (pid 1) → fuse (pid 11, 12, 13)\n" +
				"    " + fuse + "\n"},
		{"not alike: by the word, the program, the parent, and an exited parent",
			[]Listed{
				mention("nodev", "init", 1, "a|a nodev", 11), mention("node2", "init", 1, "a|a node2", 12),
				mention("nodev", "init", 1, "b|b nodev", 13), mention("nodev", "init", 1, "sh", 2, "a|a nodev", 14),
				mention("nodev", "init", 1, "?a|a nodev", 15)},
			"5 processes mention it on their command lines:\n" +
				"  init (pid 1) → a (pid 11)\n    a nodev\n" +
				"  init (pid 1) → a (pid 12)\n    a node2\n" +
				"  init (pid 1) → b (pid 13)\n    b nodev\n" +
				"  init (pid 1) → sh (pid 2) → a (pid 14)\n    a nodev\n" +
				"  init (pid 1) → ? (original parent exited) → a (pid 15)\n    a nodev\n"},
		{"one that started others is in their chain",
			[]Listed{
				mention("/node_modules/x", "init", 1, "sh|sh -c /node_modules/x", 5),
				mention("/node_modules/x", "init", 1, "sh|sh -c /node_modules/x", 5, "x|/node_modules/x", 6),
				mention("/node_modules/x", "init", 1, "sh|sh -c /node_modules/x", 5, "x|/node_modules/x", 7)},
			"3 processes mention it on their command lines:\n" +
				"  init (pid 1) → sh (pid 5) → x (pid 6, 7)\n" +
				"    /node_modules/x\n"},
		{"and keeps its own line when that differs, said once",
			[]Listed{
				mention("NODE=1", "init", 1, "sh|sh -c NODE=1", 5),
				mention("nodev", "init", 1, "sh|sh -c NODE=1", 5, "x|x nodev", 6),
				mention("nodev", "init", 1, "sh|sh -c NODE=1", 5, "y|y nodev", 7)},
			"3 processes mention it on their command lines:\n" +
				"  init (pid 1) → sh (pid 5) → x (pid 6)\n" +
				"    pid 5: sh -c NODE=1\n" +
				"    pid 6: x nodev\n" +
				"  init (pid 1) → sh (pid 5) → y (pid 7)\n" +
				"    pid 7: y nodev\n"},
	} {
		var b strings.Builder
		PrintMentions(NewPrinter(&b), tc.list, false, false, "witr all node", false)
		end := "\nIf that's what you mean, run:\n  witr --pid <pid>\n\nOr explain every one:\n  witr all node\n"
		if len(tc.list) == 1 {
			end = "\nIf that's what you mean, run:\n  witr --pid 7\n"
		}
		if got := b.String(); got != tc.want+end {
			t.Errorf("%s:\n%s\nwant:\n%s", tc.name, got, tc.want+end)
		}
	}

	// In a name there is nothing to say below.
	var b strings.Builder
	PrintMentions(NewPrinter(&b), []Listed{mention("", "init", 1, "crashd|crashd", 8), mention("", "init", 1, "crashd|crashd -x", 9)}, true, true, "witr all sh --env", false)
	if got, want := b.String(), "2 processes have it only as part of a word in their names:\n  init (pid 1) → crashd (pid 8, 9)\n\nIf that's what you mean, run:\n  witr --pid <pid> --env\n\nOr explain every one:\n  witr all sh --env\n"; got != want {
		t.Errorf("in a name:\n%s\nwant:\n%s", got, want)
	}

	// A long argument is cut around the word, and nothing gets to the terminal raw.
	long := strings.Repeat("/lib.jar:", 50) + "node" + strings.Repeat(":/lib.jar", 50)
	b.Reset()
	PrintMentions(NewPrinter(&b), []Listed{mention(long, "init", 1, "java|java "+long, 8), mention(long, "init", 1, "java|java "+long+" -x", 9), mention("node\x1b[2J", "in\nit", 1, "x|node\x1b[2J", 10)}, false, false, "", true)
	for _, line := range strings.Split(b.String(), "\n") {
		if n := len([]rune(line)); n > 120 {
			t.Errorf("a line of %d characters: %s", n, line)
		}
	}
	if out := b.String(); strings.Contains(out, "\x1b[2J") || strings.Contains(out, "in\nit") {
		t.Errorf("raw text: %q", out)
	}
}

func TestPrintChoices(t *testing.T) {
	under := []model.ProcessMatch{{PID: 11}, {PID: 12}, {PID: 13}, {PID: 14}, {PID: 15}, {PID: 16}, {PID: 17}, {PID: 18}, {PID: 19}, {PID: 20}, {PID: 21}}
	list := []Listed{
		Choice(chainOf("init", 1, "node|node master.js", 10), under),
		Choice(chainOf("init", 1, "node|node master.js", 30), nil),
		Choice(chainOf("init", 1, "bash|-bash", 2, "node|node vite", 40), nil),
		Choice(chainOf("init", 1, "bash|-bash", 2, "node|node vite", 41), nil),
		Choice(chainOf("init", 1, "bash|-bash", 2, "node|node test", 42), nil),
	}
	near := []model.NearMatch{{PID: 90, Command: "node_exporter"}}
	want := `Multiple matching processes found:

[1] init (pid 1) → node (pid 10), and 11 under it (pid 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21)
    node master.js
[2] init (pid 1) → node (pid 30)
    node master.js
[3] init (pid 1) → bash (pid 2) → node (pid 40, 41)
    node vite
[4] init (pid 1) → bash (pid 2) → node (pid 42)
    node test

Near matches: node_exporter (pid 90)

Re-run with:
  witr --pid <pid>

Or explain every match:
  witr all node
`
	var b strings.Builder
	PrintChoices(NewPrinter(&b), "node", list, near, nil, "witr --pid <pid>", "witr all node", false)
	if b.String() != want {
		t.Errorf("got:\n%s\nwant:\n%s", b.String(), want)
	}

	// Two command lines that only differ past what a list shows aren't alike.
	long := "java " + strings.Repeat("x", maxCommandLine)
	b.Reset()
	PrintChoices(NewPrinter(&b), "node", []Listed{Choice(chainOf("java|"+long+" a", 5), nil), Choice(chainOf("java|"+long+" b", 6), nil)}, nil, nil, "witr --pid <pid>", "", false)
	if !strings.Contains(b.String(), "\n[2] java (pid 6)\n") || strings.Contains(b.String(), "Or explain") {
		t.Errorf("long command lines:\n%s", b.String())
	}

	// Every match stands out, also inside a chain.
	b.Reset()
	PrintChoices(NewPrinter(&b), "node", []Listed{Choice(chainOf("systemd|init", 1), nil), Choice(chainOf("systemd|init", 1, "systemd|systemd --user", 9), nil)}, nil, nil, "p", "", true)
	bold := func(s string) string { return string(ColorBold) + s + string(ColorReset) }
	if out := b.String(); strings.Count(out, bold("systemd")) != 2 || !strings.Contains(out, "    pid 1: init\n    pid 9: systemd --user\n") {
		t.Errorf("linked:\n%q", out)
	}
}
