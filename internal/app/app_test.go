package app

import (
	"bytes"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/pranshuparmar/witr/internal/output"
	procpkg "github.com/pranshuparmar/witr/internal/proc"
	"github.com/pranshuparmar/witr/internal/target"
	"github.com/pranshuparmar/witr/pkg/model"
	"github.com/spf13/cobra"
)

// The mappings here drive script and CI integrations, so any
// regression in classification is a breaking change for users.
func TestClassifyError(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		msg  string
		want int
	}{
		{"permission denied → 3", "open /proc/1/environ: permission denied", ExitPermission},
		{"operation not permitted → 3", "kill: operation not permitted", ExitPermission},
		{"insufficient permissions → 3", "insufficient permissions to read process info", ExitPermission},

		{"no matching → 2", "no matching process found", ExitNotFound},
		{"no running process → 2", "no running process with that name", ExitNotFound},
		{"not found → 2", "process 999999 not found", ExitNotFound},
		{"no process → 2", "no process listening on port 80", ExitNotFound},

		{"invalid → 4", "invalid pid", ExitInvalidInput},
		{"empty name → 4", "invalid name: must not be empty", ExitInvalidInput},
		{"must specify → 4", "must specify --pid, --port, --file, or a process name", ExitInvalidInput},

		{"unknown error → internal", "something exploded", ExitInternalError},
		{"a network folder out of reach → internal", `can't tell which process holds \\nas\a.txt: Windows can't reach that network folder`, ExitInternalError},
		{"empty message → internal", "", ExitInternalError},

		{"case-insensitive (uppercase)", "PERMISSION DENIED", ExitPermission},
		{"case-insensitive (mixed)", "No Matching Process", ExitNotFound},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := classifyError(errors.New(tt.msg))
			if got != tt.want {
				t.Errorf("classifyError(%q) = %d, want %d", tt.msg, got, tt.want)
			}
		})
	}
}

// A runtime that didn't answer exits 5, even when the query quoted in the
// message holds words the text checks look for.
func TestClassifyErrorRuntimeTimeout(t *testing.T) {
	t.Parallel()
	for _, query := range []string{"invalid-db", "api-not-found", "not-running", "db"} {
		err := unansweredError(query, &procpkg.RuntimeTimeoutError{Runtimes: []string{"podman"}})
		if got := classifyError(err); got != ExitInternalError {
			t.Errorf("classifyError(%q) = %d, want %d", err, got, ExitInternalError)
		}
	}
}

// Only a lookup that found nothing gets the not-found hint.
func TestWithSuggestions(t *testing.T) {
	t.Parallel()
	if got := withSuggestions("invalid pid", ExitInvalidInput, nil); strings.Contains(got, "No matching") {
		t.Errorf("invalid input got the not-found hint:\n%s", got)
	}
	if got := withSuggestions(`no running process or service named "x"`, ExitNotFound, nil); !strings.Contains(got, "No matching") {
		t.Errorf("a lookup that found nothing lost its hint:\n%s", got)
	}
	hints := []model.Suggestion{{Args: []string{"nginx"}, Reason: "nginx (pid 812) is running"}, {Args: []string{"--port", "80"}}}
	want := `no running process or service named "ngnix"

Did you mean:
  witr nginx        nginx (pid 812) is running
  witr --port 80

For usage and options, run: witr --help`
	if got := withSuggestions(`no running process or service named "ngnix"`, ExitNotFound, hints); got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

// An internal error must be distinguishable from "process has warnings" so
// scripts gating on exit 1 don't conflate the two.
func TestExitCodesDistinct(t *testing.T) {
	t.Parallel()
	if ExitInternalError == ExitWarnings {
		t.Errorf("ExitInternalError (%d) must differ from ExitWarnings (%d)", ExitInternalError, ExitWarnings)
	}
	if ExitInternalError != 5 {
		t.Errorf("ExitInternalError = %d, want 5 (documented)", ExitInternalError)
	}
	if ExitCauseUnknown != 6 {
		t.Errorf("ExitCauseUnknown = %d, want 6 (documented)", ExitCauseUnknown)
	}
}

// Across several targets the most severe code wins: cause unknown outranks
// plain warnings but not any failure.
func TestExitSeverityOrder(t *testing.T) {
	t.Parallel()
	order := []int{ExitOK, ExitWarnings, ExitCauseUnknown, ExitNotFound, ExitPermission, ExitInvalidInput, ExitInternalError}
	for i := 1; i < len(order); i++ {
		if exitSeverity[order[i]] <= exitSeverity[order[i-1]] {
			t.Errorf("exit %d should rank above exit %d", order[i], order[i-1])
		}
	}
}

// A failed lookup's exit code never comes from the user's own value quoted in
// its message: a file named "permission denied" that doesn't exist is not
// found, not a permission problem. A sentinel tells first; the words of the
// rest of the message come after.
func TestClassifyLookupErrorIgnoresValue(t *testing.T) {
	t.Parallel()
	file := func(v string) model.Target { return model.Target{Type: model.TargetFile, Value: v} }
	name := func(v string) model.Target { return model.Target{Type: model.TargetName, Value: v} }
	rel := filepath.Join("dir", "permission denied")
	abs, err := filepath.Abs(rel)
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name string
		t    model.Target
		err  error
		want int
	}{
		{"missing file", file("/x/permission denied"), target.NotFound("file %s does not exist", "/x/permission denied"), ExitNotFound},
		{"missing file, unsupported's words", file("/x/not supported on"), target.NotFound("file %s does not exist", "/x/not supported on"), ExitNotFound},
		{"no such name", name("operation not permitted"), target.NotFound("no running process or service named %q", "operation not permitted"), ExitNotFound},
		{"relative file, quoted as its absolute path", file(rel), fmt.Errorf("lsof failed for %s: exit status 2", abs), ExitInternalError},
		{"name, Go-quoted", name("not found"), fmt.Errorf("can't list processes for %q: exit status 1", "not found"), ExitInternalError},
		{"name, as given", name("invalid"), fmt.Errorf("odd answer for invalid: exit status 1"), ExitInternalError},
		{"words outside the value still count", name("invalid"), fmt.Errorf("open /proc/1/stat for %q: permission denied", "invalid"), ExitPermission},
		{"a value that joins the text around it", name("t"), fmt.Errorf("no%s found", "t"), ExitInternalError},
		{"a value inside a word of the message", name("su"), fmt.Errorf("insufficient permissions to read %s", "su"), ExitPermission},
		{"a value inside a word, and quoted", name("ss"), fmt.Errorf("can't read %q: access denied, insufficient permissions", "ss"), ExitPermission},
	}
	for _, tt := range tests {
		if got := classifyLookupError(tt.err, tt.t); got != tt.want {
			t.Errorf("%s: classifyLookupError(%q, %q) = %d, want %d", tt.name, tt.err, tt.t.Value, got, tt.want)
		}
	}

	// Through the main command's handling, a missing file whose name holds
	// unsupported's words is not found, with the not-found hint.
	cmd := &cobra.Command{}
	var out, errOut bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetErr(&errOut)
	missing := file("/x/not supported on")
	if code := handleResolveError(cmd, &out, output.NewPrinter(&out), missing, target.NotFound("file %s does not exist", missing.Value), appFlags{}, false, nil); code != ExitNotFound || !strings.Contains(errOut.String(), "No matching process") {
		t.Errorf("handleResolveError: exit %d, stderr %q", code, errOut.String())
	}
}
