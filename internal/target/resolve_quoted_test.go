package target

import (
	"testing"
)

// On Unix the command line is argv joined with spaces. An apostrophe in an
// earlier argument is just another character and must not hide later tokens.
func TestMatchesExactTokenUnixApostrophe(t *testing.T) {
	cmdline := `sh -c 'echo it works' /usr/bin/python3`
	if !matchesExactToken(cmdline, "python3") {
		t.Errorf("matchesExactToken(%q, %q) = false, want true", cmdline, "python3")
	}
	if matchesExactToken(cmdline, "works") {
		t.Errorf("matchesExactToken(%q, %q) = true, want false (quoted prose is not a token)", cmdline, "works")
	}
}
