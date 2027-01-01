package output

import (
	"encoding/json"
	"fmt"
	"slices"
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
	return MarshalJSON(reportDocument{SchemaURL("report"), listed(r)})
}

// listed is r as the full report prints it: a list or map that is always
// there but has nothing in it is [] or {}, never null, which a script would
// have to tell apart. r itself, which the caller may still use, stays as it
// is.
func listed(r model.Result) model.Result {
	r.Process = listedProcess(r.Process)
	r.Ancestry = listedProcesses(r.Ancestry)
	if len(r.Children) > 0 {
		r.Children = listedProcesses(r.Children)
	}
	r.Warnings = nonNil(r.Warnings)
	r.NotRunning = listedEndings(r.NotRunning)
	if r.LastExit != nil {
		r.LastExit = &listedEndings([]model.Ending{*r.LastExit})[0]
	}
	if r.Source.Details == nil {
		r.Source.Details = map[string]string{}
	}
	if r.FileContext != nil {
		files := *r.FileContext
		files.LockedFiles = nonNil(files.LockedFiles)
		r.FileContext = &files
	}
	return r
}

func listedProcess(p model.Process) model.Process {
	p.Sockets = nonNil(p.Sockets)
	return p
}

func listedProcesses(ps []model.Process) []model.Process {
	out := make([]model.Process, len(ps))
	for i, p := range ps {
		out[i] = listedProcess(p)
	}
	return out
}

func listedEndings(ends []model.Ending) []model.Ending {
	out := slices.Clone(ends)
	for i := range out {
		out[i].Chain = nonNil(out[i].Chain)
	}
	return out
}

// shortProcess is a process of a chain, or one that another started, with
// only what tells it apart.
type shortProcess struct {
	PID     int
	Command string // its name
	// PPID, ParentExited and SessionLeader are there where the process that
	// started this one has exited. PPID is then the parent it has now, on
	// Windows still the PID of the one that exited.
	PPID          int  `json:",omitempty"`
	ParentExited  bool `json:",omitempty"` // the process that started this one has exited
	SessionLeader int  `json:",omitempty"` // the PID of its session's leader, when that is the process above it
}

// matched is how the main command's target matched the process, which every
// view's JSON has.
type matched struct {
	AlsoMatched     []model.ProcessMatch `json:",omitempty"` // the other processes that the target matched, which belong to the same program
	MatchedBy       string               `json:",omitempty"` // how a name that was looked up fits the process, in the full report's words
	MatchedArgument string               `json:",omitempty"` // the argument on its command line that the name fits
	NearMatches     []model.NearMatch    `json:",omitempty"` // the programs that the name fits less closely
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

// ToShortJSON is the main command's --short --json: the chain, in an object
// that says what it answers.
func ToShortJSON(r model.Result) (string, error) {
	return MarshalJSON(shortDocument{SchemaURL("short"), shortResult{targetOf(r), shortValue(r), matchedOf(r)}})
}

// shortResult is a process as the chain that led to it.
type shortResult struct {
	Target   *model.Target  `json:",omitempty"` // what was looked up
	Ancestry []shortProcess // the chain that led to the process, from the top; the process itself is last

	matched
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
	return MarshalJSON(treeDocument{SchemaURL("tree"), v})
}

// treeResult is a process with the chain that led to it and its children.
type treeResult struct {
	Target   *model.Target  `json:",omitempty"` // what was looked up
	Ancestry []shortProcess // the chain that led to the process, from the top; the process itself is last
	Children []shortProcess `json:",omitempty"` // the processes whose parent it is now, adopted ones included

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
	return MarshalJSON(warningsDocument{SchemaURL("warnings"), v})
}

// warningResult is a process and what stands out about it.
type warningResult struct {
	Target   *model.Target `json:",omitempty"` // what was looked up
	PID      int
	Process  string   // its name
	Command  string   // its command line
	Warnings []string // what stands out about it
	Notes    []string `json:",omitempty"` // facts worth knowing that are normal for many processes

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

	return warningResult{
		PID:      r.Process.PID,
		Process:  procName,
		Command:  cmdLine,
		Warnings: nonNil(r.Warnings),
		Notes:    r.Notes,
	}
}

func ToEnvJSON(r model.Result) (string, error) {
	v := envValue(r)
	v.Target, v.matched = targetOf(r), matchedOf(r)
	return MarshalJSON(envDocument{SchemaURL("env"), v})
}

// envResult is a process and its environment variables.
type envResult struct {
	Target  *model.Target `json:",omitempty"` // what was looked up
	PID     int
	Process string   // its name
	Command string   // its command line
	Env     []string // its environment variables, each as "NAME=value"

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
		Env:     nonNil(r.Process.Env),
	}
}
