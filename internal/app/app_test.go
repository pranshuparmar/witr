package app

import (
	"errors"
	"strings"
	"testing"

	procpkg "github.com/pranshuparmar/witr/internal/proc"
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
		err := containerTimeoutError(query, &procpkg.RuntimeTimeoutError{Runtimes: []string{"podman"}})
		if got := classifyError(err); got != ExitInternalError {
			t.Errorf("classifyError(%q) = %d, want %d", err, got, ExitInternalError)
		}
	}
}

// Only a lookup that found nothing gets the not-found hint.
func TestErrorWithHint(t *testing.T) {
	t.Parallel()
	if got := errorWithHint(errors.New("invalid pid")); strings.Contains(got, "No matching") {
		t.Errorf("invalid input got the not-found hint:\n%s", got)
	}
	if got := errorWithHint(errors.New(`no running process or service named "x"`)); !strings.Contains(got, "No matching") {
		t.Errorf("a lookup that found nothing lost its hint:\n%s", got)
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
