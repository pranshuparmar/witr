package output

import (
	"encoding/json"
	"fmt"
	"strings"
	"unicode/utf16"

	"github.com/pranshuparmar/witr/pkg/model"
)

// MarshalJSON renders v as indented JSON without escaping <, > and &, which
// appear in port mappings and command lines. What the text views escape
// before it reaches a terminal (DEL, the C1 controls, the format characters
// that hide or reorder text) is written as \u escapes too: encoding/json
// escapes only the C0 controls, and JSON often goes to a terminal.
func MarshalJSON(v any) (string, error) {
	var b strings.Builder
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		return "", err
	}
	return escapeJSONText(strings.TrimSuffix(b.String(), "\n")), nil
}

// escapeJSONText writes the runes a terminal could act on as \u escapes.
// They can only be inside strings (JSON's own syntax is ASCII), where an
// escape reads back as the same rune.
func escapeJSONText(s string) string {
	i := strings.IndexFunc(s, jsonEscaped)
	if i < 0 {
		return s
	}
	var b strings.Builder
	b.Grow(len(s) + 16)
	b.WriteString(s[:i])
	for _, r := range s[i:] {
		if !jsonEscaped(r) {
			b.WriteRune(r)
			continue
		}
		if r > 0xffff {
			r1, r2 := utf16.EncodeRune(r)
			fmt.Fprintf(&b, "\\u%04x\\u%04x", r1, r2)
			continue
		}
		fmt.Fprintf(&b, "\\u%04x", r)
	}
	return b.String()
}

func jsonEscaped(r rune) bool {
	return r == 0x7f || r >= 0x80 && r <= 0x9f || hiddenFormat(r)
}

func ToJSON(r model.Result) (string, error) {
	return MarshalJSON(r)
}

type shortProcess struct {
	PID           int
	Command       string
	PPID          int           `json:",omitempty"`
	ParentExited  bool          `json:",omitempty"`
	SessionLeader int           `json:",omitempty"`
	Target        *model.Target `json:",omitempty"` // on the main command's process, the target it answers

	matched // on the main command's process
}

// matched is how the main command's target matched the process, which every
// view's JSON has.
type matched struct {
	AlsoMatched     []model.ProcessMatch `json:",omitempty"`
	MatchedBy       string               `json:",omitempty"`
	MatchedArgument string               `json:",omitempty"`
	NearMatches     []model.NearMatch    `json:",omitempty"`
}

func matchedOf(r model.Result) matched {
	return matched{r.AlsoMatched, r.MatchedBy, r.MatchedArgument, r.NearMatches}
}

// toShort trims a process to the fields short and tree JSON carry, keeping
// the PPID where the process that started it has exited.
func toShort(p model.Process) shortProcess {
	s := shortProcess{PID: p.PID, Command: p.Command}
	if p.ParentExited {
		s.PPID, s.ParentExited, s.SessionLeader = p.PPID, true, p.SessionLeader
	}
	return s
}

// ToShortJSON is the main command's --short --json: the chain, with the
// process itself naming the target it answers, so an entry of several
// targets' list stands on its own.
func ToShortJSON(r model.Result) (string, error) {
	v := shortValue(r)
	if n := len(v); n > 0 {
		v[n-1].Target, v[n-1].matched = targetOf(r), matchedOf(r)
	}
	return MarshalJSON(v)
}

// targetOf is the target a main-command result answers, or nil. witr all's
// entries leave it out: their PID says which process each one is.
func targetOf(r model.Result) *model.Target {
	if r.Target.Type == "" {
		return nil
	}
	t := r.Target
	return &t
}

func shortValue(r model.Result) []shortProcess {
	ancestry := make([]shortProcess, len(r.Ancestry))
	for i, p := range r.Ancestry {
		ancestry[i] = toShort(p)
	}
	return ancestry
}

func ToTreeJSON(r model.Result) (string, error) {
	v := treeValue(r)
	v.Target, v.matched = targetOf(r), matchedOf(r)
	return MarshalJSON(v)
}

type treeResult struct {
	Target   *model.Target `json:",omitempty"`
	Ancestry []shortProcess
	Children []shortProcess `json:",omitempty"`

	matched
}

func treeValue(r model.Result) treeResult {
	res := treeResult{
		Ancestry: make([]shortProcess, len(r.Ancestry)),
	}

	for i, p := range r.Ancestry {
		res.Ancestry[i] = toShort(p)
	}

	if len(r.Children) > 0 {
		res.Children = make([]shortProcess, len(r.Children))
		for i, p := range r.Children {
			res.Children[i] = toShort(p)
		}
	}
	return res
}

func ToWarningsJSON(r model.Result) (string, error) {
	v := warningsValue(r)
	v.Target, v.matched = targetOf(r), matchedOf(r)
	return MarshalJSON(v)
}

type warningResult struct {
	Target   *model.Target `json:",omitempty"`
	PID      int
	Process  string
	Command  string
	Warnings []string
	Notes    []string `json:",omitempty"`

	matched
}

func warningsValue(r model.Result) warningResult {

	procName := "unknown"
	if len(r.Ancestry) > 0 {
		procName = r.Ancestry[len(r.Ancestry)-1].Command
	} else if r.Process.Command != "" {
		procName = r.Process.Command
	}

	cmdLine := r.Process.Cmdline
	if cmdLine == "" {
		cmdLine = r.Process.Command
	}

	warnings := r.Warnings
	if warnings == nil {
		warnings = []string{}
	}

	return warningResult{
		PID:      r.Process.PID,
		Process:  procName,
		Command:  cmdLine,
		Warnings: warnings,
		Notes:    r.Notes,
	}
}

func ToEnvJSON(r model.Result) (string, error) {
	v := envValue(r)
	v.Target, v.matched = targetOf(r), matchedOf(r)
	return MarshalJSON(v)
}

type envResult struct {
	Target  *model.Target `json:",omitempty"`
	PID     int
	Process string
	Command string
	Env     []string

	matched
}

func envValue(r model.Result) envResult {

	procName := "unknown"
	if len(r.Ancestry) > 0 {
		procName = r.Ancestry[len(r.Ancestry)-1].Command
	} else if r.Process.Command != "" {
		procName = r.Process.Command
	}

	return envResult{
		PID:     r.Process.PID,
		Process: procName,
		Command: r.Process.Cmdline,
		Env:     r.Process.Env,
	}
}
