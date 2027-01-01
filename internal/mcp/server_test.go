package mcp

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"reflect"
	"strings"
	"testing"
	"time"
)

// echo answers with the arguments it was given; fail says it couldn't.
func testServer() *Server {
	return &Server{
		Name: "witr", Version: "1.2.3", Instructions: "how to",
		Tools: []Tool{
			{Name: "echo", Title: "Echo", Description: "d", InputSchema: map[string]any{"type": "object"},
				Call: func(_ context.Context, args json.RawMessage) Answer { return Answer{Text: string(args)} }},
			{Name: "fail", Title: "Fail", Description: "d", InputSchema: map[string]any{"type": "object"},
				Call: func(context.Context, json.RawMessage) Answer { return Answer{Text: "no", Failed: true} }},
		},
	}
}

// talk sends the lines to a server and returns the lines it answered.
func talk(t *testing.T, lines ...string) []string {
	t.Helper()
	var out strings.Builder
	if err := testServer().Serve(strings.NewReader(strings.Join(lines, "\n")), &out); err != nil {
		t.Fatal(err)
	}
	if out.Len() == 0 {
		return nil
	}
	text, ended := strings.CutSuffix(out.String(), "\n")
	if !ended {
		t.Errorf("the last answer isn't a whole line: %q", text)
	}
	return strings.Split(text, "\n")
}

// at follows a path of keys and indexes into decoded JSON.
func at(v any, path ...any) any {
	for _, step := range path {
		switch s := step.(type) {
		case string:
			m, _ := v.(map[string]any)
			v = m[s]
		case int:
			l, _ := v.([]any)
			if s >= len(l) {
				return nil
			}
			v = l[s]
		}
	}
	return v
}

func decode(t *testing.T, line string) any {
	t.Helper()
	var v any
	if err := json.Unmarshal([]byte(line), &v); err != nil {
		t.Fatalf("not JSON: %v\n%s", err, line)
	}
	return v
}

const currentMeta = `"_meta":{"io.modelcontextprotocol/protocolVersion":"2026-07-28","io.modelcontextprotocol/clientCapabilities":{}}`

func TestHandshakeVersions(t *testing.T) {
	for asked, want := range map[string]string{
		"2024-11-05": "2024-11-05",
		"2025-03-26": "2025-03-26",
		"2025-06-18": "2025-06-18",
		"2025-11-25": "2025-11-25",
		"2026-07-28": "2025-11-25", // has no handshake
		"2031-01-01": "2025-11-25",
		"":           "2025-11-25",
	} {
		out := talk(t, fmt.Sprintf(`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":%q,"capabilities":{},"clientInfo":{"name":"x","version":"1"}}}`, asked),
			`{"jsonrpc":"2.0","method":"notifications/initialized"}`)
		if len(out) != 1 {
			t.Fatalf("%s: want one answer, got %q", asked, out)
		}
		r := at(decode(t, out[0]), "result")
		if at(r, "protocolVersion") != want || at(r, "serverInfo", "name") != "witr" || at(r, "serverInfo", "version") != "1.2.3" ||
			at(r, "instructions") != "how to" || at(r, "capabilities", "tools") == nil {
			t.Errorf("asked for %q, want %q: %s", asked, want, out[0])
		}
	}
}

// The older form's results stay as those versions define them; the current
// one's carry a type, who answered and how long they may be kept.
func TestResultsFollowTheRequestsForm(t *testing.T) {
	out := talk(t,
		`{"jsonrpc":"2.0","id":1,"method":"tools/list"}`,
		`{"jsonrpc":"2.0","id":2,"method":"tools/list","params":{`+currentMeta+`}}`,
		`{"jsonrpc":"2.0","id":3,"method":"server/discover","params":{`+currentMeta+`}}`,
		`{"jsonrpc":"2.0","id":4,"method":"tools/list","params":{"_meta":{"io.modelcontextprotocol/protocolVersion":"2025-11-25"}}}`,
	)
	if len(out) != 4 {
		t.Fatalf("want 4 answers, got %q", out)
	}
	for _, i := range []int{0, 3} {
		r := at(decode(t, out[i]), "result")
		if at(r, "resultType") != nil || at(r, "_meta") != nil || at(r, "ttlMs") != nil {
			t.Errorf("an older form's result has the current one's fields: %s", out[i])
		}
	}
	for _, i := range []int{1, 2} {
		r := at(decode(t, out[i]), "result")
		if at(r, "resultType") != "complete" || at(r, "_meta", "io.modelcontextprotocol/serverInfo", "name") != "witr" ||
			at(r, "ttlMs") == nil || at(r, "cacheScope") != "public" {
			t.Errorf("the current form's result lacks its fields: %s", out[i])
		}
	}
	tool := at(decode(t, out[0]), "result", "tools", 0)
	if at(tool, "name") != "echo" || at(tool, "inputSchema", "type") != "object" ||
		at(tool, "annotations", "readOnlyHint") != true || at(tool, "annotations", "destructiveHint") != false {
		t.Errorf("tool: %v", tool)
	}
	if got := at(decode(t, out[2]), "result", "supportedVersions"); !reflect.DeepEqual(got, []any{"2026-07-28", "2025-11-25", "2025-06-18", "2025-03-26", "2024-11-05"}) {
		t.Errorf("supportedVersions = %v", got)
	}
}

func TestToolCalls(t *testing.T) {
	out := talk(t,
		`{"jsonrpc":"2.0","id":"a","method":"tools/call","params":{"name":"echo","arguments":{"x":"<\n>"}}}`,
		`{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"echo"}}`,
		`{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"fail","arguments":{},`+currentMeta+`}}`,
	)
	if len(out) != 3 {
		t.Fatalf("want 3 answers, got %q", out)
	}
	first := decode(t, out[0])
	if at(first, "id") != "a" || at(first, "result", "content", 0, "type") != "text" ||
		at(first, "result", "content", 0, "text") != `{"x":"<\n>"}` || at(first, "result", "isError") != false {
		t.Errorf("first: %s", out[0])
	}
	if strings.Contains(out[0], `\u003c`) {
		t.Errorf("< shouldn't be escaped: %s", out[0])
	}
	if at(decode(t, out[1]), "result", "content", 0, "text") != "{}" {
		t.Errorf("missing arguments should read as none: %s", out[1])
	}
	third := decode(t, out[2])
	if at(third, "result", "isError") != true || at(third, "result", "resultType") != "complete" || at(third, "result", "ttlMs") != nil {
		t.Errorf("third: %s", out[2])
	}
}

func TestErrors(t *testing.T) {
	for _, tc := range []struct {
		name, line string
		id         any
		code       float64
	}{
		{"not JSON", `{"jsonrpc":`, nil, codeParse},
		{"not JSON in a list", `[1,`, nil, codeParse},
		{"not a message", `42`, nil, codeInvalidRequest},
		{"an empty list", `[]`, nil, codeInvalidRequest},
		{"no id nor method", `{"jsonrpc":"2.0"}`, nil, codeInvalidRequest},
		{"a null id", `{"jsonrpc":"2.0","id":null,"method":"ping"}`, nil, codeInvalidRequest},
		{"an object as id", `{"jsonrpc":"2.0","id":{},"method":"ping"}`, nil, codeInvalidRequest},
		{"no version", `{"id":1,"method":"ping"}`, 1.0, codeInvalidRequest},
		{"no method", `{"jsonrpc":"2.0","id":1}`, 1.0, codeInvalidRequest},
		{"an unknown method", `{"jsonrpc":"2.0","id":1,"method":"resources/list"}`, 1.0, codeMethodNotFound},
		{"an unknown tool", `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"kill"}}`, 1.0, codeInvalidParams},
		{"params that aren't an object", `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":[1]}`, 1.0, codeInvalidParams},
		{"discover without a version", `{"jsonrpc":"2.0","id":1,"method":"server/discover"}`, 1.0, codeInvalidParams},
		{"a version that isn't text", `{"jsonrpc":"2.0","id":1,"method":"tools/list","params":{"_meta":{"io.modelcontextprotocol/protocolVersion":3}}}`, 1.0, codeInvalidParams},
		{"no capabilities", `{"jsonrpc":"2.0","id":1,"method":"tools/list","params":{"_meta":{"io.modelcontextprotocol/protocolVersion":"2026-07-28"}}}`, 1.0, codeInvalidParams},
		{"a handshake in the current form", `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{` + currentMeta + `}}`, 1.0, codeMethodNotFound},
		{"a ping in the current form", `{"jsonrpc":"2.0","id":1,"method":"ping","params":{` + currentMeta + `}}`, 1.0, codeMethodNotFound},
	} {
		out := talk(t, tc.line)
		if len(out) != 1 {
			t.Errorf("%s: want one answer, got %q", tc.name, out)
			continue
		}
		v := decode(t, out[0])
		if at(v, "id") != tc.id || at(v, "error", "code") != tc.code || at(v, "error", "message") == "" || at(v, "result") != nil {
			t.Errorf("%s: want id %v and code %v, got %s", tc.name, tc.id, tc.code, out[0])
		}
	}
}

// A client that asks in a version not served learns which are.
func TestUnsupportedVersion(t *testing.T) {
	out := talk(t, `{"jsonrpc":"2.0","id":1,"method":"tools/list","params":{"_meta":{"io.modelcontextprotocol/protocolVersion":"2031-01-01","io.modelcontextprotocol/clientCapabilities":{}}}}`)
	e := at(decode(t, out[0]), "error")
	if at(e, "code") != float64(codeUnsupportedVersion) || at(e, "data", "requested") != "2031-01-01" || at(e, "data", "supported", 0) != "2026-07-28" {
		t.Errorf("got %s", out[0])
	}
}

func TestNoAnswer(t *testing.T) {
	for _, line := range []string{
		``, `   `,
		`{"jsonrpc":"2.0","method":"notifications/initialized"}`,
		`{"jsonrpc":"2.0","method":"tools/call","params":{"name":"echo"}}`,
		`{"jsonrpc":"2.0","method":"notifications/cancelled","params":{"requestId":9}}`,
		`{"jsonrpc":"2.0","method":"notifications/cancelled","params":[]}`,
		`{"jsonrpc":"2.0","id":7,"result":{}}`,
		`{"jsonrpc":"2.0","id":7,"error":{"code":1,"message":"x"}}`,
		`[{"jsonrpc":"2.0","method":"notifications/initialized"}]`,
	} {
		if out := talk(t, line); out != nil {
			t.Errorf("%q should get no answer, got %q", line, out)
		}
	}
}

// 2025-03-26 clients may send several messages as a list, answered as one.
func TestListOfMessages(t *testing.T) {
	out := talk(t, `[{"jsonrpc":"2.0","id":1,"method":"ping"},{"jsonrpc":"2.0","method":"x"},{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"echo"}},{"jsonrpc":"2.0","id":3,"method":"nope"}]`)
	if len(out) != 1 {
		t.Fatalf("want one line, got %q", out)
	}
	list, _ := decode(t, out[0]).([]any)
	if len(list) != 3 || at(list[0], "id") != 1.0 || at(list[1], "id") != 2.0 || at(list[2], "error", "code") != float64(codeMethodNotFound) ||
		at(list[0], "jsonrpc") != "2.0" {
		t.Errorf("got %s", out[0])
	}
	if result, ok := at(list[0], "result").(map[string]any); !ok || len(result) != 0 {
		t.Errorf("a ping's result should be {}: %s", out[0])
	}
}

// While a tool works, other requests are answered and calls can be cancelled:
// one that waits never runs, and one that runs is told to stop and gets no
// answer.
func TestSlowCall(t *testing.T) {
	started, release := make(chan string), make(chan bool)
	s := testServer()
	s.Tools[0].Call = func(ctx context.Context, args json.RawMessage) Answer {
		started <- string(args)
		select {
		case <-ctx.Done(): // cancelled, so it needn't be waited for
		case <-release:
		}
		return Answer{Text: "done"}
	}
	inR, inW := io.Pipe()
	outR, outW := io.Pipe()
	served := make(chan error, 1)
	go func() {
		err := s.Serve(inR, outW)
		_ = outW.Close()
		served <- err
	}()
	lines := make(chan string)
	go func() {
		for scan := bufio.NewScanner(outR); scan.Scan(); {
			lines <- scan.Text()
		}
		close(lines)
	}()
	send := func(line string) {
		if _, err := io.WriteString(inW, line+"\n"); err != nil {
			t.Error(err)
		}
	}
	next := func(what string) string {
		select {
		case l := <-lines:
			return l
		case <-time.After(10 * time.Second):
			t.Fatalf("no answer: %s", what)
			return ""
		}
	}
	call := func(id int) string {
		return fmt.Sprintf(`{"jsonrpc":"2.0","id":%d,"method":"tools/call","params":{"name":"echo","arguments":{"n":%d}}}`, id, id)
	}

	send(call(1))
	if got := <-started; got != `{"n":1}` {
		t.Fatalf("started %s", got)
	}
	send(call(2))
	send(call(3))
	send(`{"jsonrpc":"2.0","id":4,"method":"ping"}`)
	if l := next("a ping during a call"); at(decode(t, l), "id") != 4.0 {
		t.Errorf("want the ping's answer first, got %s", l)
	}
	send(`{"jsonrpc":"2.0","method":"notifications/cancelled","params":{"requestId":2}}`)
	send(`{"jsonrpc":"2.0","method":"notifications/cancelled","params":{"requestId":1,"reason":"x"}}`)
	send(`{"jsonrpc":"2.0","id":5,"method":"ping"}`) // read after the two above
	next("the second ping")
	if got := <-started; got != `{"n":3}` {
		t.Errorf("a cancelled call that waited should not run, started %s", got)
	}
	// The app closing its end lets the call finish.
	if err := inW.Close(); err != nil {
		t.Error(err)
	}
	release <- true
	if l := next("the call read before the end"); at(decode(t, l), "id") != 3.0 {
		t.Errorf("only the third call should be answered, got %s", l)
	}
	if l, more := <-lines; more {
		t.Errorf("unexpected answer: %s", l)
	}
	if err := <-served; err != nil {
		t.Error(err)
	}
}

type brokenWriter struct{}

func (brokenWriter) Write([]byte) (int, error) { return 0, io.ErrClosedPipe }

func TestAnswersThatCantBeWritten(t *testing.T) {
	err := testServer().Serve(strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"ping"}`), brokenWriter{})
	if err == nil {
		t.Error("an answer that can't be written should be reported")
	}
}
