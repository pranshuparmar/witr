// Package schema makes the JSON schemas of witr's --json output, which are in
// docs/schema/1 and served by the project's site, and checks output against
// them. witr itself doesn't use it: a document only names its schema.
//
// The schemas come from the Go types that are marshalled, and their
// descriptions from the comments on those types' fields. Each address stays
// valid for every release that printed it, so a schema only grows: a field
// that a later release adds is never required, since the output of earlier
// ones doesn't have it, and a change that would fail their output is refused.
package schema

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/pranshuparmar/witr/internal/output"
)

// Dir is where the schemas are in the repository.
const Dir = "docs/schema/1"

const (
	module  = "github.com/pranshuparmar/witr/"
	dialect = "https://json-schema.org/draft/2020-12/schema"
)

// Generate returns the schema files by name. root is the repository, whose
// sources have the descriptions, and whose schemas as they are now the new
// ones may only add to.
func Generate(root string) (map[string][]byte, error) {
	files := map[string][]byte{}
	src := &sources{root: root, packages: map[string]*comments{}}
	var errs []error
	for _, doc := range output.Documents() {
		s, err := build(doc, src)
		if err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", doc.Name, err))
			continue
		}
		name := doc.Name + ".json"
		old, err := os.ReadFile(filepath.Join(root, Dir, name))
		switch {
		case err == nil:
			var before *schema
			if err := decode(old, &before); err != nil {
				return nil, fmt.Errorf("%s: %w", name, err)
			}
			if err := s.extend(before); err != nil {
				errs = append(errs, fmt.Errorf("%s: %w", doc.Name, err))
			}
		case !errors.Is(err, os.ErrNotExist):
			return nil, err
		}
		data, err := s.file()
		if err != nil {
			return nil, err
		}
		files[name] = data
	}
	published, err := filepath.Glob(filepath.Join(root, Dir, "*"))
	if err != nil {
		return nil, err
	}
	for _, path := range published {
		if name := filepath.Base(path); files[name] == nil && len(errs) == 0 {
			errs = append(errs, fmt.Errorf("%s is the schema of no document: if a release printed its address, keep the document in output.Documents, and delete the file only if none did", name))
		}
	}
	return files, errors.Join(errs...)
}

// Since says how the schemas in root would fail what a release printed, whose
// repository is at released: one of its schemas is gone, or says something
// else. Generate can't tell when a schema was deleted and made anew.
func Since(root, released string) error {
	names, err := filepath.Glob(filepath.Join(released, Dir, "*.json"))
	if err != nil {
		return err
	}
	if len(names) == 0 {
		return fmt.Errorf("no schemas in %s", filepath.Join(released, Dir))
	}
	read := func(path string) (s *schema, err error) {
		data, err := os.ReadFile(path)
		if err == nil {
			err = decode(data, &s)
		}
		return s, err
	}
	var errs []error
	for _, path := range names {
		name := filepath.Base(path)
		before, err := read(path)
		if err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
		now, err := read(filepath.Join(root, Dir, name))
		if err != nil {
			errs = append(errs, err)
			continue
		}
		wasRequired := map[string][]string{"": slices.Clone(now.Required)}
		for _, d := range now.Defs {
			wasRequired[d.name] = slices.Clone(d.Required)
		}
		if err := now.extend(before); err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", name, err))
			continue
		}
		// extend drops what the release didn't always print.
		dropped := func(where string, was, is []string) {
			for _, field := range was {
				if !slices.Contains(is, field) {
					errs = append(errs, fmt.Errorf("%s: %s%s is required, and the release didn't always print it", name, where, field))
				}
			}
		}
		dropped("", wasRequired[""], now.Required)
		for _, d := range now.Defs {
			dropped(d.name+".", wasRequired[d.name], d.Required)
		}
	}
	return errors.Join(errs...)
}

// schema is the part of JSON Schema that witr's output needs, in the order a
// reader wants it.
type schema struct {
	Dialect     string     `json:"$schema,omitempty"`
	ID          string     `json:"$id,omitempty"`
	Title       string     `json:"title,omitempty"`
	Description string     `json:"description,omitempty"`
	Ref         string     `json:"$ref,omitempty"`
	AnyOf       []*schema  `json:"anyOf,omitempty"`
	Type        string     `json:"type,omitempty"`
	Format      string     `json:"format,omitempty"`
	Const       string     `json:"const,omitempty"`
	Examples    []string   `json:"examples,omitempty"`
	Minimum     *int       `json:"minimum,omitempty"`
	Items       *schema    `json:"items,omitempty"`
	Values      *schema    `json:"additionalProperties,omitempty"` // of a map
	Properties  properties `json:"properties,omitempty"`
	Required    []string   `json:"required,omitempty"`
	Defs        properties `json:"$defs,omitempty"`
}

func (s *schema) file() ([]byte, error) {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	err := enc.Encode(s)
	return b.Bytes(), err
}

// decode reads a schema, and refuses keywords that this package doesn't know.
func decode(data []byte, v any) error {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	return dec.Decode(v)
}

type property struct {
	name string
	*schema
}

// properties are schemas by name that keep their order in JSON.
type properties []property

func (ps properties) get(name string) *schema {
	for _, p := range ps {
		if p.name == name {
			return p.schema
		}
	}
	return nil
}

func (ps properties) MarshalJSON() ([]byte, error) {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	for i, p := range ps {
		b.WriteByte("{,"[min(i, 1)])
		if err := enc.Encode(p.name); err != nil {
			return nil, err
		}
		b.WriteByte(':')
		if err := enc.Encode(p.schema); err != nil {
			return nil, err
		}
	}
	b.WriteByte('}')
	return b.Bytes(), nil
}

func (ps *properties) UnmarshalJSON(data []byte) error {
	var m map[string]*schema
	if err := decode(data, &m); err != nil {
		return err
	}
	for _, name := range slices.Sorted(maps.Keys(m)) {
		*ps = append(*ps, property{name, m[name]})
	}
	return nil
}

// builder makes one document's schema.
type builder struct {
	src    *sources
	doc    output.Document
	defs   map[string]*schema
	names  map[string]reflect.Type // which type each definition is of
	errs   []error
	either map[string]bool // the fields of doc.Either that were found
}

func build(doc output.Document, src *sources) (*schema, error) {
	b := &builder{src: src, doc: doc, defs: map[string]*schema{}, names: map[string]reflect.Type{}, either: map[string]bool{}}
	s := b.object(reflect.TypeOf(doc.Value))
	if len(s.Properties) == 0 || s.Properties[0].name != "$schema" {
		b.fail("it doesn't start with $schema")
	} else {
		s.Properties[0].schema = &schema{Description: "The address of this schema.", Type: "string", Const: output.SchemaURL(doc.Name)}
	}
	for name := range doc.Either {
		if !b.either[name] {
			b.fail("it has no field %s of type any", name)
		}
	}
	s.Dialect, s.ID = dialect, output.SchemaURL(doc.Name)
	// Tools that make types from a schema name them by its title.
	s.Title = "witr " + strings.ReplaceAll(doc.Name, "-", " ")
	s.Description = doc.About + " Printed by: " + doc.Command
	for _, name := range slices.Sorted(maps.Keys(b.defs)) {
		s.Defs = append(s.Defs, property{name, b.defs[name]})
	}
	return s, errors.Join(b.errs...)
}

func (b *builder) fail(format string, args ...any) {
	b.errs = append(b.errs, fmt.Errorf(format, args...))
}

// value is the schema of t's values, as encoding/json writes them. field is
// the name of the field that holds them.
func (b *builder) value(t reflect.Type, field string) *schema {
	if t == reflect.TypeFor[time.Time]() {
		return &schema{Type: "string", Format: "date-time"}
	}
	switch t.Kind() {
	case reflect.Pointer:
		return b.value(t.Elem(), field)
	case reflect.Struct:
		return b.ref(t)
	case reflect.Slice:
		return &schema{Type: "array", Items: b.value(t.Elem(), field)}
	case reflect.Map:
		return &schema{Type: "object", Values: b.value(t.Elem(), field)}
	case reflect.String:
		return &schema{Type: "string", Examples: b.src.values(t)}
	case reflect.Bool:
		return &schema{Type: "boolean"}
	case reflect.Int:
		return &schema{Type: "integer"}
	case reflect.Uint64:
		return &schema{Type: "integer", Minimum: new(int)}
	case reflect.Float64:
		return &schema{Type: "number"}
	case reflect.Interface:
		var kinds []*schema
		for _, v := range b.doc.Either[field] {
			kinds = append(kinds, b.value(reflect.TypeOf(v), field))
		}
		if len(kinds) > 0 {
			b.either[field] = true
			return &schema{Type: "array", Items: &schema{AnyOf: kinds}}
		}
	}
	b.fail("%s: no schema for the type %s", field, t)
	return &schema{}
}

// ref defines the struct t once and refers to it.
func (b *builder) ref(t reflect.Type) *schema {
	first, size := utf8.DecodeRuneInString(t.Name())
	name := string(unicode.ToUpper(first)) + t.Name()[size:]
	if known, ok := b.names[name]; !ok {
		b.names[name] = t
		def := b.object(t)
		def.Description = b.src.of(t).types[t.Name()]
		if def.Description == "" {
			b.fail("%s has no comment, which would describe it", t)
		}
		b.defs[name] = def
	} else if known != t {
		b.fail("%s and %s have the same name", known, t)
	}
	return &schema{Ref: "#/$defs/" + name}
}

// object is the schema of a struct, with the fields of embedded structs among
// its own, as encoding/json writes them.
func (b *builder) object(t reflect.Type) *schema {
	s := &schema{Type: "object"}
	for i := range t.NumField() {
		f := t.Field(i)
		tag, options, _ := strings.Cut(f.Tag.Get("json"), ",")
		if tag == "-" || !f.IsExported() && !f.Anonymous {
			continue
		}
		if f.Anonymous && tag == "" {
			embedded := b.object(f.Type)
			s.Properties = append(s.Properties, embedded.Properties...)
			s.Required = append(s.Required, embedded.Required...)
			continue
		}
		name := f.Name
		if tag != "" {
			name = tag
		}
		v := b.value(f.Type, name)
		// witr mcp leaves some fields out of a long answer.
		optional := strings.HasPrefix(options, "omit") || f.Tag.Get("schema") == "optional"
		if !optional {
			s.Required = append(s.Required, name)
			if f.Type.Kind() == reflect.Pointer {
				v = &schema{AnyOf: []*schema{v, {Type: "null"}}}
			}
		}
		if s.Properties.get(name) != nil {
			b.fail("%s has the field %s twice", t, name)
		}
		if name != "$schema" {
			v.Description = b.src.field(t, f.Name)
			if v.Description == "" && !plain[name] {
				b.fail("%s.%s has no comment, which would describe it", t, f.Name)
			}
		}
		s.Properties = append(s.Properties, property{name, v})
	}
	return s
}

// plain are the names that say all there is to say.
var plain = map[string]bool{
	"PID": true, "Port": true, "Hostname": true, "BootedAt": true,
	"ID": true, "Name": true, "Image": true, "ContainerID": true, "ContainerName": true,
	"Networks": true, "Mounts": true, "Command": true, "Names": true,
	"ComposeProject": true, "ComposeService": true, "ComposeConfigFile": true, "ComposeWorkingDir": true,
}

// extend makes s, for a new release, a schema that the output of earlier ones
// still follows: a field that before doesn't have is not required. It is an
// error when that isn't enough, because a field is gone or has changed.
func (s *schema) extend(before *schema) error {
	var errs []error
	each := func(where string, s, before *schema) {
		for _, p := range before.Properties {
			now := s.Properties.get(p.name)
			switch {
			case now == nil:
				errs = append(errs, fmt.Errorf("%s%s is gone", where, p.name))
			case now.shape() != p.shape():
				errs = append(errs, fmt.Errorf("%s%s was %s and is %s", where, p.name, p.shape(), now.shape()))
			case slices.Contains(before.Required, p.name) && !slices.Contains(s.Required, p.name):
				errs = append(errs, fmt.Errorf("%s%s was always there and may now be left out", where, p.name))
			}
			if now != nil {
				for _, word := range p.Examples {
					if !slices.Contains(now.Examples, word) {
						errs = append(errs, fmt.Errorf("%s%s no longer has the value %q", where, p.name, word))
					}
				}
			}
		}
		s.Required = slices.DeleteFunc(s.Required, func(name string) bool { return !slices.Contains(before.Required, name) })
	}
	each("", s, before)
	if s.shape() != before.shape() {
		errs = append(errs, fmt.Errorf("it was %s and is %s", before.shape(), s.shape()))
	}
	for _, d := range before.Defs {
		if now := s.Defs.get(d.name); now != nil {
			each(d.name+".", now, d.schema)
		}
	}
	if len(errs) > 0 {
		errs = append(errs, errors.New("that breaks what reads the output, or the schema for what earlier releases printed; when it is meant, it takes a new docs/schema/2 (output.SchemaBase)"))
	}
	return errors.Join(errs...)
}

// shape is what s accepts, apart from its fields.
func (s *schema) shape() string {
	switch {
	case s == nil:
		return "anything"
	case s.Ref != "":
		return strings.TrimPrefix(s.Ref, "#/$defs/")
	case s.Const != "":
		return strconv.Quote(s.Const)
	case s.Items != nil:
		return "a list of " + s.Items.shape()
	case s.Values != nil:
		return "a map of " + s.Values.shape()
	case len(s.AnyOf) > 0:
		var kinds []string
		for _, k := range s.AnyOf {
			kinds = append(kinds, k.shape())
		}
		return strings.Join(kinds, " or ")
	case s.Format != "":
		return s.Type + " (" + s.Format + ")"
	case s.Minimum != nil:
		return s.Type + " (from " + strconv.Itoa(*s.Minimum) + ")"
	}
	return s.Type
}

// sources reads the comments on types and fields, and the constants of string
// types, from the packages that the types are in.
type sources struct {
	root     string
	packages map[string]*comments
}

type comments struct {
	types  map[string]string   // by type
	fields map[string]string   // by type and field: "Process.PID"
	values map[string][]string // the constants of a string type
}

func (s *sources) field(t reflect.Type, name string) string {
	return s.of(t).fields[baseName(t)+"."+name]
}

func (s *sources) values(t reflect.Type) []string {
	if t.PkgPath() == "" {
		return nil
	}
	return s.of(t).values[t.Name()]
}

// baseName is t's name without its type arguments.
func baseName(t reflect.Type) string {
	name, _, _ := strings.Cut(t.Name(), "[")
	return name
}

func (s *sources) of(t reflect.Type) *comments {
	path := strings.TrimPrefix(t.PkgPath(), module)
	if c := s.packages[path]; c != nil {
		return c
	}
	c := &comments{types: map[string]string{}, fields: map[string]string{}, values: map[string][]string{}}
	s.packages[path] = c
	names, _ := filepath.Glob(filepath.Join(s.root, filepath.FromSlash(path), "*.go"))
	for _, name := range names {
		if strings.HasSuffix(name, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(token.NewFileSet(), name, nil, parser.ParseComments|parser.SkipObjectResolution)
		if err != nil {
			continue // the compiler reports it; what it describes is missed here
		}
		for _, d := range f.Decls {
			if g, ok := d.(*ast.GenDecl); ok {
				c.add(g)
			}
		}
	}
	return c
}

func (c *comments) add(g *ast.GenDecl) {
	for _, spec := range g.Specs {
		switch d := spec.(type) {
		case *ast.TypeSpec:
			c.types[d.Name.Name] = sentence(g.Doc, d.Doc, d.Comment)
			if st, ok := d.Type.(*ast.StructType); ok {
				for _, f := range st.Fields.List {
					for _, name := range f.Names {
						c.fields[d.Name.Name+"."+name.Name] = sentence(f.Doc, f.Comment)
					}
				}
			}
		case *ast.ValueSpec:
			t, ok := d.Type.(*ast.Ident)
			if !ok || g.Tok != token.CONST {
				continue
			}
			for _, v := range d.Values {
				if lit, ok := v.(*ast.BasicLit); ok && lit.Kind == token.STRING {
					if text, err := strconv.Unquote(lit.Value); err == nil {
						c.values[t.Name] = append(c.values[t.Name], text)
					}
				}
			}
		}
	}
}

// sentence is a comment as a description: on one line, starting with a
// capital.
func sentence(groups ...*ast.CommentGroup) string {
	var words []string
	for _, g := range groups {
		words = append(words, strings.Fields(g.Text())...)
	}
	text := strings.Join(words, " ")
	first, size := utf8.DecodeRuneInString(text)
	if size == 0 {
		return ""
	}
	return string(unicode.ToUpper(first)) + text[size:]
}
