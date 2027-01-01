package schema

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

// Set is the published schemas by name.
type Set map[string]*schema

// Load reads the schemas of the repository at root.
func Load(root string) (Set, error) {
	names, err := filepath.Glob(filepath.Join(root, Dir, "*.json"))
	if err != nil {
		return nil, err
	}
	set := Set{}
	for _, name := range names {
		data, err := os.ReadFile(name)
		if err != nil {
			return nil, err
		}
		var s *schema
		if err := decode(data, &s); err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		set[strings.TrimSuffix(filepath.Base(name), ".json")] = s
	}
	return set, nil
}

// Check says what is wrong with a document that witr printed, against the
// schema that it names. A field that the schema doesn't have is wrong too,
// although the schemas allow it: witr's own schemas have all of them. With
// several targets, each entry of the list names its own.
func (set Set) Check(data []byte) (problems []string) {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	var v any
	if err := dec.Decode(&v); err != nil {
		return []string{err.Error()}
	}
	if dec.More() {
		return []string{"there is more after the document"}
	}
	list, isList := v.([]any)
	if !isList {
		return set.document(v, "")
	}
	for i, e := range list {
		problems = append(problems, set.document(e, fmt.Sprintf("[%d]", i))...)
	}
	return problems
}

func (set Set) document(v any, at string) []string {
	o, _ := v.(map[string]any)
	url, _ := o["$schema"].(string)
	s := set[strings.TrimSuffix(path.Base(url), ".json")]
	if s == nil {
		return []string{at + ": it names no schema"}
	}
	c := checker{root: s}
	c.check(s, v, at)
	return c.problems
}

type checker struct {
	root     *schema
	problems []string
}

func (c *checker) fail(at, format string, args ...any) {
	c.problems = append(c.problems, at+": "+fmt.Sprintf(format, args...))
}

func (c *checker) check(s *schema, v any, at string) {
	if s.Ref != "" {
		name := strings.TrimPrefix(s.Ref, "#/$defs/")
		def := c.root.Defs.get(name)
		if def == nil {
			c.fail(at, "the schema doesn't define %s", name)
			return
		}
		s = def
	}
	if len(s.AnyOf) > 0 {
		var closest []string
		for i, option := range s.AnyOf {
			try := checker{root: c.root}
			try.check(option, v, at)
			if len(try.problems) == 0 {
				return
			}
			if i == 0 || len(try.problems) < len(closest) {
				closest = try.problems
			}
		}
		c.problems = append(c.problems, closest...)
		return
	}
	is := ""
	switch x := v.(type) {
	case nil:
		is = "null"
	case bool:
		is = "boolean"
	case string:
		is = "string"
		if s.Const != "" && x != s.Const {
			c.fail(at, "%q, want %q", x, s.Const)
		}
		if s.Format == "date-time" {
			if _, err := time.Parse(time.RFC3339Nano, x); err != nil {
				c.fail(at, "%q isn't a time", x)
			}
		}
	case json.Number:
		is = "number"
		if s.Type == "integer" && !strings.ContainsAny(x.String(), ".eE") {
			is = "integer"
		}
		if n, err := x.Float64(); err == nil && s.Minimum != nil && n < float64(*s.Minimum) {
			c.fail(at, "%s is under %d", x, *s.Minimum)
		}
	case []any:
		is = "array"
		for i, e := range x {
			if s.Items != nil {
				c.check(s.Items, e, fmt.Sprintf("%s[%d]", at, i))
			}
		}
	case map[string]any:
		is = "object"
		if s.Type != is {
			break
		}
		for _, name := range s.Required {
			if _, ok := x[name]; !ok {
				c.fail(at, "%s is missing", name)
			}
		}
		for name, e := range x {
			field := strings.TrimPrefix(at+"."+name, ".")
			if p := s.Properties.get(name); p != nil {
				c.check(p, e, field)
			} else if s.Values != nil {
				c.check(s.Values, e, field)
			} else {
				c.fail(field, "the schema doesn't have it")
			}
		}
		slices.Sort(c.problems)
	}
	if is != s.Type {
		c.fail(at, "%s, want %s", is, s.Type)
	}
}
