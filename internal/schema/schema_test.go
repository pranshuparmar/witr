package schema

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/pranshuparmar/witr/internal/output"
	"github.com/pranshuparmar/witr/pkg/model"
)

const root = "../.."

// The schemas on the site must be what the types and their comments say.
func TestSchemasAreCurrent(t *testing.T) {
	files, err := Generate(root)
	if err != nil {
		t.Fatal(err)
	}
	for name, want := range files {
		got, err := os.ReadFile(filepath.Join(root, Dir, name))
		if err != nil {
			t.Error(err)
			continue
		}
		// A Windows checkout may have CRLF line endings.
		if !bytes.Equal(bytes.ReplaceAll(got, []byte("\r\n"), []byte("\n")), want) {
			t.Errorf("%s/%s is out of date: run \"make schema\"", Dir, name)
		}
	}
}

func load(t *testing.T) Set {
	t.Helper()
	set, err := Load(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(set) != len(output.Documents()) {
		t.Fatalf("%d schemas for %d documents", len(set), len(output.Documents()))
	}
	return set
}

func document(t *testing.T, s string, err error) string {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// With nothing known about a process, every document must still follow its
// schema: a list that is always there is [], never null.
func TestEmptyDocuments(t *testing.T) {
	set := load(t)
	named := map[string]bool{}
	check := func(what, s string) {
		t.Helper()
		if p := set.Check([]byte(s)); len(p) > 0 {
			t.Errorf("%s: %s\n%s", what, strings.Join(p, "\n"), s)
		}
		for name := range set {
			if strings.Contains(s, `"$schema": "`+output.SchemaURL(name)+`"`) {
				named[name] = true
			}
		}
	}
	pid := model.Target{Type: model.TargetPID, Value: "1"}
	for _, r := range []model.Result{
		{},
		{
			Ancestry: []model.Process{{}}, Children: []model.Process{{}}, Notes: []string{""},
			Process:     model.Process{Sockets: []model.Socket{{}}, Memory: &model.MemoryInfo{}, IO: &model.IOStats{}},
			FileContext: &model.FileContext{}, ResourceContext: &model.ResourceContext{}, SocketInfo: &model.SocketInfo{},
			Container: &model.ContainerMatch{}, Clues: []model.Clue{{}}, MatchedBy: "name", NearMatches: []model.NearMatch{{}},
			Login: &model.SSHLogin{}, LastExit: &model.Ending{}, NotRunning: []model.Ending{{}}, Suggestions: []model.Suggestion{{Args: []string{}}},
		},
	} {
		r.Target = pid
		s, err := output.ToJSON(r)
		check("report", document(t, s, err))
		s, err = output.ToShortJSON(r)
		check("short", document(t, s, err))
		s, err = output.ToTreeJSON(r)
		check("tree", document(t, s, err))
		s, err = output.ToWarningsJSON(r)
		check("warnings", document(t, s, err))
		s, err = output.ToEnvJSON(r)
		check("env", document(t, s, err))
		for view := output.AllStandard; view <= output.AllSummaryTree; view++ {
			for _, snap := range []model.Snapshot{{}, {Results: []model.Result{r}, CapturedAt: time.Now(), HiddenPorts: []model.ListeningPort{{Addresses: []string{}}}, Errors: []model.SnapshotError{{}}, Notes: []string{""}}} {
				s, err := output.AllToJSON(snap, view)
				check("all", document(t, s, err))
			}
		}
	}
	s, err := output.ContainerFallbackToJSON("container x", &model.ContainerMatch{}, nil, nil, "")
	check("container", document(t, s, err))
	for _, matches := range []any{nil, []output.Candidate{{}}, []*model.ContainerMatch{{}}} {
		s, err := output.ToFailureJSON(output.Failure{
			Target: pid, Error: "error", Matches: matches, NotRunning: []model.Ending{{}}, NearMatches: []model.NearMatch{{}},
			Suggestions: []model.Suggestion{{Args: []string{}}}, Notes: []string{""},
		})
		check("failure", document(t, s, err))
	}
	for _, r := range []model.DownReport{{}, {Error: "error", Suggestions: []model.Suggestion{{Args: []string{}}}}, {Since: time.Now(), Down: []model.Ending{{}}, Notes: []string{""}}} {
		s, err := output.DownToJSON(r)
		check("down", document(t, s, err))
	}
	for name := range set {
		if !named[name] {
			t.Errorf("no document named the schema %s", name)
		}
	}
}

// The playground's documents, which are witr's own for its two machines.
func TestFixtures(t *testing.T) {
	set := load(t)
	names, _ := filepath.Glob(filepath.Join(root, "docs", "fixtures", "*.json"))
	checked := 0
	for _, name := range names {
		if strings.HasPrefix(filepath.Base(name), "_") {
			continue
		}
		data, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		checked++
		for _, p := range set.Check(data) {
			t.Errorf("%s: %s", filepath.Base(name), p)
		}
	}
	if checked < 50 {
		t.Errorf("only %d fixtures found", checked)
	}
}

// Check has to notice what the tests above rely on it for.
func TestCheck(t *testing.T) {
	set := load(t)
	r := model.Result{Ancestry: []model.Process{{PID: 1}}, Process: model.Process{PID: 1, StartedAt: time.Now()}}
	good, err := output.ToJSON(r)
	if err != nil {
		t.Fatal(err)
	}
	if p := set.Check([]byte(good)); len(p) > 0 {
		t.Fatal(p)
	}
	for _, tc := range []struct{ old, new, want string }{
		{`"PID": 1`, `"PID": "1"`, "string, want integer"},
		{`"PID": 1`, `"PID": 1.5`, "number, want integer"},
		{`"PID": 1`, `"Pid": 1`, "PID is missing"},
		{`"PID": 1`, `"PID": 1, "New": 1`, "the schema doesn't have it"},
		{`"Sockets": []`, `"Sockets": null`, "null, want array"},
		{`"Details": {}`, `"Details": null`, "null, want object"},
		{`"MemoryRSS": 0`, `"MemoryRSS": -1`, "-1 is under 0"},
		{`"StartedAt": "`, `"StartedAt": "x`, "isn't a time"},
		{`"SocketInfo": null`, `"SocketInfo": 1`, "SocketInfo: "},
		{`schema/1/report.json`, `schema/2/report.json`, "schema/2/report.json"},
		{`schema/1/report.json`, `schema/1/other.json`, "it names no schema"},
	} {
		bad := strings.Replace(good, tc.old, tc.new, 1)
		if bad == good {
			t.Errorf("%s isn't in the document", tc.old)
			continue
		}
		for _, doc := range []string{bad, "[" + good + ", " + bad + "]"} {
			if p := strings.Join(set.Check([]byte(doc)), "\n"); !strings.Contains(p, tc.want) {
				t.Errorf("%s instead of %s: got %q, want %q", tc.new, tc.old, p, tc.want)
			}
		}
	}
	for doc, want := range map[string]string{
		`{"PID": 1}`:   "it names no schema",
		`[{"PID": 1}]`: "[0]: it names no schema",
		`[[]]`:         "[0]: it names no schema",
		`[] []`:        "more after",
		`{`:            "EOF",
		`"$schema"`:    "it names no schema",
	} {
		if p := strings.Join(set.Check([]byte(doc)), "\n"); !strings.Contains(p, want) {
			t.Errorf("%s: got %q, want %q", doc, p, want)
		}
	}
}

// A schema stays valid for what earlier releases printed.
func TestExtend(t *testing.T) {
	str, list := &schema{Type: "string"}, &schema{Type: "array", Items: &schema{Type: "string"}}
	object := func(required string, ps ...property) *schema {
		return &schema{Type: "object", Properties: ps, Required: strings.Fields(required)}
	}
	with := func(def *schema) *schema {
		s := object("A", property{"A", str})
		s.Defs = properties{{"D", def}}
		return s
	}
	words := func(w ...string) *schema { return &schema{Type: "string", Examples: w} }
	before := object("A B", property{"A", str}, property{"B", list}, property{"C", str})
	for _, tc := range []struct {
		name          string
		before, after *schema
		required      []string
		err           string
	}{
		{"the same", before, object("A B", property{"A", str}, property{"B", list}, property{"C", str}), []string{"A", "B"}, ""},
		{"a field added", before, object("N A B", property{"N", str}, property{"A", str}, property{"B", list}, property{"C", str}), []string{"A", "B"}, ""},
		{"a field now always there", before, object("A B C", property{"A", str}, property{"B", list}, property{"C", str}), []string{"A", "B"}, ""},
		{"a field gone", before, object("A B", property{"A", str}, property{"B", list}), nil, "C is gone"},
		{"a field left out", before, object("A", property{"A", str}, property{"B", list}, property{"C", str}), nil, "B was always there"},
		{"another type", before, object("A B", property{"A", list}, property{"B", list}, property{"C", str}), nil, "A was string and is a list of string"},
		{"now null", before, object("A B", property{"A", str}, property{"B", &schema{AnyOf: []*schema{list, {Type: "null"}}}}, property{"C", str}), nil, "B was a list of string and is a list of string or null"},
		{"another kind of document", before, list, nil, "it was object and is a list of string"},
		{"a word gone", object("", property{"A", words("a", "b")}), object("", property{"A", words("a", "c")}), nil, `A no longer has the value "b"`},
		{"a word added", object("", property{"A", words("a")}), object("", property{"A", words("a", "b")}), nil, ""},
		{"in a definition", with(before), with(object("A B", property{"A", str}, property{"B", list})), nil, "D.C is gone"},
	} {
		err := tc.after.extend(tc.before)
		if tc.err != "" {
			if err == nil || !strings.Contains(err.Error(), tc.err) {
				t.Errorf("%s: %v, want %q", tc.name, err, tc.err)
			}
			continue
		}
		if err != nil || !slices.Equal(tc.after.Required, tc.required) {
			t.Errorf("%s: %v, required %v, want %v", tc.name, err, tc.after.Required, tc.required)
		}
	}
}

// The schemas may be deleted and made anew, but not to say something else than
// a release's did.
func TestSince(t *testing.T) {
	files, err := Generate(root)
	if err != nil {
		t.Fatal(err)
	}
	copyTo := func(t *testing.T, skip string, edit func(string) string) string {
		t.Helper()
		dir := t.TempDir()
		if err := os.MkdirAll(filepath.Join(dir, Dir), 0o755); err != nil {
			t.Fatal(err)
		}
		for name, data := range files {
			if name == skip {
				continue
			}
			if err := os.WriteFile(filepath.Join(dir, Dir, name), []byte(edit(string(data))), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		return dir
	}
	same := func(s string) string { return s }
	replace := func(old, with string) func(string) string {
		return func(s string) string { return strings.ReplaceAll(s, old, with) }
	}
	for _, tc := range []struct {
		name           string
		released, here func(string) string
		skip, want     string
	}{
		{"nothing changed", same, same, "", ""},
		{"a schema gone", same, same, "tree.json", "tree.json"},
		{"a field renamed", same, replace(`"GitRepo"`, `"GitName"`), "", "Process.GitRepo is gone"},
		{"a value renamed", same, replace(`"windows_service"`, `"windows-service"`), "", `no longer has the value "windows_service"`},
		{"a field added as required", replace(`"GitRepo",`, ``), same, "", "Process.GitRepo is required"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := Since(copyTo(t, tc.skip, tc.here), copyTo(t, "", tc.released))
			if tc.want == "" && err != nil || tc.want != "" && (err == nil || !strings.Contains(err.Error(), tc.want)) {
				t.Errorf("got %v, want %q", err, tc.want)
			}
		})
	}
	if err := Since(root, t.TempDir()); err == nil {
		t.Error("a folder without schemas passed")
	}
}

// A field that encoding/json doesn't print isn't in the schema.
func TestUnexportedFields(t *testing.T) {
	for _, d := range output.Documents() {
		data, err := os.ReadFile(filepath.Join(root, Dir, d.Name+".json"))
		if err != nil {
			t.Fatal(err)
		}
		var s *schema
		if err := decode(data, &s); err != nil {
			t.Fatal(err)
		}
		for _, def := range append(properties{{"", s}}, s.Defs...) {
			for _, p := range def.Properties {
				if c := p.name[0]; c != '$' && (c < 'A' || c > 'Z') {
					t.Errorf("%s: %s.%s", d.Name, def.name, p.name)
				}
			}
		}
	}
}
