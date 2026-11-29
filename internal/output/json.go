package output

import (
	"encoding/json"
	"strings"

	"github.com/pranshuparmar/witr/pkg/model"
)

// MarshalJSON renders v as indented JSON without escaping <, > and &, which
// appear in port mappings and command lines.
func MarshalJSON(v any) (string, error) {
	var b strings.Builder
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		return "", err
	}
	return strings.TrimSuffix(b.String(), "\n"), nil
}

func ToJSON(r model.Result) (string, error) {
	return MarshalJSON(r)
}

type shortProcess struct {
	PID          int
	Command      string
	PPID         int  `json:",omitempty"`
	ParentExited bool `json:",omitempty"`
}

// toShort trims a process to the fields short and tree JSON carry, keeping
// the PPID where the process that started it has exited.
func toShort(p model.Process) shortProcess {
	s := shortProcess{PID: p.PID, Command: p.Command}
	if p.ParentExited {
		s.PPID, s.ParentExited = p.PPID, true
	}
	return s
}

func ToShortJSON(r model.Result) (string, error) {
	return MarshalJSON(shortValue(r))
}

func shortValue(r model.Result) []shortProcess {
	ancestry := make([]shortProcess, len(r.Ancestry))
	for i, p := range r.Ancestry {
		ancestry[i] = toShort(p)
	}
	return ancestry
}

func ToTreeJSON(r model.Result) (string, error) {
	return MarshalJSON(treeValue(r))
}

type treeResult struct {
	Ancestry []shortProcess
	Children []shortProcess `json:",omitempty"`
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
	return MarshalJSON(warningsValue(r))
}

type warningResult struct {
	PID      int
	Process  string
	Command  string
	Warnings []string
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
	}
}

func ToEnvJSON(r model.Result) (string, error) {
	return MarshalJSON(envValue(r))
}

type envResult struct {
	PID     int
	Process string
	Command string
	Env     []string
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
