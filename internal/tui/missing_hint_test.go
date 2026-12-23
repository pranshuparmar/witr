package tui

import (
	"strings"
	"testing"

	"github.com/pranshuparmar/witr/internal/proc"
)

// The Containers footer says whose containers aren't listed, and offers more
// rights only when witr lacks them.
func TestMissingHint(t *testing.T) {
	defer func(f func() bool) { elevated = f }(elevated)
	denied := &proc.RuntimeDeniedError{Runtimes: []string{"docker"}}
	elevated = func() bool { return false }
	if got := missingHint(nil); got != "" {
		t.Errorf("nothing missing: %q", got)
	}
	if got := missingHint(denied); !strings.HasPrefix(got, " (no access to docker; ") || !strings.HasSuffix(got, " may show more)") {
		t.Errorf("refused: %q", got)
	}
	if got := missingHint(&proc.RuntimeTimeoutError{Runtimes: []string{"podman"}}); !strings.HasPrefix(got, " (podman didn't answer within ") {
		t.Errorf("timed out: %q", got)
	}
	elevated = func() bool { return true }
	if got := missingHint(denied); got != " (no access to docker)" {
		t.Errorf("refused as root: %q", got)
	}
}
